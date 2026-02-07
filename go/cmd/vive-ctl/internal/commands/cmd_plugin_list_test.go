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
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

var testListPluginsResponse = &vsrpc.VsPluginList{
	Plugins: []*vsrpc.VsPlugin{
		{
			Uid:           "pn:d14c2:9df42:e4750:0b375",
			Type:          vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
			Location:      "/opt/vivesound/plugins/my-native.so",
			InstanceCount: 3,
		},
		{
			Uid:           "pm:95c35:1ce5d:582c3:b5ea8",
			Type:          vsrpc.VsPluginType_VS_PLUGIN_GOLANG,
			Location:      "/opt/vivesound/plugins/my-go-plugin",
			InstanceCount: 1,
		},
	},
}

type PluginListSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestPluginList(t *testing.T) {
	suite.Run(t, new(PluginListSuite))
}

func (s *PluginListSuite) SetupSuite() {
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

	s.server.Engine.EXPECT().
		ListPlugins(mock.Anything, &vsrpc.VsListPluginsRequest{
			SessionToken: "test-token",
		}).
		Return(testListPluginsResponse, nil).
		Maybe()
}

func (s *PluginListSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PluginListSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *PluginListSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "plugin", "list"}, args...),
	})
}

func (s *PluginListSuite) TestShort() {
	s.run()
	s.Equal(dedent.Dedent(`
		UID                         TYPE    INSTANCES  LOCATION
		pn:d14c2:9df42:e4750:0b375  Native  3          /opt/vivesound/plugins/my-native.so
		pm:95c35:1ce5d:582c3:b5ea8  Golang  1          /opt/vivesound/plugins/my-go-plugin
	`)[1:], s.buf.String())
}

func (s *PluginListSuite) TestShortNoHeader() {
	s.run("--no-header")
	s.Equal(dedent.Dedent(`
		pn:d14c2:9df42:e4750:0b375  Native  3  /opt/vivesound/plugins/my-native.so
		pm:95c35:1ce5d:582c3:b5ea8  Golang  1  /opt/vivesound/plugins/my-go-plugin
	`)[1:], s.buf.String())
}

func (s *PluginListSuite) TestLong() {
	s.run("--long")
	s.Equal(dedent.Dedent(`
		UID:        pn:d14c2:9df42:e4750:0b375
		Type:       Native
		Location:   /opt/vivesound/plugins/my-native.so
		Instances:  3

		UID:        pm:95c35:1ce5d:582c3:b5ea8
		Type:       Golang
		Location:   /opt/vivesound/plugins/my-go-plugin
		Instances:  1
	`)[1:], s.buf.String())
}

func (s *PluginListSuite) TestJSON() {
	s.run("--json")
	s.Equal(dedent.Dedent(`
		[
		  {
		    "uid": "pn:d14c2:9df42:e4750:0b375",
		    "type": "native",
		    "location": "/opt/vivesound/plugins/my-native.so",
		    "instance_count": 3
		  },
		  {
		    "uid": "pm:95c35:1ce5d:582c3:b5ea8",
		    "type": "golang",
		    "location": "/opt/vivesound/plugins/my-go-plugin",
		    "instance_count": 1
		  }
		]
	`)[1:], s.buf.String())
}

func (s *PluginListSuite) TestJSONAndLongConflict() {
	s.run("--json", "--long")
	s.Equal(dedent.Dedent(`
		ERRO --json and --long can't be used together
	`)[1:], s.buf.String())
}
