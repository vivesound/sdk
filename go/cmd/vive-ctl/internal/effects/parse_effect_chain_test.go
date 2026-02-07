// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects_test

import (
	"testing"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
	"vivesound.com/sdk/go/vsapi"
)

type ParseEffectChainSuite struct {
	suite.Suite
}

func TestParseEffectChain(t *testing.T) {
	suite.Run(t, new(ParseEffectChainSuite))
}

func (s *ParseEffectChainSuite) TestSingle() {
	chain, err := effects.ParseEffectChain([]string{"gain", "--chans", "0.9,0.9"})
	s.Require().NoError(err)
	s.Require().Len(chain, 1)
	s.Equal(uint32(0), chain[0].EffectKey)
	s.Equal(&vsapi.GainEffect{ChannelGains: []float64{0.9, 0.9}}, chain[0].Gain)
}

func (s *ParseEffectChainSuite) TestMultipleEffects() {
	chain, err := effects.ParseEffectChain([]string{
		"gain", "--chans", "0.9,0.9",
		"nr", "--mode", "rnn",
		"cap", "--lang", "en-US",
	})
	s.Require().NoError(err)
	s.Require().Len(chain, 3)

	s.Equal(uint32(0), chain[0].EffectKey)
	s.Equal(&vsapi.GainEffect{ChannelGains: []float64{0.9, 0.9}}, chain[0].Gain)

	s.Equal(uint32(0), chain[1].EffectKey)
	s.Equal(&vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}, chain[1].NoiseReduction)

	s.Equal(uint32(0), chain[2].EffectKey)
	s.Equal(&vsapi.CaptioningEffect{LanguageCode: "en-US"}, chain[2].Captioning)
}

func (s *ParseEffectChainSuite) TestAllEffectTypes() {
	chain, err := effects.ParseEffectChain([]string{
		"gain",
		"eq",
		"nr",
		"drc",
		"cap",
		"plug",
	})
	s.Require().NoError(err)
	s.Require().Len(chain, 6)

	s.NotNil(chain[0].Gain)
	s.NotNil(chain[1].Equalizer)
	s.NotNil(chain[2].NoiseReduction)
	s.NotNil(chain[3].RangeCompression)
	s.NotNil(chain[4].Captioning)
	s.NotNil(chain[5].Plugin)

	for _, ec := range chain {
		s.Equal(uint32(0), ec.EffectKey)
	}
}

func (s *ParseEffectChainSuite) TestPlugin() {
	s.Run("FullName", func() {
		chain, err := effects.ParseEffectChain([]string{"plugin", "--uid", "pn:d14c2:9df42:e4750:0b375"})
		s.Require().NoError(err)
		s.Require().Len(chain, 1)
		s.Require().NotNil(chain[0].Plugin)
		s.Equal("pn:d14c2:9df42:e4750:0b375", chain[0].Plugin.PluginUID)
		s.Nil(chain[0].Plugin.CustomConfig)
	})

	s.Run("Alias", func() {
		chain, err := effects.ParseEffectChain([]string{"plug", "-u", "pn:d14c2:9df42:e4750:0b375"})
		s.Require().NoError(err)
		s.Require().Len(chain, 1)
		s.Require().NotNil(chain[0].Plugin)
		s.Equal("pn:d14c2:9df42:e4750:0b375", chain[0].Plugin.PluginUID)
		s.Nil(chain[0].Plugin.CustomConfig)
	})

	s.Run("CustomConfig", func() {
		protoset := writeTestProtoset(s.T())
		chain, err := effects.ParseEffectChain([]string{
			"plugin", "--uid", "pn:d14c2:9df42:e4750:0b375",
			"--protoset", protoset,
			"--msg-type", "vivetest.Config",
			"--msg-json", `{"value":"hi"}`,
		})
		s.Require().NoError(err)
		s.Require().Len(chain, 1)
		s.Require().NotNil(chain[0].Plugin)
		s.Equal("pn:d14c2:9df42:e4750:0b375", chain[0].Plugin.PluginUID)
		s.Require().NotNil(chain[0].Plugin.CustomConfig)
		s.Equal("type.googleapis.com/vivetest.Config", chain[0].Plugin.CustomConfig.GetTypeUrl())
	})

	s.Run("PartialCustomConfig", func() {
		_, err := effects.ParseEffectChain([]string{
			"plugin", "--uid", "pn:d14c2:9df42:e4750:0b375", "--protoset", "some.protoset",
		})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				plugin: Custom config requires all of --protoset, --msg-type, --msg-json (or none)`)[1:],
			err.Error(),
		)
	})
}

func (s *ParseEffectChainSuite) TestKeys() {
	s.Run("Explicit", func() {
		chain, err := effects.ParseEffectChain([]string{
			"gain", "-k", "10",
			"nr", "-k", "20",
		})
		s.Require().NoError(err)
		s.Require().Len(chain, 2)
		s.Equal(uint32(10), chain[0].EffectKey)
		s.Equal(uint32(20), chain[1].EffectKey)
	})

	s.Run("Mixed", func() {
		chain, err := effects.ParseEffectChain([]string{
			"gain", "-k", "10", "--chans", "0.9,0.9",
			"nr", "--mode", "rnn",
			"cap", "-k", "20", "--lang", "en-US",
		})
		s.Require().NoError(err)
		s.Require().Len(chain, 3)
		s.Equal(uint32(10), chain[0].EffectKey)
		s.Equal(uint32(0), chain[1].EffectKey)
		s.Equal(uint32(20), chain[2].EffectKey)
	})
}

func (s *ParseEffectChainSuite) TestFullNameAndAlias() {
	chain, err := effects.ParseEffectChain([]string{
		"equalizer", "--bands", "100.0",
		"noise_reduction",
		"range_compression", "--boost", "1.0",
		"captioning", "--lang", "es-ES",
	})
	s.Require().NoError(err)
	s.Require().Len(chain, 4)
	s.NotNil(chain[0].Equalizer)
	s.NotNil(chain[1].NoiseReduction)
	s.NotNil(chain[2].RangeCompression)
	s.NotNil(chain[3].Captioning)
}

func (s *ParseEffectChainSuite) TestEffectFlags() {
	s.Run("Gain", func() {
		chain, err := effects.ParseEffectChain([]string{"gain", "-c", "1.0,0.8,0.6"})
		s.Require().NoError(err)
		s.Require().Len(chain, 1)
		s.Equal([]float64{1.0, 0.8, 0.6}, chain[0].Gain.ChannelGains)
	})

	s.Run("Equalizer", func() {
		chain, err := effects.ParseEffectChain([]string{
			"eq", "-b", "100.0,500.0,2000.0", "-g", "1.0,-1.0,2.0",
		})
		s.Require().NoError(err)
		s.Require().Len(chain, 1)
		s.Equal([]float64{100.0, 500.0, 2000.0}, chain[0].Equalizer.BandFrequencies)
		s.Equal([]float64{1.0, -1.0, 2.0}, chain[0].Equalizer.BandGains)
	})

	s.Run("RangeCompression", func() {
		chain, err := effects.ParseEffectChain([]string{
			"drc", "--boost", "2.5", "--ratio", "4.0", "-l", "70.0,75.0,72.0",
		})
		s.Require().NoError(err)
		s.Require().Len(chain, 1)
		rc := chain[0].RangeCompression
		s.Require().NotNil(rc)
		s.Equal(2.5, rc.BoostLevel)
		s.Equal(4.0, rc.CompressionRatio)
		s.Require().NotNil(rc.Levels)
		s.Equal(70.0, rc.Levels.BassTargetLevel)
		s.Equal(75.0, rc.Levels.MidsTargetLevel)
		s.Equal(72.0, rc.Levels.TrebleTargetLevel)
	})
}

func (s *ParseEffectChainSuite) TestErrors() {
	s.Run("EmptyArgs", func() {
		_, err := effects.ParseEffectChain([]string{})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				Unexpected end of string
				Expected: {effect_name} {effect_flags}...`)[1:],
			err.Error(),
		)
	})

	s.Run("UnknownEffect", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "bad_bad"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				Unexpected token "bad_bad": not an effect name
				Expected: {effect_name} {effect_flags}...
				Got: bad_bad
				Allowed effects: gain, eq, nr, drc, cap, plug`)[1:],
			err.Error(),
		)
	})

	s.Run("ZeroKey", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "--key", "0"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Invalid argument for flag '-k, --key'
				gain: Key must be non-zero`)[1:],
			err.Error(),
		)
	})

	s.Run("InvalidMode", func() {
		_, err := effects.ParseEffectChain([]string{"nr", "--mode", "bad"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				nr: Invalid value 'bad' for option '-m, --mode'
				nr: Allowed values are: dsp or rnn`)[1:],
			err.Error(),
		)
	})

	s.Run("LevelsWrongCount", func() {
		_, err := effects.ParseEffectChain([]string{"drc", "--levels", "1.0"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				drc: Invalid value [1] for option '-l, --levels'
				drc: Levels must either be omitted or have exactly 3 elements`)[1:],
			err.Error(),
		)
	})

	s.Run("UnknownEffectWithFlags", func() {
		_, err := effects.ParseEffectChain([]string{"bad_bad", "--key", "1"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				Unexpected token "bad_bad": not an effect name
				Expected: {effect_name} {effect_flags}...
				Got: bad_bad --key 1
				Allowed effects: gain, eq, nr, drc, cap, plug`)[1:],
			err.Error(),
		)
	})

	s.Run("UnknownFlag", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "--bad"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Unknown flag 'bad'
				gain: Allowed flags: -k, -c`)[1:],
			err.Error(),
		)
	})

	s.Run("MissingFlagValue", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "--chans"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Expected argument for flag '-c, --chans'`)[1:],
			err.Error(),
		)
	})

	s.Run("WrongFlagValueType", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "--chans", "not-a-float"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Invalid argument for flag '-c, --chans'
				gain: Expected float, got "not-a-float"`)[1:],
			err.Error(),
		)
	})
}

func (s *ParseEffectChainSuite) TestHelp() {
	s.Run("FirstEffectShortFlag", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "-h"})
		var helpErr *effects.ErrHelp
		s.Require().ErrorAs(err, &helpErr)
		s.Equal("gain", helpErr.EffectName)
	})

	s.Run("FirstEffectLongFlag", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "--help"})
		var helpErr *effects.ErrHelp
		s.Require().ErrorAs(err, &helpErr)
		s.Equal("gain", helpErr.EffectName)
	})

	s.Run("NonFirstEffectShortFlag", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "nr", "-h"})
		var helpErr *effects.ErrHelp
		s.Require().ErrorAs(err, &helpErr)
		s.Equal("nr", helpErr.EffectName)
	})

	s.Run("NonFirstEffectLongFlag", func() {
		_, err := effects.ParseEffectChain([]string{"gain", "nr", "--help"})
		var helpErr *effects.ErrHelp
		s.Require().ErrorAs(err, &helpErr)
		s.Equal("nr", helpErr.EffectName)
	})
}
