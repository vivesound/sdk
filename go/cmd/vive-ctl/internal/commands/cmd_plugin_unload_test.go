// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

type PluginUnloadSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestPluginUnload(t *testing.T) {
	suite.Run(t, new(PluginUnloadSuite))
}

func (s *PluginUnloadSuite) SetupSuite() {
	s.server = vsmock.StartServer(s.T())

	s.server.Engine.EXPECT().
		OpenSession(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsOpenSessionRequest) bool {
			return req.GetOpenMode() == vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER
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
}

func (s *PluginUnloadSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PluginUnloadSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *PluginUnloadSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "plugin", "unload"}, args...),
	})
}

func (s *PluginUnloadSuite) TestSuccess() {
	s.server.Engine.EXPECT().
		UnloadPlugin(mock.Anything, &vsrpc.VsUnloadPluginRequest{
			SessionToken: "test-token",
			PluginUid:    "pn:d14c2:9df42:e4750:0b375",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	s.run("--uid", "pn:d14c2:9df42:e4750:0b375")
	s.Equal(dedent.Dedent(`
		Plugin pn:d14c2:9df42:e4750:0b375 unloaded
	`)[1:], s.buf.String())
}

func (s *PluginUnloadSuite) TestJSON() {
	s.server.Engine.EXPECT().
		UnloadPlugin(mock.Anything, &vsrpc.VsUnloadPluginRequest{
			SessionToken: "test-token",
			PluginUid:    "pn:d14c2:9df42:e4750:0b375",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	s.run("--uid", "pn:d14c2:9df42:e4750:0b375", "--json")
	s.Equal("", s.buf.String())
}

func (s *PluginUnloadSuite) TestMissingUID() {
	s.run()
	s.Equal(dedent.Dedent(`
		ERRO --uid is required
	`)[1:], s.buf.String())
}

func (s *PluginUnloadSuite) TestNotFound() {
	s.server.Engine.EXPECT().
		UnloadPlugin(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, status.Error(codes.NotFound, "plugin not found")).
		Once()

	s.run("--uid", "pn:d14c2:9df42:e4750:0b375")
	s.Equal(dedent.Dedent(`
		ERRO failed to unload plugin: UnloadPlugin: resource not found
		failed to unload plugin: rpc error: code = NotFound desc = plugin not found
	`)[1:], s.buf.String())
}
