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

var testEffectGain = &vsrpc.VsEffectConfig{
	EffectKey: 5,
	Disabled:  false,
	Effect: &vsrpc.VsEffectConfig_Gain{
		Gain: &vsrpc.VsGainEffect{ChannelGains: []float64{0.9, 0.9}},
	},
}

var testEffectGainKey3 = &vsrpc.VsEffectConfig{
	EffectKey: 3,
	Disabled:  false,
	Effect: &vsrpc.VsEffectConfig_Gain{
		Gain: &vsrpc.VsGainEffect{ChannelGains: []float64{0.9, 0.9}},
	},
}

var testFlowTwoEffects = &vsrpc.VsFlowConfig{
	Route: nil,
	EffectChain: []*vsrpc.VsEffectConfig{
		{
			EffectKey: 1,
			Effect: &vsrpc.VsEffectConfig_Gain{
				Gain: &vsrpc.VsGainEffect{ChannelGains: []float64{0.9}},
			},
		},
		{
			EffectKey: 2,
			Effect: &vsrpc.VsEffectConfig_Gain{
				Gain: &vsrpc.VsGainEffect{ChannelGains: []float64{0.8}},
			},
		},
	},
}

var testFlowEmpty = &vsrpc.VsFlowConfig{}

type EffectAddSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestEffectAdd(t *testing.T) {
	suite.Run(t, new(EffectAddSuite))
}

func (s *EffectAddSuite) SetupSuite() {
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

func (s *EffectAddSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EffectAddSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *EffectAddSuite) run(args ...string) int {
	return commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "effect", "add"}, args...),
	})
}

func (s *EffectAddSuite) TestAppendAutoKey() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(testFlowTwoEffects, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsInsertEffectRequest) bool {
			return req.GetChainPosition() == 2 &&
				req.GetEffectConfig().GetEffectKey() == 3
		})).
		Return(testEffectGainKey3, nil).
		Once()

	code := s.run("-D", "input", "gain", "--chans", "0.9,0.9")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    3
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}

func (s *EffectAddSuite) TestExplicitPos() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(testFlowTwoEffects, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsInsertEffectRequest) bool {
			return req.GetChainPosition() == 0
		})).
		Return(testEffectGainKey3, nil).
		Once()

	code := s.run("-D", "input", "--pos", "0", "gain", "--chans", "0.9,0.9")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    3
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}

func (s *EffectAddSuite) TestExplicitKey() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(testFlowTwoEffects, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsInsertEffectRequest) bool {
			return req.GetEffectConfig().GetEffectKey() == 7 &&
				req.GetChainPosition() == 2
		})).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "input", "gain", "-k", "7", "--chans", "0.9,0.9")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    5
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}

func (s *EffectAddSuite) TestJSON() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(testFlowEmpty, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.Anything).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "input", "--json", "gain", "--chans", "0.9,0.9")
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

func (s *EffectAddSuite) TestOutputDirection() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsQueryFlowRequest) bool {
			return req.GetFlowSelector().GetDirection() ==
				vsrpc.VsDirection_VS_DIRECTION_OUTPUT
		})).
		Return(testFlowEmpty, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsInsertEffectRequest) bool {
			return req.GetFlowSelector().GetDirection() ==
				vsrpc.VsDirection_VS_DIRECTION_OUTPUT
		})).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "output", "gain", "--chans", "0.9,0.9")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    5
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}

func (s *EffectAddSuite) TestDuplicateKey() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(testFlowEmpty, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.AlreadyExists, "effect already exists")).
		Once()

	code := s.run("-D", "input", "gain", "-k", "5", "--chans", "0.9,0.9")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO InsertEffect: resource already exists
		failed to insert effect: rpc error: code = AlreadyExists desc = effect already exists
	`)[1:], s.buf.String())
}

func (s *EffectAddSuite) TestPosOutOfRange() {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(testFlowEmpty, nil).
		Once()
	s.server.Engine.EXPECT().
		InsertEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.InvalidArgument, "position out of range")).
		Once()

	code := s.run("-D", "input", "--pos", "99", "gain", "--chans", "0.9,0.9")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO InsertEffect: invalid request
		failed to insert effect: rpc error: code = InvalidArgument desc = position out of range
	`)[1:], s.buf.String())
}
