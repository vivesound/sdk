// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type DefsSuite struct {
	suite.Suite
}

func TestDefs(t *testing.T) {
	suite.Run(t, new(DefsSuite))
}

func (s *DefsSuite) TestPascalToSnake() {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"Input", "input"},
		{"Output", "output"},
		{"Default", "default"},
		{"Bluetooth", "bluetooth"},
		{"Airplay", "airplay"},
		{"Thunderbolt", "thunderbolt"},
		{"DisplayPort", "display_port"},
		{"CoreAudio", "core_audio"},
		{"HDMI", "hdmi"},
		{"USB", "usb"},
		{"WASAPI", "wasapi"},
	}

	for _, tc := range tests {
		s.Run(tc.input, func() {
			s.Equal(tc.expected, pascalToSnake(tc.input))
		})
	}
}

func (s *DefsSuite) TestDeviceFeatureToString() {
	tests := []struct {
		feature  DeviceFeature
		expected string
	}{
		{0, "Unspecified"},
		{DeviceFeatureInput, "Input"},
		{DeviceFeatureOutput, "Output"},
		{DeviceFeatureDefault, "Default"},
		{DeviceFeatureBluetooth, "Bluetooth"},
		{DeviceFeatureInput | DeviceFeatureOutput, "Input|Output"},
		{DeviceFeatureInput | DeviceFeatureDefault | DeviceFeatureBuiltin, "Input|Default|Builtin"},
		{MaxDeviceFeature, "Unspecified"},
	}

	for _, tc := range tests {
		s.Run(tc.expected, func() {
			s.Equal(tc.expected, tc.feature.String())
		})
	}
}

func (s *DefsSuite) TestDeviceFeatureToJSON() {
	tests := []struct {
		feature  DeviceFeature
		expected string
	}{
		{0, `[]`},
		{DeviceFeatureInput, `["input"]`},
		{DeviceFeatureOutput, `["output"]`},
		{DeviceFeatureBluetooth, `["bluetooth"]`},
		{DeviceFeatureInput | DeviceFeatureOutput, `["input","output"]`},
		{DeviceFeatureInput | DeviceFeatureDefault | DeviceFeatureBuiltin,
			`["input","default","builtin"]`},
		{DeviceFeatureUSB, `["usb"]`},
		{DeviceFeatureHDMI, `["hdmi"]`},
		{DeviceFeatureDisplayPort, `["display_port"]`},
	}

	for _, tc := range tests {
		s.Run(tc.expected, func() {
			data, err := tc.feature.MarshalJSON()
			s.Require().NoError(err)
			s.Equal(tc.expected, string(data))
		})
	}
}
