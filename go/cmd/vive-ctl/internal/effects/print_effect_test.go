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

type PrintEffectSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestPrintEffect(t *testing.T) {
	suite.Run(t, new(PrintEffectSuite))
}

func (s *PrintEffectSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PrintEffectSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *PrintEffectSuite) TestGain() {
	s.Run("Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey: 5,
			Gain:      &vsapi.GainEffect{ChannelGains: []float64{0.9, 0.8}},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:   gain
			  Key:    5
			  Chans:  [0.9, 0.8]
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			Gain: &vsapi.GainEffect{},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:   gain
			  Key:    0
			  Chans:  []
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectSuite) TestEqualizer() {
	s.Run("Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey: 5,
			Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: []float64{100.0, 1000.0},
				BandGains:       []float64{3.0, -2.0},
			},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:   equalizer
			  Key:    5
			  Bands:  [100, 1000]
			  Gains:  [3, -2]
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			Equalizer: &vsapi.EqualizerEffect{},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:   equalizer
			  Key:    0
			  Bands:  []
			  Gains:  []
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectSuite) TestNoiseReduction() {
	s.Run("RNN-Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey:      1,
			NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  noise_reduction
			  Key:   1
			  Mode:  "rnn"
		`)[1:], s.buf.String())
	})

	s.Run("DSP-Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey:      2,
			NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionDSP},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  noise_reduction
			  Key:   2
			  Mode:  "dsp"
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectSuite) TestRangeCompression() {
	s.Run("Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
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

	s.Run("WithoutLevels", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey: 3,
			RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.5,
				CompressionRatio: 4.0,
				Levels:           nil,
			},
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

	s.Run("Empty", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			RangeCompression: &vsapi.RangeCompressionEffect{},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    range_compression
			  Key:     0
			  Boost:   0
			  Ratio:   0
			  Levels:  (none)
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectSuite) TestCaptioning() {
	s.Run("Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey:     5,
			Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  captioning
			  Key:   5
			  Lang:  "en-US"
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			Captioning: &vsapi.CaptioningEffect{},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:  captioning
			  Key:   0
			  Lang:  ""
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectSuite) TestPlugin() {
	s.Run("Full", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			EffectKey: 6,
			Plugin: &vsapi.PluginEffect{
				PluginUID: "pn:d14c2:9df42:e4750:0b375",
				CustomConfig: &anypb.Any{
					TypeUrl: "type.googleapis.com/vivetest.Config",
					Value:   []byte{0x0a, 0x02, 0x68, 0x69},
				},
			},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    plugin
			  Key:     6
			  UID:     pn:d14c2:9df42:e4750:0b375
			  Config:
			    MsgType:  type.googleapis.com/vivetest.Config
			    MsgData:  (4 bytes)
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffect(vsapi.EffectConfig{
			Plugin: &vsapi.PluginEffect{},
		})
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			* Type:    plugin
			  Key:     0
			  UID:     (none)
			  Config:  (none)
		`)[1:], s.buf.String())
	})
}
