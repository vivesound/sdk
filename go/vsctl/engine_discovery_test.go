// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/vsctl"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

type EngineDiscoverySuite struct {
	suite.Suite
}

func TestEngineDiscovery(t *testing.T) {
	suite.Run(t, new(EngineDiscoverySuite))
}

func (s *EngineDiscoverySuite) tempDir() string {
	dir, err := os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func (s *EngineDiscoverySuite) writeMetadata(dir, identifier string, meta map[string]string) {
	data, err := json.Marshal(meta)
	s.Require().NoError(err)
	path := filepath.Join(dir, identifier+".metadata.json")
	s.Require().NoError(os.WriteFile(path, data, 0o644))
}

// No metadata files -> DiscoverEngines returns empty slice without error.
func (s *EngineDiscoverySuite) TestDiscoverNone() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Empty(engines)
}

// No metadata files -> DefaultEngine fails with ErrEngineNotDiscovered.
func (s *EngineDiscoverySuite) TestDefaultNone() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	_, err := vsctl.DefaultEngine()
	s.True(errors.Is(err, vsctl.ErrEngineNotDiscovered))
}

// Single shared edition -> discovered and selected as default.
func (s *EngineDiscoverySuite) TestDiscoverShared() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	s.writeMetadata(dir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52731",
	})

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Require().Len(engines, 1)
	s.Equal("com.vivesound.viveengine-shared", engines[0].Identifier)
	s.Equal("ViveEngine (Shared)", engines[0].Edition)
	s.Equal("1.1.92", engines[0].Version)
	s.Equal("127.0.0.1:52731", engines[0].RpcAddress)

	meta, err := vsctl.DefaultEngine()
	s.Require().NoError(err)
	s.Equal("com.vivesound.viveengine-shared", meta.Identifier)
}

// Single non-shared edition -> discovered, but DefaultEngine fails.
func (s *EngineDiscoverySuite) TestDiscoverNonShared() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	s.writeMetadata(dir, "com.vivesound.viveengine-enterprise", map[string]string{
		"edition":     "ViveEngine (Enterprise)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52732",
	})

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Require().Len(engines, 1)
	s.Equal("com.vivesound.viveengine-enterprise", engines[0].Identifier)

	_, err = vsctl.DefaultEngine()
	s.True(errors.Is(err, vsctl.ErrEngineNotDiscovered))
}

// Multiple editions including shared -> all listed; shared chosen as default.
func (s *EngineDiscoverySuite) TestDiscoverMultiple() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	s.writeMetadata(dir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52731",
	})
	s.writeMetadata(dir, "com.vivesound.viveengine-enterprise", map[string]string{
		"edition":     "ViveEngine (Enterprise)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52732",
	})

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Len(engines, 2)

	meta, err := vsctl.DefaultEngine()
	s.Require().NoError(err)
	s.Equal("com.vivesound.viveengine-shared", meta.Identifier)
}

// Malformed JSON file is skipped; valid files are still returned.
func (s *EngineDiscoverySuite) TestMalformedSkipped() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	// Write a malformed file.
	path := filepath.Join(dir, "com.vivesound.bad.metadata.json")
	s.Require().NoError(os.WriteFile(path, []byte("{not json}"), 0o644))

	// Write a valid file.
	s.writeMetadata(dir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52731",
	})

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Require().Len(engines, 1)
	s.Equal("com.vivesound.viveengine-shared", engines[0].Identifier)
}

// File with missing required fields is skipped.
func (s *EngineDiscoverySuite) TestMissingFieldsSkipped() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	// File missing rpc_address.
	s.writeMetadata(dir, "com.vivesound.incomplete", map[string]string{
		"edition": "ViveEngine (Shared)",
		"version": "1.1.92",
	})

	// Valid file.
	s.writeMetadata(dir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52731",
	})

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Require().Len(engines, 1)
	s.Equal("com.vivesound.viveengine-shared", engines[0].Identifier)
}

// Files without the com.vivesound. prefix or .metadata.json suffix are ignored.
func (s *EngineDiscoverySuite) TestFilenameFiltering() {
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	// Wrong prefix.
	wrongPrefix := filepath.Join(dir, "other.viveengine.metadata.json")
	s.Require().NoError(os.WriteFile(wrongPrefix, []byte(`{"edition":"X","version":"1","rpc_address":"a"}`), 0o644))

	// Wrong suffix.
	wrongSuffix := filepath.Join(dir, "com.vivesound.test.json")
	s.Require().NoError(os.WriteFile(wrongSuffix, []byte(`{"edition":"X","version":"1","rpc_address":"a"}`), 0o644))

	// Correct file.
	s.writeMetadata(dir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52731",
	})

	engines, err := vsctl.DiscoverEngines()
	s.Require().NoError(err)
	s.Require().Len(engines, 1)
	s.Equal("com.vivesound.viveengine-shared", engines[0].Identifier)
}

// ConnectEngine("") resolves via DefaultEngine using a temp metadata file.
func (s *EngineDiscoverySuite) TestConnectEngineAutoDiscover() {
	server := vsmock.StartServer(s.T())

	server.Engine.EXPECT().
		OpenSession(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsOpenSessionRequest) bool {
			return req.GetOpenMode() == vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER
		})).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(time.Hour),
			ExpiresAt:       nil,
		}, nil).
		Once()

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	s.writeMetadata(dir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": server.Address,
	})

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{})
	s.Require().NoError(err)
	s.Require().NoError(client.Close())
}

// ConnectEngine with malformed explicit address fails with ErrClientConfigInvalid.
func (s *EngineDiscoverySuite) TestConnectEngineMalformedAddress() {
	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address: "%zz",
	})
	s.Require().Error(err)
	s.Nil(client)
	s.True(errors.Is(err, vsctl.ErrClientConfigInvalid))
}

// ConnectEngine with explicit address bypasses auto-discovery.
func (s *EngineDiscoverySuite) TestConnectEngineExplicitAddress() {
	server := vsmock.StartServer(s.T())

	server.Engine.EXPECT().
		OpenSession(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsOpenSessionRequest) bool {
			return req.GetOpenMode() == vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER
		})).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(time.Hour),
			ExpiresAt:       nil,
		}, nil).
		Once()

	server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	// Override with empty dir -- auto-discovery would fail.
	dir := s.tempDir()
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address: server.Address,
	})
	s.Require().NoError(err)
	s.Require().NoError(client.Close())
}
