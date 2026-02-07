// Copyright (c) ViveSound, LLC.
// All rights reserved.

using FakeItEasy;
using FakeItEasy.Configuration;
using FakeItEasy.Core;
using Google.Protobuf.WellKnownTypes;
using Grpc.Core;
using NUnit.Framework;
using System;
using System.Threading;
using System.Threading.Tasks;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Tests;

// Base class for AsyncClientRequestsXxxTests.
[TestFixture]
abstract public class AsyncClientRequestsTestBase : AsyncClientTestBase
{
    protected const int SmallTimeoutMs = 100;

    protected static readonly RpcException InternalServerError =
        new RpcException(new Status(StatusCode.Internal, "engine error"));

    protected IReturnValueArgumentValidationConfiguration<Task<VsSessionState>>
        OpenSessionCall => A.CallTo(
            () => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._));

    protected IReturnValueArgumentValidationConfiguration<Task<VsEmpty>>
        CloseSessionCall => A.CallTo(
            () => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._));

    [SetUp]
    public void SetUpSession()
    {
        A.CallTo(() => MockService.OpenSession(A<VsOpenSessionRequest>._, A<ServerCallContext>._))
            .Returns(new VsSessionState
            {
                SessionToken = "test-token",
                RenewalInterval = Duration.FromTimeSpan(TimeSpan.FromMinutes(999))
            });
        A.CallTo(() => MockService.CloseSession(A<VsCloseSessionRequest>._, A<ServerCallContext>._))
            .Returns(new VsEmpty());
    }

    // Entry interface in test case table.
    // Interface does not depend on request and response type.
    public interface IRequestCase
    {
        void SetupMock(VsEngine.VsEngineBase engine);

        Task WaitMockBlocked();
        void UnblockMock();

        void CheckMockCalled(VsEngine.VsEngineBase mock, int count, Times times);

        Task<object> SendRequest(AsyncEngineClient client, CancellationToken ct = default);
        void CheckResponse(object result);
    }

    // Entry implementation in test case table.
    // T defines DTO type returned from client.
    // Implements IRequestCase using type-safe delegates stored in entry properties.
    protected sealed record RequestCase<T> : IRequestCase where T : notnull
    {
        private readonly SemaphoreSlim _MockBlocked = new(0);
        private readonly SemaphoreSlim _MockUnblock = new(0);

        public required Action<VsEngine.VsEngineBase, SemaphoreSlim, SemaphoreSlim>
            SetupMock { get; init; }

        public Action<VsEngine.VsEngineBase, int, Times>?
            CheckMockCalled { get; init; }

        public required Func<AsyncEngineClient, CancellationToken, Task<T>>
            SendRequest { get; init; }

        public Action<T>?
            CheckResponse { get; init; }

        void IRequestCase.SetupMock(VsEngine.VsEngineBase engine)
            => SetupMock(engine, _MockBlocked, _MockUnblock);

        async Task IRequestCase.WaitMockBlocked()
            => await _MockBlocked.WaitAsync();

        void IRequestCase.UnblockMock()
            => _MockUnblock.Release();

        void IRequestCase.CheckMockCalled(VsEngine.VsEngineBase mock, int count, Times times)
            => CheckMockCalled!.Invoke(mock, count, times);

        async Task<object> IRequestCase.SendRequest(AsyncEngineClient client, CancellationToken ct)
            => await SendRequest(client, ct);

        void IRequestCase.CheckResponse(object result)
            => CheckResponse!.Invoke((T)result);
    }

    // Helper for unary request mocks.
    protected static Task<T> UnaryResponseAsync<T>(
        IFakeObjectCall call, Func<ServerCallContext, Task<T>> asyncAction)
    {
        var ctx = call.GetArgument<ServerCallContext>(1)!;

        return asyncAction(ctx);
    }

    // Helper for streaming request mocks.
    protected static Task StreamResponseAsync<T>(
        IFakeObjectCall call, Func<IServerStreamWriter<T>, ServerCallContext, Task> asyncAction)
    {
        var stream = call.GetArgument<IServerStreamWriter<T>>(1)!;
        var ctx = call.GetArgument<ServerCallContext>(2)!;

        return asyncAction(stream, ctx);
    }
}
