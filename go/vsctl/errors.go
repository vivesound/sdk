// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl

// Error is the umbrella interface satisfied by every error returned by the
// vsctl client. Every sentinel below satisfies Error and exactly one of the
// six error categories:
//
//   - [ConfigurationError]
//   - [ConnectionError]
//   - [CompatibilityError]
//   - [RuntimeError]
//   - [RequestError]
//   - [LifecycleError]
//
// Callers can branch at three levels:
//
//   - umbrella, to detect any vsctl error:
//
//	var vsErr vsctl.Error
//	if errors.As(err, &vsErr) { ... }
//
//   - category, to detect a class of failures:
//
//	var connErr vsctl.ConnectionError
//	if errors.As(err, &connErr) { ... }
//
//   - instance, to detect a specific error:
//
//	if errors.Is(err, vsctl.ErrEngineUnavailable) { ... }
type Error interface {
	error
	isVsError()
}

// backing struct for Error
type baseError struct {
	s string
}

func (e baseError) Error() string {
	return e.s
}

func (e baseError) isVsError() {}

// ConfigurationError indicates invalid or incomplete client configuration
// detected locally before any request is sent to the engine.
//
// Values:
//   - [ErrClientConfigInvalid]
//
// Example:
//
//	var cfgErr vsctl.ConfigurationError
//	if errors.As(err, &cfgErr) { ... }
type ConfigurationError interface {
	Error
	isVsConfigurationError()
}

// backing struct for ConfigurationError
type configurationError struct {
	baseError
}

func (e configurationError) isVsConfigurationError() {}

func newConfigurationErr(s string) error {
	return configurationError{baseError{s}}
}

// ConnectionError indicates that the engine cannot be reached: no engine was
// discovered, the connection could not be established, or an established
// connection or session was lost.
//
// Values:
//   - [ErrEngineNotDiscovered]
//   - [ErrEngineUnavailable]
//
// Example:
//
//	var connErr vsctl.ConnectionError
//	if errors.As(err, &connErr) { ... }
type ConnectionError interface {
	Error
	isVsConnectionError()
}

// backing struct for ConnectionError
type connectionError struct {
	baseError
}

func (e connectionError) isVsConnectionError() {}

func newConnectionErr(s string) error {
	return connectionError{baseError{s}}
}

// CompatibilityError indicates that the client and engine versions are not
// compatible with each other.
//
// Values:
//   - [ErrEngineVersionMismatch]
//   - [ErrEngineUnexpectedResponse]
//
// Example:
//
//	var compErr vsctl.CompatibilityError
//	if errors.As(err, &compErr) { ... }
type CompatibilityError interface {
	Error
	isVsCompatibilityError()
}

// backing struct for CompatibilityError
type compatibilityError struct {
	baseError
}

func (e compatibilityError) isVsCompatibilityError() {}

func newCompatibilityErr(s string) error {
	return compatibilityError{baseError{s}}
}

// RuntimeError indicates that the engine failed while handling the request, as
// opposed to rejecting it. The client is typically recommended to retry.
//
// Values:
//   - [ErrEngineFault]
//
// Example:
//
//	var rtErr vsctl.RuntimeError
//	if errors.As(err, &rtErr) { ... }
type RuntimeError interface {
	Error
	isVsRuntimeError()
}

// backing struct for RuntimeError
type runtimeError struct {
	baseError
}

func (e runtimeError) isVsRuntimeError() {}

func newRuntimeErr(s string) error {
	return runtimeError{baseError{s}}
}

// RequestError indicates that the request reached the engine and was rejected
// by it, for example because it was ill-formed or not permitted.
//
// Values:
//   - [ErrRequestInvalid]
//   - [ErrResourceNotFound]
//   - [ErrResourceAlreadyExists]
//   - [ErrResourceExhausted]
//   - [ErrPermissionDenied]
//
// Example:
//
//	var reqErr vsctl.RequestError
//	if errors.As(err, &reqErr) { ... }
type RequestError interface {
	Error
	isVsRequestError()
}

// backing struct for RequestError
type requestError struct {
	baseError
}

func (e requestError) isVsRequestError() {}

func newRequestErr(s string) error {
	return requestError{baseError{s}}
}

// LifecycleError indicates that the request was terminated locally before the
// engine responded (client closed, client-side timeout elapsed, or caller's
// context canceled). This is not an engine verdict.
//
// Values:
//   - [ErrClientClosed]
//   - [ErrRequestTimeout]
//   - [ErrRequestCanceled]
//
// Example:
//
//	var lifeErr vsctl.LifecycleError
//	if errors.As(err, &lifeErr) { ... }
type LifecycleError interface {
	Error
	isVsLifecycleError()
}

// backing struct for LifecycleError
type lifecycleError struct {
	baseError
}

func (e lifecycleError) isVsLifecycleError() {}

func newLifecycleErr(s string) error {
	return lifecycleError{baseError{s}}
}

var (
	// ErrClientConfigInvalid indicates invalid EngineConfig.
	// For example missing required field.
	//
	// Implements:
	//  - [Error]
	//  - [ConfigurationError]
	//
	// Corresponding gRPC statuses:
	//  - none (client-side condition)
	ErrClientConfigInvalid = newConfigurationErr("invalid client config")

	// ErrEngineNotDiscovered indicates that the client didn't find the engine to connect.
	// Can happen when trying to use the client when the engine is not properly installed.
	//
	// Implements:
	//  - [Error]
	//  - [ConnectionError]
	//
	// Corresponding gRPC statuses:
	//  - none (client-side condition)
	ErrEngineNotDiscovered = newConnectionErr("no engine discovered")

	// ErrEngineUnavailable indicates that the client either can't establish connection to
	// the engine, or lost existing connection, or client session expired on server and is
	// not usable. Can happen if active user switches and engine drops all existing session.
	// Also can happen if the engine isn't running or restarts.
	//
	// Implements:
	//  - [Error]
	//  - [ConnectionError]
	//
	// Corresponding gRPC statuses:
	//  - UNAVAILABLE
	ErrEngineUnavailable = newConnectionErr("no connection to engine")

	// ErrEngineVersionMismatch indicates attempt to use engine with incompatible version.
	// Can happen when trying to use older engine with newer client.
	//
	// Implements:
	//  - [Error]
	//  - [CompatibilityError]
	//
	// Corresponding gRPC statuses:
	//  - UNIMPLEMENTED
	ErrEngineVersionMismatch = newCompatibilityErr("incompatible engine version")

	// ErrEngineUnexpectedResponse indicates that the engine returned a successful
	// response that is semantically invalid or incomplete, implying a client/engine
	// protocol or version mismatch. For example, OpenSession returned an empty
	// session token or a missing/non-positive renewal interval.
	//
	// Implements:
	//  - [Error]
	//  - [CompatibilityError]
	//
	// Corresponding gRPC statuses:
	//  - none (client-side validation of a successful response)
	ErrEngineUnexpectedResponse = newCompatibilityErr("unexpected engine response")

	// ErrEngineFault indicates temporary engine failure.
	// The client is recommended to re-create session and retry.
	// Also used as fallback for unmapped engine statuses.
	//
	// Implements:
	//  - [Error]
	//  - [RuntimeError]
	//
	// Corresponding gRPC statuses:
	//  - ABORTED
	//  - INTERNAL
	//  - any other engine status not otherwise mapped
	ErrEngineFault = newRuntimeErr("engine fault")

	// ErrRequestInvalid indicates that request is ill-formed and rejected by engine.
	// For example, a required field is empty, or mutually exclusive fields are set.
	//
	// Implements:
	//  - [Error]
	//  - [RequestError]
	//
	// Corresponding gRPC statuses:
	//  - INVALID_ARGUMENT
	ErrRequestInvalid = newRequestErr("invalid request")

	// ErrResourceNotFound indicates that requested identifier was not found.
	// For example, client requested to read unknown device ID.
	//
	// Implements:
	//  - [Error]
	//  - [RequestError]
	//
	// Corresponding gRPC statuses:
	//  - NOT_FOUND
	ErrResourceNotFound = newRequestErr("resource not found")

	// ErrResourceAlreadyExists indicates that requested identifier already exists.
	// For example, client requested to create duplicate effect ID.
	//
	// Implements:
	//  - [Error]
	//  - [RequestError]
	//
	// Corresponding gRPC statuses:
	//  - ALREADY_EXISTS
	ErrResourceAlreadyExists = newRequestErr("resource already exists")

	// ErrResourceExhausted indicates that the engine rejected operation because some
	// limit was reached. For example, available number of license activations, or maximum
	// number of sessions.
	//
	// Implements:
	//  - [Error]
	//  - [RequestError]
	//
	// Corresponding gRPC statuses:
	//  - RESOURCE_EXHAUSTED
	ErrResourceExhausted = newRequestErr("resource exhausted")

	// ErrPermissionDenied indicates that engine rejected operation because the client is
	// not permitted to do it. For example, client tries to enable processing without
	// active license, or processing is currently locked by another edition of the engine.
	//
	// Implements:
	//  - [Error]
	//  - [RequestError]
	//
	// Corresponding gRPC statuses:
	//  - PERMISSION_DENIED
	ErrPermissionDenied = newRequestErr("permission denied")

	// ErrClientClosed indicates that operation was interrupted locally by Close().
	// Close() aborts all ongoing requests and make them return ErrClientClosed.
	// Close() itself does not return this error.
	//
	// Implements:
	//  - [Error]
	//  - [LifecycleError]
	//
	// Corresponding gRPC statuses:
	//  - none (client-side condition)
	ErrClientClosed = newLifecycleErr("client is closed")

	// errClientAlreadyConnected indicates that Connect() was called on a client that has
	// already successfully connected. It is an internal sentinel used to distinguish
	// this case from an actual error; callers of Connect() treat it as success.
	//
	// Implements:
	//  - [Error]
	//  - [LifecycleError]
	//
	// Corresponding gRPC statuses:
	//  - none (client-side condition)
	errClientAlreadyConnected = newLifecycleErr("connect already completed")

	// ErrRequestTimeout indicates that request was aborted by timeout from EngineConfig.
	// It can be ConnectTimeout, RequestTimeout, or CloseTimeout depending on the operation.
	//
	// Implements:
	//  - [Error]
	//  - [LifecycleError]
	//
	// Corresponding gRPC statuses:
	//  - DEADLINE_EXCEEDED (client-side condition)
	ErrRequestTimeout = newLifecycleErr("request timed out")

	// ErrRequestCanceled indicates that request was aborted by canceling per-request
	// context provided by user. In this case error will also contain value returned
	// by context.Cause() or context.Canceled.
	//
	// Implements:
	//  - [Error]
	//  - [LifecycleError]
	//
	// Corresponding gRPC statuses:
	//  - CANCELLED (client-side condition)
	ErrRequestCanceled = newLifecycleErr("request canceled")
)
