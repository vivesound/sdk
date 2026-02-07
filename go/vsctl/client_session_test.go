// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/vsctl"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

const (
	testRenewInterval = 30 * time.Millisecond
)

type ClientSessionSuite struct {
	suite.Suite
}

func TestClientSession(t *testing.T) {
	suite.Run(t, new(ClientSessionSuite))
}

// Call ConnectEngine with different open modes.
// Check that server receives correct arguments.
func (s *ClientSessionSuite) TestOpenSession() {
	tests := []struct {
		name        string
		userName    string
		connectMode vsctl.ConnectMode
		openMode    vsrpc.VsOpenMode
	}{
		{
			name:        "WaitUser",
			userName:    "alice",
			connectMode: vsctl.ConnectWaitUser,
			openMode:    vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
		},
		{
			name:        "FailFast",
			userName:    "bob",
			connectMode: vsctl.ConnectFailFast,
			openMode:    vsrpc.VsOpenMode_VS_OPEN_MODE_FAIL_FAST,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			server := vsmock.StartServer(s.T())
			defer server.Stop()

			server.Engine.EXPECT().
				OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
					OpenMode: tt.openMode,
					UserName: tt.userName,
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

			client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
				Address:     server.Address,
				UserName:    tt.userName,
				ConnectMode: tt.connectMode,
			})
			s.Require().NoError(err)
			s.Require().NotNil(client)

			err = client.Close()
			s.NoError(err)
		})
	}
}

// Call ConnectEngine when server returns an error.
// Check that client receives the error translated to appropriate vsctl error type.
func (s *ClientSessionSuite) TestOpenSessionError() {
	tests := []struct {
		name          string
		grpcCode      codes.Code
		grpcMessage   string
		expectedError error
	}{
		{
			name:          "InvalidArgument",
			grpcCode:      codes.InvalidArgument,
			grpcMessage:   "invalid username",
			expectedError: vsctl.ErrRequestInvalid,
		},
		{
			name:          "Unavailable",
			grpcCode:      codes.Unavailable,
			grpcMessage:   "server unavailable",
			expectedError: vsctl.ErrEngineUnavailable,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			server := vsmock.StartServer(s.T())
			defer server.Stop()

			server.Engine.EXPECT().
				OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
					OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
					UserName: "test-user",
				}).
				Return(nil, status.Error(tt.grpcCode, tt.grpcMessage)).
				Once()

			_, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
				Address:  server.Address,
				UserName: "test-user",
			})
			s.Require().Error(err)
			s.ErrorIs(err, tt.expectedError)
		})
	}
}

// Call ConnectEngine when server returns a successful but malformed response.
// Check that client receives ErrEngineUnexpectedResponse.
func (s *ClientSessionSuite) TestOpenSessionUnexpectedResponse() {
	tests := []struct {
		name     string
		response *vsrpc.VsSessionState
	}{
		{
			name: "EmptySessionToken",
			response: &vsrpc.VsSessionState{
				SessionToken:    "",
				RenewalInterval: durationpb.New(testRenewInterval),
				ExpiresAt:       nil,
			},
		},
		{
			name: "NilRenewalInterval",
			response: &vsrpc.VsSessionState{
				SessionToken:    "test-token",
				RenewalInterval: nil,
				ExpiresAt:       nil,
			},
		},
		{
			name: "NonPositiveRenewalInterval",
			response: &vsrpc.VsSessionState{
				SessionToken:    "test-token",
				RenewalInterval: durationpb.New(0),
				ExpiresAt:       nil,
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			server := vsmock.StartServer(s.T())
			defer server.Stop()

			server.Engine.EXPECT().
				OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
					OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
					UserName: "test-user",
				}).
				Return(tt.response, nil).
				Once()

			_, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
				Address:  server.Address,
				UserName: "test-user",
			})
			s.Require().Error(err)
			s.ErrorIs(err, vsctl.ErrEngineUnexpectedResponse)
		})
	}
}

// Call ConnectEngine with a timeout when server hangs.
// Check that client receives ErrRequestTimeout.
func (s *ClientSessionSuite) TestOpenSessionTimeout() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	blockCh := make(chan struct{})
	defer close(blockCh)

	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Run(func(ctx context.Context, req *vsrpc.VsOpenSessionRequest) {
			<-blockCh
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(hugeRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := vsctl.ConnectEngine(ctx, vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrRequestTimeout)
}

// Call Close when server returns an error.
// Check that client receives the error translated to appropriate vsctl error type.
func (s *ClientSessionSuite) TestCloseSessionError() {
	tests := []struct {
		name          string
		grpcCode      codes.Code
		grpcMessage   string
		expectedError error
	}{
		{
			name:          "InvalidArgument",
			grpcCode:      codes.InvalidArgument,
			grpcMessage:   "invalid session token",
			expectedError: vsctl.ErrRequestInvalid,
		},
		{
			name:          "Unavailable",
			grpcCode:      codes.Unavailable,
			grpcMessage:   "server unavailable",
			expectedError: vsctl.ErrEngineUnavailable,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			server := vsmock.StartServer(s.T())
			defer server.Stop()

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
				Return(nil, status.Error(tt.grpcCode, tt.grpcMessage)).
				Once()

			client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
				Address:  server.Address,
				UserName: "test-user",
			})
			s.Require().NoError(err)

			err = client.Close()
			s.Require().Error(err)
			s.ErrorIs(err, tt.expectedError)
		})
	}
}

// Call Close with a timeout when server hangs.
// Check that client receives ErrRequestTimeout.
func (s *ClientSessionSuite) TestCloseSessionTimeout() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(testRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:      server.Address,
		UserName:     "test-user",
		CloseTimeout: 50 * time.Millisecond,
	})
	s.Require().NoError(err)

	blockCh := make(chan struct{})
	defer close(blockCh)
	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Run(func(ctx context.Context, req *vsrpc.VsCloseSessionRequest) {
			<-blockCh
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	err = client.Close()
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrRequestTimeout)
}

// Wait for periodic RenewSession calls.
// Check that they happen as expected.
func (s *ClientSessionSuite) TestKeepalive() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(testRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	renewCh := make(chan struct{}, 10)
	server.Engine.EXPECT().
		RenewSession(mock.Anything, &vsrpc.VsRenewSessionRequest{
			SessionToken: "test-token",
		}).
		Run(func(ctx context.Context, req *vsrpc.VsRenewSessionRequest) {
			renewCh <- struct{}{}
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(testRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Maybe()

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	for i := 0; i < 3; i++ {
		<-renewCh
	}

	err = client.Close()
	s.NoError(err)
}

// Wait for RenewSession to fail.
// Check that client context is canceled with ErrEngineUnavailable.
func (s *ClientSessionSuite) TestKeepaliveError() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(testRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Once()

	server.Engine.EXPECT().
		RenewSession(mock.Anything, &vsrpc.VsRenewSessionRequest{
			SessionToken: "test-token",
		}).
		Return(nil, status.Error(codes.Unavailable, "server unavailable")).
		Once()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	ctx := client.Context()
	<-ctx.Done()

	err = context.Cause(ctx)
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrEngineUnavailable)
}
