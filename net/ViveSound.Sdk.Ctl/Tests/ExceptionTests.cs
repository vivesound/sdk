// Copyright (c) ViveSound, LLC.
// All rights reserved.

using Grpc.Core;
using NUnit.Framework;
using System;
using System.Threading;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class ExceptionTests
{
    private sealed record TranslateMappingTestCase(StatusCode Status, Type ExpectedType, object ExpectedError);

    // TranslateFromRpc maps every gRPC status to the correct exception type, error enum,
    // RpcStatus, InnerException, and Message. All 10 branches are verified in one table.
    [Test]
    public void TranslateStatusMapping()
    {
        var cases = new[]
        {
            new TranslateMappingTestCase(StatusCode.Unavailable,       typeof(EngineConnectionException),    EngineConnectionError.Unavailable),
            new TranslateMappingTestCase(StatusCode.Unimplemented,     typeof(EngineCompatibilityException), EngineCompatibilityError.VersionMismatch),
            new TranslateMappingTestCase(StatusCode.Aborted,           typeof(EngineRuntimeException),       EngineRuntimeError.EngineFault),
            new TranslateMappingTestCase(StatusCode.Internal,          typeof(EngineRuntimeException),       EngineRuntimeError.EngineFault),
            new TranslateMappingTestCase(StatusCode.InvalidArgument,   typeof(EngineRequestException),       EngineRequestError.InvalidRequest),
            new TranslateMappingTestCase(StatusCode.NotFound,          typeof(EngineRequestException),       EngineRequestError.ResourceNotFound),
            new TranslateMappingTestCase(StatusCode.AlreadyExists,     typeof(EngineRequestException),       EngineRequestError.ResourceAlreadyExists),
            new TranslateMappingTestCase(StatusCode.ResourceExhausted, typeof(EngineRequestException),       EngineRequestError.ResourceExhausted),
            new TranslateMappingTestCase(StatusCode.PermissionDenied,  typeof(EngineRequestException),       EngineRequestError.PermissionDenied),
            new TranslateMappingTestCase(StatusCode.DataLoss,          typeof(EngineRuntimeException),       EngineRuntimeError.EngineFault),
        };

        foreach (var tc in cases)
        {
            TestContext.WriteLine($"StatusCode.{tc.Status}");

            var rpcEx = new RpcException(new Status(tc.Status, $"detail for {tc.Status}"));
            var ex = EngineException.TranslateFromRpc(rpcEx, timeoutSource: null);

            Assert.Multiple(() =>
            {
                Assert.That(ex, Is.InstanceOf(tc.ExpectedType));
                var engineEx = (EngineException)ex;
                Assert.That(engineEx.RpcStatus, Is.EqualTo(tc.Status));
                Assert.That(engineEx.Message, Is.EqualTo($"detail for {tc.Status}"));
                Assert.That(engineEx.InnerException, Is.SameAs(rpcEx));
                var errorValue = ex.GetType().GetProperty("Error")!.GetValue(ex);
                Assert.That(errorValue, Is.EqualTo(tc.ExpectedError));
            });
        }
    }

    // Cancelled status with non-cancelled timeout source. TranslateFromRpc returns OperationCanceledException.
    [Test]
    public void TranslateOperationCancellation()
    {
        var rpcEx = new RpcException(new Status(StatusCode.Cancelled, "cancelled"));
        using var cts = new CancellationTokenSource();

        var ex = EngineException.TranslateFromRpc(rpcEx, timeoutSource: cts);

        Assert.That(ex, Is.InstanceOf<OperationCanceledException>());
        Assert.That(ex.Message, Is.EqualTo("cancelled"));
        Assert.That(ex.InnerException, Is.SameAs(rpcEx));
    }

    // Cancelled status with null timeout source. TranslateFromRpc returns OperationCanceledException.
    [Test]
    public void TranslateCancellationWithoutTimeoutSource()
    {
        var rpcEx = new RpcException(new Status(StatusCode.Cancelled, "cancelled"));

        var ex = EngineException.TranslateFromRpc(rpcEx, timeoutSource: null);

        Assert.That(ex, Is.InstanceOf<OperationCanceledException>());
        Assert.That(ex.Message, Is.EqualTo("cancelled"));
        Assert.That(ex.InnerException, Is.SameAs(rpcEx));
    }

    // Cancelled status with a cancelled timeout source. TranslateFromRpc returns TimeoutException.
    [Test]
    public void TranslateOperationTimeout()
    {
        var rpcEx = new RpcException(new Status(StatusCode.Cancelled, "timed out"));
        using var cts = new CancellationTokenSource();
        cts.Cancel();

        var ex = EngineException.TranslateFromRpc(rpcEx, timeoutSource: cts);

        Assert.That(ex, Is.InstanceOf<TimeoutException>());
        Assert.That(ex.Message, Is.EqualTo("timed out"));
        Assert.That(ex.InnerException, Is.SameAs(rpcEx));
    }

    // RpcException has empty Detail. TranslateFromRpc falls back to the status code name as the message.
    [Test]
    public void TranslateEmptyDetailUsesStatusCode()
    {
        var rpcEx = new RpcException(new Status(StatusCode.NotFound, ""));

        var ex = (EngineRequestException)EngineException.TranslateFromRpc(rpcEx, timeoutSource: null);

        Assert.That(ex.Message, Is.EqualTo("NotFound"));
    }
}
