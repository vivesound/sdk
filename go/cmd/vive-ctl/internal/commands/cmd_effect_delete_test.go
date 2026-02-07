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

type EffectDeleteSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestEffectDelete(t *testing.T) {
	suite.Run(t, new(EffectDeleteSuite))
}

func (s *EffectDeleteSuite) SetupSuite() {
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

func (s *EffectDeleteSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EffectDeleteSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *EffectDeleteSuite) run(args ...string) int {
	return commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "effect", "delete"}, args...),
	})
}

func (s *EffectDeleteSuite) TestDelete() {
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsDeleteEffectRequest) bool {
			return req.GetEffectKey() == 5
		})).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	code := s.run("-D", "input", "-k", "5")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		Effect 5 deleted
	`)[1:], s.buf.String())
}

func (s *EffectDeleteSuite) TestJSON() {
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsDeleteEffectRequest) bool {
			return req.GetEffectKey() == 5
		})).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	code := s.run("-D", "input", "-k", "5", "--json")
	s.Equal(0, code)
	s.Equal("", s.buf.String())
}

func (s *EffectDeleteSuite) TestMissingKey() {
	code := s.run("-D", "input")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO --key is required
	`)[1:], s.buf.String())
}

func (s *EffectDeleteSuite) TestNotFound() {
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.NotFound, "effect not found")).
		Once()

	code := s.run("-D", "input", "-k", "5")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO DeleteEffect: resource not found
		failed to delete effect: rpc error: code = NotFound desc = effect not found
	`)[1:], s.buf.String())
}

func (s *EffectDeleteSuite) TestAlias() {
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsDeleteEffectRequest) bool {
			return req.GetEffectKey() == 5
		})).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()

	code := commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "effect", "rm", "-D", "input", "-k", "5"},
	})
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		Effect 5 deleted
	`)[1:], s.buf.String())
}
