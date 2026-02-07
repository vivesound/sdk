// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
	"vivesound.com/sdk/go/vsctl"
)

type EngineStatusSuite struct {
	suite.Suite
	server     *vsmock.MockServer
	onlineDir  string
	offlineDir string
	emptyDir   string
	buf        *bytes.Buffer
	restoreDir func()
}

func TestEngineStatus(t *testing.T) {
	suite.Run(t, new(EngineStatusSuite))
}

func (s *EngineStatusSuite) SetupSuite() {
	s.server = vsmock.StartServer(s.T())

	s.server.Engine.EXPECT().
		OpenSession(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsOpenSessionRequest) bool {
			return req.GetOpenMode() == vsrpc.VsOpenMode_VS_OPEN_MODE_FAIL_FAST
		})).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(time.Hour),
			ExpiresAt:       nil,
		}, nil).
		Maybe()

	s.server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	var err error

	s.onlineDir, err = os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = os.RemoveAll(s.onlineDir) })
	s.writeMetadata(s.onlineDir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": s.server.Address,
	})

	s.offlineDir, err = os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = os.RemoveAll(s.offlineDir) })
	s.writeMetadata(s.offlineDir, "com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:1",
	})

	s.emptyDir, err = os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = os.RemoveAll(s.emptyDir) })
}

func (s *EngineStatusSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = s.onlineDir
	s.restoreDir = func() { vsctl.DiscoveryDir = old }
}

func (s *EngineStatusSuite) TearDownTest() {
	console.RestoreOutput()
	s.restoreDir()
}

func (s *EngineStatusSuite) writeMetadata(dir, identifier string, meta map[string]string) {
	data, err := json.Marshal(meta)
	s.Require().NoError(err)
	path := filepath.Join(dir, identifier+".metadata.json")
	s.Require().NoError(os.WriteFile(path, data, 0o644))
}

func (s *EngineStatusSuite) run(args ...string) int {
	return commands.Execute(commands.Config{
		Argv: append([]string{"engine", "status"}, args...),
	})
}

func (s *EngineStatusSuite) TestOnline() {
	s.run()
	s.Equal(dedent.Dedent(fmt.Sprintf(`
		Edition:     ViveEngine (Shared)
		Identifier:  com.vivesound.viveengine-shared
		Version:     1.1.92
		Address:     %s
		Status:      online
	`, s.server.Address))[1:], s.buf.String())
}

func (s *EngineStatusSuite) TestOnlineJSON() {
	s.run("--json")
	s.Equal(dedent.Dedent(fmt.Sprintf(`
		{
		  "edition": "ViveEngine (Shared)",
		  "identifier": "com.vivesound.viveengine-shared",
		  "version": "1.1.92",
		  "rpc_address": "%s",
		  "online": true
		}
	`, s.server.Address))[1:], s.buf.String())
}

func (s *EngineStatusSuite) TestOffline() {
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = s.offlineDir
	defer func() { vsctl.DiscoveryDir = old }()

	s.run()
	s.Equal(dedent.Dedent(`
		Edition:     ViveEngine (Shared)
		Identifier:  com.vivesound.viveengine-shared
		Version:     1.1.92
		Address:     127.0.0.1:1
		Status:      offline
	`)[1:], s.buf.String())
}

func (s *EngineStatusSuite) TestNoEngine() {
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = s.emptyDir
	defer func() { vsctl.DiscoveryDir = old }()

	code := s.run()
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO no default engine detected: no engine discovered
	`)[1:], s.buf.String())
}
