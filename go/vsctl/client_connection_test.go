// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl_test

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/vsctl"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

const (
	hugeRenewInterval = 99 * time.Minute
)

func newGrpcConn(address string) *grpc.ClientConn {
	conn, err := grpc.NewClient(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	return conn
}

// wrappedListener wraps a net.Listener and can tell connections to discard
// all data written to them to simulate network losses.
type wrappedListener struct {
	net.Listener
	acceptCh    chan struct{}
	acceptCnt   atomic.Int32
	rejectFlag  atomic.Bool
	discardFlag atomic.Bool
}

func newWrappedListener(network, address string) *wrappedListener {
	ln, err := net.Listen(network, address)
	if err != nil {
		panic(err)
	}

	return &wrappedListener{ //nolint
		Listener: ln,
		acceptCh: make(chan struct{}, 100),
	}
}

func (l *wrappedListener) rejectConnections(reject bool) {
	l.rejectFlag.Store(reject)
}

func (l *wrappedListener) discardWrites(discard bool) {
	l.discardFlag.Store(discard)
}

func (l *wrappedListener) acceptCount() int {
	return int(l.acceptCnt.Load())
}

func (l *wrappedListener) waitAccepted() {
	<-l.acceptCh
}

func (l *wrappedListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}

		l.acceptCnt.Add(1)
		l.acceptCh <- struct{}{}

		if l.rejectFlag.Load() {
			_ = conn.Close()
			continue
		}

		return &wrappedConn{
			Conn:     conn,
			listener: l,
		}, nil
	}
}

type wrappedConn struct {
	net.Conn
	listener *wrappedListener
}

func (c *wrappedConn) Write(b []byte) (int, error) {
	if c.listener.discardFlag.Load() {
		return len(b), nil
	}
	return c.Conn.Write(b)
}

type ClientConnectionSuite struct {
	suite.Suite
}

func TestClientConnection(t *testing.T) {
	suite.Run(t, new(ClientConnectionSuite))
}

// Happy path for ConnectEngine and Connect.
func (s *ClientConnectionSuite) TestConnect() {
	tests := []struct {
		name    string
		connect func(server *vsmock.MockServer) (*vsctl.EngineClient, error)
	}{
		{
			name: "ConnectEngine",
			connect: func(server *vsmock.MockServer) (*vsctl.EngineClient, error) {
				return vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
					Address:  server.Address,
					UserName: "test-user",
				})
			},
		},
		{
			name: "Connect",
			connect: func(server *vsmock.MockServer) (*vsctl.EngineClient, error) {
				rpcConn := newGrpcConn(server.Address)

				client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
					Address:  server.Address,
					UserName: "test-user",
				})
				if err != nil {
					return nil, err
				}
				if err := client.Connect(context.Background()); err != nil {
					return nil, err
				}

				return client, nil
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

			client, err := tt.connect(server)
			s.Require().NoError(err)
			s.Require().NotNil(client)

			err = client.Close()
			s.NoError(err)
		})
	}
}

// Cancel context, then call ConnectEngine or Connect.
// Should fail with ErrRequestCanceled.
func (s *ClientConnectionSuite) TestCancelBeforeConnect() {
	tests := []struct {
		name    string
		connect func(ctx context.Context, server *vsmock.MockServer) error
	}{
		{
			name: "ConnectEngine",
			connect: func(ctx context.Context, server *vsmock.MockServer) error {
				_, err := vsctl.ConnectEngine(ctx, vsctl.EngineConfig{
					Address:  server.Address,
					UserName: "test-user",
				})
				return err
			},
		},
		{
			name: "Connect",
			connect: func(ctx context.Context, server *vsmock.MockServer) error {
				rpcConn := newGrpcConn(server.Address)

				client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
					Address:  server.Address,
					UserName: "test-user",
				})
				s.Require().NoError(err)

				err = client.Connect(ctx)
				_ = client.Close()
				return err
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			server := vsmock.StartServer(s.T())
			defer server.Stop()

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			err := tt.connect(ctx, server)
			s.Require().Error(err)
			s.ErrorIs(err, vsctl.ErrRequestCanceled)
			s.ErrorIs(err, context.Canceled)
		})
	}
}

// Second Connect is no-op.
func (s *ClientConnectionSuite) TestConnectTwice() {
	tests := []struct {
		name    string
		connect func(server *vsmock.MockServer) (*vsctl.EngineClient, error)
	}{
		{
			name: "ConnectEngine",
			connect: func(server *vsmock.MockServer) (*vsctl.EngineClient, error) {
				return vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
					Address:  server.Address,
					UserName: "test-user",
				})
			},
		},
		{
			name: "Connect",
			connect: func(server *vsmock.MockServer) (*vsctl.EngineClient, error) {
				rpcConn := newGrpcConn(server.Address)

				client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
					Address:  server.Address,
					UserName: "test-user",
				})
				if err != nil {
					return nil, err
				}

				if err := client.Connect(context.Background()); err != nil {
					return nil, err
				}

				return client, nil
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

			client, err := tt.connect(server)
			s.Require().NoError(err)
			defer func() { _ = client.Close() }()

			err = client.Connect(context.Background())
			s.Require().NoError(err)
		})
	}
}

// Close client, then call Connect.
// Should fail with ErrClientClosed.
func (s *ClientConnectionSuite) TestConnectAfterClose() {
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
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	err = client.Close()
	s.Require().NoError(err)

	err = client.Connect(context.Background())
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrClientClosed)
}

// Server accepts connection and immediately closes it.
// Connect should fail with ErrEngineUnavailable.
func (s *ClientConnectionSuite) TestConnectNetworkError() {
	ln := newWrappedListener("tcp", "127.0.0.1:0")
	defer func() { _ = ln.Close() }()

	server := vsmock.NewServer(s.T(), ln.Addr().String())
	server.Start(ln)
	defer server.Stop()

	ln.rejectConnections(true)

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  ln.Addr().String(),
		UserName: "test-user",
	})

	s.Require().Equal(1, ln.acceptCount())

	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrEngineUnavailable)
	s.Nil(client)
}

// Server accepts connection and never responds.
// Connect should fail with ErrRequestTimeout.
func (s *ClientConnectionSuite) TestConnectNetworkTimeout() {
	ln := newWrappedListener("tcp", "127.0.0.1:0")
	defer func() { _ = ln.Close() }()

	server := vsmock.NewServer(s.T(), ln.Addr().String())
	server.Start(ln)
	defer server.Stop()

	ln.discardWrites(true)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	client, err := vsctl.ConnectEngine(ctx, vsctl.EngineConfig{
		Address:  ln.Addr().String(),
		UserName: "test-user",
	})

	s.Require().Equal(1, ln.acceptCount())

	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrRequestTimeout)
	s.Nil(client)
}

// Server accepts connections and hangs.
// Check that we can interrupt Connect with context, timeout, or close.
// Connect should fail with ErrRequestCanceled, ErrRequestTimeout, or ErrClientClosed.
func (s *ClientConnectionSuite) TestConnectInterrupted() {
	testErr := errors.New("test")

	tests := []struct {
		name     string
		setupCtx func() (context.Context, context.CancelFunc)
		trigger  func(cancel context.CancelFunc, client *vsctl.EngineClient)
		checkErr func(err error)
	}{
		{
			name: "ContextCancel",
			setupCtx: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			trigger: func(cancel context.CancelFunc, client *vsctl.EngineClient) {
				cancel()
			},
			checkErr: func(err error) {
				s.Require().Error(err)
				s.ErrorIs(err, vsctl.ErrRequestCanceled)
				s.ErrorIs(err, context.Canceled)
			},
		},
		{
			name: "ContextCancelCause",
			setupCtx: func() (context.Context, context.CancelFunc) {
				ctx, cancelCause := context.WithCancelCause(context.Background())
				cancel := func() {
					cancelCause(testErr)
				}
				return ctx, cancel
			},
			trigger: func(cancel context.CancelFunc, client *vsctl.EngineClient) {
				cancel()
			},
			checkErr: func(err error) {
				s.Require().Error(err)
				s.ErrorIs(err, vsctl.ErrRequestCanceled)
				s.ErrorIs(err, testErr)
			},
		},
		{
			name: "ContextTimeout",
			setupCtx: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 50*time.Millisecond)
			},
			trigger: func(cancel context.CancelFunc, client *vsctl.EngineClient) {
			},
			checkErr: func(err error) {
				s.Require().Error(err)
				s.ErrorIs(err, vsctl.ErrRequestTimeout)
			},
		},
		{
			name: "Close",
			setupCtx: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			trigger: func(cancel context.CancelFunc, client *vsctl.EngineClient) {
				_ = client.Close()
			},
			checkErr: func(err error) {
				s.Require().Error(err)
				s.ErrorIs(err, vsctl.ErrClientClosed)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			s.Require().NoError(err)

			acceptCh := make(chan struct{})
			closeConnCh := make(chan struct{})
			go func() {
				conn, _ := ln.Accept()
				close(acceptCh)
				<-closeConnCh
				_ = conn.Close()
				_ = ln.Close()
			}()
			defer close(closeConnCh)

			ctx, cancel := tt.setupCtx()
			defer cancel()

			rpcConn := newGrpcConn(ln.Addr().String())
			defer func() { _ = rpcConn.Close() }()

			client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
				Address:  ln.Addr().String(),
				UserName: "test-user",
			})
			s.Require().NoError(err)

			errCh := make(chan error, 1)
			go func() {
				errCh <- client.Connect(ctx)
			}()

			<-acceptCh
			time.Sleep(50 * time.Millisecond)
			tt.trigger(cancel, client)

			err = <-errCh
			tt.checkErr(err)
		})
	}
}

// When we Connect, server closes connection and Connect fails with ErrEngineUnavailable.
// Then we fix server, Connect again, and it works.
func (s *ClientConnectionSuite) TestConnectRetry() {
	ln := newWrappedListener("tcp", "127.0.0.1:0")
	defer func() { _ = ln.Close() }()

	server := vsmock.NewServer(s.T(), ln.Addr().String())
	server.Start(ln)

	rpcConn := newGrpcConn(ln.Addr().String())

	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		Address:  ln.Addr().String(),
		UserName: "test-user",
	})
	s.Require().NoError(err)
	defer func() { _ = client.Close() }()

	// Reject connections
	ln.rejectConnections(true)

	// Connect fails
	err = client.Connect(context.Background())
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrEngineUnavailable)

	s.Require().Equal(1, ln.acceptCount())

	// Don't reject connection
	ln.rejectConnections(false)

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

	// Connect succeeds
	err = client.Connect(context.Background())
	s.Require().NoError(err)

	s.Require().Equal(2, ln.acceptCount())
}

// First Connect fails, second Connect hangs in WaitForStateChange() loop.
// Check that we can interrupt the second one by canceling context.
func (s *ClientConnectionSuite) TestConnectInterruptAfterRetry() {
	ln := newWrappedListener("tcp", "127.0.0.1:0")
	defer func() { _ = ln.Close() }()

	server := vsmock.NewServer(s.T(), ln.Addr().String())
	server.Start(ln)

	rpcConn := newGrpcConn(ln.Addr().String())

	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		Address:  ln.Addr().String(),
		UserName: "test-user",
	})
	s.Require().NoError(err)
	defer func() { _ = client.Close() }()

	// Reject connections
	ln.rejectConnections(true)

	// Connect fails
	err = client.Connect(context.Background())
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrEngineUnavailable)

	ln.waitAccepted()
	s.Require().Equal(1, ln.acceptCount())

	// Don't reject connection
	ln.rejectConnections(false)
	// Instead trigger network timeout
	ln.discardWrites(true)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- client.Connect(ctx)
	}()

	// Wait until Connect open connection
	ln.waitAccepted()
	s.Require().Equal(2, ln.acceptCount())

	time.Sleep(50 * time.Millisecond)
	select {
	case <-errCh:
		// Ensure Connect still running.
		s.FailNow("Connect returned early")
	default:
	}

	// Ensure we can cancel Connect with context.
	cancel()

	err = <-errCh
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrRequestCanceled)
}

// Happy path for Close.
func (s *ClientConnectionSuite) TestClose() {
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
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	err = client.Close()
	s.Require().NoError(err)
}

// Second Close is no-op.
func (s *ClientConnectionSuite) TestCloseTwice() {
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
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	err1 := client.Close()
	err2 := client.Close()

	s.NoError(err1)
	s.NoError(err2)
}

// Create client and Close without connecting.
func (s *ClientConnectionSuite) TestCloseWithoutConnect() {
	server := vsmock.StartServer(s.T())
	defer server.Stop()

	rpcConn := newGrpcConn(server.Address)

	client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	err = client.Close()
	s.Require().NoError(err)
}

// Server closes connection during Close.
// Close should fail with ErrEngineUnavailable.
func (s *ClientConnectionSuite) TestCloseNetworkError() {
	server := vsmock.StartServer(s.T())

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

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:  server.Address,
		UserName: "test-user",
	})
	s.Require().NoError(err)

	server.Stop()

	err = client.Close()
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrEngineUnavailable)
}

// Server hangs during Close.
// Close should fail with ErrRequestTimeout.
func (s *ClientConnectionSuite) TestCloseNetworkTimeout() {
	ln := newWrappedListener("tcp", "127.0.0.1:0")
	defer func() { _ = ln.Close() }()

	server := vsmock.NewServer(s.T(), ln.Addr().String())
	server.Start(ln)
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

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:      ln.Addr().String(),
		UserName:     "test-user",
		CloseTimeout: 50 * time.Millisecond,
	})
	s.Require().NoError(err)

	ln.waitAccepted()
	ln.discardWrites(true)

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	err = client.Close()
	s.Require().Error(err)
	s.ErrorIs(err, vsctl.ErrRequestTimeout)
}
