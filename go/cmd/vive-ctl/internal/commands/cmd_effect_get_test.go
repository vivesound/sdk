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

type EffectGetSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestEffectGet(t *testing.T) {
	suite.Run(t, new(EffectGetSuite))
}

func (s *EffectGetSuite) SetupSuite() {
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

func (s *EffectGetSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EffectGetSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *EffectGetSuite) run(args ...string) int {
	return commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "effect", "get"}, args...),
	})
}

func (s *EffectGetSuite) TestGet() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsQueryEffectRequest) bool {
			return req.GetEffectKey() == 5
		})).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "input", "-k", "5")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    5
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}

func (s *EffectGetSuite) TestJSON() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.Anything).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "input", "-k", "5", "--json")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		{
		  "effect_key": 5,
		  "gain": {
		    "channel_gains": [
		      0.9,
		      0.9
		    ]
		  }
		}
	`)[1:], s.buf.String())
}

func (s *EffectGetSuite) TestMissingKey() {
	code := s.run("-D", "input")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO --key is required
	`)[1:], s.buf.String())
}

func (s *EffectGetSuite) TestNotFound() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.NotFound, "effect not found")).
		Once()

	code := s.run("-D", "input", "-k", "5")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO QueryEffect: resource not found
		failed to query effect: rpc error: code = NotFound desc = effect not found
	`)[1:], s.buf.String())
}

func (s *EffectGetSuite) TestFxAlias() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsQueryEffectRequest) bool {
			return req.GetEffectKey() == 5
		})).
		Return(testEffectGain, nil).
		Once()

	code := commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "fx", "get", "-D", "input", "-k", "5"},
	})
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    5
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}
