// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using Grpc.Core;
using Grpc.Net.Client;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Logging.Abstractions;
using System.Collections.Immutable;
using ViveSound.Sdk.Ctl.Dto;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Client for the ViveEngine Control API. It wraps a gRPC channel and an engine
/// session, and exposes each engine RPC as an asynchronous method.
///
/// On top of gRPC, it adds:
/// <list type="bullet">
/// <item>session management: a session is opened on connect, renewed
/// periodically by a background keepalive, and closed on disconnect;</item>
/// <item>an idiomatic API: async methods, DTO records, cancellation tokens, and
/// per-request timeouts;</item>
/// <item>typed error handling via the <see cref="EngineException"/>
/// hierarchy;</item>
/// <item>connection events: <see cref="ConnectedAsync"/> and
/// <see cref="ClosedAsync"/> notify when the session opens and closes;</item>
/// <item>logging: diagnostics are emitted through an optional
/// <see cref="Microsoft.Extensions.Logging.ILogger"/>.</item>
/// </list>
///
/// Connecting is optional: if an RPC is called on a client that is not connected
/// yet, that first call connects automatically. Calling
/// <see cref="ConnectAsync"/> explicitly is only needed to connect eagerly.
///
/// The client is thread-safe. Concurrent <see cref="ConnectAsync"/> and
/// <see cref="CloseAsync"/> calls are serialized internally, while RPC calls
/// normally proceed concurrently. <see cref="CloseAsync"/> aborts any pending
/// calls, including an in-progress connect.
///
/// Each RPC surfaces failures in three ways: cancelling the per-call token
/// throws <see cref="OperationCanceledException"/>; exceeding the per-request
/// timeout throws <see cref="TimeoutException"/>; calling on a closed client, or
/// losing the connection, throws <see cref="EngineConnectionException"/>. Errors
/// reported by the engine surface as other <see cref="EngineException"/>
/// subclasses.
/// </summary>
public sealed partial class AsyncEngineClient : IAsyncEngineClient
{
    #region Connection lifetime

    // Cancels the entire client lifetime. When cancelled, also cancels _connectionCts.
    // Not protected by any lock, thread-safe on its own.
    private readonly CancellationTokenSource _lifetimeCts = new();

    // Cancels all ongoing requests and tasks.
    // Not protected by any lock, thread-safe on its own.
    private readonly CancellationTokenSource _connectionCts;

    // Represents the current state of the client connection lifecycle.
    private enum ClientState
    {
        LazyConnect,    // Not connected, should auto-connect on first use.
        Connecting,     // Connection attempt in progress.
        Connected,      // Connection established.
        Closing,        // Connection is being closed from client side.
        Aborting,       // Connection is being aborted after server error.
        Closed,         // Connection closed by server or client.
        Disposed,       // Dispose called.
    }

    // Synchronous lock using Monitor for protecting client state.
    // Used only for short, non-blocking critical sections.
    // Never held across async operations or I/O calls.
    private readonly object _stateLock = new();

    // Current state of the client connection lifecycle.
    // State transitions are protected by _stateLock.
    private ClientState _state = ClientState.LazyConnect;

    // Tasks for connecting and disconnecting.
    // (Re)creation of tasks and assigning this fields is protected by _stateLock.
    // Tasks themselves are running without a lock.
    private Task? _connectTask;
    private Task? _closeTask;

    // Exception to throw on attempt to use client in Disconnected state.
    // Protected by _stateLock.
    private Exception? _disconnectReason;

    // Counter of ongoing requests.
    // Protected by _stateLock.
    private int _ongoingRequestsCount;
    // Semaphore to wait when _ongoingRequestsCount becomes zero.
    private readonly SemaphoreSlim _ongoingRequestsLock = new(initialCount: 1, maxCount: 1);

    // Semaphore to signal state changes.
    private readonly SemaphoreSlim _notificationSem = new(initialCount: 0);
    // Background task that processes notofications and invokes event handlers.
    private Task? _notificationTask;

    #endregion

    #region ViveEngine session

    // Asynchronous lock that protects opening and closing session.
    private readonly SemaphoreSlim _sessionLock = new(initialCount: 1, maxCount: 1);

    // Unique token returned by server.
    // Set when session is opened.
    // Protected by _sessionLock.
    private string _sessionToken = string.Empty;

    // Keepalive task that regularly sends session renewal requests to engine.
    // Protected by _sessionLock.
    private TimeSpan _sessionKeepaliveInterval;
    private Task? _sessionKeepaliveTask;

    #endregion

    #region gRPC objects

    // Auto-generated gRPC stub for making remote calls to ViveEngine service.
    // Wraps GrpcChannel.
    // Underlying GrpcChannel may or may not be owned by ViveEngineClient.
    private readonly VsEngine.VsEngineClient _rpcClient;

    // gRPC channel used for communication.
    private GrpcChannel _channel;
    // True if ViveEngineClient owns _channel and should dispose it.
    private bool _ownsChannel;

    #endregion

    #region Client config

    // Address, timeouts, etc.
    private readonly EngineClientOptions _options;
    // Logger for diagnostic output.
    private readonly ILogger _logger;

    #endregion

    /// <summary>
    /// Creates a client that owns its gRPC channel. The channel is created for
    /// <see cref="EngineClientOptions.Address"/>, or for the auto-discovered
    /// default engine when the address is <c>null</c>. Does not connect; the
    /// session is opened on <see cref="ConnectAsync"/> or on the first RPC.
    /// </summary>
    public AsyncEngineClient(EngineClientOptions? options = null,
                                ILogger<AsyncEngineClient>? logger = null)
        : this(options, logger, channel: null, createOwnedChannel: true)
    {
    }

    /// <summary>
    /// Creates a client that uses a caller-supplied <paramref name="channel"/>.
    /// The channel is not owned, so it is not disposed by the client. Does not
    /// connect; the session is opened on <see cref="ConnectAsync"/> or on the
    /// first RPC.
    /// </summary>
    public AsyncEngineClient(GrpcChannel channel,
                               EngineClientOptions? options = null,
                                ILogger<AsyncEngineClient>? logger = null)
        : this(options, logger, channel, createOwnedChannel: false)
    {
    }

    private AsyncEngineClient(EngineClientOptions? options,
                              ILogger<AsyncEngineClient>? logger,
                                  GrpcChannel? channel,
                                  bool createOwnedChannel)
    {
        _connectionCts = CancellationTokenSource.CreateLinkedTokenSource(_lifetimeCts.Token);

        try
        {
            _logger = logger ?? NullLogger<AsyncEngineClient>.Instance;

            _options = (options != null ? options with { } : new EngineClientOptions());
            _options.ResolveUserName();

            if (createOwnedChannel)
            {
                if (_options.Address == null)
                {
                    var meta = EngineDiscovery.GetDefaultEngine();
                    _options = _options with { Address = new Uri("http://" + meta.RpcAddress) };
                }

                _channel = GrpcChannel.ForAddress(_options.Address);
                _ownsChannel = true;
            }
            else
            {
                ArgumentNullException.ThrowIfNull(channel);

                _channel = channel;
                _ownsChannel = false;

                _options = _options with
                {
                    Address = new Uri("http://" + _channel.Target)
                };
            }

            _rpcClient = new VsEngine.VsEngineClient(_channel);

            _logger.LogInformation("{MethodName}: " +
                "Created, address={Address}, userName={UserName}, ownsChannel={OwnsChannel}",
                nameof(AsyncEngineClient), _options.Address, _options.UserName,
                _ownsChannel);
        }
        catch (RpcException ex)
        {
            DoDispose();
            _logger?.LogError(ex, "{MethodName}: Failed to create client",
                              nameof(AsyncEngineClient));
            throw EngineException.TranslateFromRpc(ex, timeoutSource: null);
        }
        catch (Exception ex)
        {
            DoDispose();
            _logger?.LogError(ex, "{MethodName}: Failed to create client",
                              nameof(AsyncEngineClient));
            throw;
        }
    }

    /// <summary>
    /// Creates a client that owns its channel and connects it in one step.
    /// </summary>
    public static async Task<AsyncEngineClient> CreateConnectedAsync(
        EngineClientOptions? options = null,
        ILogger<AsyncEngineClient>? logger = null,
        CancellationToken ct = default)
    {
        AsyncEngineClient? client = null;

        try
        {
            client = new AsyncEngineClient(options, logger);

            await client.ConnectAsync(ct).ConfigureAwait(false);
        }
        catch
        {
            if (client != null)
                await client.DisposeAsync().ConfigureAwait(false);
            throw;
        }

        return client;
    }

    /// <summary>
    /// gRPC channel used for communication. It is owned and disposed by the
    /// client only when the client created it itself.
    /// </summary>
    public GrpcChannel Channel => _channel;

    /// <summary>
    /// Effective options the client runs with. Reflects resolved values, such as
    /// the discovered engine address and the resolved user name.
    /// </summary>
    public EngineClientOptions Options => _options;

    /// <summary>
    /// Whether the client currently has an open session. This is a snapshot that
    /// may change concurrently, for example if the connection is lost.
    /// </summary>
    public bool IsConnected
    {
        get
        {
            lock (_stateLock)
            {
                return GetIsConnected();
            }
        }
    }

    /// <summary>
    /// Whether the client has been closed or disposed. Once set, this is terminal
    /// and the client can no longer be used.
    /// </summary>
    public bool IsClosed
    {
        get
        {
            lock (_stateLock)
            {
                return GetIsClosed();
            }
        }
    }

    private bool GetIsConnected()
    {
        switch (_state)
        {
            case ClientState.LazyConnect:
            case ClientState.Connecting:
                return false;

            case ClientState.Connected:
            case ClientState.Closing:
            case ClientState.Aborting:
                return true;

            case ClientState.Closed:
            case ClientState.Disposed:
                return false;
        }
        return false;
    }

    private bool GetIsClosed()
    {
        switch (_state)
        {
            case ClientState.LazyConnect:
            case ClientState.Connecting:
            case ClientState.Connected:
            case ClientState.Closing:
            case ClientState.Aborting:
                return false;

            case ClientState.Closed:
            case ClientState.Disposed:
                return true;
        }
        return false;
    }

    /// <summary>
    /// Raised once, when the client becomes connected. Handlers are invoked on a
    /// background task; any exception they throw is logged and suppressed.
    /// </summary>
    public event Func<object, EventArgs, Task>? ConnectedAsync;

    /// <summary>
    /// Raised once, when the client becomes closed, whether by
    /// <see cref="CloseAsync"/>, disposal, or a connection loss detected by the
    /// keepalive. Handlers are invoked on a background task; any exception they
    /// throw is logged and suppressed.
    /// </summary>
    public event Func<object, EventArgs, Task>? ClosedAsync;

    /// <inheritdoc/>
    public async ValueTask DisposeAsync()
    {
        // Close session and connection, if not closed yet.
        // Close is no-op if called twice.
        try
        {
            await CloseAsync().ConfigureAwait(false);
        }
        catch (Exception ex)
        {
            _logger.LogWarning(ex, "{MethodName}: Suppressing exception from {From}",
                               nameof(DisposeAsync), nameof(CloseAsync));
        }

        lock (_stateLock)
        {
            // Dispose is no-op if called twice.
            if (_state == ClientState.Disposed)
                return;

            // After we release the lock, future requests will see this state and fail.
            SwitchState(ClientState.Disposed);
        }

        // Wait for completion of all requests started before we've updated state.
        // Note that new requests can't start because we've set state to Disposed.
        _logger.LogDebug("{MethodName}: Waiting for ongoing requests to complete",
            nameof(DisposeAsync));
        await _ongoingRequestsLock.WaitAsync().ConfigureAwait(false);

        // Ensure that all previous requests leaved critical section in EndRequest().
        lock (_stateLock) { }

        // Cancel lifetime token to stop background tasks.
        await _lifetimeCts.CancelAsync().ConfigureAwait(false);

        // Wait for completion of background tasks.
        _logger.LogDebug("{MethodName}: Waiting for background tasks to complete",
            nameof(DisposeAsync));
        foreach (var task in new[] { _sessionKeepaliveTask, _notificationTask })
        {
            try
            {
                if (task != null)
                    await task.ConfigureAwait(false);
            }
            catch (Exception ex)
            {
                _logger.LogDebug(ex, "{MethodName}: Suppressing exception from background task",
                    nameof(DisposeAsync));
            }
        }

        // When we're here, there are no concurrent calls that read or update state,
        // and everything can be safely disposed, including locks except _stateLock.
        DoDispose();
    }

    private void DoDispose()
    {
        _lifetimeCts.Dispose();
        _connectionCts.Dispose();

        _sessionLock.Dispose();
        _ongoingRequestsLock.Dispose();
        _notificationSem.Dispose();

        if (_ownsChannel)
            _channel.Dispose();
    }

    /// <summary>
    /// Connects the client: opens the engine session, establishing the gRPC
    /// connection if needed, and starts the background keepalive.
    ///
    /// It is thread-safe and idempotent: once a connect succeeds, further calls
    /// return immediately. Calling it is optional, since RPC methods auto-connect
    /// on first use. A concurrent <see cref="CloseAsync"/> aborts an in-progress
    /// connect. Connecting is bounded by
    /// <see cref="EngineClientOptions.ConnectTimeout"/>.
    /// </summary>
    public async Task ConnectAsync(CancellationToken ct = default)
    {
        ct.ThrowIfCancellationRequested();

        while (true)
        {
            Task connTask;
            lock (_stateLock)
            {
                connTask = ScheduleConnectAsync(ct);
            }

            try
            {
                await connTask.WaitAsync(ct).ConfigureAwait(false);
                return;
            }
            catch (OperationCanceledException) when (!ct.IsCancellationRequested &&
                                                     !_connectionCts.IsCancellationRequested)
            {
                continue;
            }
        }
    }

    // Create async connection task or return existing one.
    // Called under _stateLock.
    private Task ScheduleConnectAsync(CancellationToken ct)
    {
        ThrowIfClosedOrDisposed();

        if (_notificationTask == null)
        {
            // Start notification task on first call to ConnectAsync().
            _logger.LogDebug("{MethodName}: Launching notification task",
                nameof(ScheduleConnectAsync));
            _notificationTask = Task.Run(
                () => ProcessNotificationsAsync(), CancellationToken.None);
        }

        if (_state == ClientState.LazyConnect)
        {
            // We're here if ConnectAsync() wasn't called before, or was called and
            // already completed with error and reverted state back to LazyConnect.
            _logger.LogDebug("{MethodName}: Initiating asynchronous connect",
                nameof(ScheduleConnectAsync));

            SwitchState(ClientState.Connecting);
            _connectTask = Task.Run(() => DoConnectAsync(ct), ct);
        }

        return _connectTask ?? Task.CompletedTask;
    }

    // Body of connection task.
    private async Task DoConnectAsync(CancellationToken ct)
    {
        // This lock serializes connects and disconnects.
        await _sessionLock.WaitAsync(ct).ConfigureAwait(false);
        try
        {
            _logger.LogDebug("{MethodName}: Establishing connection to {Address}",
                             nameof(DoConnectAsync), _options.Address);

            lock (_stateLock)
            {
                ThrowIfClosedOrDisposed();

                // Re-check state after acquiring _sessionLock.
                if (_state != ClientState.Connecting)
                {
                    _logger.LogDebug("{MethodName}: State is not {State}, nothing to do",
                        nameof(DoConnectAsync), ClientState.Connecting);
                    return;
                }
            }

            await OpenSessionAsync(ct).ConfigureAwait(false);

            lock (_stateLock)
            {
                ThrowIfClosedOrDisposed();

                // Re-check state after sleep.
                if (_state != ClientState.Connecting)
                {
                    _logger.LogDebug("{MethodName}: State is {State}, not switching to {Target}",
                        nameof(DoConnectAsync), _state, ClientState.Connected);
                    return;
                }

                SwitchState(ClientState.Connected);
            }

            // Start keepalive task only after successful transition to connected state.
            _sessionKeepaliveTask = Task.Run(
                () => KeepaliveConnectionAsync(), _connectionCts.Token);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "{MethodName}: Connection attempt failed", nameof(DoConnectAsync));
            lock (_stateLock)
            {
                // Connect failed. If we're not closing or disposing, revert client
                // to LazyConnect state, so that the user can try again later.
                if (_state == ClientState.Connecting)
                {
                    _logger.LogDebug("{MethodName}: Reverting state after failed connect attempt",
                        nameof(DoConnectAsync));
                    SwitchState(ClientState.LazyConnect);
                }
            }
            throw;
        }
        finally
        {
            _sessionLock.Release();
        }
    }

    /// <summary>
    /// Closes the client and releases its resources: cancels pending and future
    /// calls, which then fail with <see cref="EngineConnectionException"/>, stops
    /// the keepalive, closes the engine session, and closes the gRPC connection
    /// if the client owns it.
    ///
    /// It is idempotent. Closing is bounded by
    /// <see cref="EngineClientOptions.DisconnectTimeout"/>.
    /// </summary>
    public Task CloseAsync()
    {
        lock (_stateLock)
        {
            return ScheduleCloseAsync();
        }
    }

    // Create async close task or return existing one.
    // Called under _stateLock.
    private Task ScheduleCloseAsync()
    {
        if (_notificationTask == null)
        {
            // Start notification task on first call to ConnectAsync()/CloseAsync().
            _logger.LogDebug("{MethodName}: Launching notification task",
                nameof(ScheduleCloseAsync));
            _notificationTask = Task.Run(
                () => ProcessNotificationsAsync(), CancellationToken.None);
        }

        if (_state == ClientState.LazyConnect)
        {
            // Instant close.
            _logger.LogDebug("{MethodName}: Instantly marking connection as closed",
                nameof(ScheduleCloseAsync));

            SwitchState(ClientState.Closed);
        }
        else if (_state != ClientState.Closing && _state != ClientState.Closed
                 && _state != ClientState.Disposed)
        {
            // Connection in progress or established, initiate close.
            _logger.LogDebug("{MethodName}: Initiating asynchronous close",
                nameof(ScheduleCloseAsync));

            SwitchState(ClientState.Closing);
            _closeTask = Task.Run(() => DoCloseAsync(), CancellationToken.None);
        }

        return _closeTask ?? Task.CompletedTask;
    }

    // Body of close task.
    private async Task DoCloseAsync()
    {
        // Cancel all ongoing and future requests.
        _logger.LogDebug("{MethodName}: Canceling all ongoing requests and tasks",
            nameof(DoCloseAsync));
        await _connectionCts.CancelAsync().ConfigureAwait(false);

        // If connect task is in progress, wait until it completes to be sure connect logic
        // wouldn't run after disconnect logic. It's guaranteed to complete shortly because
        // we've canceled CTS. It's also guararnteed that no new connect attempts would be
        // made because we've set state to Closing.
        Task? connTask;
        lock (_stateLock)
        {
            connTask = _connectTask;
        }
        try
        {
            if (connTask != null)
            {
                _logger.LogDebug("{MethodName}: Waiting until ongoing ConnectAsync completes",
                    nameof(DoCloseAsync));
                await connTask.ConfigureAwait(false);
            }
        }
        catch (Exception ex)
        {
            _logger.LogDebug(ex, "{MethodName}: Suppressing exception from {From}",
                             nameof(DoCloseAsync), nameof(ConnectAsync));
        }

        // This lock serializes connects and disconnects.
        await _sessionLock.WaitAsync().ConfigureAwait(false);
        try
        {
            _logger.LogDebug("{MethodName}: Closing connection", nameof(DoCloseAsync));

            Exception? closeException = null;

            lock (_stateLock)
            {
                // Re-check state after acquiring _sessionLock.
                if (_state != ClientState.Closing)
                {
                    _logger.LogDebug("{MethodName}: State is not {State}, nothing to do",
                        nameof(DoCloseAsync), ClientState.Closing);
                    return;
                }
            }

            if (_sessionKeepaliveTask != null)
            {
                try
                {
                    await _sessionKeepaliveTask.ConfigureAwait(false);
                }
                catch (OperationCanceledException)
                {
                }
                catch (Exception ex)
                {
                    _logger.LogWarning(
                        ex, "{MethodName}: Suppressing exception from {From}",
                        nameof(DoCloseAsync), nameof(KeepaliveConnectionAsync));
                }
                _sessionKeepaliveTask = null;
            }

            if (!string.IsNullOrEmpty(_sessionToken))
            {
                try
                {
                    await CloseSessionAsync().ConfigureAwait(false);
                }
                catch (OperationCanceledException)
                {
                }
                catch (Exception ex)
                {
                    _logger.LogWarning(ex, "{MethodName}: Failed to cleanly close session",
                                       nameof(DoCloseAsync));
                    closeException = ex;
                }
            }

            if (_ownsChannel)
            {
                _channel.Dispose();
                _ownsChannel = false;
            }

            lock (_stateLock)
            {
                // Re-check state after sleep.
                if (_state == ClientState.Closing)
                {
                    SwitchState(ClientState.Closed);
                }
                else
                {
                    _logger.LogDebug("{MethodName}: State is {State}, keeping it as is",
                        nameof(DoCloseAsync), _state);
                }

                SetDisconnectReason(new InvalidOperationException("Engine client closed"));
            }

            if (closeException != null)
            {
                throw closeException;
            }
        }
        finally
        {
            _sessionLock.Release();
        }
    }

    // Background task that regularly sends session renewal requests to ViveEngine
    // to keep session alive. Also serves as detection of connection loss.
    private async Task KeepaliveConnectionAsync()
    {
        try
        {
            while (!_connectionCts.Token.IsCancellationRequested)
            {
                await Task.Delay(_sessionKeepaliveInterval, _connectionCts.Token).ConfigureAwait(false);

                try
                {
                    await RenewSessionAsync().ConfigureAwait(false);
                }
                catch (EngineException ex)
                {
                    _logger.LogError(ex,
                        "{MethodName}: Session keepalive failed, aborting connection",
                        nameof(KeepaliveConnectionAsync));
                    await AbortConnectionAsync(ex).ConfigureAwait(false);
                    return;
                }
            }
        }
        catch (OperationCanceledException ex)
        {
            _logger.LogDebug(ex, "{MethodName}: Keepalive task was canceled",
                nameof(KeepaliveConnectionAsync));
        }
    }

    // Called when keepalive task detects connection loss.
    private async Task AbortConnectionAsync(Exception exception)
    {
        lock (_stateLock)
        {
            if (_state == ClientState.Closing || _state == ClientState.Closed
                || _state == ClientState.Disposed)
            {
                _logger.LogDebug(
                    "{MethodName}: State is {State}, nothing to do",
                    nameof(AbortConnectionAsync), _state);
                return;
            }

            SwitchState(ClientState.Aborting);
        }

        // Cancel all ongoing requests.
        _logger.LogDebug("{MethodName}: Canceling all ongoing requests",
            nameof(AbortConnectionAsync));
        await _connectionCts.CancelAsync().ConfigureAwait(false);

        // This lock serializes connects and disconnects.
        await _sessionLock.WaitAsync().ConfigureAwait(false);
        try
        {
            _logger.LogDebug("{MethodName}: Closing connection", nameof(AbortConnectionAsync));

            lock (_stateLock)
            {
                // Re-check state after acquiring lock.
                if (_state != ClientState.Aborting)
                {
                    _logger.LogDebug("{MethodName}: State is not {State}, nothing to do",
                        nameof(AbortConnectionAsync), ClientState.Aborting);
                    return;
                }
            }

            // Close connection.
            // No need to close session because it's already dead.
            if (_ownsChannel)
            {
                _channel.Dispose();
                _ownsChannel = false;
            }

            lock (_stateLock)
            {
                // Re-check state after acquiring lock.
                if (_state == ClientState.Aborting)
                {
                    SwitchState(ClientState.Closed);
                }
                else
                {
                    _logger.LogDebug("{MethodName}: State is {State}, keeping it as is",
                        nameof(AbortConnectionAsync), _state);
                }

                SetDisconnectReason(exception);
            }
        }
        finally
        {
            _sessionLock.Release();
        }
    }

    private async Task ProcessNotificationsAsync()
    {
        bool wasConnected = false;
        bool wasClosed = false;
        bool disposed = false;

        while (!disposed)
        {
            await _notificationSem.WaitAsync().ConfigureAwait(false);

            bool isConnected;
            bool isClosed;

            lock (_stateLock)
            {
                isConnected = GetIsConnected();
                isClosed = GetIsClosed();
                disposed = _state == ClientState.Disposed;
            }

            _logger.LogDebug(
                "{MethodName}: wasConnected={WasConnected} isConnected={IsConnected} "
                + "wasClosed={WasClosed} isClosed={IsClosed} disposed={Disposed}",
                nameof(ProcessNotificationsAsync),
                wasConnected, isConnected, wasClosed, isClosed, disposed);

            if (!wasConnected && isConnected)
            {
                _logger.LogInformation("{MethodName}: Generating {EventName} event",
                    nameof(ProcessNotificationsAsync), nameof(ConnectedAsync));
                await TriggetEventAsync(ConnectedAsync).ConfigureAwait(false);
                wasConnected = isConnected;
            }

            if (!wasClosed && isClosed)
            {
                _logger.LogInformation("{MethodName}: Generating {EventName} event",
                    nameof(ProcessNotificationsAsync), nameof(ClosedAsync));
                await TriggetEventAsync(ClosedAsync).ConfigureAwait(false);
                wasClosed = isClosed;
            }
        }
    }

    private async Task TriggetEventAsync(Func<object, EventArgs, Task>? evtHandler)
    {
        if (evtHandler != null)
        {
            var handlers = evtHandler.GetInvocationList();
            _logger.LogDebug("{MethodName}: Invoking {Count} user event handlers",
                nameof(TriggetEventAsync), handlers.Length);

            foreach (Func<object, EventArgs, Task> evtDelegate in handlers)
            {
                try
                {
                    var handlerTask = Task.Run(() => evtDelegate(this, EventArgs.Empty));

                    if (!_lifetimeCts.IsCancellationRequested)
                        await handlerTask.WaitAsync(_lifetimeCts.Token).ConfigureAwait(false);
                }
                catch (OperationCanceledException) when (_lifetimeCts.IsCancellationRequested)
                {
                    // Dispose was called during wait. Remaining handlers are invoked fire-and-forget.
                }
                catch (Exception ex)
                {
                    _logger.LogWarning(
                        ex, "{MethodName}: Suppressing exception from user event handler",
                        nameof(TriggetEventAsync));
                }
            }
        }
    }

    private void ThrowIfClosedOrDisposed()
    {
        switch (_state)
        {
            case ClientState.LazyConnect:
            case ClientState.Connecting:
            case ClientState.Connected:
                return;

            case ClientState.Closing:
            case ClientState.Aborting:
                _logger.LogError("{MethodName}: Client is in state {State}",
                    nameof(ThrowIfClosedOrDisposed), _state);
                throw _disconnectReason
                    ?? new InvalidOperationException("Engine client is closing");

            case ClientState.Closed:
                _logger.LogError("{MethodName}: Client is in state {State}",
                    nameof(ThrowIfClosedOrDisposed), _state);
                throw _disconnectReason
                    ?? new InvalidOperationException("Engine client is closed");

            case ClientState.Disposed:
                throw new ObjectDisposedException(nameof(AsyncEngineClient));
        }
    }

    // Called under _stateLock.
    // Updates _state and logs the transition.
    private void SwitchState(ClientState newState)
    {
        var oldState = _state;
        if (oldState == newState)
            return;

        _logger.LogInformation("{MethodName}: {OldState} -> {NewState}",
            nameof(SwitchState), oldState, newState);

        _state = newState;
        _notificationSem.Release();
    }

    // Called under _stateLock.
    // Sets _disconnectReason if not already set, logs the result.
    private void SetDisconnectReason(Exception reason)
    {
        if (_disconnectReason == null)
        {
            _disconnectReason = reason;
            _logger.LogInformation("{MethodName}: Setting disconnect reason: {Reason}",
                nameof(SetDisconnectReason), reason.Message);
        }
        else
        {
            _logger.LogInformation("{MethodName}: Ignoring disconnect reason: {Reason}",
                nameof(SetDisconnectReason), reason.Message);
        }
    }

    // Holds linked token + associated state returned by CreateLinkedCts.
    private record struct LinkedCts(CancellationTokenSource LinkedSource,
                                    CancellationTokenSource? TimeoutSource) : IDisposable
    {
        public CancellationToken Token => LinkedSource.Token;

        public void Dispose()
        {
            LinkedSource.Dispose();
            TimeoutSource?.Dispose();
        }
    }

    // Created linked cancellation token that combines:
    //  - _connectionCts (client-wide token canceled when client is closed or disposed)
    //  - reqToken, if not None (per-request token provided by user)
    //  - timeout, if positive (per-request timeout from client options)
    private LinkedCts CreateLinkedCts(TimeSpan reqTimeout, CancellationToken reqToken,
                                      bool linkConnectionCts = true)
    {
        var tokens = new CancellationToken[3];
        int tokenCount = 0;

        if (linkConnectionCts)
            tokens[tokenCount++] = _connectionCts.Token;

        if (reqToken != CancellationToken.None)
            tokens[tokenCount++] = reqToken;

        CancellationTokenSource? timeoutCts = null;

        if (reqTimeout > TimeSpan.Zero)
        {
            timeoutCts = new(reqTimeout);
            tokens[tokenCount++] = timeoutCts.Token;
        }

        var linkedCts =
            CancellationTokenSource.CreateLinkedTokenSource(tokens[..tokenCount]);

        return new LinkedCts(linkedCts, timeoutCts);
    }

    // Called in the beginning of every RPC request.
    // Effects:
    //  - if client is already closed or disposed, throws exception
    //  - if client is not yet connected, performs auto-connect
    //  - increments ongoing requests counter for synchronization with Dispose
    private async Task BeginRequest(CancellationToken ct)
    {
        ct.ThrowIfCancellationRequested();

        while (true)
        {
            Task connTask;
            lock (_stateLock)
            {
                // If disconnected or disposed, throws.
                // If connected, returns completed task.
                // If not connected, return task that will complete when connection
                // is established or fails.
                connTask = ScheduleConnectAsync(ct);

                // If we're here, connection is established or in progress.
                if (_ongoingRequestsCount == 0)
                {
                    // If _ongoingRequestsCount is zero, semaphore is always "unlocked",
                    // i.e. has value 1.
                    if (!_ongoingRequestsLock.Wait(0, CancellationToken.None))
                        throw new UnreachableException("Unexpected semaphore state");
                }

                _ongoingRequestsCount++;
            }

            try
            {
                await connTask.WaitAsync(ct).ConfigureAwait(false);
                return;
            }
            catch (OperationCanceledException) when (!ct.IsCancellationRequested &&
                                                     !_connectionCts.IsCancellationRequested)
            {
                continue;
            }
            catch (Exception ex)
            {
                // If BeginRequest() throws, caller won't call EndRequest().
                // If exception was thrown from ScheduleConnectAsync(), no further action needed.
                // If exception was thrown in connTask, need to decrement request counter back
                // because we already incremented it.
                _logger.LogDebug(ex, "{MethodName}: Canceling request due to connection failure",
                    nameof(BeginRequest));
                EndRequest();
                throw;
            }
        }
    }

    // Called in the end of every RPC request.
    // Should be called after successful call to BeginRequest().
    // Should NOT be called if BeginRequest() had thrown exception.
    private void EndRequest()
    {
        lock (_stateLock)
        {
            _ongoingRequestsCount--;

            if (_ongoingRequestsCount == 0)
                _ongoingRequestsLock.Release();
        }
    }

    // Per-request state.
    // Calls BeginRequest() when constructed (via Create) and EndRequest() when disposed.
    // Holds linked token for the request.
    private record RequestContext(AsyncEngineClient Client,
                                  LinkedCts LinkedCts) : IDisposable
    {
        public CancellationToken Token => LinkedCts.Token;

        public CancellationTokenSource? TimeoutSource => LinkedCts.TimeoutSource;

        static public async Task<RequestContext> Create(
            AsyncEngineClient client, TimeSpan timeout, CancellationToken ct)
        {
            var ctx = new RequestContext(client, client.CreateLinkedCts(timeout, ct));

            await client.BeginRequest(ctx.Token).ConfigureAwait(false);
            return ctx;
        }

        public void Dispose()
        {
            Client.EndRequest();
            LinkedCts.Dispose();
        }
    }

    private static partial class RequestLog
    {
        [LoggerMessage(Level = LogLevel.Trace, Message = "{MethodName}: Sending request")]
        public static partial void SendRequest(ILogger logger, string methodName);

        [LoggerMessage(Level = LogLevel.Error, Message = "{MethodName}: RPC request failed")]
        public static partial void RequestFailed(ILogger logger, Exception exception, string methodName);
    }

    private async Task OpenSessionAsync(CancellationToken ct)
    {
        var openMode = _options.Mode == EngineClientOptions.ConnectMode.WaitUser
            ? VsOpenMode.WaitUser
            : VsOpenMode.FailFast;

        _logger.LogDebug("{MethodName}: Opening session for user {UserName} with mode {OpenMode}",
            nameof(OpenSessionAsync), _options.UserName, openMode);

        using var linkedCts = CreateLinkedCts(_options.ConnectTimeout, ct);
        try
        {
            var response = await _rpcClient.OpenSessionAsync(
                new VsOpenSessionRequest
                {
                    OpenMode = openMode,
                    UserName = _options.UserName!
                },
                cancellationToken: linkedCts.Token).ConfigureAwait(false);

            if (string.IsNullOrEmpty(response.SessionToken))
                throw new EngineCompatibilityException(EngineCompatibilityError.UnexpectedResponse,
                    "Engine didn't return a session token");

            if (response.RenewalInterval == null
                || response.RenewalInterval.ToTimeSpan() <= TimeSpan.Zero)
                throw new EngineCompatibilityException(EngineCompatibilityError.UnexpectedResponse,
                    "Engine didn't return a renewal interval");

            _sessionToken = response.SessionToken;
            _sessionKeepaliveInterval = response.RenewalInterval.ToTimeSpan();

            _logger.LogDebug(
                "{MethodName}: Session opened, token={SessionToken}, renewalInterval={RenewalInterval}",
                nameof(OpenSessionAsync), _sessionToken, _sessionKeepaliveInterval);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(OpenSessionAsync));
            throw EngineException.TranslateFromRpc(ex, linkedCts.TimeoutSource);
        }
        catch (EngineException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(OpenSessionAsync));
            throw;
        }
    }

    private async Task CloseSessionAsync()
    {
        if (string.IsNullOrEmpty(_sessionToken))
        {
            _logger.LogDebug("{MethodName}: No session to close", nameof(CloseSessionAsync));
            return;
        }

        _logger.LogDebug("{MethodName}: Closing session {SessionToken}",
            nameof(CloseSessionAsync), _sessionToken);

        using var linkedCts = CreateLinkedCts(_options.DisconnectTimeout, CancellationToken.None,
                                              linkConnectionCts: false);
        try
        {
            await _rpcClient.CloseSessionAsync(
                new VsCloseSessionRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: linkedCts.Token).ConfigureAwait(false);

            _logger.LogDebug("{MethodName}: Session closed", nameof(CloseSessionAsync));
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(CloseSessionAsync));
            throw EngineException.TranslateFromRpc(ex, linkedCts.TimeoutSource);
        }
    }

    private async Task RenewSessionAsync()
    {
        RequestLog.SendRequest(_logger, nameof(RenewSessionAsync));

        using var linkedCts = CreateLinkedCts(_options.RequestTimeout, CancellationToken.None);
        try
        {
            await _rpcClient.RenewSessionAsync(
                new VsRenewSessionRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: linkedCts.Token).ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(RenewSessionAsync));
            throw EngineException.TranslateFromRpc(ex, linkedCts.TimeoutSource);
        }
    }

    /// <summary>
    /// Queries the current license state.
    ///
    /// Returns the current <see cref="LicenseState"/> without changing it. The
    /// state reports the activation type and, when a license is active, either
    /// full or trial activation details.
    /// </summary>
    /// <returns>The current license state.</returns>
    public async Task<LicenseState> GetLicenseAsync(CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(GetLicenseAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.GetLicenseAsync(
                new VsGetLicenseRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return LicenseState.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(GetLicenseAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Activates a time-limited trial license and returns the resulting
    /// <see cref="LicenseState"/>. A trial requires no credentials and expires
    /// after a fixed period.
    ///
    /// The call contacts the licensing service and may take noticeably longer
    /// than other requests. It fails if the edition does not permit a trial or if
    /// the service rejects the activation.
    /// </summary>
    /// <returns>The resulting license state.</returns>
    public async Task<LicenseState> ActivateTrialAsync(CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ActivateTrialAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ActivateLicenseAsync(
                new VsActivateLicenseRequest
                {
                    SessionToken = _sessionToken,
                    ActivationType = VsActivationType.VsActivationTrial
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return LicenseState.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ActivateTrialAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Activates a full license using the given license key and returns the
    /// resulting <see cref="LicenseState"/>. The activation is granted to this
    /// computer and counts against the license's available activations.
    ///
    /// The call contacts the licensing service and may take noticeably longer
    /// than other requests. It fails if the edition does not permit key
    /// activation or if the service rejects the activation.
    /// </summary>
    /// <param name="licenseKey">License key to activate with.</param>
    /// <returns>The resulting license state.</returns>
    public async Task<LicenseState> ActivateWithKeyAsync(string licenseKey,
                                                         CancellationToken ct = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(licenseKey);

        RequestLog.SendRequest(_logger, nameof(ActivateWithKeyAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ActivateLicenseAsync(
                new VsActivateLicenseRequest
                {
                    SessionToken = _sessionToken,
                    ActivationType = VsActivationType.VsActivationKey,
                    LicenseKey = licenseKey
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return LicenseState.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ActivateWithKeyAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Activates a full license using user account credentials (email and
    /// password) and returns the resulting <see cref="LicenseState"/>. The
    /// activation is granted to this computer and counts against the license's
    /// available activations.
    ///
    /// The call contacts the licensing service and may take noticeably longer
    /// than other requests. It fails if the edition does not permit credentials
    /// activation or if the service rejects the activation.
    /// </summary>
    /// <param name="email">Account email address.</param>
    /// <param name="password">Account password.</param>
    /// <returns>The resulting license state.</returns>
    public async Task<LicenseState> ActivateWithCredentialsAsync(string email, string password,
                                                           CancellationToken ct = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(email);
        ArgumentException.ThrowIfNullOrWhiteSpace(password);

        RequestLog.SendRequest(_logger, nameof(ActivateWithCredentialsAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ActivateLicenseAsync(
                new VsActivateLicenseRequest
                {
                    SessionToken = _sessionToken,
                    ActivationType = VsActivationType.VsActivationCreds,
                    Credentials = new VsCredentials
                    {
                        Email = email,
                        Password = password
                    }
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return LicenseState.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ActivateWithCredentialsAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Releases the current activation and returns the updated
    /// <see cref="LicenseState"/>. This frees the activation so it can be used on
    /// another computer. Once deactivated, the engine stops audio processing
    /// until a license is activated again.
    /// </summary>
    /// <returns>The updated license state.</returns>
    public async Task<LicenseState> DeactivateLicenseAsync(CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(DeactivateLicenseAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.DeactivateLicenseAsync(
                new VsDeactivateLicenseRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return LicenseState.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(DeactivateLicenseAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Lists loaded plugins.
    ///
    /// Returns one <see cref="Plugin"/> per plugin currently loaded in the
    /// engine. This lists loaded plugin binaries, not the instances created from
    /// them for use as effects.
    /// </summary>
    /// <returns>The list of loaded plugins.</returns>
    public async Task<IReadOnlyList<Plugin>> ListPluginsAsync(CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ListPluginsAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ListPluginsAsync(
                new VsListPluginsRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return response.Plugins.Select(Plugin.FromRpc).ToImmutableArray();
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ListPluginsAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Loads the plugin binary at <paramref name="location"/>, treating it as the
    /// given <paramref name="type"/>, and returns the resulting
    /// <see cref="Plugin"/> with its assigned UID. The UID can then be used to
    /// create instances of the plugin as <see cref="PluginEffect"/> effects and
    /// to address the plugin in messaging calls.
    ///
    /// Loading is persistent: the plugin is remembered and loaded again
    /// automatically after a restart. The call is idempotent; loading a plugin
    /// that is already loaded returns its existing UID without loading it twice.
    /// The UID is stable across unload and reload of the same plugin.
    /// </summary>
    /// <param name="type">Kind of plugin binary. See
    /// <see cref="PluginType"/>.</param>
    /// <param name="location">Filesystem path of the plugin binary to load.</param>
    /// <returns>The loaded plugin.</returns>
    public async Task<Plugin> LoadPluginAsync(PluginType type, string location,
                                              CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(LoadPluginAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.LoadPluginAsync(
                new VsLoadPluginRequest
                {
                    SessionToken = _sessionToken,
                    Type = Plugin.ToRpcType(type),
                    Location = location ?? string.Empty
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return Plugin.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(LoadPluginAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Unloads the plugin identified by <paramref name="pluginUid"/> and removes
    /// it from the persistent set, so it is no longer loaded after a restart. All
    /// instances created from the plugin are destroyed and their effects are
    /// removed from the flows that contained them.
    /// </summary>
    /// <param name="pluginUid">UID of the plugin to unload.</param>
    public async Task UnloadPluginAsync(string pluginUid, CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(UnloadPluginAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            _ = await _rpcClient.UnloadPluginAsync(
                new VsUnloadPluginRequest
                {
                    SessionToken = _sessionToken,
                    PluginUid = pluginUid ?? string.Empty
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(UnloadPluginAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Delivers <paramref name="messagePayload"/> to the single plugin instance
    /// selected by <paramref name="targetEffect"/>. The payload is an opaque
    /// protobuf message understood by the plugin. The message is delivered
    /// asynchronously; the call returns once the message is accepted, not once
    /// the plugin has processed it.
    /// </summary>
    /// <param name="targetEffect">Instance to deliver the message to.</param>
    /// <param name="messagePayload">Opaque message payload.</param>
    public async Task SendMessageAsync(EffectSelector targetEffect,
                                       Google.Protobuf.WellKnownTypes.Any? messagePayload = null,
                                       CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(SendMessageAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var request = new VsSendMessageRequest
            {
                SessionToken = _sessionToken,
                TargetEffect = targetEffect.ToRpc()
            };
            if (messagePayload != null)
                request.MessagePayload = messagePayload;

            _ = await _rpcClient.SendMessageAsync(request, cancellationToken: reqContext.Token)
                .ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(SendMessageAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Delivers <paramref name="messagePayload"/> to every instance created from
    /// the plugin identified by <paramref name="targetPluginUid"/>. Aside from
    /// selecting all instances of a plugin rather than one instance, it behaves
    /// like <see cref="SendMessageAsync"/>.
    /// </summary>
    /// <param name="targetPluginUid">UID of the plugin whose instances receive
    /// the message.</param>
    /// <param name="messagePayload">Opaque message payload.</param>
    public async Task BroadcastMessageAsync(string targetPluginUid,
                                            Google.Protobuf.WellKnownTypes.Any? messagePayload = null,
                                            CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(BroadcastMessageAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var request = new VsBroadcastMessageRequest
            {
                SessionToken = _sessionToken,
                TargetPluginUid = targetPluginUid ?? string.Empty
            };
            if (messagePayload != null)
                request.MessagePayload = messagePayload;

            _ = await _rpcClient.BroadcastMessageAsync(request, cancellationToken: reqContext.Token)
                .ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(BroadcastMessageAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Subscribes to messages produced by the plugin selected by
    /// <paramref name="sourcePluginUid"/>, optionally narrowed to the instances
    /// listed in <paramref name="sourceEffects"/>, and opens a stream of them. If
    /// <paramref name="sourceEffects"/> is empty, messages from all instances of
    /// the plugin are received.
    ///
    /// The returned sequence yields messages until the stream ends, the session
    /// ends, or <paramref name="ct"/> is cancelled. Any error is thrown from the
    /// enumerator. Once the subscription is established, every matching message is
    /// guaranteed to be delivered, including messages from instances created
    /// afterwards.
    ///
    /// This call aggregates the underlying subscribe, receive, and unsubscribe
    /// requests. The subscription is established when the returned task is
    /// awaited: once the task completes, the subscription is active, and every
    /// matching message produced from that point on is guaranteed to be
    /// delivered. Enumerating the returned sequence yields the messages.
    ///
    /// Cancelling <paramref name="ct"/>, or disposing the enumerator (for example
    /// by breaking out of the iteration loop), automatically unsubscribes and
    /// ends the stream.
    /// </summary>
    /// <param name="sourcePluginUid">UID of the plugin whose messages to
    /// receive.</param>
    /// <param name="sourceEffects">Instances to narrow the subscription to, or
    /// empty for all.</param>
    /// <returns>A task that completes once the subscription is active,
    /// yielding an async stream of plugin messages.</returns>
    public async Task<IAsyncEnumerable<PluginMessage>> ReceiveMessagesAsync(
        string sourcePluginUid, IEnumerable<EffectSelector> sourceEffects,
        CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ReceiveMessagesAsync));

        var reqContext = await RequestContext.Create(this, Timeout.InfiniteTimeSpan, ct)
                      .ConfigureAwait(false);

        var reqContextOwned = true;
        try
        {
            var subscribeRequest = new VsSubscribeMessagesRequest
            {
                SessionToken = _sessionToken,
                SourcePluginUid = sourcePluginUid ?? string.Empty
            };
            subscribeRequest.SourceEffects.AddRange(
                sourceEffects.Select(effect => effect.ToRpc()));

            VsSubscription subscription;
            try
            {
                subscription = await _rpcClient.SubscribeMessagesAsync(
                    subscribeRequest,
                    cancellationToken: reqContext.Token).ConfigureAwait(false);
            }
            catch (RpcException ex)
            {
                RequestLog.RequestFailed(_logger, ex, nameof(ReceiveMessagesAsync));
                throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
            }

            AsyncServerStreamingCall<VsMessage> stream;
            try
            {
                stream = _rpcClient.ReceiveMessages(
                    new VsReceiveMessagesRequest
                    {
                        SessionToken = _sessionToken,
                        SubscriptionToken = subscription.SubscriptionToken
                    },
                    cancellationToken: reqContext.Token);
            }
            catch (RpcException ex)
            {
                RequestLog.RequestFailed(_logger, ex, nameof(ReceiveMessagesAsync));
                await UnsubscribeMessagesAsync(subscription.SubscriptionToken).ConfigureAwait(false);
                throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
            }

            var enumerable = EnumerateMessagesAsync(
                stream, subscription.SubscriptionToken, reqContext);
            reqContextOwned = false;
            return enumerable;
        }
        finally
        {
            if (reqContextOwned)
                reqContext.Dispose();
        }
    }

    private async IAsyncEnumerable<PluginMessage> EnumerateMessagesAsync(
        AsyncServerStreamingCall<VsMessage> stream, string subscriptionToken,
        RequestContext reqContext)
    {
        try
        {
            using (stream)
            {
                await foreach (var message in EnumerateStreamAsync(
                                   stream, nameof(ReceiveMessagesAsync), reqContext)
                               .ConfigureAwait(false))
                {
                    yield return PluginMessage.FromRpc(message);
                }
            }
        }
        finally
        {
            await UnsubscribeMessagesAsync(subscriptionToken).ConfigureAwait(false);
            reqContext.Dispose();
        }
    }

    // Best-effort release of a message subscription on the engine once the
    // stream ends, fails, or is cancelled. Failures are logged and swallowed,
    // since the stream is already being torn down.
    private async Task UnsubscribeMessagesAsync(string subscriptionToken)
    {
        using var linkedCts = CreateLinkedCts(_options.RequestTimeout, CancellationToken.None);
        try
        {
            await _rpcClient.UnsubscribeMessagesAsync(
                new VsUnsubscribeMessagesRequest
                {
                    SessionToken = _sessionToken,
                    SubscriptionToken = subscriptionToken
                },
                cancellationToken: linkedCts.Token).ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            _logger.LogWarning(ex, "{MethodName}: Failed to unsubscribe from messages",
                nameof(ReceiveMessagesAsync));
        }
    }

    /// <summary>
    /// Retrieves the current run mode.
    ///
    /// Returns a <see cref="RunMode"/> indicating whether input and output
    /// processing are currently enabled or disabled.
    /// </summary>
    /// <returns>The current run mode.</returns>
    public async Task<RunMode> GetRunModeAsync(CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(GetRunModeAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.GetRunModeAsync(
                new VsGetModeRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return RunMode.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(GetRunModeAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Enables or disables the engine for input, output, or both. Only the
    /// directions set on <paramref name="mode"/> are updated; a <c>null</c> input
    /// or output processing retains its current value. Returns the resulting
    /// <see cref="RunMode"/> after the change is applied.
    /// </summary>
    /// <param name="mode">Run mode to apply.</param>
    /// <returns>The resulting run mode.</returns>
    public async Task<RunMode> SetRunModeAsync(RunMode mode,
                                               CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(SetRunModeAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var request = mode.ToRpc();
            request.SessionToken = _sessionToken;

            var response = await _rpcClient.SetRunModeAsync(
                request,
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return RunMode.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(SetRunModeAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Retrieves the configuration of a flow.
    ///
    /// Locates the flow by <paramref name="selector"/> and returns its
    /// <see cref="FlowConfig"/>, with the current route and effect chain.
    /// </summary>
    /// <param name="selector">Selector addressing the flow.</param>
    /// <returns>The flow configuration.</returns>
    public async Task<FlowConfig> QueryFlowAsync(FlowSelector selector,
                                                  CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(QueryFlowAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.QueryFlowAsync(
                new VsQueryFlowRequest
                {
                    SessionToken = _sessionToken,
                    FlowSelector = selector.ToRpc()
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return FlowConfig.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(QueryFlowAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Locates the flow by <paramref name="selector"/> and replaces its
    /// configuration with <paramref name="config"/>, setting its route and effect
    /// chain in one call. Returns the resulting <see cref="FlowConfig"/>.
    ///
    /// If the route is omitted, the default route is used. An empty effect chain
    /// means default processing, that is, no processing.
    /// </summary>
    /// <param name="selector">Selector addressing the flow.</param>
    /// <param name="config">New flow configuration.</param>
    /// <returns>The resulting flow configuration.</returns>
    public async Task<FlowConfig> ConfigureFlowAsync(FlowSelector selector, FlowConfig config,
                                                      CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ConfigureFlowAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ConfigureFlowAsync(
                new VsConfigureFlowRequest
                {
                    SessionToken = _sessionToken,
                    FlowSelector = selector.ToRpc(),
                    FlowConfig = config.ToRpc()
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return FlowConfig.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ConfigureFlowAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Retrieves a single effect from a flow.
    ///
    /// Locates the effect by <paramref name="selector"/> and
    /// <paramref name="effectKey"/>, and returns its <see cref="EffectConfig"/>.
    /// Fails if no such effect exists.
    /// </summary>
    /// <param name="selector">Selector addressing the flow.</param>
    /// <param name="effectKey">Key of the effect within the flow's chain.</param>
    /// <returns>The effect configuration.</returns>
    public async Task<EffectConfig> QueryEffectAsync(FlowSelector selector, uint effectKey,
                                                      CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(QueryEffectAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.QueryEffectAsync(
                new VsQueryEffectRequest
                {
                    SessionToken = _sessionToken,
                    FlowSelector = selector.ToRpc(),
                    EffectKey = effectKey
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return EffectConfig.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(QueryEffectAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Locates the flow by <paramref name="selector"/> and inserts
    /// <paramref name="effectConfig"/> into its effect chain at the zero-based
    /// <paramref name="chainPosition"/>, shifting later effects toward the end.
    /// Returns the resulting <see cref="EffectConfig"/>. Fails if
    /// <paramref name="chainPosition"/> is past the end of the chain, or if the
    /// effect key is already in use within that chain.
    /// </summary>
    /// <param name="selector">Selector addressing the flow.</param>
    /// <param name="effectConfig">Effect to insert.</param>
    /// <param name="chainPosition">Zero-based position at which to insert the
    /// effect.</param>
    /// <returns>The resulting effect configuration.</returns>
    public async Task<EffectConfig> InsertEffectAsync(FlowSelector selector,
                                                      EffectConfig effectConfig,
                                                      uint chainPosition,
                                                      CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(InsertEffectAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.InsertEffectAsync(
                new VsInsertEffectRequest
                {
                    SessionToken = _sessionToken,
                    FlowSelector = selector.ToRpc(),
                    EffectConfig = effectConfig.ToRpc(),
                    ChainPosition = chainPosition
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return EffectConfig.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(InsertEffectAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Reconfigures a single effect in a flow.
    ///
    /// Locates the effect by <paramref name="selector"/> and the effect key of
    /// <paramref name="effectConfig"/>, and replaces it, keeping its position.
    /// Returns the resulting <see cref="EffectConfig"/>. Fails if no such effect
    /// exists.
    /// </summary>
    /// <param name="selector">Selector addressing the flow.</param>
    /// <param name="effectConfig">New configuration for the effect.</param>
    /// <returns>The resulting effect configuration.</returns>
    public async Task<EffectConfig> ConfigureEffectAsync(FlowSelector selector,
                                                          EffectConfig effectConfig,
                                                          CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ConfigureEffectAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ConfigureEffectAsync(
                new VsConfigureEffectRequest
                {
                    SessionToken = _sessionToken,
                    FlowSelector = selector.ToRpc(),
                    EffectConfig = effectConfig.ToRpc()
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return EffectConfig.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ConfigureEffectAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Removes a single effect from a flow.
    ///
    /// Locates the effect by <paramref name="selector"/> and
    /// <paramref name="effectKey"/>, and removes it, shifting later effects
    /// toward the start. Fails if no such effect exists.
    /// </summary>
    /// <param name="selector">Selector addressing the flow.</param>
    /// <param name="effectKey">Key of the effect to remove.</param>
    public async Task DeleteEffectAsync(FlowSelector selector, uint effectKey,
                                        CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(DeleteEffectAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            _ = await _rpcClient.DeleteEffectAsync(
                new VsDeleteEffectRequest
                {
                    SessionToken = _sessionToken,
                    FlowSelector = selector.ToRpc(),
                    EffectKey = effectKey
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(DeleteEffectAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Selects the captioning provider and configures its credentials.
    ///
    /// Sets the provider in <paramref name="config"/> and returns the resulting
    /// <see cref="CaptionsConfig"/>. The built-in provider needs no credentials.
    /// To use your own cloud account, select the Bring Your Own Cloud provider
    /// and supply the keys in the config.
    /// </summary>
    /// <param name="config">Captioning configuration to apply.</param>
    /// <returns>The resulting captioning configuration.</returns>
    public async Task<CaptionsConfig> ConfigureCaptionsAsync(CaptionsConfig config,
                                                             CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ConfigureCaptionsAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ConfigureCaptionsAsync(
                new VsConfigureCaptionsRequest
                {
                    SessionToken = _sessionToken,
                    Config = config.ToRpc()
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            return CaptionsConfig.FromRpc(response);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ConfigureCaptionsAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    /// <summary>
    /// Subscribes to captions and opens a stream of them. The subscription covers
    /// every flow in the session that has captioning enabled.
    ///
    /// The returned sequence yields captions until the stream ends, the session
    /// ends, or <paramref name="ct"/> is cancelled. Any error is thrown from the
    /// enumerator. The <see cref="CaptionMessage.DeviceUid"/> of each caption
    /// identifies the audio stream it came from.
    ///
    /// Captions include both partial and final messages, distinguished by
    /// <see cref="CaptionMessage.IsPartial"/>. While a phrase is being spoken,
    /// several partial messages refine the text, followed by one final message
    /// when the phrase is complete.
    ///
    /// The <see cref="CaptionMessage.Timecode"/> is the position of the caption
    /// within the audio stream, measured from the moment captioning started on
    /// that flow.
    ///
    /// Some fields depend on the provider. In particular, speaker identification
    /// (<see cref="CaptionMessage.Speaker"/>) is only populated by providers that
    /// support it, and is otherwise left empty.
    ///
    /// This call aggregates the underlying subscribe, receive, and unsubscribe
    /// requests. The subscription is established when the returned task is
    /// awaited: once the task completes, the subscription is active, and every
    /// caption produced from that point on is guaranteed to be delivered.
    /// Enumerating the returned sequence yields the captions.
    ///
    /// Cancelling <paramref name="ct"/>, or disposing the enumerator (for example
    /// by breaking out of the iteration loop), automatically unsubscribes and
    /// ends the stream.
    /// </summary>
    /// <returns>A task that completes once the subscription is active,
    /// yielding an async stream of captions.</returns>
    public async Task<IAsyncEnumerable<CaptionMessage>> ReceiveCaptionsAsync(
        CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ReceiveCaptionsAsync));

        var reqContext = await RequestContext.Create(this, Timeout.InfiniteTimeSpan, ct)
                      .ConfigureAwait(false);

        var reqContextOwned = true;
        try
        {
            VsSubscription subscription;
            try
            {
                subscription = await _rpcClient.SubscribeCaptionsAsync(
                    new VsSubscribeCaptionsRequest
                    {
                        SessionToken = _sessionToken
                    },
                    cancellationToken: reqContext.Token).ConfigureAwait(false);
            }
            catch (RpcException ex)
            {
                RequestLog.RequestFailed(_logger, ex, nameof(ReceiveCaptionsAsync));
                throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
            }

            AsyncServerStreamingCall<VsCaption> stream;
            try
            {
                stream = _rpcClient.ReceiveCaptions(
                    new VsReceiveCaptionsRequest
                    {
                        SessionToken = _sessionToken,
                        SubscriptionToken = subscription.SubscriptionToken
                    },
                    cancellationToken: reqContext.Token);
            }
            catch (RpcException ex)
            {
                RequestLog.RequestFailed(_logger, ex, nameof(ReceiveCaptionsAsync));
                await UnsubscribeCaptionsAsync(subscription.SubscriptionToken).ConfigureAwait(false);
                throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
            }

            var enumerable = EnumerateCaptionsAsync(
                stream, subscription.SubscriptionToken, reqContext);
            reqContextOwned = false;
            return enumerable;
        }
        finally
        {
            if (reqContextOwned)
                reqContext.Dispose();
        }
    }

    private async IAsyncEnumerable<CaptionMessage> EnumerateCaptionsAsync(
        AsyncServerStreamingCall<VsCaption> stream, string subscriptionToken,
        RequestContext reqContext)
    {
        try
        {
            using (stream)
            {
                await foreach (var message in EnumerateStreamAsync(
                                   stream, nameof(ReceiveCaptionsAsync), reqContext)
                               .ConfigureAwait(false))
                {
                    yield return CaptionMessage.FromRpc(message);
                }
            }
        }
        finally
        {
            await UnsubscribeCaptionsAsync(subscriptionToken).ConfigureAwait(false);
            reqContext.Dispose();
        }
    }

    // Best-effort release of a caption subscription on the engine once the
    // stream ends, fails, or is cancelled. Failures are logged and swallowed,
    // since the stream is already being torn down.
    private async Task UnsubscribeCaptionsAsync(string subscriptionToken)
    {
        using var linkedCts = CreateLinkedCts(_options.RequestTimeout, CancellationToken.None);
        try
        {
            await _rpcClient.UnsubscribeCaptionsAsync(
                new VsUnsubscribeCaptionsRequest
                {
                    SessionToken = _sessionToken,
                    SubscriptionToken = subscriptionToken
                },
                cancellationToken: linkedCts.Token).ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            _logger.LogWarning(ex, "{MethodName}: Failed to unsubscribe from captions",
                nameof(ReceiveCaptionsAsync));
        }
    }

    /// <summary>
    /// Lists the available audio devices.
    ///
    /// Returns the current input and output devices, each described by a
    /// <see cref="DeviceInfo"/>. Exactly one input device and one output device
    /// are marked with <see cref="DeviceFeatures.Default"/>, indicating the
    /// current system default for that direction.
    /// </summary>
    /// <returns>The list of available devices.</returns>
    public async Task<IReadOnlyList<DeviceInfo>> ListDevicesAsync(CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ListDevicesAsync));

        using var reqContext = await RequestContext.Create(this, _options.RequestTimeout, ct)
                      .ConfigureAwait(false);
        try
        {
            var response = await _rpcClient.ListDevicesAsync(
                new VsListDevicesRequest
                {
                    SessionToken = _sessionToken
                },
                cancellationToken: reqContext.Token).ConfigureAwait(false);

            var inputDevices = DeviceInfo.ListFromRpc(response.InputDevices);
            var outputDevices = DeviceInfo.ListFromRpc(response.OutputDevices);

            return inputDevices.Concat(outputDevices).ToImmutableArray();
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, nameof(ListDevicesAsync));
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }
    }

    private async IAsyncEnumerable<T> EnumerateStreamAsync<T>(
        AsyncServerStreamingCall<T> stream, string callerMethodName, RequestContext reqContext)
    {
        IAsyncEnumerator<T> enumerator;
        try
        {
            enumerator = stream.ResponseStream.ReadAllAsync(reqContext.Token)
                .GetAsyncEnumerator(reqContext.Token);
        }
        catch (RpcException ex)
        {
            RequestLog.RequestFailed(_logger, ex, callerMethodName);
            throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
        }

        _logger.LogDebug("{MethodName}: Starting stream enumeration",
            callerMethodName);

        await using (enumerator.ConfigureAwait(false))
        {
            while (true)
            {
                try
                {
                    if (!await enumerator.MoveNextAsync().ConfigureAwait(false))
                        break;
                }
                catch (OperationCanceledException ex)
                {
                    _logger.LogDebug(ex, "{MethodName}: Stream enumeration canceled",
                        callerMethodName);
                    throw;
                }
                catch (RpcException ex)
                {
                    RequestLog.RequestFailed(_logger, ex, callerMethodName);
                    throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
                }

                yield return enumerator.Current;
            }
        }

        _logger.LogDebug("{MethodName}: Stream enumeration ended", callerMethodName);
    }

    /// <summary>
    /// Subscribes to engine events and opens a stream of them.
    ///
    /// The returned sequence yields events until the stream ends, the session
    /// ends, or <paramref name="ct"/> is cancelled. Any error is thrown from the
    /// enumerator. Each <see cref="EventMessage"/> reports a single change through
    /// its <see cref="EventMessage.Code"/>; the application then reads the new
    /// state through the relevant call.
    ///
    /// This call aggregates the underlying subscribe, receive, and unsubscribe
    /// requests. The subscription is established when the returned task is
    /// awaited: once the task completes, the subscription is active, and every
    /// event produced from that point on is guaranteed to be delivered.
    /// Enumerating the returned sequence yields the events.
    ///
    /// Cancelling <paramref name="ct"/>, or disposing the enumerator (for example
    /// by breaking out of the iteration loop), automatically unsubscribes and
    /// ends the stream.
    /// </summary>
    /// <returns>A task that completes once the subscription is active,
    /// yielding an async stream of engine events.</returns>
    public async Task<IAsyncEnumerable<EventMessage>> ReceiveEventsAsync(
        CancellationToken ct = default)
    {
        RequestLog.SendRequest(_logger, nameof(ReceiveEventsAsync));

        var reqContext = await RequestContext.Create(this, Timeout.InfiniteTimeSpan, ct)
                      .ConfigureAwait(false);

        var reqContextOwned = true;
        try
        {
            VsSubscription subscription;
            try
            {
                subscription = await _rpcClient.SubscribeEventsAsync(
                    new VsSubscribeEventsRequest
                    {
                        SessionToken = _sessionToken
                    },
                    cancellationToken: reqContext.Token).ConfigureAwait(false);
            }
            catch (RpcException ex)
            {
                RequestLog.RequestFailed(_logger, ex, nameof(ReceiveEventsAsync));
                throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
            }

            AsyncServerStreamingCall<VsEvent> stream;
            try
            {
                stream = _rpcClient.ReceiveEvents(
                    new VsReceiveEventsRequest
                    {
                        SessionToken = _sessionToken,
                        SubscriptionToken = subscription.SubscriptionToken
                    },
                    cancellationToken: reqContext.Token);
            }
            catch (RpcException ex)
            {
                RequestLog.RequestFailed(_logger, ex, nameof(ReceiveEventsAsync));
                await UnsubscribeEventsAsync(subscription.SubscriptionToken).ConfigureAwait(false);
                throw EngineException.TranslateFromRpc(ex, reqContext.TimeoutSource);
            }

            var enumerable = EnumerateEventsAsync(
                stream, subscription.SubscriptionToken, reqContext);
            reqContextOwned = false;
            return enumerable;
        }
        finally
        {
            if (reqContextOwned)
                reqContext.Dispose();
        }
    }

    private async IAsyncEnumerable<EventMessage> EnumerateEventsAsync(
        AsyncServerStreamingCall<VsEvent> stream, string subscriptionToken,
        RequestContext reqContext)
    {
        try
        {
            using (stream)
            {
                await foreach (var message in EnumerateStreamAsync(
                                   stream, nameof(ReceiveEventsAsync), reqContext)
                               .ConfigureAwait(false))
                {
                    yield return EventMessage.FromRpc(message);
                }
            }
        }
        finally
        {
            await UnsubscribeEventsAsync(subscriptionToken).ConfigureAwait(false);
            reqContext.Dispose();
        }
    }

    // Best-effort release of an event subscription on the engine once the
    // stream ends, fails, or is cancelled. Failures are logged and swallowed,
    // since the stream is already being torn down.
    private async Task UnsubscribeEventsAsync(string subscriptionToken)
    {
        using var linkedCts = CreateLinkedCts(_options.RequestTimeout, CancellationToken.None);
        try
        {
            await _rpcClient.UnsubscribeEventsAsync(
                new VsUnsubscribeEventsRequest
                {
                    SessionToken = _sessionToken,
                    SubscriptionToken = subscriptionToken
                },
                cancellationToken: linkedCts.Token).ConfigureAwait(false);
        }
        catch (RpcException ex)
        {
            _logger.LogWarning(ex, "{MethodName}: Failed to unsubscribe from events",
                nameof(ReceiveEventsAsync));
        }
    }

}
