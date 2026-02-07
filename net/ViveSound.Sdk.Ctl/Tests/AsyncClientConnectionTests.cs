// Copyright (c) ViveSound, LLC.
// All rights reserved.

using FakeItEasy;
using FakeItEasy.Configuration;
using Google.Protobuf.WellKnownTypes;
using Grpc.Core;
using Grpc.Net.Client;
using NUnit.Framework;
using System;
using System.Threading.Channels;
using System.Threading.Tasks;
using System.Threading;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AsyncClientConnectionTests : AsyncClientTestBase
{
    private const int SmallTimeoutMs = 100;

    protected IReturnValueArgumentValidationConfiguration<Task<VsSessionState>>
        OpenSessionCall => A.CallTo(
            () => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._));

    protected IReturnValueArgumentValidationConfiguration<Task<VsEmpty>>
        CloseSessionCall => A.CallTo(
            () => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._));

    protected SemaphoreSlim OpenSessionEntered { get; private set; } = null!;
    protected SemaphoreSlim CloseSessionEntered { get; private set; } = null!;

    protected Channel<Task<VsSessionState>> OpenSessionResponse { get; private set; } = null!;
    protected Channel<Task<VsEmpty>> CloseSessionResponse { get; private set; } = null!;

    [SetUp]
    public void SetUpMocks()
    {
        OpenSessionEntered = new SemaphoreSlim(0);
        CloseSessionEntered = new SemaphoreSlim(0);

        OpenSessionResponse = Channel.CreateUnbounded<Task<VsSessionState>>();
        CloseSessionResponse = Channel.CreateUnbounded<Task<VsEmpty>>();

        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(call =>
            {
                var ctx = call.GetArgument<ServerCallContext>(1)!;
                async Task<VsSessionState> Impl()
                {
                    OpenSessionEntered.Release();
                    var resultTask = await OpenSessionResponse.Reader.ReadAsync(ctx.CancellationToken);
                    return await resultTask;
                }
                return Impl();
            });

        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(call =>
            {
                var ctx = call.GetArgument<ServerCallContext>(1)!;
                async Task<VsEmpty> Impl()
                {
                    CloseSessionEntered.Release();
                    var resultTask = await CloseSessionResponse.Reader.ReadAsync(ctx.CancellationToken);
                    return await resultTask;
                }
                return Impl();
            });
    }

    [TearDown]
    public void TearDownMocks()
    {
        // Ensure all responses provided by test were actually used.
        Assert.That(OpenSessionResponse.Reader.Count, Is.EqualTo(0));
        Assert.That(CloseSessionResponse.Reader.Count, Is.EqualTo(0));

        OpenSessionEntered?.Dispose();
        CloseSessionEntered?.Dispose();
    }

    private static VsSessionState DefaultOpenResponse =
        new VsSessionState
        {
            SessionToken = "test-token",
            RenewalInterval = Duration.FromTimeSpan(TimeSpan.FromMinutes(999))
        };

    private static VsEmpty DefaultCloseResponse =
        new VsEmpty();

    private bool IsDisposed(GrpcChannel channel)
    {
        try
        {
            channel.CreateCallInvoker();
            return false;
        }
        catch (ObjectDisposedException)
        {
            return true;
        }
    }

    // Connect, check session is open. Close, check session is closed.
    [Test]
    public async Task ConnectAndClose()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            Assert.That(IsDisposed(client.Channel), Is.False);

            await client.CloseAsync();

            CloseSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            Assert.That(IsDisposed(client.Channel), Is.True);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Connect, check session is open. Dispose, check session is closed.
    [Test]
    public async Task ConnectAndDispose()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            Assert.That(IsDisposed(client.Channel), Is.False);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Server returns error. ConnectAsync wraps it into EngineRuntimeException.
    [Test]
    public async Task ConnectServerError()
    {
        await OpenSessionResponse.Writer.WriteAsync(
            Task.FromException<VsSessionState>(
                new RpcException(new Status(StatusCode.Internal, "engine error"))));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connEx = Assert.ThrowsAsync<EngineRuntimeException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.EqualTo(StatusCode.Internal));
            Assert.That(connEx!.Error, Is.EqualTo(EngineRuntimeError.EngineFault));

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Server hangs on connect. ConnectAsync throws TimeoutException.
    [Test]
    public async Task ConnectServerTimeout()
    {
        var options = ClientOptions with
        {
            ConnectTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await using (var client = new AsyncEngineClient(options))
        {
            Assert.ThrowsAsync<TimeoutException>(() => client.ConnectAsync());

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Client connects to server via TCP proxy. Proxy drops connection on accept,
    // and ConnectAsync throws EngineConnectionException.
    [Test]
    public async Task ConnectNetworkError()
    {
        await using var proxy = new TcpProxy(ServerAddress);
        proxy.DropOnAccept = true;

        var options = ClientOptions with
        {
            Address = proxy.Address
        };

        await using (var client = new AsyncEngineClient(options))
        {
            var connEx = Assert.ThrowsAsync<EngineConnectionException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(connEx!.Error, Is.EqualTo(EngineConnectionError.Unavailable));

            OpenSessionCall.MustNotHaveHappened();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);
        }

        Assert.That(proxy.AcceptedConnectionCount, Is.GreaterThanOrEqualTo(1));
        Assert.That(proxy.DroppedConnectionCount, Is.GreaterThanOrEqualTo(1));
        Assert.That(proxy.DiscardedByteCount, Is.EqualTo(0));

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Client connects to server via TCP proxy. Proxy discards server replies so client
    // never receives a response. ConnectAsync throws TimeoutException.
    [Test]
    public async Task ConnectNetworkTimeout()
    {
        await using var proxy = new TcpProxy(ServerAddress);
        proxy.DiscardServerReplies = true;

        var options = ClientOptions with
        {
            Address = proxy.Address,
            ConnectTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await using (var client = new AsyncEngineClient(options))
        {
            Assert.ThrowsAsync<TimeoutException>(() => client.ConnectAsync());

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);
        }

        Assert.That(proxy.AcceptedConnectionCount, Is.GreaterThanOrEqualTo(1));
        Assert.That(proxy.DroppedConnectionCount, Is.EqualTo(0));
        Assert.That(proxy.DiscardedByteCount, Is.GreaterThan(0));

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Server returns empty session token. ConnectAsync throws EngineCompatibilityException.
    [Test]
    public async Task ConnectResponseMissingSessionToken()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(new VsSessionState
        {
            SessionToken = "",
            RenewalInterval = Duration.FromTimeSpan(TimeSpan.FromMinutes(1))
        }));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connEx = Assert.ThrowsAsync<EngineCompatibilityException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.Null);
            Assert.That(connEx!.Error, Is.EqualTo(EngineCompatibilityError.UnexpectedResponse));

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Server returns missing renewal interval. ConnectAsync throws EngineCompatibilityException.
    [Test]
    public async Task ConnectResponseMissingRenewalInterval()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(new VsSessionState
        {
            SessionToken = "test-token",
            RenewalInterval = null
        }));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connEx = Assert.ThrowsAsync<EngineCompatibilityException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.Null);
            Assert.That(connEx!.Error, Is.EqualTo(EngineCompatibilityError.UnexpectedResponse));

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Connect succeeds. Call ConnectAsync again, second call is no-op.
    [Test]
    public async Task ConnectAlreadyConnected()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            await client.ConnectAsync();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Pass pre-canceled token. ConnectAsync fails immediately.
    [Test]
    public async Task CancelBeforeConnect()
    {
        using var cts = new CancellationTokenSource();
        cts.Cancel();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            Assert.ThrowsAsync<OperationCanceledException>(() => client.ConnectAsync(cts.Token));

            OpenSessionCall.MustNotHaveHappened();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);
        }

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Connect blocks in server. Cancel token, ConnectAsync throws TaskCanceledException.
    [Test]
    public async Task CancelOngoingConnect()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            using var connCts = new CancellationTokenSource();
            var connTask = client.ConnectAsync(connCts.Token);

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            await connCts.CancelAsync();
            Assert.ThrowsAsync<TaskCanceledException>(() => connTask);

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Server fails first connect.
    // Retry and ensure that we can connect second time.
    [Test]
    public async Task RetryAfterFailedAttempt()
    {
        await OpenSessionResponse.Writer.WriteAsync(
            Task.FromException<VsSessionState>(
                new RpcException(new Status(StatusCode.Unavailable, "not ready"))));

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connEx = Assert.ThrowsAsync<EngineConnectionException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(connEx!.Error, Is.EqualTo(EngineConnectionError.Unavailable));

            OpenSessionCall.MustHaveHappened(1, Times.Exactly);

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            await client.ConnectAsync();

            OpenSessionCall.MustHaveHappened(2, Times.Exactly);

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappened(2, Times.Exactly);
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // First connect fails. Retry blocks in server.
    // Cancel token, retried ConnectAsync throws TaskCanceledException.
    [Test]
    public async Task CancelRetryAfterFailedAttempt()
    {
        await OpenSessionResponse.Writer.WriteAsync(
            Task.FromException<VsSessionState>(
                new RpcException(new Status(StatusCode.Unavailable, "not ready"))));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            // First attempt: fails immediately.
            var connEx1 = Assert.ThrowsAsync<EngineConnectionException>(() => client.ConnectAsync());
            Assert.That(connEx1!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(connEx1!.Error, Is.EqualTo(EngineConnectionError.Unavailable));

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappened(1, Times.Exactly);

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            // Second attempt: blocks in server, then is cancelled.
            using var retryCts = new CancellationTokenSource();
            var retryTask = client.ConnectAsync(retryCts.Token);

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappened(2, Times.Exactly);

            await retryCts.CancelAsync();
            Assert.ThrowsAsync<TaskCanceledException>(() => retryTask);

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappened(2, Times.Exactly);
        CloseSessionCall.MustNotHaveHappened();
    }

    // First ConnectAsync blocks. Second ConnectAsync is called concurrently.
    // Server unblocks, both connects complete, session is opened only once.
    [Test]
    public async Task ConnectConcurrent()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connTask1 = client.ConnectAsync();

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            var connTask2 = client.ConnectAsync();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

            await connTask1;
            await connTask2;

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // First ConnectAsync blocks. Second ConnectAsync is called concurrently.
    // Server returns error, both throw.
    [Test]
    public async Task ConnectConcurrentBothFail()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connTask1 = client.ConnectAsync();

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            var connTask2 = client.ConnectAsync();

            await OpenSessionResponse.Writer.WriteAsync(
                Task.FromException<VsSessionState>(
                    new RpcException(new Status(StatusCode.Internal, "engine error"))));

            var connEx1 = Assert.ThrowsAsync<EngineRuntimeException>(() => connTask1);
            var connEx2 = Assert.ThrowsAsync<EngineRuntimeException>(() => connTask2);

            Assert.That(connEx1!.RpcStatus, Is.EqualTo(StatusCode.Internal));
            Assert.That(connEx1!.Error, Is.EqualTo(EngineRuntimeError.EngineFault));
            Assert.That(connEx2!.RpcStatus, Is.EqualTo(StatusCode.Internal));
            Assert.That(connEx2!.Error, Is.EqualTo(EngineRuntimeError.EngineFault));

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Run two connects concurrently. The first call is blocked on server, the second waits
    // for the first one to complete. Cancel second call via token. Unblock server and ensure
    // the first call succeeds.
    [Test]
    public async Task CancelSecondConcurrentConnect()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connTask1 = client.ConnectAsync();

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            using var connCts2 = new CancellationTokenSource();
            var connTask2 = client.ConnectAsync(connCts2.Token);

            await connCts2.CancelAsync();
            Assert.ThrowsAsync<TaskCanceledException>(() => connTask2);

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            // Unblock server; first connect succeeds.
            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await connTask1;

            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Run two connects concurrently. The first call is blocked on server, the second waits
    // for the first one to complete. Cancel first call via token. Unblock server and ensure
    // the second call succeeds will retry and connect successfully.
    [Test]
    public async Task CancelFirstConcurrentConnect()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            using var connCts1 = new CancellationTokenSource();
            var connTask1 = client.ConnectAsync(connCts1.Token);

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappened(1, Times.Exactly);

            var connTask2 = client.ConnectAsync();

            await connCts1.CancelAsync();
            Assert.ThrowsAsync<TaskCanceledException>(() => connTask1);

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.False);

            // The first OpenSession call was cancelled. connectTask2 retries.
            // Wait for the retry to reach the server before unblocking it.
            await OpenSessionEntered.WaitAsync();

            // Unblock server; second connect succeeds.
            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await connTask2;

            OpenSessionCall.MustHaveHappened(2, Times.Exactly);

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            CloseSessionCall.MustNotHaveHappened();
        }

        OpenSessionCall.MustHaveHappened(2, Times.Exactly);
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Close without connecting. Client transitions to Closed state, no RPCs sent.
    [Test]
    public async Task CloseBeforeConnect()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.CloseAsync();

            OpenSessionCall.MustNotHaveHappened();
            CloseSessionCall.MustNotHaveHappened();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);
        }

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();
    }

    // ConnectAsync blocks in server. Concurrent call to CloseAsync cancels it.
    [Test]
    public async Task CloseDuringConnect()
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connTask = client.ConnectAsync();

            await OpenSessionEntered.WaitAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            await client.CloseAsync();
            Assert.ThrowsAsync<OperationCanceledException>(() => connTask);

            CloseSessionCall.MustNotHaveHappened();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Call CloseAsync twice sequentially. Second call is no-op.
    [Test]
    public async Task CloseAlreadyClosed()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            await client.CloseAsync();
            CloseSessionCall.MustHaveHappenedOnceExactly();

            await client.CloseAsync();
            CloseSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            Assert.That(IsDisposed(client.Channel), Is.True);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Server returns error from CloseSession. CloseAsync properly closes client and
    // then throws EngineRuntimeException.
    [Test]
    public async Task CloseServerError()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        await CloseSessionResponse.Writer.WriteAsync(
            Task.FromException<VsEmpty>(
                new RpcException(new Status(StatusCode.Internal, "close failed"))));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            var closeEx = Assert.ThrowsAsync<EngineRuntimeException>(() => client.CloseAsync());
            Assert.That(closeEx!.RpcStatus, Is.EqualTo(StatusCode.Internal));
            Assert.That(closeEx!.Error, Is.EqualTo(EngineRuntimeError.EngineFault));

            CloseSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            Assert.That(IsDisposed(client.Channel), Is.True);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Server hangs in CloseSession. CloseAsync properly closes client and then
    // throws TimeoutException.
    [Test]
    public async Task CloseServerTimeout()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        var options = ClientOptions with
        {
            DisconnectTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await using (var client = new AsyncEngineClient(options))
        {
            await client.ConnectAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.ThrowsAsync<TimeoutException>(() => client.CloseAsync());
            CloseSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            Assert.That(IsDisposed(client.Channel), Is.True);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Client connects to server via TCP proxy. After connection is established, and
    // before calling CloseAsync, proxy closed connection.
    [Test]
    public async Task CloseNetworkError()
    {
        await using var proxy = new TcpProxy(ServerAddress);

        var options = ClientOptions with
        {
            Address = proxy.Address
        };

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        await using (var client = new AsyncEngineClient(options))
        {
            await client.ConnectAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);

            proxy.DropOnAccept = true;
            proxy.DropAllConnections();
            await proxy.WaitConnectionDroppedAsync();

            var ex = Assert.ThrowsAsync<EngineConnectionException>(() => client.CloseAsync());
            Assert.That(ex!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(ex!.Error, Is.EqualTo(EngineConnectionError.Unavailable));

            CloseSessionCall.MustNotHaveHappened();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);
        }

        Assert.That(proxy.AcceptedConnectionCount, Is.GreaterThanOrEqualTo(1));
        Assert.That(proxy.DroppedConnectionCount, Is.GreaterThanOrEqualTo(1));
        Assert.That(proxy.DiscardedByteCount, Is.EqualTo(0));

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Client connects to server via TCP proxy. After connection is established, proxy
    // starts discarding all server replies. CloseAsync throws TimeoutException.
    [Test]
    public async Task CloseNetworkTimeout()
    {
        await using var proxy = new TcpProxy(ServerAddress);

        var options = ClientOptions with
        {
            Address = proxy.Address,
            DisconnectTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(options))
        {
            await client.ConnectAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.True);
            Assert.That(client.IsClosed, Is.False);

            proxy.DiscardServerReplies = true;

            Assert.ThrowsAsync<TimeoutException>(() => client.CloseAsync());
            CloseSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);
        }

        Assert.That(proxy.AcceptedConnectionCount, Is.GreaterThanOrEqualTo(1));
        Assert.That(proxy.DroppedConnectionCount, Is.EqualTo(0));
        Assert.That(proxy.DiscardedByteCount, Is.GreaterThan(0));

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Call CloseAsync twice concurrently. Both return, CloseSession sent once.
    [Test]
    public async Task CloseConcurrent()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();
            OpenSessionCall.MustHaveHappenedOnceExactly();

            var closeTask1 = client.CloseAsync();

            await CloseSessionEntered.WaitAsync();
            CloseSessionCall.MustHaveHappenedOnceExactly();

            var closeTask2 = client.CloseAsync();

            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await closeTask1;
            await closeTask2;

            CloseSessionCall.MustHaveHappenedOnceExactly();

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            Assert.That(IsDisposed(client.Channel), Is.True);
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Connect, then dispose. Dispose will close session.
    [Test]
    public async Task DisposeCallsClose()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        var client = new AsyncEngineClient(ClientOptions);

        await client.ConnectAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        await client.DisposeAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Dispose twice sequentially. Second call is no-op.
    [Test]
    public async Task DisposeAlreadyDisposed()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        var client = new AsyncEngineClient(ClientOptions);

        await client.ConnectAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        await client.DisposeAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        await client.DisposeAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Server returns error from CloseSession during dispose.
    // DisposeAsync does not throw (unlike CloseAsync).
    [Test]
    public async Task DisposeCloseError()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        await CloseSessionResponse.Writer.WriteAsync(
            Task.FromException<VsEmpty>(
                new RpcException(new Status(StatusCode.Internal, "close failed"))));

        var client = new AsyncEngineClient(ClientOptions);

        await client.ConnectAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        await client.DisposeAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Server hangs on CloseSession during dispose.
    // Timeout expires, DisposeAsync finishes and does not throw.
    [Test]
    public async Task DisposeCloseTimeout()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        var options = ClientOptions with
        {
            DisconnectTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        var client = new AsyncEngineClient(options);

        await client.ConnectAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        await client.DisposeAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Dispose twice in concurrently. Both calls return, CloseSession sent once.
    [Test]
    public async Task DisposeConcurrent()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        var client = new AsyncEngineClient(ClientOptions);

        await client.ConnectAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        var disposeTask1 = client.DisposeAsync();

        await CloseSessionEntered.WaitAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        var disposeTask2 = client.DisposeAsync();

        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await disposeTask1;
        await disposeTask2;

        CloseSessionCall.MustHaveHappenedOnceExactly();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Connect blocks in server. Call Dispose. Client closes, connect task fails.
    [Test]
    public async Task DisposeDuringConnect()
    {
        var client = new AsyncEngineClient(ClientOptions);

        var connTask = client.ConnectAsync();

        await OpenSessionEntered.WaitAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        await client.DisposeAsync();
        Assert.ThrowsAsync<OperationCanceledException>(() => connTask);

        CloseSessionCall.MustNotHaveHappened();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Close blocks in server. Call Dispose. Client closes, close task fails.
    [Test]
    public async Task DisposeDuringClose()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        var client = new AsyncEngineClient(ClientOptions);

        await client.ConnectAsync();
        OpenSessionCall.MustHaveHappenedOnceExactly();

        var closeTask = client.CloseAsync();

        await CloseSessionEntered.WaitAsync();
        CloseSessionCall.MustHaveHappenedOnceExactly();

        // Dispose while close is in progress.
        var disposeTask = client.DisposeAsync();

        // Unblock close.
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await disposeTask;
        await closeTask;

        CloseSessionCall.MustHaveHappenedOnceExactly();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Dispose client, then call ConnectAsync. Should throw ObjectDisposedException.
    [Test]
    public async Task ConnectAfterDispose()
    {
        var client = new AsyncEngineClient(ClientOptions);

        await client.DisposeAsync();

        Assert.ThrowsAsync<ObjectDisposedException>(() => client.ConnectAsync());

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);
    }

    // Dispose client, then call CloseAsync. No exception thrown.
    [Test]
    public async Task CloseAfterDispose()
    {
        var client = new AsyncEngineClient(ClientOptions);

        await client.DisposeAsync();

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();

        Assert.That(client.IsConnected, Is.False);
        Assert.That(client.IsClosed, Is.True);

        Assert.That(IsDisposed(client.Channel), Is.True);

        await client.CloseAsync();

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();
    }

    // Connect, close, then call a regular RPC. Closed client throws OperationCanceledException
    // because _connectionCts is cancelled during close, which propagates before ThrowIfClosedOrDisposed.
    [Test]
    public async Task RpcAfterClose()
    {
        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();
            await client.CloseAsync();

            Assert.ThrowsAsync<OperationCanceledException>(() => client.GetRunModeAsync());
        }

        OpenSessionCall.MustHaveHappenedOnceExactly();
        CloseSessionCall.MustHaveHappenedOnceExactly();
    }

    // Dispose client without connecting, then call a regular RPC. Throws ObjectDisposedException.
    [Test]
    public async Task RpcAfterDispose()
    {
        var client = new AsyncEngineClient(ClientOptions);

        await client.DisposeAsync();

        Assert.ThrowsAsync<ObjectDisposedException>(() => client.GetRunModeAsync());

        OpenSessionCall.MustNotHaveHappened();
        CloseSessionCall.MustNotHaveHappened();
    }
}
