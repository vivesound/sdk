// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"encoding/json"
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

var testFlowConfigResponse = &vsrpc.VsFlowConfig{
	Route: &vsrpc.VsRoute{DeviceUid: "di:a3f2c:1b8e4:00000:7e91b"},
	EffectChain: []*vsrpc.VsEffectConfig{
		{
			EffectKey: 1,
			Effect: &vsrpc.VsEffectConfig_NoiseReduction{
				NoiseReduction: &vsrpc.VsNoiseReductionEffect{
					Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
				},
			},
		},
		{
			EffectKey: 2,
			Effect: &vsrpc.VsEffectConfig_Captioning{
				Captioning: &vsrpc.VsCaptioningEffect{
					LanguageCode: "en-US",
				},
			},
		},
	},
}

var testFlowConfigNoRoute = &vsrpc.VsFlowConfig{
	Route: nil,
	EffectChain: []*vsrpc.VsEffectConfig{
		{
			EffectKey: 1,
			Effect: &vsrpc.VsEffectConfig_NoiseReduction{
				NoiseReduction: &vsrpc.VsNoiseReductionEffect{
					Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
				},
			},
		},
	},
}

var testFlowConfigNoEffects = &vsrpc.VsFlowConfig{
	Route:       &vsrpc.VsRoute{DeviceUid: "di:a3f2c:1b8e4:00000:7e91b"},
	EffectChain: nil,
}

type FlowSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestFlow(t *testing.T) {
	suite.Run(t, new(FlowSuite))
}

func (s *FlowSuite) SetupSuite() {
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
		ListDevices(mock.Anything, &vsrpc.VsListDevicesRequest{
			SessionToken: "test-token",
		}).
		Return(testListDevicesResponse, nil).
		Maybe()
}

func (s *FlowSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *FlowSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *FlowSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *FlowSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *FlowSuite) runQuery(response *vsrpc.VsFlowConfig, args ...string) {
	s.server.Engine.EXPECT().
		QueryFlow(mock.Anything, mock.Anything).
		Return(response, nil).
		Once()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "flow", "query"}, args...),
	})
}

func (s *FlowSuite) runConfigure(response *vsrpc.VsFlowConfig, args ...string) {
	s.server.Engine.EXPECT().
		ConfigureFlow(mock.Anything, mock.Anything).
		Return(response, nil).
		Once()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "flow", "configure"}, args...),
	})
}

func (s *FlowSuite) TestQueryShort() {
	s.runQuery(testFlowConfigResponse, "-D", "input")
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b
		Effects:
		  1  noise_reduction  --mode=rnn
		  2  captioning       --lang=en-US
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestQueryLong() {
	s.runQuery(testFlowConfigResponse, "-D", "input", "--long")
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b (Built-in Microphone)
		Effects:
		* Type:  noise_reduction
		  Key:   1
		  Mode:  "rnn"

		* Type:  captioning
		  Key:   2
		  Lang:  "en-US"
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestQueryJSON() {
	s.runQuery(testFlowConfigResponse, "-D", "input", "--json")
	s.Equal(dedent.Dedent(`
		{
		  "route": {
		    "device_uid": "di:a3f2c:1b8e4:00000:7e91b"
		  },
		  "effect_chain": [
		    {
		      "effect_key": 1,
		      "noise_reduction": {
		        "mode": "rnn"
		      }
		    },
		    {
		      "effect_key": 2,
		      "captioning": {
		        "language_code": "en-US"
		      }
		    }
		  ]
		}
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestQueryJSONParse() {
	s.runQuery(testFlowConfigResponse, "-D", "input", "--json")

	var got map[string]interface{}
	s.Require().NoError(json.Unmarshal([]byte(s.buf.String()), &got))

	s.Equal(map[string]interface{}{
		"route": map[string]interface{}{
			"device_uid": "di:a3f2c:1b8e4:00000:7e91b",
		},
		"effect_chain": []interface{}{
			map[string]interface{}{
				"effect_key": float64(1),
				"noise_reduction": map[string]interface{}{
					"mode": "rnn",
				},
			},
			map[string]interface{}{
				"effect_key": float64(2),
				"captioning": map[string]interface{}{
					"language_code": "en-US",
				},
			},
		},
	}, got)
}

func (s *FlowSuite) TestQueryNoRoute() {
	s.runQuery(testFlowConfigNoRoute, "-D", "input")
	s.Equal(dedent.Dedent(`
		Route: (none)
		Effects:
		  1  noise_reduction  --mode=rnn
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestQueryNoEffects() {
	s.runQuery(testFlowConfigNoEffects, "-D", "input")
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b
		Effects: (none)
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestQueryOutputDirection() {
	s.runQuery(testFlowConfigResponse, "-D", "output")
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b
		Effects:
		  1  noise_reduction  --mode=rnn
		  2  captioning       --lang=en-US
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestConfigureShort() {
	s.runConfigure(testFlowConfigResponse,
		"-D", "input",
		"-r", "di:a3f2c:1b8e4:00000:7e91b",
		"nr", "-m=rnn",
		"cap", "-l=en-US",
	)
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b
		Effects:
		  1  noise_reduction  --mode=rnn
		  2  captioning       --lang=en-US
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestConfigureLong() {
	s.runConfigure(testFlowConfigResponse,
		"-D", "input",
		"-r", "di:a3f2c:1b8e4:00000:7e91b",
		"noise_reduction", "--mode=rnn",
	)
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b
		Effects:
		  1  noise_reduction  --mode=rnn
		  2  captioning       --lang=en-US
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestConfigureJSON() {
	s.runConfigure(testFlowConfigResponse,
		"-D", "output",
		"-r", "di:a3f2c:1b8e4:00000:7e91b",
		"--json",
	)
	s.Equal(dedent.Dedent(`
		{
		  "route": {
		    "device_uid": "di:a3f2c:1b8e4:00000:7e91b"
		  },
		  "effect_chain": [
		    {
		      "effect_key": 1,
		      "noise_reduction": {
		        "mode": "rnn"
		      }
		    },
		    {
		      "effect_key": 2,
		      "captioning": {
		        "language_code": "en-US"
		      }
		    }
		  ]
		}
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestConfigureRouteOnly() {
	s.runConfigure(testFlowConfigNoEffects,
		"-D", "output",
		"-r", "di:a3f2c:1b8e4:00000:7e91b",
	)
	s.Equal(dedent.Dedent(`
		Route: di:a3f2c:1b8e4:00000:7e91b
		Effects: (none)
	`)[1:], s.buf.String())
}

func (s *FlowSuite) TestConfigureEffectsOnly() {
	s.runConfigure(testFlowConfigNoRoute,
		"-D", "input",
		"nr", "-m=rnn",
	)
	s.Equal(dedent.Dedent(`
		Route: (none)
		Effects:
		  1  noise_reduction  --mode=rnn
	`)[1:], s.buf.String())
}
