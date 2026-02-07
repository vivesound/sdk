// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsmock

import (
	"net"
	"sync"
	"testing"

	"google.golang.org/grpc"

	"vivesound.com/sdk/go/internal/vsrpc"
)

type MockServer struct {
	Engine  *MockEngine
	Server  *grpc.Server
	Address string

	mu sync.Mutex
	wg sync.WaitGroup
}

func StartServer(t *testing.T) *MockServer {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to create listener: %v", err)
	}

	srv := NewServer(t, ln.Addr().String())
	srv.Start(ln)

	return srv
}

func NewServer(t *testing.T, address string) *MockServer {
	srv := &MockServer{ //nolint
		Engine:  NewMockEngine(t),
		Address: address,
	}

	t.Cleanup(func() {
		srv.Stop()
	})

	return srv
}

func (srv *MockServer) Start(ln net.Listener) {
	srv.mu.Lock()
	defer srv.mu.Unlock()

	srv.stop()
	srv.start(ln)
}

func (srv *MockServer) Stop() {
	srv.mu.Lock()
	defer srv.mu.Unlock()

	srv.stop()
}

func (srv *MockServer) start(ln net.Listener) {
	srv.Server = grpc.NewServer()
	vsrpc.RegisterVsEngineServer(srv.Server, srv.Engine)

	srv.wg.Add(1)
	go func() {
		defer srv.wg.Done()
		_ = srv.Server.Serve(ln)
	}()
}

func (srv *MockServer) stop() {
	if srv.Server != nil {
		srv.Server.GracefulStop()
	}

	srv.wg.Wait()
	srv.Server = nil
}
