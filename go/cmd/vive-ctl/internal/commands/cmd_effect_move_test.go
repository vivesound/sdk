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

var testEffectGainKey3Low = &vsrpc.VsEffectConfig{
	EffectKey: 3,
	Disabled:  false,
	Effect: &vsrpc.VsEffectConfig_Gain{
		Gain: &vsrpc.VsGainEffect{ChannelGains: []float64{0.7}},
	},
}

type EffectMoveSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestEffectMove(t *testing.T) {
	suite.Run(t, new(EffectMoveSuite))
}

func (s *EffectMoveSuite) SetupSuite() {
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

func (s *EffectMoveSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EffectMoveSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *EffectMoveSuite) run(args ...string) int {
	return commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "effect", "move"}, args...),
	})
}

func (s *EffectMoveSuite) TestMove() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsQueryEffectRequest) bool {
			return req.GetEffectKey() == 3
		})).
		Return(testEffectGainKey3Low, nil).
		Once()
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsDeleteEffectRequest) bool {
			return req.GetEffectKey() == 3
		})).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsInsertEffectRequest) bool {
			return req.GetEffectConfig().GetEffectKey() == 3 &&
				req.GetChainPosition() == 0
		})).
		Return(testEffectGainKey3Low, nil).
		Once()

	code := s.run("-D", "input", "-k", "3", "--pos", "0")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    3
		  Chans:  [0.7]
	`)[1:], s.buf.String())
}

func (s *EffectMoveSuite) TestJSON() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.Anything).
		Return(testEffectGainKey3Low, nil).
		Once()
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.Anything).
		Return(testEffectGainKey3Low, nil).
		Once()

	code := s.run("-D", "input", "-k", "3", "--pos", "0", "--json")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		{
		  "effect_key": 3,
		  "gain": {
		    "channel_gains": [
		      0.7
		    ]
		  }
		}
	`)[1:], s.buf.String())
}

func (s *EffectMoveSuite) TestMissingKey() {
	code := s.run("-D", "input", "--pos", "0")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO --key is required
	`)[1:], s.buf.String())
}

func (s *EffectMoveSuite) TestMissingPos() {
	code := s.run("-D", "input", "-k", "3")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO --pos is required
	`)[1:], s.buf.String())
}

func (s *EffectMoveSuite) TestNotFound() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.NotFound, "effect not found")).
		Once()

	code := s.run("-D", "input", "-k", "3", "--pos", "0")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO QueryEffect: resource not found
		failed to query effect: rpc error: code = NotFound desc = effect not found
	`)[1:], s.buf.String())
}

func (s *EffectMoveSuite) TestInsertOutOfRange() {
	s.server.Engine.EXPECT().
		QueryEffect(mock.Anything, mock.Anything).
		Return(testEffectGainKey3Low, nil).
		Once()
	s.server.Engine.EXPECT().
		DeleteEffect(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.InvalidArgument, "position out of range")).
		Once()

	code := s.run("-D", "input", "-k", "3", "--pos", "99")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO InsertEffect: invalid request
		failed to insert effect: rpc error: code = InvalidArgument desc = position out of range
	`)[1:], s.buf.String())
}
