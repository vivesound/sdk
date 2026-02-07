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

type PluginLoadSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestPluginLoad(t *testing.T) {
	suite.Run(t, new(PluginLoadSuite))
}

func (s *PluginLoadSuite) SetupSuite() {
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

func (s *PluginLoadSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PluginLoadSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *PluginLoadSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "plugin", "load"}, args...),
	})
}

func (s *PluginLoadSuite) TestNative() {
	s.server.Engine.EXPECT().
		LoadPlugin(mock.Anything, &vsrpc.VsLoadPluginRequest{
			SessionToken: "test-token",
			Type:         vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
			Location:     "/opt/vivesound/plugins/my-native.so",
		}).
		Return(&vsrpc.VsPlugin{
			Uid:           "pn:d14c2:9df42:e4750:0b375",
			Type:          vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
			Location:      "/opt/vivesound/plugins/my-native.so",
			InstanceCount: 2,
		}, nil).
		Once()

	s.run("--type", "native", "--location", "/opt/vivesound/plugins/my-native.so")
	s.Equal(dedent.Dedent(`
		UID                         TYPE    INSTANCES  LOCATION
		pn:d14c2:9df42:e4750:0b375  Native  2          /opt/vivesound/plugins/my-native.so
	`)[1:], s.buf.String())
}

func (s *PluginLoadSuite) TestGolang() {
	s.server.Engine.EXPECT().
		LoadPlugin(mock.Anything, &vsrpc.VsLoadPluginRequest{
			SessionToken: "test-token",
			Type:         vsrpc.VsPluginType_VS_PLUGIN_GOLANG,
			Location:     "/opt/vivesound/plugins/my-go-plugin",
		}).
		Return(&vsrpc.VsPlugin{
			Uid:           "pm:95c35:1ce5d:582c3:b5ea8",
			Type:          vsrpc.VsPluginType_VS_PLUGIN_GOLANG,
			Location:      "/opt/vivesound/plugins/my-go-plugin",
			InstanceCount: 1,
		}, nil).
		Once()

	s.run("--type", "golang", "--location", "/opt/vivesound/plugins/my-go-plugin")
	s.Equal(dedent.Dedent(`
		UID                         TYPE    INSTANCES  LOCATION
		pm:95c35:1ce5d:582c3:b5ea8  Golang  1          /opt/vivesound/plugins/my-go-plugin
	`)[1:], s.buf.String())
}

func (s *PluginLoadSuite) TestJSON() {
	s.server.Engine.EXPECT().
		LoadPlugin(mock.Anything, &vsrpc.VsLoadPluginRequest{
			SessionToken: "test-token",
			Type:         vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
			Location:     "/opt/vivesound/plugins/my-native.so",
		}).
		Return(&vsrpc.VsPlugin{
			Uid:           "pn:d14c2:9df42:e4750:0b375",
			Type:          vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
			Location:      "/opt/vivesound/plugins/my-native.so",
			InstanceCount: 2,
		}, nil).
		Once()

	s.run("--type", "native", "--location", "/opt/vivesound/plugins/my-native.so", "--json")
	s.Equal(dedent.Dedent(`
		{
		  "uid": "pn:d14c2:9df42:e4750:0b375",
		  "type": "native",
		  "location": "/opt/vivesound/plugins/my-native.so",
		  "instance_count": 2
		}
	`)[1:], s.buf.String())
}

func (s *PluginLoadSuite) TestMissingType() {
	s.run("--location", "/opt/vivesound/plugins/my-native.so")
	s.Equal(dedent.Dedent(`
		ERRO --type is required
	`)[1:], s.buf.String())
}

func (s *PluginLoadSuite) TestInvalidType() {
	s.run("--type", "badtype", "--location", "/opt/vivesound/plugins/my-native.so")
	s.Equal(dedent.Dedent(`
		ERRO invalid --type "badtype": must be native or golang
	`)[1:], s.buf.String())
}

func (s *PluginLoadSuite) TestMissingLocation() {
	s.run("--type", "native")
	s.Equal(dedent.Dedent(`
		ERRO --location is required
	`)[1:], s.buf.String())
}

func (s *PluginLoadSuite) TestServerError() {
	s.server.Engine.EXPECT().
		LoadPlugin(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.AlreadyExists, "plugin already loaded")).
		Once()

	s.run("--type", "native", "--location", "/opt/vivesound/plugins/my-native.so")
	s.Equal(dedent.Dedent(`
		ERRO failed to load plugin: LoadPlugin: resource already exists
		failed to load plugin: rpc error: code = AlreadyExists desc = plugin already loaded
	`)[1:], s.buf.String())
}
