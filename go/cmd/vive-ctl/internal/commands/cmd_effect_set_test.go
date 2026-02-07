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

type EffectSetSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestEffectSet(t *testing.T) {
	suite.Run(t, new(EffectSetSuite))
}

func (s *EffectSetSuite) SetupSuite() {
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

func (s *EffectSetSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EffectSetSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *EffectSetSuite) run(args ...string) int {
	return commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "effect", "set"}, args...),
	})
}

func (s *EffectSetSuite) TestSet() {
	s.server.Engine.EXPECT().
		ConfigureEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsConfigureEffectRequest) bool {
			return req.GetEffectConfig().GetEffectKey() == 5
		})).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "input", "gain", "-k", "5", "--chans", "0.9,0.9")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:   gain
		  Key:    5
		  Chans:  [0.9, 0.9]
	`)[1:], s.buf.String())
}

func (s *EffectSetSuite) TestTypeChange() {
	nrEffect := &vsrpc.VsEffectConfig{
		EffectKey: 5,
		Disabled:  false,
		Effect: &vsrpc.VsEffectConfig_NoiseReduction{
			NoiseReduction: &vsrpc.VsNoiseReductionEffect{
				Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
			},
		},
	}

	s.server.Engine.EXPECT().
		ConfigureEffect(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsConfigureEffectRequest) bool {
			return req.GetEffectConfig().GetEffectKey() == 5 &&
				req.GetEffectConfig().GetNoiseReduction() != nil
		})).
		Return(nrEffect, nil).
		Once()

	code := s.run("-D", "input", "nr", "-k", "5", "--mode", "rnn")
	s.Equal(0, code)
	s.Equal(dedent.Dedent(`
		* Type:  noise_reduction
		  Key:   5
		  Mode:  "rnn"
	`)[1:], s.buf.String())
}

func (s *EffectSetSuite) TestJSON() {
	s.server.Engine.EXPECT().
		ConfigureEffect(mock.Anything, mock.Anything).
		Return(testEffectGain, nil).
		Once()

	code := s.run("-D", "input", "--json", "gain", "-k", "5", "--chans", "0.9,0.9")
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

func (s *EffectSetSuite) TestMissingKey() {
	code := s.run("-D", "input", "gain", "--chans", "0.9,0.9")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO effect key is required for 'set' (pass -k/--key on the effect, e.g. "gain -k 5 ...")
	`)[1:], s.buf.String())
}

func (s *EffectSetSuite) TestNotFound() {
	s.server.Engine.EXPECT().
		ConfigureEffect(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.NotFound, "effect not found")).
		Once()

	code := s.run("-D", "input", "gain", "-k", "5", "--chans", "0.9,0.9")
	s.NotEqual(0, code)
	s.Equal(dedent.Dedent(`
		ERRO ConfigureEffect: resource not found
		failed to configure effect: rpc error: code = NotFound desc = effect not found
	`)[1:], s.buf.String())
}
