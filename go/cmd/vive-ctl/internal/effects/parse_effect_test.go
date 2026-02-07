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

type ParseEffectSuite struct {
	suite.Suite
}

func TestParseEffect(t *testing.T) {
	suite.Run(t, new(ParseEffectSuite))
}

func (s *ParseEffectSuite) TestGain() {
	s.Run("Long", func() {
		ec, err := effects.ParseEffect([]string{"gain", "--key", "5", "--chans", "0.9,0.8"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Gain: &vsapi.GainEffect{
				ChannelGains: []float64{0.9, 0.8},
			},
		}, ec)
	})

	s.Run("Short", func() {
		ec, err := effects.ParseEffect([]string{"gain", "-k", "5", "-c", "0.9,0.8"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Gain: &vsapi.GainEffect{
				ChannelGains: []float64{0.9, 0.8},
			},
		}, ec)
	})

	s.Run("NoFlags", func() {
		ec, err := effects.ParseEffect([]string{"gain"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			Gain: &vsapi.GainEffect{
				ChannelGains: nil,
			},
		}, ec)
	})
}

func (s *ParseEffectSuite) TestEqualizer() {
	s.Run("Long", func() {
		ec, err := effects.ParseEffect([]string{
			"equalizer", "--key", "5", "--bands", "100.0,1000.0", "--gains", "3.0,-2.0",
		})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: []float64{100.0, 1000.0},
				BandGains:       []float64{3.0, -2.0},
			},
		}, ec)
	})

	s.Run("Short", func() {
		ec, err := effects.ParseEffect([]string{"eq", "-k", "5", "-b", "100.0,1000.0",
			"-g", "3.0,-2.0"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: []float64{100.0, 1000.0},
				BandGains:       []float64{3.0, -2.0},
			},
		}, ec)
	})

	s.Run("NoFlags", func() {
		ec, err := effects.ParseEffect([]string{"equalizer"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 0,
			Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: nil,
				BandGains:       nil,
			},
		}, ec)
	})
}

func (s *ParseEffectSuite) TestNoiseReduction() {
	s.Run("Long", func() {
		ec, err := effects.ParseEffect([]string{"noise_reduction", "--key", "5", "--mode", "rnn"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			NoiseReduction: &vsapi.NoiseReductionEffect{
				Mode: vsapi.NoiseReductionRNN,
			},
		}, ec)
	})

	s.Run("Short", func() {
		ec, err := effects.ParseEffect([]string{"nr", "-k", "5", "-m", "rnn"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			NoiseReduction: &vsapi.NoiseReductionEffect{
				Mode: vsapi.NoiseReductionRNN,
			},
		}, ec)
	})

	s.Run("NoFlags", func() {
		ec, err := effects.ParseEffect([]string{"noise_reduction"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 0,
			NoiseReduction: &vsapi.NoiseReductionEffect{
				Mode: vsapi.NoiseReductionDSP,
			},
		}, ec)
	})
}

func (s *ParseEffectSuite) TestRangeCompression() {
	s.Run("Long", func() {
		ec, err := effects.ParseEffect([]string{
			"range_compression", "--key", "5", "--boost", "2.0", "--ratio", "3.0",
			"--levels", "70.0,75.0,72.0",
		})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.0,
				CompressionRatio: 3.0,
				Levels: &vsapi.RangeCompressionLevels{
					BassTargetLevel:   70.0,
					MidsTargetLevel:   75.0,
					TrebleTargetLevel: 72.0,
				},
			},
		}, ec)
	})

	s.Run("Short", func() {
		ec, err := effects.ParseEffect([]string{
			"drc", "-k", "5", "-b", "2.0", "-r", "3.0", "-l", "70.0,75.0,72.0",
		})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.0,
				CompressionRatio: 3.0,
				Levels: &vsapi.RangeCompressionLevels{
					BassTargetLevel:   70.0,
					MidsTargetLevel:   75.0,
					TrebleTargetLevel: 72.0,
				},
			},
		}, ec)
	})

	s.Run("NoFlags", func() {
		ec, err := effects.ParseEffect([]string{"range_compression"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 0,
			RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       0,
				CompressionRatio: 0,
				Levels:           nil,
			},
		}, ec)
	})
}

func (s *ParseEffectSuite) TestCaptioning() {
	s.Run("Long", func() {
		ec, err := effects.ParseEffect([]string{"captioning", "--key", "5", "--lang", "en-US"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Captioning: &vsapi.CaptioningEffect{
				LanguageCode: "en-US",
			},
		}, ec)
	})

	s.Run("Short", func() {
		ec, err := effects.ParseEffect([]string{"cap", "-k", "5", "-l", "en-US"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Captioning: &vsapi.CaptioningEffect{
				LanguageCode: "en-US",
			},
		}, ec)
	})

	s.Run("NoFlags", func() {
		ec, err := effects.ParseEffect([]string{"captioning"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 0,
			Captioning: &vsapi.CaptioningEffect{
				LanguageCode: "",
			},
		}, ec)
	})
}

func (s *ParseEffectSuite) TestPlugin() {
	s.Run("Long", func() {
		ec, err := effects.ParseEffect([]string{"plugin", "--key", "5", "--uid", "pn:d14c2:9df42:e4750:0b375"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Plugin: &vsapi.PluginEffect{
				PluginUID:    "pn:d14c2:9df42:e4750:0b375",
				CustomConfig: nil,
			},
		}, ec)
	})

	s.Run("Short", func() {
		ec, err := effects.ParseEffect([]string{"plug", "-k", "5", "-u", "pn:d14c2:9df42:e4750:0b375"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 5,
			Plugin: &vsapi.PluginEffect{
				PluginUID:    "pn:d14c2:9df42:e4750:0b375",
				CustomConfig: nil,
			},
		}, ec)
	})

	s.Run("NoFlags", func() {
		ec, err := effects.ParseEffect([]string{"plugin"})
		s.Require().NoError(err)
		s.Equal(vsapi.EffectConfig{
			EffectKey: 0,
			Plugin: &vsapi.PluginEffect{
				PluginUID:    "",
				CustomConfig: nil,
			},
		}, ec)
	})
}

func (s *ParseEffectSuite) TestSyntax() {
	expected := vsapi.EffectConfig{
		EffectKey: 0,
		Captioning: &vsapi.CaptioningEffect{
			LanguageCode: "en-US",
		},
	}

	s.Run("LongWithEqual", func() {
		ec, err := effects.ParseEffect([]string{"captioning", "--lang=en-US"})
		s.Require().NoError(err)
		s.Equal(expected, ec)
	})

	s.Run("LongWithSpace", func() {
		ec, err := effects.ParseEffect([]string{"captioning", "--lang", "en-US"})
		s.Require().NoError(err)
		s.Equal(expected, ec)
	})

	s.Run("ShortWithSpace", func() {
		ec, err := effects.ParseEffect([]string{"cap", "-l", "en-US"})
		s.Require().NoError(err)
		s.Equal(expected, ec)
	})

	s.Run("ShortNoSpace", func() {
		ec, err := effects.ParseEffect([]string{"cap", "-len-US"})
		s.Require().NoError(err)
		s.Equal(expected, ec)
	})
}

func (s *ParseEffectSuite) TestErrors() {
	s.Run("EmptyArgs", func() {
		_, err := effects.ParseEffect([]string{})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				Unexpected end of string
				Expected: {effect_name} {effect_flags}...`)[1:],
			err.Error(),
		)
	})

	s.Run("UnknownEffect", func() {
		_, err := effects.ParseEffect([]string{"bad_bad"})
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

	s.Run("UnknownEffectWithFlags", func() {
		_, err := effects.ParseEffect([]string{"bad_bad", "--key", "1"})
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

	s.Run("ExtraArgument", func() {
		_, err := effects.ParseEffect([]string{"gain", "nr"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Unexpected token "nr": not a flag name
				gain: Expected: gain {effect_flags}...
				gain: Got: gain nr
				gain: Allowed flags: -k, -c`)[1:],
			err.Error(),
		)
	})

	s.Run("UnknownFlag", func() {
		_, err := effects.ParseEffect([]string{"gain", "--bad"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Unknown flag 'bad'
				gain: Allowed flags: -k, -c`)[1:],
			err.Error(),
		)
	})

	s.Run("MissingFlagValue", func() {
		_, err := effects.ParseEffect([]string{"gain", "--chans"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Expected argument for flag '-c, --chans'`)[1:],
			err.Error(),
		)
	})

	s.Run("ZeroKey", func() {
		_, err := effects.ParseEffect([]string{"gain", "--key", "0"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				gain: Invalid argument for flag '-k, --key'
				gain: Key must be non-zero`)[1:],
			err.Error(),
		)
	})

	s.Run("InvalidMode", func() {
		_, err := effects.ParseEffect([]string{"nr", "--mode", "bad"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				nr: Invalid value 'bad' for option '-m, --mode'
				nr: Allowed values are: dsp or rnn`)[1:],
			err.Error(),
		)
	})

	s.Run("LevelsWrongCount", func() {
		_, err := effects.ParseEffect([]string{"drc", "--levels", "1.0,2.0"})
		s.Require().Error(err)
		s.Equal(
			dedent.Dedent(`
				drc: Invalid value [1 2] for option '-l, --levels'
				drc: Levels must either be omitted or have exactly 3 elements`)[1:],
			err.Error(),
		)
	})
}

func (s *ParseEffectSuite) TestHelp() {
	s.Run("ShortFlag", func() {
		_, err := effects.ParseEffect([]string{"gain", "-h"})
		var helpErr *effects.ErrHelp
		s.Require().ErrorAs(err, &helpErr)
		s.Equal("gain", helpErr.EffectName)
	})

	s.Run("LongFlag", func() {
		_, err := effects.ParseEffect([]string{"gain", "--help"})
		var helpErr *effects.ErrHelp
		s.Require().ErrorAs(err, &helpErr)
		s.Equal("gain", helpErr.EffectName)
	})
}
