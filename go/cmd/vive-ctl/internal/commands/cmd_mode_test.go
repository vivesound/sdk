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

var testGetRunModeResponse = &vsrpc.VsRunMode{
	InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
	OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
}

type ModeGetSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestModeGet(t *testing.T) {
	suite.Run(t, new(ModeGetSuite))
}

func (s *ModeGetSuite) SetupSuite() {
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
		GetRunMode(mock.Anything, &vsrpc.VsGetModeRequest{
			SessionToken: "test-token",
		}).
		Return(testGetRunModeResponse, nil).
		Maybe()
}

func (s *ModeGetSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *ModeGetSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *ModeGetSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "mode", "get"}, args...),
	})
}

func (s *ModeGetSuite) TestShort() {
	s.run()
	s.Equal(dedent.Dedent(`
		Input:   on
		Output:  off
	`)[1:], s.buf.String())
}

func (s *ModeGetSuite) TestJSON() {
	s.run("--json")
	s.Equal(dedent.Dedent(`
		{
		  "input_processing": {
		    "enabled": true
		  },
		  "output_processing": {
		    "enabled": false
		  }
		}
	`)[1:], s.buf.String())
}

type ModeSetSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestModeSet(t *testing.T) {
	suite.Run(t, new(ModeSetSuite))
}

func (s *ModeSetSuite) SetupSuite() {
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

func (s *ModeSetSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *ModeSetSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *ModeSetSuite) runSet(response *vsrpc.VsRunMode, args ...string) {
	s.server.Engine.EXPECT().
		SetRunMode(mock.Anything, mock.Anything).
		Return(response, nil).
		Once()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "mode", "set"}, args...),
	})
}

func (s *ModeSetSuite) runSetWithRequest(
	req *vsrpc.VsSetModeRequest, response *vsrpc.VsRunMode, args ...string,
) {
	s.server.Engine.EXPECT().
		SetRunMode(mock.Anything, req).
		Return(response, nil).
		Once()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "mode", "set"}, args...),
	})
}

func (s *ModeSetSuite) TestInputOnly() {
	s.runSetWithRequest(
		&vsrpc.VsSetModeRequest{
			SessionToken:     "test-token",
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: nil,
		},
		&vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		"--input", "on",
	)
	s.Equal(dedent.Dedent(`
		Input:   on
		Output:  off
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestOutputOnly() {
	s.runSetWithRequest(
		&vsrpc.VsSetModeRequest{
			SessionToken:     "test-token",
			InputProcessing:  nil,
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		&vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		"--output", "off",
	)
	s.Equal(dedent.Dedent(`
		Input:   on
		Output:  off
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestBothDirections() {
	s.runSetWithRequest(
		&vsrpc.VsSetModeRequest{
			SessionToken:     "test-token",
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		&vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		"--input", "on", "--output", "off",
	)
	s.Equal(dedent.Dedent(`
		Input:   on
		Output:  off
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestAliasAndShortFlags() {
	s.server.Engine.EXPECT().
		SetRunMode(mock.Anything, mock.Anything).
		Return(&vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: false},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: true},
		}, nil).
		Once()

	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "m", "s", "-i", "off", "-o", "on"},
	})
	s.Equal(dedent.Dedent(`
		Input:   off
		Output:  on
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestJSON() {
	s.runSet(
		&vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		"--input", "on", "--json",
	)
	s.Equal(dedent.Dedent(`
		{
		  "input_processing": {
		    "enabled": true
		  },
		  "output_processing": {
		    "enabled": false
		  }
		}
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestNoFlags() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "mode", "set"},
	})
	s.Equal(dedent.Dedent(`
		ERRO must specify at least one of: --input, --output
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestInvalidInput() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "mode", "set", "--input", "yes"},
	})
	s.Equal(dedent.Dedent(`
		ERRO invalid --input "yes": must be on or off
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestInvalidOutput() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "mode", "set", "--output", "maybe"},
	})
	s.Equal(dedent.Dedent(`
		ERRO invalid --output "maybe": must be on or off
	`)[1:], s.buf.String())
}

func (s *ModeSetSuite) TestServerError() {
	s.server.Engine.EXPECT().
		SetRunMode(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.PermissionDenied, "processing is locked")).
		Once()

	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "mode", "set", "--input", "on"},
	})
	s.Equal(dedent.Dedent(`
		ERRO SetRunMode: permission denied
		failed to set run mode: rpc error: code = PermissionDenied desc = processing is locked
	`)[1:], s.buf.String())
}
