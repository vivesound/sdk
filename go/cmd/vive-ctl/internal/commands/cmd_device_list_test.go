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

var testListDevicesResponse = &vsrpc.VsDeviceList{
	InputDevices: []*vsrpc.VsDevice{
		{
			Uid:         "di:a3f2c:1b8e4:00000:7e91b",
			Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_COREAUDIO,
			SystemName:  "AppleHDA Microphone",
			DisplayName: "Built-in Microphone",
			FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_INPUT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_DEFAULT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BUILTIN),
		},
		{
			Uid:         "di:7b904:2c5f1:00000:c5d38",
			Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI,
			SystemName:  "Headset Microphone",
			DisplayName: "Headset Microphone",
			FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_INPUT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_HEADSET),
		},
		{
			Uid:         "di:e5d81:3a7d0:00000:2f406",
			Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI,
			SystemName:  "Bluetooth Microphone",
			DisplayName: "Bluetooth Microphone",
			FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_INPUT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BLUETOOTH),
		},
	},
	OutputDevices: []*vsrpc.VsDevice{
		{
			Uid:         "do:c1e49:4f8b2:00000:8a7f3",
			Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_COREAUDIO,
			SystemName:  "AppleHDA Speaker",
			DisplayName: "Built-in Speaker",
			FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_OUTPUT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_DEFAULT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BUILTIN),
		},
		{
			Uid:         "do:6a3f7:5d0c9:00000:b0d52",
			Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI,
			SystemName:  "Headset Speaker",
			DisplayName: "Headset Speaker",
			FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_OUTPUT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_HEADSET),
		},
		{
			Uid:         "do:9d2b0:6e3a1:00000:43e1c",
			Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI,
			SystemName:  "Bluetooth Speaker",
			DisplayName: "Bluetooth Speaker",
			FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_OUTPUT) |
				uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BLUETOOTH),
		},
	},
}

type ListDevicesSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestListDevices(t *testing.T) {
	suite.Run(t, new(ListDevicesSuite))
}

func (s *ListDevicesSuite) SetupSuite() {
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

func (s *ListDevicesSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *ListDevicesSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *ListDevicesSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *ListDevicesSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *ListDevicesSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "device", "list"}, args...),
	})
}

func (s *ListDevicesSuite) TestLong() {
	s.run("--long")
	s.Equal(dedent.Dedent(`
		* Input devices:
		    UID:           di:e5d81:3a7d0:00000:2f406
		    Display Name:  Bluetooth Microphone
		    System Name:   Bluetooth Microphone
		    Driver:        WASAPI
		    Features:      Input|Bluetooth

		    UID:           di:a3f2c:1b8e4:00000:7e91b
		    Display Name:  Built-in Microphone
		    System Name:   AppleHDA Microphone
		    Driver:        CoreAudio
		    Features:      Input|Default|Builtin

		    UID:           di:7b904:2c5f1:00000:c5d38
		    Display Name:  Headset Microphone
		    System Name:   Headset Microphone
		    Driver:        WASAPI
		    Features:      Input|Headset

		* Output devices:
		    UID:           do:9d2b0:6e3a1:00000:43e1c
		    Display Name:  Bluetooth Speaker
		    System Name:   Bluetooth Speaker
		    Driver:        WASAPI
		    Features:      Output|Bluetooth

		    UID:           do:c1e49:4f8b2:00000:8a7f3
		    Display Name:  Built-in Speaker
		    System Name:   AppleHDA Speaker
		    Driver:        CoreAudio
		    Features:      Output|Default|Builtin

		    UID:           do:6a3f7:5d0c9:00000:b0d52
		    Display Name:  Headset Speaker
		    System Name:   Headset Speaker
		    Driver:        WASAPI
		    Features:      Output|Headset
	`)[1:], s.buf.String())
}

func (s *ListDevicesSuite) TestShort() {
	s.run()
	s.Equal(dedent.Dedent(`
		UID                         NAME                  DRIVER     FEATURES
		di:e5d81:3a7d0:00000:2f406  Bluetooth Microphone  WASAPI     Input|Bluetooth
		di:a3f2c:1b8e4:00000:7e91b  Built-in Microphone   CoreAudio  Input|Default|Builtin
		di:7b904:2c5f1:00000:c5d38  Headset Microphone    WASAPI     Input|Headset
		do:9d2b0:6e3a1:00000:43e1c  Bluetooth Speaker     WASAPI     Output|Bluetooth
		do:c1e49:4f8b2:00000:8a7f3  Built-in Speaker      CoreAudio  Output|Default|Builtin
		do:6a3f7:5d0c9:00000:b0d52  Headset Speaker       WASAPI     Output|Headset
	`)[1:], s.buf.String())
}

func (s *ListDevicesSuite) TestShortNoHeader() {
	s.run("--no-header")
	s.Equal(dedent.Dedent(`
		di:e5d81:3a7d0:00000:2f406  Bluetooth Microphone  WASAPI     Input|Bluetooth
		di:a3f2c:1b8e4:00000:7e91b  Built-in Microphone   CoreAudio  Input|Default|Builtin
		di:7b904:2c5f1:00000:c5d38  Headset Microphone    WASAPI     Input|Headset
		do:9d2b0:6e3a1:00000:43e1c  Bluetooth Speaker     WASAPI     Output|Bluetooth
		do:c1e49:4f8b2:00000:8a7f3  Built-in Speaker      CoreAudio  Output|Default|Builtin
		do:6a3f7:5d0c9:00000:b0d52  Headset Speaker       WASAPI     Output|Headset
	`)[1:], s.buf.String())
}

func (s *ListDevicesSuite) TestJSON() {
	s.run("--json")
	s.Equal(dedent.Dedent(`
		{
		  "input": [
		    {
		      "uid": "di:e5d81:3a7d0:00000:2f406",
		      "driver": "wasapi",
		      "system_name": "Bluetooth Microphone",
		      "display_name": "Bluetooth Microphone",
		      "features": [
		        "input",
		        "bluetooth"
		      ]
		    },
		    {
		      "uid": "di:a3f2c:1b8e4:00000:7e91b",
		      "driver": "core_audio",
		      "system_name": "AppleHDA Microphone",
		      "display_name": "Built-in Microphone",
		      "features": [
		        "input",
		        "default",
		        "builtin"
		      ]
		    },
		    {
		      "uid": "di:7b904:2c5f1:00000:c5d38",
		      "driver": "wasapi",
		      "system_name": "Headset Microphone",
		      "display_name": "Headset Microphone",
		      "features": [
		        "input",
		        "headset"
		      ]
		    }
		  ],
		  "output": [
		    {
		      "uid": "do:9d2b0:6e3a1:00000:43e1c",
		      "driver": "wasapi",
		      "system_name": "Bluetooth Speaker",
		      "display_name": "Bluetooth Speaker",
		      "features": [
		        "output",
		        "bluetooth"
		      ]
		    },
		    {
		      "uid": "do:c1e49:4f8b2:00000:8a7f3",
		      "driver": "core_audio",
		      "system_name": "AppleHDA Speaker",
		      "display_name": "Built-in Speaker",
		      "features": [
		        "output",
		        "default",
		        "builtin"
		      ]
		    },
		    {
		      "uid": "do:6a3f7:5d0c9:00000:b0d52",
		      "driver": "wasapi",
		      "system_name": "Headset Speaker",
		      "display_name": "Headset Speaker",
		      "features": [
		        "output",
		        "headset"
		      ]
		    }
		  ]
		}
	`)[1:], s.buf.String())
}

func (s *ListDevicesSuite) TestJSONParse() {
	s.run("--json")

	var got map[string]interface{}
	s.Require().NoError(json.Unmarshal([]byte(s.buf.String()), &got))

	expected := map[string]interface{}{
		"input": []interface{}{
			map[string]interface{}{
				"uid":          "di:e5d81:3a7d0:00000:2f406",
				"driver":       "wasapi",
				"system_name":  "Bluetooth Microphone",
				"display_name": "Bluetooth Microphone",
				"features":     []interface{}{"input", "bluetooth"},
			},
			map[string]interface{}{
				"uid":          "di:a3f2c:1b8e4:00000:7e91b",
				"driver":       "core_audio",
				"system_name":  "AppleHDA Microphone",
				"display_name": "Built-in Microphone",
				"features":     []interface{}{"input", "default", "builtin"},
			},
			map[string]interface{}{
				"uid":          "di:7b904:2c5f1:00000:c5d38",
				"driver":       "wasapi",
				"system_name":  "Headset Microphone",
				"display_name": "Headset Microphone",
				"features":     []interface{}{"input", "headset"},
			},
		},
		"output": []interface{}{
			map[string]interface{}{
				"uid":          "do:9d2b0:6e3a1:00000:43e1c",
				"driver":       "wasapi",
				"system_name":  "Bluetooth Speaker",
				"display_name": "Bluetooth Speaker",
				"features":     []interface{}{"output", "bluetooth"},
			},
			map[string]interface{}{
				"uid":          "do:c1e49:4f8b2:00000:8a7f3",
				"driver":       "core_audio",
				"system_name":  "AppleHDA Speaker",
				"display_name": "Built-in Speaker",
				"features":     []interface{}{"output", "default", "builtin"},
			},
			map[string]interface{}{
				"uid":          "do:6a3f7:5d0c9:00000:b0d52",
				"driver":       "wasapi",
				"system_name":  "Headset Speaker",
				"display_name": "Headset Speaker",
				"features":     []interface{}{"output", "headset"},
			},
		},
	}
	s.Equal(expected, got)
}

// TestOnlyInput verifies that --match input shows only input devices
// and hides the output section entirely, across all output formats.
func (s *ListDevicesSuite) TestOnlyInput() {
	s.Run("Long", func() {
		s.run("--match", "input", "--long")
		s.Equal(dedent.Dedent(`
			* Input devices:
			    UID:           di:e5d81:3a7d0:00000:2f406
			    Display Name:  Bluetooth Microphone
			    System Name:   Bluetooth Microphone
			    Driver:        WASAPI
			    Features:      Input|Bluetooth

			    UID:           di:a3f2c:1b8e4:00000:7e91b
			    Display Name:  Built-in Microphone
			    System Name:   AppleHDA Microphone
			    Driver:        CoreAudio
			    Features:      Input|Default|Builtin

			    UID:           di:7b904:2c5f1:00000:c5d38
			    Display Name:  Headset Microphone
			    System Name:   Headset Microphone
			    Driver:        WASAPI
			    Features:      Input|Headset
		`)[1:], s.buf.String())
	})

	s.Run("Short", func() {
		s.run("--match", "input")
		s.Equal(dedent.Dedent(`
			UID                         NAME                  DRIVER     FEATURES
			di:e5d81:3a7d0:00000:2f406  Bluetooth Microphone  WASAPI     Input|Bluetooth
			di:a3f2c:1b8e4:00000:7e91b  Built-in Microphone   CoreAudio  Input|Default|Builtin
			di:7b904:2c5f1:00000:c5d38  Headset Microphone    WASAPI     Input|Headset
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("--match", "input", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "input": [
			    {
			      "uid": "di:e5d81:3a7d0:00000:2f406",
			      "driver": "wasapi",
			      "system_name": "Bluetooth Microphone",
			      "display_name": "Bluetooth Microphone",
			      "features": [
			        "input",
			        "bluetooth"
			      ]
			    },
			    {
			      "uid": "di:a3f2c:1b8e4:00000:7e91b",
			      "driver": "core_audio",
			      "system_name": "AppleHDA Microphone",
			      "display_name": "Built-in Microphone",
			      "features": [
			        "input",
			        "default",
			        "builtin"
			      ]
			    },
			    {
			      "uid": "di:7b904:2c5f1:00000:c5d38",
			      "driver": "wasapi",
			      "system_name": "Headset Microphone",
			      "display_name": "Headset Microphone",
			      "features": [
			        "input",
			        "headset"
			      ]
			    }
			  ],
			  "output": []
			}
		`)[1:], s.buf.String())
	})
}

// TestOnlyOutput verifies that --match output shows only output devices
// and hides the input section entirely, across all output formats.
func (s *ListDevicesSuite) TestOnlyOutput() {
	s.Run("Long", func() {
		s.run("--match", "output", "--long")
		s.Equal(dedent.Dedent(`
			* Output devices:
			    UID:           do:9d2b0:6e3a1:00000:43e1c
			    Display Name:  Bluetooth Speaker
			    System Name:   Bluetooth Speaker
			    Driver:        WASAPI
			    Features:      Output|Bluetooth

			    UID:           do:c1e49:4f8b2:00000:8a7f3
			    Display Name:  Built-in Speaker
			    System Name:   AppleHDA Speaker
			    Driver:        CoreAudio
			    Features:      Output|Default|Builtin

			    UID:           do:6a3f7:5d0c9:00000:b0d52
			    Display Name:  Headset Speaker
			    System Name:   Headset Speaker
			    Driver:        WASAPI
			    Features:      Output|Headset
		`)[1:], s.buf.String())
	})

	s.Run("Short", func() {
		s.run("--match", "output")
		s.Equal(dedent.Dedent(`
			UID                         NAME               DRIVER     FEATURES
			do:9d2b0:6e3a1:00000:43e1c  Bluetooth Speaker  WASAPI     Output|Bluetooth
			do:c1e49:4f8b2:00000:8a7f3  Built-in Speaker   CoreAudio  Output|Default|Builtin
			do:6a3f7:5d0c9:00000:b0d52  Headset Speaker    WASAPI     Output|Headset
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("--match", "output", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "input": [],
			  "output": [
			    {
			      "uid": "do:9d2b0:6e3a1:00000:43e1c",
			      "driver": "wasapi",
			      "system_name": "Bluetooth Speaker",
			      "display_name": "Bluetooth Speaker",
			      "features": [
			        "output",
			        "bluetooth"
			      ]
			    },
			    {
			      "uid": "do:c1e49:4f8b2:00000:8a7f3",
			      "driver": "core_audio",
			      "system_name": "AppleHDA Speaker",
			      "display_name": "Built-in Speaker",
			      "features": [
			        "output",
			        "default",
			        "builtin"
			      ]
			    },
			    {
			      "uid": "do:6a3f7:5d0c9:00000:b0d52",
			      "driver": "wasapi",
			      "system_name": "Headset Speaker",
			      "display_name": "Headset Speaker",
			      "features": [
			        "output",
			        "headset"
			      ]
			    }
			  ]
			}
		`)[1:], s.buf.String())
	})
}

// TestEmptyResult verifies that when no devices match the filter,
// each output format handles the empty set correctly.
func (s *ListDevicesSuite) TestEmptyResult() {
	s.Run("Long", func() {
		s.run("--match", "usb", "--long")
		s.Equal(dedent.Dedent(`
			No matching devices.
		`)[1:], s.buf.String())
	})

	s.Run("Short", func() {
		s.run("--match", "usb")
		s.Equal(dedent.Dedent(`
			UID  NAME  DRIVER  FEATURES
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("--match", "usb", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "input": [],
			  "output": []
			}
		`)[1:], s.buf.String())
	})
}

// TestMatchMultiple verifies that multiple --match flags are ORed: devices
// matching any of the given features are shown in both sections.
func (s *ListDevicesSuite) TestMatchMultiple() {
	s.run("--match", "headset", "--match", "bluetooth")
	s.Equal(dedent.Dedent(`
		UID                         NAME                  DRIVER  FEATURES
		di:e5d81:3a7d0:00000:2f406  Bluetooth Microphone  WASAPI  Input|Bluetooth
		di:7b904:2c5f1:00000:c5d38  Headset Microphone    WASAPI  Input|Headset
		do:9d2b0:6e3a1:00000:43e1c  Bluetooth Speaker     WASAPI  Output|Bluetooth
		do:6a3f7:5d0c9:00000:b0d52  Headset Speaker       WASAPI  Output|Headset
	`)[1:], s.buf.String())
}

// TestExcludeMultiple verifies that multiple --exclude flags are ORed: devices
// matching any of the given features are hidden, leaving both sections present.
func (s *ListDevicesSuite) TestExcludeMultiple() {
	s.run("--exclude", "headset", "--exclude", "bluetooth")
	s.Equal(dedent.Dedent(`
		UID                         NAME                 DRIVER     FEATURES
		di:a3f2c:1b8e4:00000:7e91b  Built-in Microphone  CoreAudio  Input|Default|Builtin
		do:c1e49:4f8b2:00000:8a7f3  Built-in Speaker     CoreAudio  Output|Default|Builtin
	`)[1:], s.buf.String())
}

// TestMatchAndExclude verifies that --match and --exclude can be combined:
// only headset devices survive the match, then input devices are excluded,
// leaving the input section hidden and only the headset output device shown.
func (s *ListDevicesSuite) TestMatchAndExclude() {
	s.run("--match", "headset", "--exclude", "input")
	s.Equal(dedent.Dedent(`
		UID                         NAME             DRIVER  FEATURES
		do:6a3f7:5d0c9:00000:b0d52  Headset Speaker  WASAPI  Output|Headset
	`)[1:], s.buf.String())
}
