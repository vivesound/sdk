// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Concurrent;
using System.IO;
using System.Linq;
using System.Net.Sockets;
using System.Net;
using System.Threading;
using System.Threading.Tasks;

namespace ViveSound.Sdk.Ctl.Tests;

// Test-only TCP proxy that sits between a gRPC client and server.
// Supports injecting network failures: dropping connections and discarding server replies.
// Thread-safe; designed for single-test use.
internal sealed class TcpProxy : IAsyncDisposable
{
    private sealed record ProxiedConnection : IDisposable
    {
        private readonly object _lock = new();
        private bool _disposed;

        public CancellationToken Token => Cts.Token;

        public required CancellationTokenSource Cts;
        public required TaskCompletionSource Tcs;

        public required TcpClient ClientConn;
        public required TcpClient ServerConn;

        // Cancel the connection token if not yet disposed, then wait for the task to complete.
        // Uses TryEnter: if Dispose holds the lock, skip cancel (Cts is being disposed).
        // Wait is always performed outside the lock.
        public void CancelAndWait()
        {
            if (Monitor.TryEnter(_lock))
            {
                try
                {
                    if (!_disposed)
                        Cts.Cancel();
                }
                finally
                {
                    Monitor.Exit(_lock);
                }
            }
            Tcs.Task.Wait();
        }

        public void Dispose()
        {
            lock (_lock)
            {
                _disposed = true;
                ClientConn.Dispose();
                ServerConn.Dispose();
                Cts.Dispose();
            }
        }
    }

    private readonly TcpListener _listener;
    private readonly Uri _upstream;
    private readonly Task _acceptLoop;
    private readonly CancellationTokenSource _lifetimeCts = new();
    private readonly SemaphoreSlim _connectionAccepted = new(0);
    private readonly SemaphoreSlim _connectionDropped = new(0);
    private readonly ConcurrentDictionary<ProxiedConnection, byte> _connections = new();

    private volatile int _acceptedConnectionCount;
    private volatile int _droppedConnectionCount;
    private volatile int _discardedByteCount;
    private volatile bool _dropOnAccept;
    private volatile bool _discardServerReplies;

    public TcpProxy(Uri upstream)
    {
        _upstream = upstream;
        _listener = new TcpListener(IPAddress.Loopback, 0);
        _listener.Start();
        _acceptLoop = Task.Run(AcceptLoopAsync);
    }

    public async ValueTask DisposeAsync()
    {
        _lifetimeCts.Cancel();
        _listener.Stop();

        DropAllConnections();
        await _acceptLoop;

        _lifetimeCts.Dispose();
        _connectionAccepted.Dispose();
        _connectionDropped.Dispose();
    }

    // Proxy's listen address; point the gRPC client here.
    public Uri Address
    {
        get
        {
            var endpoint = (IPEndPoint)_listener.LocalEndpoint;
            return new Uri($"http://127.0.0.1:{endpoint.Port}");
        }
    }

    // When true, immediately closes each new incoming connection after accept.
    public bool DropOnAccept
    {
        get => _dropOnAccept;
        set => _dropOnAccept = value;
    }

    // When true, discards all data flowing from the upstream server to the client.
    public bool DiscardServerReplies
    {
        get => _discardServerReplies;
        set => _discardServerReplies = value;
    }

    // Number of TCP connections accepted so far.
    public int AcceptedConnectionCount => _acceptedConnectionCount;

    // Number of TCP connections dropped so far.
    public int DroppedConnectionCount => _droppedConnectionCount;

    // Total number of server-to-client bytes discarded so far.
    public int DiscardedByteCount => _discardedByteCount;

    // Close all currently active proxied connections.
    public void DropAllConnections()
    {
        foreach (var conn in _connections.Keys)
        {
            if (_connections.TryRemove(conn, out _))
                conn.CancelAndWait();
        }
    }

    // Returns a task that completes the next time a connection is accepted.
    public Task WaitConnectionAcceptedAsync() => _connectionAccepted.WaitAsync();

    // Returns a task that completes the next time a connection is dropped.
    public Task WaitConnectionDroppedAsync() => _connectionDropped.WaitAsync();

    private async Task AcceptLoopAsync()
    {
        try
        {
            while (!_lifetimeCts.Token.IsCancellationRequested)
            {
                var clientTcp = await _listener.AcceptTcpClientAsync(_lifetimeCts.Token);

                Interlocked.Increment(ref _acceptedConnectionCount);
                _connectionAccepted.Release();

                if (DropOnAccept)
                {
                    clientTcp.Dispose();
                    Interlocked.Increment(ref _droppedConnectionCount);
                    _connectionDropped.Release();
                    continue;
                }

                _ = Task.Run(() => ProxyConnectionAsync(clientTcp));
            }
        }
        catch (OperationCanceledException)
        {
        }
        catch (SocketException) when (_lifetimeCts.IsCancellationRequested)
        {
        }
        catch (Exception unexpectedEx)
        {
            Environment.FailFast(
                $"Unexpected exception in {nameof(AcceptLoopAsync)}", unexpectedEx);
        }
    }

    private async Task ProxyConnectionAsync(TcpClient clientTcp)
    {
        using var proxyConn = new ProxiedConnection()
        {
            Cts = CancellationTokenSource.CreateLinkedTokenSource(_lifetimeCts.Token),
            Tcs = new(),
            ClientConn = clientTcp,
            ServerConn = new(),
        };

        _connections.TryAdd(proxyConn, 0);

        try
        {
            proxyConn.ClientConn.NoDelay = true;
            proxyConn.ServerConn.NoDelay = true;

            await proxyConn.ServerConn.ConnectAsync(_upstream.Host, _upstream.Port, proxyConn.Token);

            var clientStream = proxyConn.ClientConn.GetStream();
            var serverStream = proxyConn.ServerConn.GetStream();

            var clientToServer = ForwardStreamAsync(clientStream, serverStream, false, proxyConn.Token);
            var serverToClient = ForwardStreamAsync(serverStream, clientStream, true, proxyConn.Token);

            try
            {
                await clientToServer;
            }
            finally
            {
                await serverToClient;
            }
        }
        catch (OperationCanceledException)
        {
            Interlocked.Increment(ref _droppedConnectionCount);
            _connectionDropped.Release();
        }
        catch (Exception unexpectedEx)
        {
            Environment.FailFast(
                $"Unexpected exception in {nameof(ProxyConnectionAsync)}", unexpectedEx);
        }
        finally
        {
            _connections.TryRemove(proxyConn, out _);
            proxyConn.Tcs.SetResult();
        }
    }

    private async Task ForwardStreamAsync(
        NetworkStream src, NetworkStream dst, bool checkDiscard, CancellationToken ct)
    {
        var buf = new byte[65536];
        try
        {
            while (true)
            {
                var n = await src.ReadAsync(buf.AsMemory(), ct);
                if (n == 0)
                    break;

                if (checkDiscard && DiscardServerReplies)
                {
                    Interlocked.Add(ref _discardedByteCount, n);
                }
                else
                {
                    await dst.WriteAsync(buf.AsMemory(0, n), ct);
                }
            }
        }
        catch (IOException ioEx) when (ioEx.InnerException is OperationCanceledException)
        {
            throw ioEx.InnerException;
        }
        catch (IOException)
        {
        }
    }
}
