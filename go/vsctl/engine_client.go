// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"runtime"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"

	"vivesound.com/sdk/go/internal/vsrpc"
	"vivesound.com/sdk/go/vsapi"
)

const (
	streamBufferSize = 1024
)

// EngineClient is a client for ViveEngine Control API.
//
// It wraps a gRPC connection and an engine session, and exposes each engine RPC
// as a Go method. On top of gRPC, it adds:
//
//   - Session management (opens a session on connect, closes it on disconnect, and
//     performs periodic renewal in background to keep the session alive).
//
//   - Idiomatic API (RPC methods, DTO structs, contexts, timeouts, channels).
//
//   - Modern error handling (with error chains and error categories via [errors.As]).
//
// # Usage
//
// Construct and connect the client in one call:
//
//	cl, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{})
//
// Do the same, but manually step by step:
//
//	// Discover the RPC address of installed ViveEngine
//	meta, err := vsctl.DefaultEngine()
//
//	// Create a gRPC connection
//	conn, err := grpc.NewClient(
//		meta.RpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
//
//	// Create a client (not connected yet)
//	cl, err := vsctl.NewEngineClient(context.Background(), vsctl.EngineConfig{})
//
//	// Connect client to the engine
//	err = cl.Connect(context.Background())
//
// Call an RPC method:
//
//	mode, err := cl.GetRunMode(context.Background())
//
//	fmt.Println(mode.InputProcessing.Enabled)
//	fmt.Println(mode.OutputProcessing.Enabled)
//
// Close the connection:
//
//	err := cl.Close()
//
// # Auto-connect
//
// If you call RPC method on a not-yet-connected client (constructed by [NewEngineClient]),
// the very first RPC call will automatically connect.
//
// This behavior matches underlying gRPC connection, which auto-connects as well, but at
// the transport level.
//
// # Thread-safety
//
// EngineClient is fully thread-safe. Concurrent [EngineClient.Connect] and
// [EngineClient.Close] calls are internally serialized, but RPC method calls
// normally don't block each other.
//
// [EngineClient.Close] call interrupt any other pending calls, including
// [EngineClient.Connect].
//
// # Cancellation
//
// Each RPC call has three client-side cancellation paths:
//   - [ErrRequestCanceled]: per-call context was cancelled (passed to each method)
//   - [ErrRequestTimeout]: per-request timeout expires (configured via [EngineConfig])
//   - [ErrClientClosed]: [EngineClient.Close] was called (concurrently or earlier)
//
// # Errors
//
// EngineClient returns chained errors. Usually chain includes single [Error]
// which you can detect via [errors.As]. It is possible to distinguish more granular
// error categories and error codes; see [Error].
type EngineClient struct {
	conf EngineConfig

	rpcConn              *grpc.ClientConn
	rpcClient            vsrpc.VsEngineClient
	rpcSessToken         string
	rpcSessRenewInterval time.Duration

	clientCtx    context.Context
	clientCancel context.CancelCauseFunc

	wg          sync.WaitGroup
	connectLock chan struct{}

	closeMu  sync.Mutex
	closeErr error
	closed   bool
}

// ConnectEngine creates an [EngineClient] and connects it in one step.
//
// It performs the following steps:
//   - validate and default config;
//   - if config.Address is empty, discover the default installed engine via
//     [DefaultEngine];
//   - construct the gRPC connection;
//   - construct the client via [NewEngineClient];
//   - connect the client via [EngineClient.Connect] (establish gRPC connection,
//     open the engine session, and start the background keepalive).
//
// The caller owns the returned client and must call [EngineClient.Close] to
// release its resources.
func ConnectEngine(
	connectCtx context.Context, config EngineConfig,
) (cl *EngineClient, err error) {
	userAddress := config.Address != ""
	if config.Address == "" {
		meta, err := DefaultEngine()
		if err != nil {
			return nil, err
		}
		config.Address = meta.RpcAddress
	}

	rpcConn, err := grpc.NewClient(config.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		var urlErr *url.Error
		if userAddress && errors.As(err, &urlErr) {
			return nil, fmt.Errorf("%w: can't resolve address: %w", ErrClientConfigInvalid, err)
		}
		return nil, fmt.Errorf("%w: can't resolve address: %w", ErrEngineNotDiscovered, err)
	}

	cl, err = NewEngineClient(rpcConn, config)
	if err != nil {
		_ = rpcConn.Close()
		return nil, err
	}

	if err := cl.Connect(connectCtx); err != nil {
		_ = cl.Close()
		return nil, err
	}

	return cl, nil
}

// NewEngineClient wraps an existing gRPC connection into an [EngineClient]
// without connecting.
//
// No network requests are made: the connection is not established and no
// session is opened until [EngineClient.Connect] is called or the first RPC
// auto-connects.
//
// The client takes ownership of rpcConn, so [EngineClient.Close] closes it.
//
// The caller owns the returned client and must call [EngineClient.Close] to
// release its resources.
func NewEngineClient(rpcConn *grpc.ClientConn, config EngineConfig) (*EngineClient, error) {
	if err := config.setDefaults(); err != nil {
		return nil, err
	}

	clientCtx, clientCancel := context.WithCancelCause(context.Background())

	cl := &EngineClient{
		conf:         config,
		rpcConn:      rpcConn,
		rpcClient:    vsrpc.NewVsEngineClient(rpcConn),
		clientCtx:    clientCtx,
		clientCancel: clientCancel,
	}

	cl.connectLock = make(chan struct{}, 1)
	cl.connectLock <- struct{}{}

	runtime.SetFinalizer(cl, func(cl *EngineClient) {
		_ = cl.Close()
	})

	return cl, nil
}

// Connect opens the engine session and starts the background keepalive.
//
// It performs the following steps:
//   - open the engine session, establishing the gRPC connection if it is not
//     established yet;
//   - start the background keepalive.
//
// It is safe to call concurrently and is idempotent: once a connect succeeds,
// further calls return nil immediately. Calling it explicitly is optional,
// since RPC methods auto-connect on first use.
//
// A concurrent [EngineClient.Close] aborts an in-progress connect.
func (cl *EngineClient) Connect(ctx context.Context) (err error) {
	defer cl.wrapRequestErr("Connect", ctx, &err)

	// Keep wg non-zero while Connect is in-progress.
	cl.wg.Add(1)
	defer cl.wg.Done()

	// lockConnect/unlockConnect perform synchronization.
	// Only one concurrent call wins, others will block in lockConnect until the lucky
	// one completes, or context is canceled.
	if err := cl.lockConnect(ctx); err != nil {
		if errors.Is(err, errClientAlreadyConnected) {
			return nil
		}
		return err
	}
	defer cl.unlockConnect()

	// Open ViveEngine session.
	// This will also trigger gRPC connection if it's not established yet.
	if err := cl.openSession(ctx); err != nil {
		return err
	}

	// Send periodic keep-alives.
	// Engine needs to know that we're still there.
	cl.wg.Add(1)
	go func() {
		defer cl.wg.Done()
		cl.keepalive()
	}()

	return nil
}

func (cl *EngineClient) lockConnect(connectCtx context.Context) error {
	select {
	case _, locked := <-cl.connectLock:
		if err := context.Cause(cl.clientCtx); err != nil {
			return err
		}
		if !locked {
			// `connectLock` was closed by unlockConnect(), which indicates success.
			return errClientAlreadyConnected
		}
		return nil

	case <-cl.clientCtx.Done():
		return context.Cause(cl.clientCtx)

	case <-connectCtx.Done():
		return context.Cause(connectCtx)
	}
}

func (cl *EngineClient) unlockConnect() {
	if cl.hasSession() {
		// Session opened successfully.
		// Close `connectLock` chan to indicate successful connect.
		// All current and future calls to lockConnect() will unblock immediately.
		close(cl.connectLock)
	} else {
		// Failed to open session.
		// Release lock, probably the user will try again later.
		cl.connectLock <- struct{}{}
	}
}

// Close shuts down the client and releases all resources.
//
// It performs the following steps:
//   - cancel pending and future calls, which then fail with [ErrClientClosed];
//   - wait for in-flight calls to finish;
//   - stop the keepalive;
//   - close the engine session;
//   - close the underlying gRPC connection.
//
// Close is idempotent: subsequent calls return the same error.
func (cl *EngineClient) Close() (err error) {
	defer cl.wrapRequestErr("Close", nil, &err)

	// Cancel all ongoing and future connects, requests, and keepalives.
	cl.clientCancel(ErrClientClosed)

	// Wait until all connects and requests called before this point are completed.
	// Those which are called after this point will guaranteedly see that cl.clientCtx
	// is canceled and will return immediately.
	cl.wg.Wait()

	cl.closeMu.Lock()
	defer cl.closeMu.Unlock()

	if cl.closed {
		// Subsequent Close() calls return same error.
		return cl.closeErr
	}
	cl.closed = true

	runtime.SetFinalizer(cl, nil)

	var errs []error

	if cl.hasSession() {
		if sessErr := cl.closeSession(); sessErr != nil {
			errs = append(errs, fmt.Errorf("failed to close session: %w", sessErr))
		}
	}

	if connErr := cl.rpcConn.Close(); connErr != nil {
		errs = append(errs, fmt.Errorf("failed to close connection: %w", connErr))
	}

	if len(errs) > 0 {
		cl.closeErr = errors.Join(errs...)
	}
	return cl.closeErr
}

// Context returns the client's internal context. It can be used to monitor
// when the client is closed: the context is cancelled on Close.
func (cl *EngineClient) Context() context.Context {
	return cl.clientCtx
}

// Conn returns the underlying gRPC connection. It is owned by the client; do
// not close it directly, use Close instead.
func (cl *EngineClient) Conn() *grpc.ClientConn {
	return cl.rpcConn
}

func (cl *EngineClient) openSession(ctx context.Context) error {
	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.ConnectTimeout)
	defer reqCancel()

	// If this is not the first attempt, wait until gRPC is ready to try again.
	// If we don't wait, and gRPC is in one of the "intermediate" states, it
	// will fail requests instantly until it enters another state.
	for {
		state := cl.rpcConn.GetState()
		if state == connectivity.Connecting || state == connectivity.TransientFailure {
			if state == connectivity.TransientFailure {
				// If gRPC is in failure state, force it to try again right now.
				cl.rpcConn.ResetConnectBackoff()
			}
			if !cl.rpcConn.WaitForStateChange(reqCtx, state) {
				if ctxErr := context.Cause(reqCtx); ctxErr != nil {
					return ctxErr
				} else {
					return ErrRequestCanceled
				}
			}
		} else {
			break
		}
	}

	openMode := vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER
	if cl.conf.ConnectMode == ConnectFailFast {
		openMode = vsrpc.VsOpenMode_VS_OPEN_MODE_FAIL_FAST
	}

	resp, err := cl.rpcClient.OpenSession(reqCtx, &vsrpc.VsOpenSessionRequest{
		OpenMode: openMode,
		UserName: cl.conf.UserName,
	})
	if err != nil {
		return fmt.Errorf("failed to open session: %w", err)
	}

	sessToken := resp.GetSessionToken()
	if sessToken == "" {
		return fmt.Errorf(
			"failed to open session: server didn't return a token: %w",
			ErrEngineUnexpectedResponse)
	}

	if resp.GetRenewalInterval() == nil {
		return fmt.Errorf(
			"failed to open session: server did not return renewal_interval: %w",
			ErrEngineUnexpectedResponse)
	}

	renewInterval := resp.GetRenewalInterval().AsDuration()
	if renewInterval <= 0 {
		return fmt.Errorf(
			"failed to open session: server returned non-positive renewal_interval: %w",
			ErrEngineUnexpectedResponse)
	}

	cl.rpcSessToken = sessToken
	cl.rpcSessRenewInterval = renewInterval

	return nil
}

func (cl *EngineClient) closeSession() error {
	reqCtx, reqCancel := context.WithTimeoutCause(
		context.Background(), cl.conf.CloseTimeout, ErrRequestTimeout)
	defer reqCancel()

	_, err := cl.rpcClient.CloseSession(reqCtx, &vsrpc.VsCloseSessionRequest{
		SessionToken: cl.rpcSessToken,
	})
	if err != nil {
		return fmt.Errorf("failed to close session cleanly: %w", err)
	}

	return nil
}

func (cl *EngineClient) hasSession() bool {
	return cl.rpcSessToken != ""
}

// GetLicense queries the current license state.
//
// Returns the current LicenseState without changing it. The state reports the
// activation type and, when a license is active, either full or trial
// activation details.
func (cl *EngineClient) GetLicense(
	ctx context.Context) (result *vsapi.LicenseState, err error) {
	defer cl.wrapRequestErr("GetLicense", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.GetLicense(reqCtx, &vsrpc.VsGetLicenseRequest{
		SessionToken: cl.rpcSessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get license state: %w", err)
	}

	return pbToLicenseState(resp), nil
}

// ActivateTrial activates a time-limited trial license and returns the
// resulting LicenseState. A trial requires no credentials and expires after a
// fixed period.
//
// The call contacts the licensing service and may take noticeably longer than
// other requests. It fails if the edition does not permit a trial or if the
// service rejects the activation.
func (cl *EngineClient) ActivateTrial(
	ctx context.Context) (result *vsapi.LicenseState, err error) {
	defer cl.wrapRequestErr("ActivateTrial", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ActivateLicense(reqCtx, &vsrpc.VsActivateLicenseRequest{
		SessionToken:   cl.rpcSessToken,
		ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_TRIAL,
		Authentication: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to activate trial: %w", err)
	}

	return pbToLicenseState(resp), nil
}

// ActivateWithKey activates a full license using the given license key and
// returns the resulting LicenseState. The activation is granted to this
// computer and counts against the license's available activations.
//
// The call contacts the licensing service and may take noticeably longer than
// other requests. It fails if the edition does not permit key activation or if
// the service rejects the activation.
func (cl *EngineClient) ActivateWithKey(
	ctx context.Context, key string) (result *vsapi.LicenseState, err error) {
	defer cl.wrapRequestErr("ActivateWithKey", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ActivateLicense(reqCtx, &vsrpc.VsActivateLicenseRequest{
		SessionToken:   cl.rpcSessToken,
		ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
		Authentication: &vsrpc.VsActivateLicenseRequest_LicenseKey{LicenseKey: key},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to activate with key: %w", err)
	}

	return pbToLicenseState(resp), nil
}

// ActivateWithCreds activates a full license using user account credentials
// (email and password) and returns the resulting LicenseState. The activation
// is granted to this computer and counts against the license's available
// activations.
//
// The call contacts the licensing service and may take noticeably longer than
// other requests. It fails if the edition does not permit credentials
// activation or if the service rejects the activation.
func (cl *EngineClient) ActivateWithCreds(
	ctx context.Context, email, password string) (result *vsapi.LicenseState, err error) {
	defer cl.wrapRequestErr("ActivateWithCreds", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ActivateLicense(reqCtx, &vsrpc.VsActivateLicenseRequest{
		SessionToken:   cl.rpcSessToken,
		ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_CREDS,
		Authentication: &vsrpc.VsActivateLicenseRequest_Credentials{
			Credentials: &vsrpc.VsCredentials{
				Email:    email,
				Password: password,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to activate with credentials: %w", err)
	}

	return pbToLicenseState(resp), nil
}

// DeactivateLicense releases the current activation and returns the updated
// LicenseState. This frees the activation so it can be used on another
// computer. Once deactivated, the engine stops audio processing until a
// license is activated again.
func (cl *EngineClient) DeactivateLicense(
	ctx context.Context) (result *vsapi.LicenseState, err error) {
	defer cl.wrapRequestErr("DeactivateLicense", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.DeactivateLicense(reqCtx, &vsrpc.VsDeactivateLicenseRequest{
		SessionToken: cl.rpcSessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to deactivate license: %w", err)
	}

	return pbToLicenseState(resp), nil
}

// ListPlugins lists loaded plugins.
//
// Returns one Plugin per plugin currently loaded in the engine. This lists
// loaded plugin binaries, not the instances created from them for use as
// effects.
func (cl *EngineClient) ListPlugins(ctx context.Context) (result []vsapi.Plugin, err error) {
	defer cl.wrapRequestErr("ListPlugins", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ListPlugins(reqCtx, &vsrpc.VsListPluginsRequest{
		SessionToken: cl.rpcSessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list plugins: %w", err)
	}

	plugins := make([]vsapi.Plugin, 0, len(resp.GetPlugins()))
	for _, plugin := range resp.GetPlugins() {
		plugins = append(plugins, pbToPlugin(plugin))
	}

	return plugins, nil
}

// LoadPlugin loads the plugin binary at location, treating it as the given
// pluginType, and returns the resulting Plugin with its assigned UID. The UID
// can then be used to create instances of the plugin as PluginEffect effects
// and to address the plugin in messaging calls.
//
// Loading is persistent: the plugin is remembered and loaded again
// automatically after a restart. The call is idempotent; loading a plugin that
// is already loaded returns its existing UID without loading it twice. The UID
// is stable across unload and reload of the same plugin.
func (cl *EngineClient) LoadPlugin(
	ctx context.Context, pluginType vsapi.PluginType, location string,
) (result *vsapi.Plugin, err error) {
	defer cl.wrapRequestErr("LoadPlugin", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	var pbType vsrpc.VsPluginType
	switch pluginType {
	case vsapi.PluginTypeUnspecified:
		pbType = vsrpc.VsPluginType_VS_PLUGIN_UNSPECIFIED
	case vsapi.PluginTypeNative:
		pbType = vsrpc.VsPluginType_VS_PLUGIN_NATIVE
	case vsapi.PluginTypeGolang:
		pbType = vsrpc.VsPluginType_VS_PLUGIN_GOLANG
	default:
		pbType = vsrpc.VsPluginType_VS_PLUGIN_UNSPECIFIED
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.LoadPlugin(reqCtx, &vsrpc.VsLoadPluginRequest{
		SessionToken: cl.rpcSessToken,
		Type:         pbType,
		Location:     location,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load plugin: %w", err)
	}

	plugin := pbToPlugin(resp)
	return &plugin, nil
}

// UnloadPlugin unloads the plugin identified by pluginUID and removes it from
// the persistent set, so it is no longer loaded after a restart. All instances
// created from the plugin are destroyed and their effects are removed from the
// flows that contained them.
func (cl *EngineClient) UnloadPlugin(ctx context.Context, pluginUID string) (err error) {
	defer cl.wrapRequestErr("UnloadPlugin", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	_, err = cl.rpcClient.UnloadPlugin(reqCtx, &vsrpc.VsUnloadPluginRequest{
		SessionToken: cl.rpcSessToken,
		PluginUid:    pluginUID,
	})
	if err != nil {
		return fmt.Errorf("failed to unload plugin: %w", err)
	}

	return nil
}

// SendMessage delivers messagePayload to the single plugin instance selected
// by targetEffect. The payload is an opaque protobuf message understood by the
// plugin. The message is delivered asynchronously; the call returns once the
// message is accepted, not once the plugin has processed it.
func (cl *EngineClient) SendMessage(
	ctx context.Context, targetEffect vsapi.EffectSelector, messagePayload *anypb.Any,
) (err error) {
	defer cl.wrapRequestErr("SendMessage", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	_, err = cl.rpcClient.SendMessage(reqCtx, &vsrpc.VsSendMessageRequest{
		SessionToken:   cl.rpcSessToken,
		TargetEffect:   effectSelectorToPb(targetEffect),
		MessagePayload: messagePayload,
	})
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// BroadcastMessage delivers messagePayload to every instance created from the
// plugin identified by targetPluginUID. Aside from selecting all instances of
// a plugin rather than one instance, it behaves like SendMessage.
func (cl *EngineClient) BroadcastMessage(
	ctx context.Context, targetPluginUID string, messagePayload *anypb.Any,
) (err error) {
	defer cl.wrapRequestErr("BroadcastMessage", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	_, err = cl.rpcClient.BroadcastMessage(reqCtx, &vsrpc.VsBroadcastMessageRequest{
		SessionToken:    cl.rpcSessToken,
		TargetPluginUid: targetPluginUID,
		MessagePayload:  messagePayload,
	})
	if err != nil {
		return fmt.Errorf("failed to broadcast message: %w", err)
	}

	return nil
}

// ReceiveMessages subscribes to messages produced by the plugin selected by
// sourcePluginUID, optionally narrowed to the instances listed in
// sourceEffects, and opens a stream of them. If sourceEffects is empty,
// messages from all instances of the plugin are received.
//
// Messages are delivered on the returned channel until the stream ends, the
// session ends, or ctx is cancelled. Any error is reported on the returned
// error channel. Once the subscription is established, every matching message
// is guaranteed to be delivered, including messages from effects created
// afterwards.
//
// This call aggregates the underlying subscribe, receive, and unsubscribe
// requests. By the time it returns, the subscription is either established or
// has failed. On success the returned channels are open and every message
// produced after the return is guaranteed to be delivered; on failure the
// error channel already holds the error and both channels are already closed.
//
// If the stream later fails, the error is sent on the error channel and both
// channels are closed, so the caller must select on both channels. Cancelling
// ctx unsubscribes and closes both channels, reporting the cancellation as
// ErrRequestCanceled on the error channel.
func (cl *EngineClient) ReceiveMessages(
	ctx context.Context, sourcePluginUID string, sourceEffects []vsapi.EffectSelector,
) (<-chan vsapi.PluginMessage, <-chan error) {
	msgChan := make(chan vsapi.PluginMessage, streamBufferSize)
	errChan := make(chan error, 1)

	chansClose := func(err error) {
		if err != nil {
			cl.wrapRequestErr("ReceiveMessages", ctx, &err)
			errChan <- err
		}
		close(msgChan)
		close(errChan)
	}

	if err := cl.Connect(ctx); err != nil {
		chansClose(err)
		return msgChan, errChan
	}

	pbEffects := make([]*vsrpc.VsEffectSelector, 0, len(sourceEffects))
	for i := range sourceEffects {
		pbEffects = append(pbEffects, effectSelectorToPb(sourceEffects[i]))
	}

	subCtx, subCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	sub, err := cl.rpcClient.SubscribeMessages(subCtx, &vsrpc.VsSubscribeMessagesRequest{
		SessionToken:    cl.rpcSessToken,
		SourcePluginUid: sourcePluginUID,
		SourceEffects:   pbEffects,
	})
	subCancel()
	if err != nil {
		chansClose(fmt.Errorf("failed to subscribe to messages: %w", err))
		return msgChan, errChan
	}

	unsubscribe := func() {
		reqCtx, reqCancel := cl.requestContext(context.Background(), cl.conf.RequestTimeout)
		defer reqCancel()

		_, _ = cl.rpcClient.UnsubscribeMessages(reqCtx, &vsrpc.VsUnsubscribeMessagesRequest{
			SessionToken:      cl.rpcSessToken,
			SubscriptionToken: sub.GetSubscriptionToken(),
		})
	}

	streamCtx, streamCancel := cl.requestContext(ctx, -1)

	stream, err := cl.rpcClient.ReceiveMessages(streamCtx, &vsrpc.VsReceiveMessagesRequest{
		SessionToken:      cl.rpcSessToken,
		SubscriptionToken: sub.GetSubscriptionToken(),
	})
	if err != nil {
		streamCancel()
		unsubscribe()
		chansClose(fmt.Errorf("failed to open messages stream: %w", err))
		return msgChan, errChan
	}

	go func() {
		defer streamCancel()

		for {
			message, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				unsubscribe()
				chansClose(nil)
				return
			}
			if err != nil {
				unsubscribe()
				chansClose(fmt.Errorf("failed to read messages stream: %w", err))
				return
			}

			select {
			case msgChan <- pbToPluginMessage(message):
				continue

			case <-streamCtx.Done():
				unsubscribe()
				chansClose(context.Cause(streamCtx))
				return
			}
		}
	}()

	return msgChan, errChan
}

// GetRunMode retrieves the current run mode.
//
// Returns a RunMode indicating whether input and output processing are
// currently enabled or disabled.
func (cl *EngineClient) GetRunMode(ctx context.Context) (result *vsapi.RunMode, err error) {
	defer cl.wrapRequestErr("GetRunMode", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.GetRunMode(reqCtx, &vsrpc.VsGetModeRequest{
		SessionToken: cl.rpcSessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get run mode: %w", err)
	}

	return pbToRunMode(resp), nil
}

// SetRunMode enables or disables the engine for input, output, or both. Only
// the directions given as non-nil are updated; a nil input or output retains
// its current value. Returns the resulting RunMode after the change is applied.
func (cl *EngineClient) SetRunMode(
	ctx context.Context, input *vsapi.ProcessingMode, output *vsapi.ProcessingMode,
) (result *vsapi.RunMode, err error) {
	defer cl.wrapRequestErr("SetRunMode", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.SetRunMode(reqCtx, &vsrpc.VsSetModeRequest{
		SessionToken:     cl.rpcSessToken,
		InputProcessing:  processingModeToPb(input),
		OutputProcessing: processingModeToPb(output),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to set run mode: %w", err)
	}

	return pbToRunMode(resp), nil
}

// QueryFlow retrieves the configuration of a flow.
//
// Locates the flow by selector and returns its FlowConfig, with the current
// route and effect chain.
func (cl *EngineClient) QueryFlow(
	ctx context.Context, selector vsapi.FlowSelector,
) (result *vsapi.FlowConfig, err error) {
	defer cl.wrapRequestErr("QueryFlow", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.QueryFlow(reqCtx, &vsrpc.VsQueryFlowRequest{
		SessionToken: cl.rpcSessToken,
		FlowSelector: flowSelectorToPb(selector),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query flow: %w", err)
	}

	return pbToFlowConfig(resp), nil
}

// ConfigureFlow locates the flow by selector and replaces its configuration
// with config, setting its route and effect chain in one call. Returns the
// resulting FlowConfig.
//
// If the route is omitted, the default route is used. An empty effect chain
// means default processing, that is, no processing.
func (cl *EngineClient) ConfigureFlow(
	ctx context.Context, selector vsapi.FlowSelector, config vsapi.FlowConfig,
) (result *vsapi.FlowConfig, err error) {
	defer cl.wrapRequestErr("ConfigureFlow", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ConfigureFlow(reqCtx, &vsrpc.VsConfigureFlowRequest{
		SessionToken: cl.rpcSessToken,
		FlowSelector: flowSelectorToPb(selector),
		FlowConfig:   flowConfigToPb(&config),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to configure flow: %w", err)
	}

	return pbToFlowConfig(resp), nil
}

// QueryEffect retrieves a single effect from a flow.
//
// Locates the effect by selector and effectKey, and returns its EffectConfig.
// Fails if no such effect exists.
func (cl *EngineClient) QueryEffect(
	ctx context.Context, selector vsapi.FlowSelector, effectKey uint32,
) (result *vsapi.EffectConfig, err error) {
	defer cl.wrapRequestErr("QueryEffect", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.QueryEffect(reqCtx, &vsrpc.VsQueryEffectRequest{
		SessionToken: cl.rpcSessToken,
		FlowSelector: flowSelectorToPb(selector),
		EffectKey:    effectKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query effect: %w", err)
	}

	ec := pbToEffectConfig(resp)
	return &ec, nil
}

// InsertEffect locates the flow by selector and inserts effectConfig into its
// effect chain at the zero-based chainPosition, shifting later effects toward
// the end. Returns the resulting EffectConfig. Fails if chainPosition is past
// the end of the chain, or if the effect key is already in use within that
// chain.
func (cl *EngineClient) InsertEffect(
	ctx context.Context, selector vsapi.FlowSelector,
	effectConfig vsapi.EffectConfig, chainPosition uint32,
) (result *vsapi.EffectConfig, err error) {
	defer cl.wrapRequestErr("InsertEffect", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.InsertEffect(reqCtx, &vsrpc.VsInsertEffectRequest{
		SessionToken:  cl.rpcSessToken,
		FlowSelector:  flowSelectorToPb(selector),
		EffectConfig:  effectConfigToPb(&effectConfig),
		ChainPosition: chainPosition,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to insert effect: %w", err)
	}

	ec := pbToEffectConfig(resp)
	return &ec, nil
}

// ConfigureEffect reconfigures a single effect in a flow.
//
// Locates the effect by selector and the effect key of effectConfig, and
// replaces it, keeping its position. Returns the resulting EffectConfig. Fails
// if no such effect exists.
func (cl *EngineClient) ConfigureEffect(
	ctx context.Context, selector vsapi.FlowSelector, effectConfig vsapi.EffectConfig,
) (result *vsapi.EffectConfig, err error) {
	defer cl.wrapRequestErr("ConfigureEffect", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ConfigureEffect(reqCtx, &vsrpc.VsConfigureEffectRequest{
		SessionToken: cl.rpcSessToken,
		FlowSelector: flowSelectorToPb(selector),
		EffectConfig: effectConfigToPb(&effectConfig),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to configure effect: %w", err)
	}

	ec := pbToEffectConfig(resp)
	return &ec, nil
}

// DeleteEffect removes a single effect from a flow.
//
// Locates the effect by selector and effectKey, and removes it, shifting later
// effects toward the start. Fails if no such effect exists.
func (cl *EngineClient) DeleteEffect(
	ctx context.Context, selector vsapi.FlowSelector, effectKey uint32,
) (err error) {
	defer cl.wrapRequestErr("DeleteEffect", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	_, err = cl.rpcClient.DeleteEffect(reqCtx, &vsrpc.VsDeleteEffectRequest{
		SessionToken: cl.rpcSessToken,
		FlowSelector: flowSelectorToPb(selector),
		EffectKey:    effectKey,
	})
	if err != nil {
		return fmt.Errorf("failed to delete effect: %w", err)
	}

	return nil
}

// ConfigureCaptions selects the captioning provider and configures its
// credentials.
//
// Sets the provider in config and returns the resulting CaptionsConfig. The
// built-in provider needs no credentials. To use your own cloud account,
// select the Bring Your Own Cloud provider and supply the keys in the config.
func (cl *EngineClient) ConfigureCaptions(
	ctx context.Context, config vsapi.CaptionsConfig,
) (result *vsapi.CaptionsConfig, err error) {
	defer cl.wrapRequestErr("ConfigureCaptions", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ConfigureCaptions(reqCtx, &vsrpc.VsConfigureCaptionsRequest{
		SessionToken: cl.rpcSessToken,
		Config:       captionsConfigToPb(&config),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to configure captions: %w", err)
	}

	return pbToCaptionsConfig(resp), nil
}

// ReceiveCaptions subscribes to captions and opens a stream of them. The
// subscription covers every flow in the session that has captioning enabled.
//
// Captions are delivered on the returned channel until the stream ends, the
// session ends, or ctx is cancelled. Any error is reported on the returned
// error channel. The DeviceUID of each Caption identifies the audio stream it
// came from.
//
// Captions include both partial and final messages, distinguished by
// IsPartial. While a phrase is being spoken, several partial messages refine
// the text, followed by one final message when the phrase is complete.
//
// The Timecode is the position of the caption within the audio stream,
// measured from the moment captioning started on that flow.
//
// Some fields depend on the provider. In particular, speaker identification
// (Speaker) is only populated by providers that support it, and is otherwise
// left empty.
//
// This call aggregates the underlying subscribe, receive, and unsubscribe
// requests. By the time it returns, the subscription is either established or
// has failed. On success the returned channels are open and every caption
// produced after the return is guaranteed to be delivered; on failure the
// error channel already holds the error and both channels are already closed.
//
// If the stream later fails, the error is sent on the error channel and both
// channels are closed, so the caller must select on both channels. Cancelling
// ctx unsubscribes and closes both channels, reporting the cancellation as
// ErrRequestCanceled on the error channel.
func (cl *EngineClient) ReceiveCaptions(
	ctx context.Context) (<-chan vsapi.Caption, <-chan error) {
	msgChan := make(chan vsapi.Caption, streamBufferSize)
	errChan := make(chan error, 1)

	chansClose := func(err error) {
		if err != nil {
			cl.wrapRequestErr("ReceiveCaptions", ctx, &err)
			errChan <- err
		}
		close(msgChan)
		close(errChan)
	}

	if err := cl.Connect(ctx); err != nil {
		chansClose(err)
		return msgChan, errChan
	}

	subCtx, subCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	sub, err := cl.rpcClient.SubscribeCaptions(subCtx, &vsrpc.VsSubscribeCaptionsRequest{
		SessionToken: cl.rpcSessToken,
	})
	subCancel()
	if err != nil {
		chansClose(fmt.Errorf("failed to subscribe to captions: %w", err))
		return msgChan, errChan
	}

	unsubscribe := func() {
		reqCtx, reqCancel := cl.requestContext(context.Background(), cl.conf.RequestTimeout)
		defer reqCancel()

		_, _ = cl.rpcClient.UnsubscribeCaptions(reqCtx, &vsrpc.VsUnsubscribeCaptionsRequest{
			SessionToken:      cl.rpcSessToken,
			SubscriptionToken: sub.GetSubscriptionToken(),
		})
	}

	streamCtx, streamCancel := cl.requestContext(ctx, -1)

	stream, err := cl.rpcClient.ReceiveCaptions(streamCtx, &vsrpc.VsReceiveCaptionsRequest{
		SessionToken:      cl.rpcSessToken,
		SubscriptionToken: sub.GetSubscriptionToken(),
	})
	if err != nil {
		streamCancel()
		unsubscribe()
		chansClose(fmt.Errorf("failed to open captions stream: %w", err))
		return msgChan, errChan
	}

	go func() {
		defer streamCancel()

		for {
			caption, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				unsubscribe()
				chansClose(nil)
				return
			}
			if err != nil {
				unsubscribe()
				chansClose(fmt.Errorf("failed to read captions stream: %w", err))
				return
			}

			select {
			case msgChan <- pbToCaption(caption):
				continue

			case <-streamCtx.Done():
				unsubscribe()
				chansClose(context.Cause(streamCtx))
				return
			}
		}
	}()

	return msgChan, errChan
}

// ListDevices lists the available audio devices.
//
// Returns the current input and output devices, each described by a Device.
// Exactly one input device and one output device are marked with
// DeviceFeatureDefault, indicating the current system default for that
// direction.
func (cl *EngineClient) ListDevices(ctx context.Context) (result []vsapi.Device, err error) {
	defer cl.wrapRequestErr("ListDevices", ctx, &err)

	if err := cl.Connect(ctx); err != nil {
		return nil, err
	}

	reqCtx, reqCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	defer reqCancel()

	resp, err := cl.rpcClient.ListDevices(reqCtx, &vsrpc.VsListDevicesRequest{
		SessionToken: cl.rpcSessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list devices: %w", err)
	}

	return pbToDeviceList(resp), nil
}

// ReceiveEvents subscribes to engine events and opens a stream of them.
//
// Events are delivered on the returned channel until the stream ends, the
// session ends, or ctx is cancelled. Any error is reported on the returned
// error channel. Each Event reports a single change through its Code; the
// application then reads the new state through the relevant call.
//
// This call aggregates the underlying subscribe, receive, and unsubscribe
// requests. By the time it returns, the subscription is either established or
// has failed. On success the returned channels are open and every event
// produced after the return is guaranteed to be delivered; on failure the
// error channel already holds the error and both channels are already closed.
//
// If the stream later fails, the error is sent on the error channel and both
// channels are closed, so the caller must select on both channels. Cancelling
// ctx unsubscribes and closes both channels, reporting the cancellation as
// ErrRequestCanceled on the error channel.
func (cl *EngineClient) ReceiveEvents(ctx context.Context) (<-chan vsapi.Event, <-chan error) {
	msgChan := make(chan vsapi.Event, streamBufferSize)
	errChan := make(chan error, 1)

	chansClose := func(err error) {
		if err != nil {
			cl.wrapRequestErr("ReceiveEvents", ctx, &err)
			errChan <- err
		}
		close(msgChan)
		close(errChan)
	}

	if err := cl.Connect(ctx); err != nil {
		chansClose(err)
		return msgChan, errChan
	}

	subCtx, subCancel := cl.requestContext(ctx, cl.conf.RequestTimeout)
	sub, err := cl.rpcClient.SubscribeEvents(subCtx, &vsrpc.VsSubscribeEventsRequest{
		SessionToken: cl.rpcSessToken,
	})
	subCancel()
	if err != nil {
		chansClose(fmt.Errorf("failed to subscribe to events: %w", err))
		return msgChan, errChan
	}

	unsubscribe := func() {
		reqCtx, reqCancel := cl.requestContext(context.Background(), cl.conf.RequestTimeout)
		defer reqCancel()

		_, _ = cl.rpcClient.UnsubscribeEvents(reqCtx, &vsrpc.VsUnsubscribeEventsRequest{
			SessionToken:      cl.rpcSessToken,
			SubscriptionToken: sub.GetSubscriptionToken(),
		})
	}

	streamCtx, streamCancel := cl.requestContext(ctx, -1)

	stream, err := cl.rpcClient.ReceiveEvents(streamCtx, &vsrpc.VsReceiveEventsRequest{
		SessionToken:      cl.rpcSessToken,
		SubscriptionToken: sub.GetSubscriptionToken(),
	})
	if err != nil {
		streamCancel()
		unsubscribe()
		chansClose(fmt.Errorf("failed to open events stream: %w", err))
		return msgChan, errChan
	}

	go func() {
		defer streamCancel()

		for {
			event, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				unsubscribe()
				chansClose(nil)
				return
			}
			if err != nil {
				unsubscribe()
				chansClose(fmt.Errorf("failed to read events stream: %w", err))
				return
			}

			select {
			case msgChan <- pbToEvent(event):
				continue

			case <-streamCtx.Done():
				unsubscribe()
				chansClose(context.Cause(streamCtx))
				return
			}
		}
	}()

	return msgChan, errChan
}

func (cl *EngineClient) keepalive() {
	ticker := time.NewTicker(cl.rpcSessRenewInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			reqCtx, reqCancel := cl.requestContext(
				context.Background(), cl.conf.RequestTimeout)

			_, err := cl.rpcClient.RenewSession(reqCtx, &vsrpc.VsRenewSessionRequest{
				SessionToken: cl.rpcSessToken,
			})

			reqCancel() // Release resources

			if err != nil {
				cl.clientCancel(ErrEngineUnavailable)
				return
			}

		case <-cl.clientCtx.Done():
			return
		}
	}
}

// Returns context that is automatically canceled when any of these happens:
//   - `callCtx` is canceled (per-call context provided by user)
//   - `cl.clientCtx` is canceled (client-wide context canceled by Close)
//   - `timeout` expires (if non-negative)
//
// Returned context is a child of `callCtx`. In addition, it is attached to `cl.clientCtx`
// using `AfterFunc` mechanism. Returned CancelFunc detaches context from `cl.clientCtx`
// and cancels context itself.
func (cl *EngineClient) requestContext(callCtx context.Context, timeout time.Duration) (
	context.Context, context.CancelFunc,
) {
	var reqCtx context.Context
	var reqCancelCause context.CancelCauseFunc

	if timeout < 0 {
		reqCtx, reqCancelCause = context.WithCancelCause(callCtx)
	} else {
		//nolint timeoutCtx is canceled via reqCtx
		timeoutCtx, _ := context.WithTimeoutCause(callCtx, timeout, ErrRequestTimeout)
		reqCtx, reqCancelCause = context.WithCancelCause(timeoutCtx)
	}

	if cl.clientCtx.Err() != nil {
		// If `cl.clientCtx` is already canceled before this call, ensure to
		// return canceled context.
		reqCancelCause(ErrClientClosed)
		return reqCtx, func() {}
	}

	// Register `cl.clientCtx` hook to propagate cancelation.
	unregisterFn := context.AfterFunc(cl.clientCtx, func() {
		reqCancelCause(ErrClientClosed)
	})

	cancelFn := func() {
		_ = unregisterFn() // Unregister `cl.clientCtx` hook.
		reqCancelCause(ErrRequestCanceled)
	}

	return reqCtx, cancelFn
}

func (cl *EngineClient) wrapRequestErr(opName string, reqCtx context.Context, reqErr *error) {
	if *reqErr == nil {
		return
	}

	var vsErr Error
	if !errors.As(*reqErr, &vsErr) {
		*reqErr = cl.deriveError(reqCtx, *reqErr)
	}

	*reqErr = fmt.Errorf("%s: %w", opName, *reqErr)
}

func (cl *EngineClient) deriveError(reqCtx context.Context, reqErr error) error {
	// Derive from gRPC status.
	switch status.Code(reqErr) { //nolint
	case codes.Unavailable:
		// Network failure or session expiration.
		return errors.Join(ErrEngineUnavailable, reqErr)

	case codes.Unimplemented:
		// Unsupported RPC.
		return errors.Join(ErrEngineVersionMismatch, reqErr)

	case codes.Aborted,
		codes.Internal:
		// Internal engine failure when serving request.
		return errors.Join(ErrEngineFault, reqErr)

	case codes.DeadlineExceeded:
		// Client-side timeout in gRPC (not real status from engine because we
		// don't use server-side deadlines).
		return errors.Join(ErrRequestTimeout, reqErr)

	case codes.Canceled:
		// Client-side cancelation in gRPC (not real status from engine).
		if clErr := context.Cause(cl.clientCtx); clErr != nil {
			// Request canceled by client-wide context.
			return errors.Join(clErr, reqErr)
		} else if reqCtx != nil {
			// Request canceled by per-request context.
			return errors.Join(ErrRequestCanceled, context.Cause(reqCtx), reqErr)
		} else {
			// Request canceled by cruel fate?
			return errors.Join(ErrRequestCanceled, reqErr)
		}

	case codes.InvalidArgument:
		// Engine didn't like request.
		return errors.Join(ErrRequestInvalid, reqErr)

	case codes.NotFound:
		// Engine didn't like request.
		return errors.Join(ErrResourceNotFound, reqErr)

	case codes.AlreadyExists:
		// Engine didn't like request.
		return errors.Join(ErrResourceAlreadyExists, reqErr)

	case codes.ResourceExhausted:
		// Limit reached on the engine side.
		return errors.Join(ErrResourceExhausted, reqErr)

	case codes.PermissionDenied:
		// Operation not permitted by the engine.
		return errors.Join(ErrPermissionDenied, reqErr)

	default:
		break
	}

	// Derive from context.Canceled.
	if errors.Is(reqErr, context.Canceled) {
		return errors.Join(ErrRequestCanceled, reqErr)
	}

	// Derive from I/O errors.
	if errors.Is(reqErr, syscall.EPIPE) {
		return errors.Join(ErrEngineUnavailable, reqErr)
	}

	// Unmapped engine status.
	return errors.Join(ErrEngineFault, reqErr)
}
