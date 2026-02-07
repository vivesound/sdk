// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/vsctl"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

type ConcurrencySuite struct {
	suite.Suite
}

func TestConcurrency(t *testing.T) {
	suite.Run(t, new(ConcurrencySuite))
}

// Call Connect concurrently from two goroutines.
// Only one goroutine should open a session; the other must wait for it and then
// return as a no-op.
func (s *ConcurrencySuite) TestTwoConnects() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	arrivedCh := make(chan struct{})
	unblockCh := make(chan struct{})

	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Run(func(ctx context.Context, req *vsrpc.VsOpenSessionRequest) {
			close(arrivedCh)
			select {
			case <-unblockCh:
			case <-ctx.Done():
			}
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(hugeRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	rpcConn := newGrpcConn(server.Address)
	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		UserName: "test-user",
	})
	s.Require().NoError(err)
	defer func() { _ = client.Close() }()

	connect1Done := make(chan error, 1)
	go func() {
		connect1Done <- client.Connect(context.Background())
	}()

	// Wait until first Connect is blocked inside the mock.
	<-arrivedCh

	connect2Done := make(chan error, 1)
	go func() {
		connect2Done <- client.Connect(context.Background())
	}()

	// Wait a bit - ensure second Connect is still blocked waiting for the first.
	time.Sleep(50 * time.Millisecond)
	select {
	case <-connect2Done:
		s.FailNow("second Connect returned early")
	default:
	}

	// Unblock first Connect; both goroutines should now complete successfully.
	close(unblockCh)

	s.NoError(<-connect1Done)
	s.NoError(<-connect2Done)
}

// Call two RPC methods concurrently on an un-connected client.
// Only one goroutine should trigger auto-connect; the other must wait for it.
func (s *ConcurrencySuite) TestTwoImplicitConnects() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	arrivedCh := make(chan struct{})
	unblockCh := make(chan struct{})

	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Run(func(ctx context.Context, req *vsrpc.VsOpenSessionRequest) {
			close(arrivedCh)
			select {
			case <-unblockCh:
			case <-ctx.Done():
			}
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(hugeRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	server.Engine.EXPECT().
		GetLicense(mock.Anything, &vsrpc.VsGetLicenseRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsLicenseState{
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_NONE,
			Details:        nil,
		}, nil).
		Times(2)

	rpcConn := newGrpcConn(server.Address)
	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		UserName: "test-user",
	})
	s.Require().NoError(err)
	defer func() { _ = client.Close() }()

	rpc1Done := make(chan error, 1)
	go func() {
		_, err := client.GetLicense(context.Background())
		rpc1Done <- err
	}()

	// Wait until the first RPC has triggered auto-connect and is blocked in the mock.
	<-arrivedCh

	rpc2Done := make(chan error, 1)
	go func() {
		_, err := client.GetLicense(context.Background())
		rpc2Done <- err
	}()

	// Wait a bit - ensure the second RPC is still blocked waiting for connect.
	time.Sleep(50 * time.Millisecond)
	select {
	case <-rpc2Done:
		s.FailNow("second RPC returned early")
	default:
	}

	// Unblock the connect; both RPCs should now complete successfully.
	close(unblockCh)

	s.NoError(<-rpc1Done)
	s.NoError(<-rpc2Done)
}

// Call Close while two Connects are in progress.
// Both Connects should be aborted and return ErrClientClosed.
func (s *ConcurrencySuite) TestTwoConnectsAndClose() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	arrivedCh := make(chan struct{})
	unblockCh := make(chan struct{})
	defer close(unblockCh)

	server.Engine.EXPECT().
		OpenSession(mock.Anything, mock.Anything).
		Run(func(ctx context.Context, req *vsrpc.VsOpenSessionRequest) {
			close(arrivedCh)
			select {
			case <-unblockCh:
			case <-ctx.Done():
			}
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(hugeRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Maybe()

	rpcConn := newGrpcConn(server.Address)
	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		UserName: "test-user",
	})
	s.Require().NoError(err)

	// Start connect1 first so that it acquires the lock and blocks in OpenSession.
	connect1Done := make(chan error, 1)
	go func() {
		connect1Done <- client.Connect(context.Background())
	}()
	<-arrivedCh // connect1 is now blocked in OpenSession

	// Start connect2 - it will block in lockConnect waiting for connect1 to release the lock.
	connect2Done := make(chan error, 1)
	go func() {
		connect2Done <- client.Connect(context.Background())
	}()

	// Wait a bit to ensure both connects are blocked.
	time.Sleep(50 * time.Millisecond)
	select {
	case <-connect1Done:
		s.FailNow("connect1 returned early")
	default:
	}
	select {
	case <-connect2Done:
		s.FailNow("connect2 returned early")
	default:
	}

	// Close the client; this should abort both connects.
	_ = client.Close()

	err = <-connect1Done
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrClientClosed)

	err = <-connect2Done
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrClientClosed)
}

// Call Connect concurrently from two goroutines and cancel one connect's context.
// Only the canceled connect should fail; the other should succeed.
func (s *ConcurrencySuite) TestTwoConnectsCancelOne() {
	// Cancel the connect that is currently blocked in OpenSession.
	// The other connect (waiting in lockConnect) retries and succeeds.
	s.Run("First", func() {
		server := vsmock.StartServer(s.T())
		defer server.Stop()

		arrivedCh := make(chan struct{})

		// First OpenSession call blocks until its context is canceled.
		server.Engine.EXPECT().
			OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
				OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
				UserName: "test-user",
			}).
			Run(func(ctx context.Context, req *vsrpc.VsOpenSessionRequest) {
				close(arrivedCh)
				<-ctx.Done()
			}).
			Return(&vsrpc.VsSessionState{
				SessionToken:    "test-token",
				RenewalInterval: durationpb.New(hugeRenewInterval),
				ExpiresAt:       nil,
			}, nil).
			Once()

		// Second OpenSession call (retried by connect2) returns immediately.
		server.Engine.EXPECT().
			OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
				OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
				UserName: "test-user",
			}).
			Return(&vsrpc.VsSessionState{
				SessionToken:    "test-token",
				RenewalInterval: durationpb.New(hugeRenewInterval),
				ExpiresAt:       nil,
			}, nil).
			Once()

		server.Engine.EXPECT().
			CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
				SessionToken: "test-token",
			}).
			Return(&vsrpc.VsEmpty{}, nil).
			Once()

		rpcConn := newGrpcConn(server.Address)
		client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
			UserName: "test-user",
		})
		s.Require().NoError(err)
		defer func() { _ = client.Close() }()

		ctx1, cancel1 := context.WithCancel(context.Background())
		defer cancel1()

		// Start connect1 first so that it acquires the lock and enters OpenSession.
		connect1Done := make(chan error, 1)
		go func() {
			connect1Done <- client.Connect(ctx1)
		}()
		<-arrivedCh // connect1 is blocked in OpenSession

		// Start connect2 - it will block in lockConnect.
		connect2Done := make(chan error, 1)
		go func() {
			connect2Done <- client.Connect(context.Background())
		}()

		// Wait a bit to ensure connect2 is in lockConnect.
		time.Sleep(50 * time.Millisecond)

		// Cancel connect1; it exits OpenSession via ctx.Done().
		cancel1()

		// Connect1 should fail with ErrRequestCanceled.
		err = <-connect1Done
		s.Require().Error(err)
		s.ErrorIs(err, vsctl.ErrRequestCanceled)

		// Connect2 now gets the lock, retries OpenSession (second mock), and succeeds.
		s.NoError(<-connect2Done)
	})

	// Cancel the connect that is waiting in lockConnect.
	// The other connect (blocking in OpenSession) completes and succeeds.
	s.Run("Second", func() {
		server := vsmock.StartServer(s.T())
		defer server.Stop()

		arrivedCh := make(chan struct{})
		unblockCh := make(chan struct{})

		server.Engine.EXPECT().
			OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
				OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
				UserName: "test-user",
			}).
			Run(func(ctx context.Context, req *vsrpc.VsOpenSessionRequest) {
				close(arrivedCh)
				select {
				case <-unblockCh:
				case <-ctx.Done():
				}
			}).
			Return(&vsrpc.VsSessionState{
				SessionToken:    "test-token",
				RenewalInterval: durationpb.New(hugeRenewInterval),
				ExpiresAt:       nil,
			}, nil).
			Once()

		server.Engine.EXPECT().
			CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
				SessionToken: "test-token",
			}).
			Return(&vsrpc.VsEmpty{}, nil).
			Once()

		rpcConn := newGrpcConn(server.Address)
		client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
			UserName: "test-user",
		})
		s.Require().NoError(err)
		defer func() { _ = client.Close() }()

		ctx2, cancel2 := context.WithCancel(context.Background())
		defer cancel2()

		// Start connect1 first so that it acquires the lock and enters OpenSession.
		connect1Done := make(chan error, 1)
		go func() {
			connect1Done <- client.Connect(context.Background())
		}()
		<-arrivedCh // connect1 is blocked in OpenSession

		// Start connect2 - it will block in lockConnect.
		connect2Done := make(chan error, 1)
		go func() {
			connect2Done <- client.Connect(ctx2)
		}()

		// Wait a bit to ensure connect2 is in lockConnect.
		time.Sleep(50 * time.Millisecond)

		// Cancel connect2; it exits lockConnect immediately via connectCtx.Done().
		cancel2()

		// Connect2 should fail with ErrRequestCanceled.
		err = <-connect2Done
		s.Require().Error(err)
		s.ErrorIs(err, vsctl.ErrRequestCanceled)

		// Unblock connect1 - it should succeed.
		close(unblockCh)
		s.NoError(<-connect1Done)
	})
}

// Start several concurrent requests of different types on an un-connected client.
// Let auto-connect proceed, then wait until all requests are blocked in the mock.
// Cancel some, unblock others, and close the client to abort the remaining ones.
func (s *ConcurrencySuite) TestConcurrentMixedRequests() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	// OpenSession returns immediately so that auto-connect completes quickly.
	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(hugeRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	// Per-request arrived channels signal when the mock handler is entered.
	getLicenseArrived := make(chan struct{})
	listDevicesArrived := make(chan struct{})
	receiveCaptionsArrived := make(chan struct{})
	receiveEventsArrived := make(chan struct{})

	// Mock channels for responses that are delivered mid-test.
	listDevicesMockCh := make(chan any)
	receiveCaptionsMockCh := make(chan struct{})

	// GetLicense: blocks until its context is canceled.
	server.Engine.EXPECT().
		GetLicense(mock.Anything, &vsrpc.VsGetLicenseRequest{
			SessionToken: "test-token",
		}).
		RunAndReturn(func(
			ctx context.Context, req *vsrpc.VsGetLicenseRequest,
		) (*vsrpc.VsLicenseState, error) {
			close(getLicenseArrived)
			<-ctx.Done()
			return nil, ctx.Err()
		}).
		Once()

	// ListDevices: blocks until a response is sent on listDevicesMockCh.
	server.Engine.EXPECT().
		ListDevices(mock.Anything, &vsrpc.VsListDevicesRequest{
			SessionToken: "test-token",
		}).
		RunAndReturn(func(
			ctx context.Context, req *vsrpc.VsListDevicesRequest,
		) (*vsrpc.VsDeviceList, error) {
			close(listDevicesArrived)
			select {
			case item := <-listDevicesMockCh:
				return item.(*vsrpc.VsDeviceList), nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}).
		Once()

	// ReceiveCaptions: blocks until receiveCaptionsMockCh is closed (stream EOF).
	server.Engine.EXPECT().
		SubscribeCaptions(mock.Anything, &vsrpc.VsSubscribeCaptionsRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsSubscription{SubscriptionToken: "captions-token"}, nil).
		Once()
	server.Engine.EXPECT().
		ReceiveCaptions(mock.Anything, mock.Anything).
		RunAndReturn(func(
			req *vsrpc.VsReceiveCaptionsRequest,
			stream grpc.ServerStreamingServer[vsrpc.VsCaption],
		) error {
			close(receiveCaptionsArrived)
			select {
			case <-receiveCaptionsMockCh:
				return nil
			case <-stream.Context().Done():
				return stream.Context().Err()
			}
		}).
		Once()

	server.Engine.EXPECT().
		UnsubscribeCaptions(mock.Anything, &vsrpc.VsUnsubscribeCaptionsRequest{
			SessionToken:      "test-token",
			SubscriptionToken: "captions-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	// ReceiveEvents: blocks until its context is canceled by Close.
	server.Engine.EXPECT().
		SubscribeEvents(mock.Anything, &vsrpc.VsSubscribeEventsRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsSubscription{SubscriptionToken: "events-token"}, nil).
		Once()
	server.Engine.EXPECT().
		ReceiveEvents(mock.Anything, mock.Anything).
		RunAndReturn(func(
			req *vsrpc.VsReceiveEventsRequest,
			stream grpc.ServerStreamingServer[vsrpc.VsEvent],
		) error {
			close(receiveEventsArrived)
			<-stream.Context().Done()
			return stream.Context().Err()
		}).
		Once()

	server.Engine.EXPECT().
		UnsubscribeEvents(mock.Anything, &vsrpc.VsUnsubscribeEventsRequest{
			SessionToken:      "test-token",
			SubscriptionToken: "events-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	rpcConn := newGrpcConn(server.Address)
	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		UserName: "test-user",
	})
	s.Require().NoError(err)

	getLicenseCtx, getLicenseCancel := context.WithCancel(context.Background())
	defer getLicenseCancel()

	// Start all requests concurrently; one of them will trigger auto-connect.
	getLicenseDone := make(chan error, 1)
	go func() {
		_, err := client.GetLicense(getLicenseCtx)
		getLicenseDone <- err
	}()

	listDevicesDone := make(chan error, 1)
	go func() {
		_, err := client.ListDevices(context.Background())
		listDevicesDone <- err
	}()

	_, captionsErrChan := client.ReceiveCaptions(context.Background())
	_, eventsErrChan := client.ReceiveEvents(context.Background())

	// Wait until all four requests are blocked in their mock handlers.
	<-getLicenseArrived
	<-listDevicesArrived
	<-receiveCaptionsArrived
	<-receiveEventsArrived

	// Cancel GetLicense.
	getLicenseCancel()
	err = <-getLicenseDone
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrRequestCanceled)

	// Unblock ListDevices by sending a response.
	listDevicesMockCh <- &vsrpc.VsDeviceList{
		InputDevices:  nil,
		OutputDevices: nil,
	}
	close(listDevicesMockCh)
	s.NoError(<-listDevicesDone)

	// Unblock ReceiveCaptions by closing the channel (stream EOF -> no error).
	close(receiveCaptionsMockCh)
	s.NoError(<-captionsErrChan)

	// Close the client; this aborts ReceiveEvents.
	_ = client.Close()
	eventsErr := <-eventsErrChan
	s.Require().Error(eventsErr)
	s.ErrorIs(eventsErr, vsctl.ErrClientClosed)
}
