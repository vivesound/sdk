// Copyright (c) ViveSound, LLC.
// All rights reserved.

using FakeItEasy;
using FakeItEasy.Configuration;
using Google.Protobuf.WellKnownTypes;
using Grpc.Core;
using NUnit.Framework;
using System;
using System.Threading;
using System.Threading.Channels;
using System.Threading.Tasks;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AsyncClientEventTests : AsyncClientTestBase
{
    private enum EventType { Connected, Closed }

    private sealed class EventLog
    {
        private readonly Channel<(EventType, int)> _channel = Channel.CreateUnbounded<(EventType, int)>();

        public Task WriteAsync(EventType type, int index)
        {
            _channel.Writer.TryWrite((type, index));
            return Task.CompletedTask;
        }

        public async Task<(EventType, int)> ReadAsync()
        {
            return await _channel.Reader.ReadAsync();
        }

        public int PendingCount => _channel.Reader.Count;
    }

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

    private static VsSessionState DefaultOpenResponse =>
        new VsSessionState
        {
            SessionToken = "test-token",
            RenewalInterval = Duration.FromTimeSpan(TimeSpan.FromMinutes(999))
        };

    private static VsEmpty DefaultCloseResponse => new VsEmpty();

    [SetUp]
    public void SetUpMocks()
    {
        OpenSessionEntered = new SemaphoreSlim(0);
        CloseSessionEntered = new SemaphoreSlim(0);

        OpenSessionResponse = Channel.CreateUnbounded<Task<VsSessionState>>();
        CloseSessionResponse = Channel.CreateUnbounded<Task<VsEmpty>>();

        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(async call =>
            {
                var ctx = call.GetArgument<ServerCallContext>(1)!;
                OpenSessionEntered.Release();
                var resultTask = await OpenSessionResponse.Reader.ReadAsync(ctx.CancellationToken);
                return await resultTask;
            });

        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(async call =>
            {
                var ctx = call.GetArgument<ServerCallContext>(1)!;
                CloseSessionEntered.Release();
                var resultTask = await CloseSessionResponse.Reader.ReadAsync(ctx.CancellationToken);
                return await resultTask;
            });
    }

    [TearDown]
    public void TearDownMocks()
    {
        // Ensure all responses provided by tests were actually used.
        Assert.That(OpenSessionResponse.Reader.Count, Is.EqualTo(0));
        Assert.That(CloseSessionResponse.Reader.Count, Is.EqualTo(0));

        OpenSessionEntered?.Dispose();
        CloseSessionEntered?.Dispose();
    }

    // Subscribe to ConnectedAsync and ClosedAsync before connect.
    // Both events fire at appropriate times in order.
    [Test]
    public async Task EventsSubscribeBeforeConnect()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Subscribe to ClosedAsync after connect (between connect and close).
    // ClosedAsync fires when client is closed.
    [Test]
    public async Task ClosedEventSubscribeAfterConnect()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            // Subscribe to ClosedAsync only after ConnectedAsync has fired.
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Subscribe to both events after they have already fired.
    // Neither late handler is called.
    [Test]
    public async Task EventsSubscribeAfterClose()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));

            // Subscribe late handlers after both events have already fired.
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 2);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 3);
        }

        // Late handlers must not have been called.
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Subscribe to ConnectedAsync while connect is blocked in the mock.
    // Handler is called when connect unblocks.
    [Test]
    public async Task ConnectedEventSubscribeDuringConnect()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            var connTask = client.ConnectAsync();
            await OpenSessionEntered.WaitAsync();

            // Subscribe while connect is blocked.
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);

            // Unblock connect.
            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await connTask;

            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Subscribe to ClosedAsync while close is blocked in the mock.
    // Handler is called when close unblocks.
    [Test]
    public async Task ClosedEventSubscribeDuringClose()
    {
        var events = new EventLog();

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var closeTask = client.CloseAsync();
            await CloseSessionEntered.WaitAsync();

            // Subscribe while close is blocked.
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 0);

            // Unblock close.
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));
            await closeTask;

            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Three handlers subscribed to ConnectedAsync are all called, in subscription order.
    [Test]
    public async Task MultipleConnectedSubscribers()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 1);
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 2);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 1)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 2)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Three handlers subscribed to ClosedAsync are all called, in subscription order.
    [Test]
    public async Task MultipleClosedSubscribers()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 0);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 2);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 2)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Unsubscribe from ConnectedAsync before connect. Handler is not called.
    [Test]
    public async Task UnsubscribeConnectedBeforeTrigger()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            // First subscriber (to be unsubscribed).
            Func<object, EventArgs, Task> handler = (_, _) => events.WriteAsync(EventType.Connected, 0);
            client.ConnectedAsync += handler;

            // Second subscriber (sentinel) - will fire.
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 1);

            client.ConnectedAsync -= handler;

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 1)));
        }

        // Removed handler must not have been called.
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Unsubscribe from ClosedAsync before close. Handler is not called.
    [Test]
    public async Task UnsubscribeClosedBeforeTrigger()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            // First subscriber (to be unsubscribed).
            Func<object, EventArgs, Task> handler = (_, _) => events.WriteAsync(EventType.Closed, 0);
            client.ClosedAsync += handler;

            // Second subscriber (sentinel) - will fire.
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();

            client.ClosedAsync -= handler;

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        // Removed handler must not have been called.
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // ConnectedAsync handlers are called sequentially.
    // Handler 2 does not start until Handler 1 finishes.
    [Test]
    public async Task ConnectedSubscribersCalledSequentially()
    {
        var events = new EventLog();
        var handler1Started = new SemaphoreSlim(0);
        var handler1CanFinish = new TaskCompletionSource();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += async (_, _) =>
            {
                handler1Started.Release();
                await handler1CanFinish.Task;
                await events.WriteAsync(EventType.Connected, 0);
            };
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            await handler1Started.WaitAsync();

            // Handler 1 is blocked; Handler 2 has not started yet.
            Assert.That(events.PendingCount, Is.EqualTo(0));

            handler1CanFinish.TrySetResult();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // ClosedAsync handlers are called sequentially.
    // Handler 2 does not start until Handler 1 finishes.
    [Test]
    public async Task ClosedSubscribersCalledSequentially()
    {
        var events = new EventLog();
        var handler1Started = new SemaphoreSlim(0);
        var handler1CanFinish = new TaskCompletionSource();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ClosedAsync += async (_, _) =>
            {
                handler1Started.Release();
                await handler1CanFinish.Task;
                await events.WriteAsync(EventType.Closed, 0);
            };
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            await client.CloseAsync();
            await handler1Started.WaitAsync();

            // Handler 1 is blocked; Handler 2 has not started yet.
            Assert.That(events.PendingCount, Is.EqualTo(0));

            handler1CanFinish.TrySetResult();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // A ConnectedAsync handler subscribes a new handler to ClosedAsync.
    // The newly added handler is called when ClosedAsync fires.
    [Test]
    public async Task SubscribeInsideSubscriber()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) =>
            {
                client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);
                return events.WriteAsync(EventType.Connected, 0);
            };

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Handler 1 unsubscribes Handler 2 inside its own body.
    // Handler 2 is still called because the invocation list was captured before iteration.
    [Test]
    public async Task UnsubscribeOtherInsideSubscriber()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            Func<object, EventArgs, Task> handler2 = (_, _) => events.WriteAsync(EventType.Connected, 1);

            client.ConnectedAsync += (_, _) =>
            {
                client.ConnectedAsync -= handler2;
                return events.WriteAsync(EventType.Connected, 0);
            };
            client.ConnectedAsync += handler2;

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            // Handler 2 was still called because invocation list was captured before iteration.
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // A ConnectedAsync handler unsubscribes a ClosedAsync handler.
    // The removed ClosedAsync handler is not called when ClosedAsync fires.
    [Test]
    public async Task UnsubscribeOtherEventInsideSubscriber()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            // First ClosedAsync subscriber (to be unsubscribed from inside ConnectedAsync handler).
            Func<object, EventArgs, Task> removedHandler = (_, _) => events.WriteAsync(EventType.Closed, 1);
            client.ClosedAsync += removedHandler;

            // Second ClosedAsync subscriber (sentinel) - will fire.
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 2);

            client.ConnectedAsync += (_, _) =>
            {
                // Unsubscribe the first ClosedAsync handler from within the ConnectedAsync handler.
                client.ClosedAsync -= removedHandler;
                return events.WriteAsync(EventType.Connected, 0);
            };

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await client.CloseAsync();
            // Only the sentinel fires; the removed handler was unsubscribed before close.
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 2)));
        }

        // Removed handler must not have been called.
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Connect, subscribe to ClosedAsync, then dispose. ClosedAsync fires.
    [Test]
    public async Task DisposeCallsClosedSubscribers()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();

            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 0);
        }

        // DisposeAsync (triggered by await using) fires ClosedAsync.
        Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }
    [Test]
    public async Task DisposeWithoutConnectCallsClosedSubscribers()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 0);
        }

        // DisposeAsync (triggered by await using) fires ClosedAsync.
        Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Connect twice. ConnectedAsync fires only once.
    [Test]
    public async Task ConnectedEventFiredOnce()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            // Second connect is a no-op; ConnectedAsync must not fire again.
            await client.ConnectAsync();
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Close twice. ClosedAsync fires only once.
    [Test]
    public async Task ClosedEventFiredOnce()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));

            // Second close is a no-op; ClosedAsync must not fire again.
            await client.CloseAsync();
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Connect, close, then dispose. ClosedAsync fires exactly once.
    [Test]
    public async Task DisposeAfterCloseEventFiredOnce()
    {
        var events = new EventLog();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += (_, _) => events.WriteAsync(EventType.Connected, 0);
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));

            await client.CloseAsync();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        // DisposeAsync (triggered by await using) must not fire ClosedAsync again.
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // ConnectedAsync handler runs asynchronously - ConnectAsync returns before the handler
    // finishes. While the handler is running, a second ConnectAsync call and RPC requests
    // complete without waiting for the handler.
    [Test]
    public async Task BlockedConnectedHandlerDoesNotBlockConnectAsync()
    {
        var events = new EventLog();
        var handlerStarted = new SemaphoreSlim(0);
        var handlerCanFinish = new TaskCompletionSource();

        A.CallTo(() => MockService.GetLicense(A<VsGetLicenseRequest>._, A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsLicenseState()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += async (_, _) =>
            {
                handlerStarted.Release();
                await handlerCanFinish.Task;
                await events.WriteAsync(EventType.Connected, 0);
            };

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            // ConnectAsync returns before handler finishes.
            await client.ConnectAsync();
            await handlerStarted.WaitAsync();

            // ConnectAsync has returned; handler is still running.
            Assert.That(events.PendingCount, Is.EqualTo(0));

            // Second ConnectAsync (already connected, no-op) returns immediately.
            await client.ConnectAsync();
            Assert.That(events.PendingCount, Is.EqualTo(0));

            // RPC request succeeds while handler is still running.
            await client.GetLicenseAsync();
            Assert.That(events.PendingCount, Is.EqualTo(0));

            handlerCanFinish.TrySetResult();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // ClosedAsync handler runs asynchronously - CloseAsync returns before the handler finishes.
    [Test]
    public async Task BlockedClosedHandlerDoesNotBlockCloseAsync()
    {
        var events = new EventLog();
        var handlerStarted = new SemaphoreSlim(0);
        var handlerCanFinish = new TaskCompletionSource();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ClosedAsync += async (_, _) =>
            {
                handlerStarted.Release();
                await handlerCanFinish.Task;
                await events.WriteAsync(EventType.Closed, 0);
            };

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();

            // CloseAsync returns before handler finishes.
            await client.CloseAsync();
            await handlerStarted.WaitAsync();

            // CloseAsync has returned; handler is still running.
            Assert.That(events.PendingCount, Is.EqualTo(0));

            handlerCanFinish.TrySetResult();
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // A blocked ConnectedAsync handler delays ClosedAsync handlers.
    // The notification task processes events sequentially, so ClosedAsync handlers
    // do not start until the ConnectedAsync handler has finished.
    [Test]
    public async Task BlockedConnectedHandlerDelaysClosedHandler()
    {
        var events = new EventLog();
        var connHandlerStarted = new SemaphoreSlim(0);
        var connHandlerCanFinish = new TaskCompletionSource();

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ConnectedAsync += async (_, _) =>
            {
                connHandlerStarted.Release();
                await connHandlerCanFinish.Task;
                await events.WriteAsync(EventType.Connected, 0);
            };
            client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 1);

            await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
            await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

            await client.ConnectAsync();
            await connHandlerStarted.WaitAsync();

            // ConnectedAsync handler is running. Close the client.
            await client.CloseAsync();

            // CloseAsync returned. ConnectedAsync handler is still running.
            // ClosedAsync handler cannot start yet (notification task is busy).
            Assert.That(events.PendingCount, Is.EqualTo(0));

            // Unblock ConnectedAsync handler.
            connHandlerCanFinish.TrySetResult();

            // ConnectedAsync handler completes, then ClosedAsync handler runs.
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Connected, 0)));
            Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 1)));
        }

        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // ClosedAsync handler calls DisposeAsync on the client. Must not deadlock.
    [Test]
    public async Task ClosedHandlerCanCallDisposeAsync()
    {
        var events = new EventLog();
        var client = new AsyncEngineClient(ClientOptions);

        client.ClosedAsync += async (sender, _) =>
        {
            await ((IAsyncEngineClient)sender).DisposeAsync();
            await events.WriteAsync(EventType.Closed, 0);
        };

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await client.ConnectAsync();
        await client.CloseAsync();

        Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Dispose is called while a single ClosedAsync handler is blocked on a semaphore.
    // Dispose must complete (not hang). The handler must be invoked and finish after unblocking.
    [Test]
    public async Task DisposeCompletesWhileHandlerIsBlocked()
    {
        var events = new EventLog();
        var handlerStarted = new SemaphoreSlim(0);
        var handlerCanFinish = new SemaphoreSlim(0);

        var client = new AsyncEngineClient(ClientOptions);

        client.ClosedAsync += async (_, _) =>
        {
            handlerStarted.Release();
            await handlerCanFinish.WaitAsync();
            await events.WriteAsync(EventType.Closed, 0);
        };

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await client.ConnectAsync();

        var disposeTask = client.DisposeAsync();

        // Wait for handler to enter before awaiting dispose.
        await handlerStarted.WaitAsync();

        // Dispose must complete even though the handler is still blocked.
        await disposeTask;

        Assert.That(events.PendingCount, Is.EqualTo(0));

        // Unblock the handler; it should finish normally after dispose.
        handlerCanFinish.Release();

        Assert.That(await events.ReadAsync(), Is.EqualTo((EventType.Closed, 0)));
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Dispose is called while the middle ClosedAsync handler (of three) is blocked.
    // Dispose must complete. All three handlers must be invoked.
    [Test]
    public async Task DisposeCompletesWhileMiddleHandlerIsBlocked()
    {
        var events = new EventLog();
        var handler1Started = new SemaphoreSlim(0);
        var handler1CanFinish = new SemaphoreSlim(0);

        var client = new AsyncEngineClient(ClientOptions);

        client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 0);
        client.ClosedAsync += async (_, _) =>
        {
            handler1Started.Release();
            await handler1CanFinish.WaitAsync();
            await events.WriteAsync(EventType.Closed, 1);
        };
        client.ClosedAsync += (_, _) => events.WriteAsync(EventType.Closed, 2);

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await client.ConnectAsync();

        var disposeTask = client.DisposeAsync();

        // Wait for the middle handler to enter before awaiting dispose.
        await handler1Started.WaitAsync();

        // Dispose must complete even though the middle handler is still blocked.
        await disposeTask;

        // Unblock the middle handler; it should finish after dispose.
        handler1CanFinish.Release();

        // All three handlers must have been invoked and must complete.
        // Order is non-deterministic since they may all run as fire-and-forget tasks.
        var received = new[]
        {
            await events.ReadAsync(),
            await events.ReadAsync(),
            await events.ReadAsync()
        };
        Assert.That(received, Is.EquivalentTo(new[]
        {
            (EventType.Closed, 0),
            (EventType.Closed, 1),
            (EventType.Closed, 2),
        }));
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }

    // Dispose is called while all three ClosedAsync handlers are blocking on semaphores.
    // Dispose must complete. All handlers must be invoked and finish after unblocking.
    [Test]
    public async Task DisposeCompletesWhileAllHandlersAreBlocked()
    {
        var events = new EventLog();
        var handler0Started = new SemaphoreSlim(0);
        var handler1Started = new SemaphoreSlim(0);
        var handler2Started = new SemaphoreSlim(0);
        var handlersCanFinish = new SemaphoreSlim(0);

        var client = new AsyncEngineClient(ClientOptions);

        client.ClosedAsync += async (_, _) =>
        {
            handler0Started.Release();
            await handlersCanFinish.WaitAsync();
            await events.WriteAsync(EventType.Closed, 0);
        };
        client.ClosedAsync += async (_, _) =>
        {
            handler1Started.Release();
            await handlersCanFinish.WaitAsync();
            await events.WriteAsync(EventType.Closed, 1);
        };
        client.ClosedAsync += async (_, _) =>
        {
            handler2Started.Release();
            await handlersCanFinish.WaitAsync();
            await events.WriteAsync(EventType.Closed, 2);
        };

        await OpenSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultOpenResponse));
        await CloseSessionResponse.Writer.WriteAsync(Task.FromResult(DefaultCloseResponse));

        await client.ConnectAsync();

        var disposeTask = client.DisposeAsync();

        // Handler 0 is the first one awaited, so it must enter before dispose can interrupt.
        await handler0Started.WaitAsync();

        // Dispose must complete even though all handlers are blocked.
        await disposeTask;

        // After dispose, handlers 1 and 2 have been invoked fire-and-forget; wait for them to enter.
        await handler1Started.WaitAsync();
        await handler2Started.WaitAsync();

        Assert.That(events.PendingCount, Is.EqualTo(0));

        // Unblock all handlers; they finish after dispose.
        handlersCanFinish.Release(3);

        // All three handlers must complete. Order is non-deterministic since they all
        // unblock simultaneously and run as fire-and-forget tasks.
        var received = new[]
        {
            await events.ReadAsync(),
            await events.ReadAsync(),
            await events.ReadAsync()
        };
        Assert.That(received, Is.EquivalentTo(new[]
        {
            (EventType.Closed, 0),
            (EventType.Closed, 1),
            (EventType.Closed, 2),
        }));
        Assert.That(events.PendingCount, Is.EqualTo(0));
    }
}
