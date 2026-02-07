// Copyright (c) ViveSound, LLC.
// All rights reserved.

using FakeItEasy;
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
public class AsyncClientKeepaliveTests : AsyncClientTestBase
{
    private const int KeepaliveIntervalMs = 50;

    private static readonly VsSessionState KeepaliveOpenResponse =
        new VsSessionState
        {
            SessionToken = "test-token",
            RenewalInterval = Duration.FromTimeSpan(TimeSpan.FromMilliseconds(KeepaliveIntervalMs))
        };

    private static readonly VsEmpty DefaultCloseResponse =
        new VsEmpty();

    // Connect with a short renewal interval.
    // Verify that RenewSession is called periodically.
    [Test]
    public async Task KeepaliveRenewsSession()
    {
        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .Returns(KeepaliveOpenResponse);

        using var renewSemaphore = new SemaphoreSlim(0);

        A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(_ =>
            {
                renewSemaphore.Release();
                return Task.FromResult(KeepaliveOpenResponse);
            });

        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .Returns(DefaultCloseResponse);

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            Assert.That(client.IsConnected, Is.True);

            for (var i = 0; i < 3; i++)
            {
                await renewSemaphore.WaitAsync();
            }

            A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
                .MustHaveHappened(3, Times.OrMore);
        }

        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();
        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();
        A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappened(3, Times.OrMore);
    }

    // Connect via TCP proxy with a short renewal interval.
    // Drop the TCP connection. Verify that keepalive failure aborts the connection.
    [Test]
    public async Task KeepaliveNetworkErrorAbortsConnection()
    {
        await using var proxy = new TcpProxy(ServerAddress);

        var options = ClientOptions with
        {
            Address = proxy.Address
        };

        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .Returns(KeepaliveOpenResponse);

        using var renewSemaphore = new SemaphoreSlim(0);

        A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(_ =>
            {
                renewSemaphore.Release();
                return Task.FromResult(KeepaliveOpenResponse);
            });

        var closedTcs = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);

        await using (var client = new AsyncEngineClient(options))
        {
            client.ClosedAsync += (_, _) =>
            {
                closedTcs.TrySetResult();
                return Task.CompletedTask;
            };

            await client.ConnectAsync();

            // Wait for at least one successful renewal.
            await renewSemaphore.WaitAsync();
            Assert.That(client.IsConnected, Is.True);

            // Drop TCP connection to simulate network error.
            proxy.DropOnAccept = true;
            proxy.DropAllConnections();

            // Wait for connection to be aborted due to keepalive failure.
            await closedTcs.Task;

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            var connEx = Assert.ThrowsAsync<EngineConnectionException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(connEx!.Error, Is.EqualTo(EngineConnectionError.Unavailable));
        }

        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();
        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .MustNotHaveHappened();
        A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappened(1, Times.OrMore);
    }

    // Connect with a short renewal interval.
    // RenewSession fails after 2 successful calls. Verify that connection transitions to Closed.
    [Test]
    public async Task KeepaliveFailureAbortsConnection()
    {
        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .Returns(KeepaliveOpenResponse);

        var renewEntered = new SemaphoreSlim(0);
        var renewResponse = Channel.CreateUnbounded<Task<VsSessionState>>();

        A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
            .ReturnsLazily(call =>
            {
                var ctx = call.GetArgument<ServerCallContext>(1)!;
                async Task<VsSessionState> Impl()
                {
                    renewEntered.Release();
                    var resultTask = await renewResponse.Reader.ReadAsync(ctx.CancellationToken);
                    return await resultTask;
                }
                return Impl();
            });

        var closedTcs = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            client.ClosedAsync += (_, _) =>
            {
                closedTcs.TrySetResult();
                return Task.CompletedTask;
            };

            await client.ConnectAsync();

            // 1st renew: success
            await renewEntered.WaitAsync();
            Assert.That(client.IsConnected, Is.True);
            await renewResponse.Writer.WriteAsync(Task.FromResult(KeepaliveOpenResponse));

            // 2nd renew: success
            await renewEntered.WaitAsync();
            Assert.That(client.IsConnected, Is.True);
            await renewResponse.Writer.WriteAsync(Task.FromResult(KeepaliveOpenResponse));

            // 3rd renew: fail
            await renewEntered.WaitAsync();
            Assert.That(client.IsConnected, Is.True);
            await renewResponse.Writer.WriteAsync(
                Task.FromException<VsSessionState>(
                    new RpcException(new Status(StatusCode.Unavailable, "server unavailable"))));

            await closedTcs.Task;

            Assert.That(client.IsConnected, Is.False);
            Assert.That(client.IsClosed, Is.True);

            var connEx = Assert.ThrowsAsync<EngineConnectionException>(() => client.ConnectAsync());
            Assert.That(connEx!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(connEx!.Error, Is.EqualTo(EngineConnectionError.Unavailable));
        }

        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();
        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .MustNotHaveHappened();
        A.CallTo(() => MockService.RenewSession(A<VsRenewSessionRequest>._, A<ServerCallContext>._))
            .MustHaveHappened(3, Times.Exactly);
    }
}
