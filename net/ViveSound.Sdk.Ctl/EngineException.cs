// Copyright (c) ViveSound, LLC.
// All rights reserved.

using Grpc.Core;
using System;
using System.Threading;

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Base class for every error reported by the client. Each concrete subclass
/// represents one category of failure and carries an <c>Error</c> property that
/// identifies the specific condition within that category.
///
/// Callers can branch at two levels:
/// <list type="bullet">
/// <item>on the exception type, to detect a category of failures, e.g.
/// <see cref="EngineConnectionException"/>;</item>
/// <item>on the <c>Error</c> property, to detect a specific condition, e.g.
/// <see cref="EngineConnectionError.Unavailable"/>.</item>
/// </list>
///
/// Locally terminated operations are not reported through this hierarchy:
/// a client-side timeout surfaces as <see cref="TimeoutException"/> and a
/// canceled operation as <see cref="OperationCanceledException"/>.
/// </summary>
public abstract class EngineException : Exception
{
    /// <summary>
    /// gRPC status code that produced this exception, or <c>null</c> for
    /// client-side conditions that did not originate from a gRPC status.
    /// </summary>
    public StatusCode? RpcStatus { get; }

    /// <summary>
    /// Initializes a new engine exception from an inner exception.
    /// </summary>
    protected EngineException(Exception? innerException)
        : base(ComputeMessage(innerException), innerException)
    {
        if (innerException is RpcException rpcEx)
            RpcStatus = rpcEx.StatusCode;
        else
            RpcStatus = null;
    }

    /// <summary>
    /// Initializes a new engine exception with an explicit message.
    /// </summary>
    protected EngineException(string message, Exception? innerException)
        : base(message, innerException)
    {
        if (innerException is RpcException rpcEx)
            RpcStatus = rpcEx.StatusCode;
        else
            RpcStatus = null;
    }

    private static string ComputeMessage(Exception? innerException)
    {
        if (innerException is RpcException rpcEx)
        {
            return !string.IsNullOrEmpty(rpcEx.Status.Detail)
                ? rpcEx.Status.Detail
                : rpcEx.Status.StatusCode.ToString();
        }

        return innerException?.Message ?? string.Empty;
    }

    internal static Exception TranslateFromRpc(RpcException rpcEx,
                                               CancellationTokenSource? timeoutSource)
    {
        if (rpcEx.Status.StatusCode == StatusCode.Cancelled)
        {
            var exceptionMessage = ComputeMessage(rpcEx);

            if (timeoutSource?.IsCancellationRequested == true)
                return new TimeoutException(exceptionMessage, rpcEx);
            else
                return new OperationCanceledException(exceptionMessage, rpcEx);
        }

        return rpcEx.Status.StatusCode switch
        {
            StatusCode.Unavailable => new EngineConnectionException(EngineConnectionError.Unavailable, rpcEx),
            StatusCode.Unimplemented => new EngineCompatibilityException(EngineCompatibilityError.VersionMismatch, rpcEx),
            StatusCode.Aborted => new EngineRuntimeException(EngineRuntimeError.EngineFault, rpcEx),
            StatusCode.Internal => new EngineRuntimeException(EngineRuntimeError.EngineFault, rpcEx),
            StatusCode.InvalidArgument => new EngineRequestException(EngineRequestError.InvalidRequest, rpcEx),
            StatusCode.NotFound => new EngineRequestException(EngineRequestError.ResourceNotFound, rpcEx),
            StatusCode.AlreadyExists => new EngineRequestException(EngineRequestError.ResourceAlreadyExists, rpcEx),
            StatusCode.ResourceExhausted => new EngineRequestException(EngineRequestError.ResourceExhausted, rpcEx),
            StatusCode.PermissionDenied => new EngineRequestException(EngineRequestError.PermissionDenied, rpcEx),
            _ => new EngineRuntimeException(EngineRuntimeError.EngineFault, rpcEx),
        };
    }
}

/// <summary>
/// Identifies a specific <see cref="EngineConnectionException"/> condition.
/// </summary>
public enum EngineConnectionError
{
    /// <summary>Unspecified connection error.</summary>
    Unknown = 0,

    /// <summary>
    /// No engine was found to connect to. Can happen when the engine is not
    /// properly installed.
    /// </summary>
    NotDiscovered,

    /// <summary>
    /// The connection to the engine could not be established, an established
    /// connection was lost, or the session expired on the engine and is no
    /// longer usable. Can happen if the active user switches and the engine
    /// drops existing sessions, or if the engine is not running or restarts.
    /// </summary>
    Unavailable
}

/// <summary>
/// Indicates that the engine cannot be reached: no engine was discovered, the
/// connection could not be established, or an established connection or session
/// was lost. See <see cref="Error"/> for the specific condition.
/// </summary>
public class EngineConnectionException : EngineException
{
    /// <summary>Specific connection condition that occurred.</summary>
    public EngineConnectionError Error { get; }

    /// <summary>Creates the exception for the given <paramref name="error"/>.</summary>
    public EngineConnectionException(EngineConnectionError error, Exception? innerException = null)
        : base(innerException)
    {
        Error = error;
    }

    /// <summary>
    /// Creates the exception for the given <paramref name="error"/> with an
    /// explicit <paramref name="message"/>.
    /// </summary>
    public EngineConnectionException(EngineConnectionError error, string message, Exception? innerException = null)
        : base(message, innerException)
    {
        Error = error;
    }
}

/// <summary>
/// Identifies a specific <see cref="EngineRequestException"/> condition.
/// </summary>
public enum EngineRequestError
{
    /// <summary>Unspecified request error.</summary>
    Unknown = 0,

    /// <summary>
    /// The request is ill-formed and was rejected by the engine. For example, a
    /// required field is empty, or mutually exclusive fields are set.
    /// </summary>
    InvalidRequest,

    /// <summary>
    /// The requested identifier was not found. For example, reading an unknown
    /// device ID.
    /// </summary>
    ResourceNotFound,

    /// <summary>
    /// The requested identifier already exists. For example, creating a
    /// duplicate effect ID.
    /// </summary>
    ResourceAlreadyExists,

    /// <summary>
    /// The engine rejected the operation because a limit was reached. For
    /// example, the number of license activations or the maximum number of
    /// sessions.
    /// </summary>
    ResourceExhausted,

    /// <summary>
    /// The engine rejected the operation because the client is not permitted to
    /// perform it. For example, enabling processing without an active license,
    /// or when processing is locked by another edition of the engine.
    /// </summary>
    PermissionDenied
}

/// <summary>
/// Indicates that the request reached the engine and was rejected by it, for
/// example because it was ill-formed or not permitted. See <see cref="Error"/>
/// for the specific condition.
/// </summary>
public class EngineRequestException : EngineException
{
    /// <summary>Specific request condition that occurred.</summary>
    public EngineRequestError Error { get; }

    /// <summary>Creates the exception for the given <paramref name="error"/>.</summary>
    public EngineRequestException(EngineRequestError error, Exception? innerException = null)
        : base(innerException)
    {
        Error = error;
    }

    /// <summary>
    /// Creates the exception for the given <paramref name="error"/> with an
    /// explicit <paramref name="message"/>.
    /// </summary>
    public EngineRequestException(EngineRequestError error, string message, Exception? innerException = null)
        : base(message, innerException)
    {
        Error = error;
    }
}

/// <summary>
/// Identifies a specific <see cref="EngineCompatibilityException"/> condition.
/// </summary>
public enum EngineCompatibilityError
{
    /// <summary>Unspecified compatibility error.</summary>
    Unknown = 0,

    /// <summary>
    /// The engine version is incompatible with the client. Can happen when
    /// using an older engine with a newer client.
    /// </summary>
    VersionMismatch,

    /// <summary>
    /// The engine returned a successful response that is semantically invalid
    /// or incomplete, implying a client/engine protocol or version mismatch.
    /// For example, an empty session token or a missing renewal interval.
    /// </summary>
    UnexpectedResponse
}

/// <summary>
/// Indicates that the client and engine versions are not compatible with each
/// other. See <see cref="Error"/> for the specific condition.
/// </summary>
public class EngineCompatibilityException : EngineException
{
    /// <summary>Specific compatibility condition that occurred.</summary>
    public EngineCompatibilityError Error { get; }

    /// <summary>Creates the exception for the given <paramref name="error"/>.</summary>
    public EngineCompatibilityException(EngineCompatibilityError error, Exception? innerException = null)
        : base(innerException)
    {
        Error = error;
    }

    /// <summary>
    /// Creates the exception for the given <paramref name="error"/> with an
    /// explicit <paramref name="message"/>.
    /// </summary>
    public EngineCompatibilityException(EngineCompatibilityError error, string message, Exception? innerException = null)
        : base(message, innerException)
    {
        Error = error;
    }
}

/// <summary>
/// Identifies a specific <see cref="EngineRuntimeException"/> condition.
/// </summary>
public enum EngineRuntimeError
{
    /// <summary>Unspecified runtime error.</summary>
    Unknown = 0,

    /// <summary>
    /// Temporary engine failure. The client is recommended to re-create the
    /// session and retry. Also used as a fallback for unmapped engine statuses.
    /// </summary>
    EngineFault
}

/// <summary>
/// Indicates that the engine failed while handling the request, as opposed to
/// rejecting it. The client is typically recommended to retry. See
/// <see cref="Error"/> for the specific condition.
/// </summary>
public class EngineRuntimeException : EngineException
{
    /// <summary>Specific runtime condition that occurred.</summary>
    public EngineRuntimeError Error { get; }

    /// <summary>Creates the exception for the given <paramref name="error"/>.</summary>
    public EngineRuntimeException(EngineRuntimeError error, Exception? innerException = null)
        : base(innerException)
    {
        Error = error;
    }

    /// <summary>
    /// Creates the exception for the given <paramref name="error"/> with an
    /// explicit <paramref name="message"/>.
    /// </summary>
    public EngineRuntimeException(EngineRuntimeError error, string message, Exception? innerException = null)
        : base(message, innerException)
    {
        Error = error;
    }
}
