// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects_test

import (
	"bytes"
	"testing"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/types/known/anypb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
	"vivesound.com/sdk/go/vsapi"
)

type PrintEffectChainLongSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestPrintEffectChainLong(t *testing.T) {
	suite.Run(t, new(PrintEffectChainLongSuite))
}

func (s *PrintEffectChainLongSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PrintEffectChainLongSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *PrintEffectChainLongSuite) TestEmpty() {
	s.Run("Empty", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{})
		s.Require().NoError(err)
		s.Equal("", s.buf.String())
	})
}

func (s *PrintEffectChainLongSuite) TestSingle() {
	s.Run("NoiseReduction", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  noise_reduction
			  Key:   1
			  Mode:  "rnn"
		`)[1:], s.buf.String())
	})

	s.Run("Captioning", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  captioning
			  Key:   2
			  Lang:  "en-US"
		`)[1:], s.buf.String())
	})

	s.Run("Gain", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 1, Gain: &vsapi.GainEffect{ChannelGains: []float64{0.9, 0.8}}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:   gain
			  Key:    1
			  Chans:  [0.9, 0.8]
		`)[1:], s.buf.String())
	})

	s.Run("RangeCompressionWithLevels", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 5, RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.0,
				CompressionRatio: 3.0,
				Levels: &vsapi.RangeCompressionLevels{
					BassTargetLevel:   70.0,
					MidsTargetLevel:   75.0,
					TrebleTargetLevel: 72.0,
				},
			}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    range_compression
			  Key:     5
			  Boost:   2
			  Ratio:   3
			  Levels:
			    Bass:    70
			    Mids:    75
			    Treble:  72
		`)[1:], s.buf.String())
	})

	s.Run("RangeCompressionWithoutLevels", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 3, RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.5,
				CompressionRatio: 4.0,
				Levels:           nil,
			}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    range_compression
			  Key:     3
			  Boost:   2.5
			  Ratio:   4
			  Levels:  (none)
		`)[1:], s.buf.String())
	})

	s.Run("PluginWithoutConfig", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 6, Plugin: &vsapi.PluginEffect{PluginUID: "pn:d14c2:9df42:e4750:0b375", CustomConfig: nil}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    plugin
			  Key:     6
			  UID:     pn:d14c2:9df42:e4750:0b375
			  Config:  (none)
		`)[1:], s.buf.String())
	})

	s.Run("PluginWithConfig", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 7, Plugin: &vsapi.PluginEffect{
				PluginUID: "pn:d14c2:9df42:e4750:0b375",
				CustomConfig: &anypb.Any{
					TypeUrl: "type.googleapis.com/vivetest.Config",
					Value:   []byte{0x0a, 0x02, 0x68, 0x69},
				},
			}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    plugin
			  Key:     7
			  UID:     pn:d14c2:9df42:e4750:0b375
			  Config:
			    MsgType:  type.googleapis.com/vivetest.Config
			    MsgData:  (4 bytes)
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainLongSuite) TestMultiple() {
	s.Run("TwoEffects", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  noise_reduction
			  Key:   1
			  Mode:  "rnn"

			* Type:  captioning
			  Key:   2
			  Lang:  "en-US"
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainLongSuite) TestAllEffectTypes() {
	s.Run("AllTypes", func() {
		err := effects.PrintEffectChainLong([]vsapi.EffectConfig{
			{EffectKey: 1, Gain: &vsapi.GainEffect{ChannelGains: []float64{0.9, 0.8}}},
			{EffectKey: 2, Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: []float64{100.0},
				BandGains:       []float64{3.0},
			}},
			{EffectKey: 3, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
			{EffectKey: 4, RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.0,
				CompressionRatio: 3.0,
				Levels: &vsapi.RangeCompressionLevels{
					BassTargetLevel:   70.0,
					MidsTargetLevel:   75.0,
					TrebleTargetLevel: 72.0,
				},
			}},
			{EffectKey: 5, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:   gain
			  Key:    1
			  Chans:  [0.9, 0.8]

			* Type:   equalizer
			  Key:    2
			  Bands:  [100]
			  Gains:  [3]

			* Type:  noise_reduction
			  Key:   3
			  Mode:  "rnn"

			* Type:    range_compression
			  Key:     4
			  Boost:   2
			  Ratio:   3
			  Levels:
			    Bass:    70
			    Mids:    75
			    Treble:  72

			* Type:  captioning
			  Key:   5
			  Lang:  "en-US"
		`)[1:], s.buf.String())
	})
}
