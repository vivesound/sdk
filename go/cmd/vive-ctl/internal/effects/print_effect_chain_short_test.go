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

type PrintEffectChainShortSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestPrintEffectChainShort(t *testing.T) {
	suite.Run(t, new(PrintEffectChainShortSuite))
}

func (s *PrintEffectChainShortSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PrintEffectChainShortSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *PrintEffectChainShortSuite) TestEmpty() {
	s.Run("HeaderNoIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{}, true, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			KEY  TYPE  CONFIG
		`)[1:], s.buf.String())
	})

	s.Run("NoHeaderNoIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{}, false, "")
		s.Require().NoError(err)
		s.Equal("", s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestSingle() {
	s.Run("HeaderNoIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
		}, true, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			KEY  TYPE             CONFIG
			1    noise_reduction  --mode=rnn
		`)[1:], s.buf.String())
	})

	s.Run("NoHeaderNoIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  noise_reduction  --mode=rnn
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestMultiple() {
	s.Run("HeaderNoIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		}, true, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			KEY  TYPE             CONFIG
			1    noise_reduction  --mode=rnn
			2    captioning       --lang=en-US
		`)[1:], s.buf.String())
	})

	s.Run("NoHeaderWithIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		}, false, ">>")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			>>1  noise_reduction  --mode=rnn
			>>2  captioning       --lang=en-US
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestKeys() {
	s.Run("ExplicitKeys", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 10, Gain: &vsapi.GainEffect{ChannelGains: []float64{0.9, 0.9}}},
			{EffectKey: 20, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
		}, true, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			KEY  TYPE             CONFIG
			10   gain             --chans=0.9,0.9
			20   noise_reduction  --mode=rnn
		`)[1:], s.buf.String())
	})

	s.Run("ZeroKey", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 0, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		}, true, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			KEY  TYPE        CONFIG
			0    captioning  --lang=en-US
		`)[1:], s.buf.String())
	})

	s.Run("MixedKeys", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 10, Gain: &vsapi.GainEffect{ChannelGains: []float64{0.9, 0.9}}},
			{EffectKey: 0, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
			{EffectKey: 20, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			10  gain             --chans=0.9,0.9
			0   noise_reduction  --mode=rnn
			20  captioning       --lang=en-US
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestAllEffectTypes() {
	s.Run("HeaderNoIndent", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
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
		}, true, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			KEY  TYPE               CONFIG
			1    gain               --chans=0.9,0.8
			2    equalizer          --bands=100 --gains=3
			3    noise_reduction    --mode=rnn
			4    range_compression  --boost=2 --ratio=3 --levels=70,75,72
			5    captioning         --lang=en-US
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestGain() {
	s.Run("WithChans", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, Gain: &vsapi.GainEffect{ChannelGains: []float64{1.0, 0.8, 0.6}}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  gain  --chans=1,0.8,0.6
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, Gain: &vsapi.GainEffect{}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  gain  
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestEqualizer() {
	s.Run("WithBandsAndGains", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: []float64{100.0, 500.0, 2000.0},
				BandGains:       []float64{1.0, -1.0, 2.0},
			}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  equalizer  --bands=100,500,2000 --gains=1,-1,2
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, Equalizer: &vsapi.EqualizerEffect{}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  equalizer  
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestNoiseReduction() {
	s.Run("RNN", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  noise_reduction  --mode=rnn
		`)[1:], s.buf.String())
	})

	s.Run("DSP-omitted", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionDSP}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  noise_reduction  
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestRangeCompression() {
	s.Run("WithAll", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.5,
				CompressionRatio: 4.0,
				Levels: &vsapi.RangeCompressionLevels{
					BassTargetLevel:   70.0,
					MidsTargetLevel:   75.0,
					TrebleTargetLevel: 72.0,
				},
			}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  range_compression  --boost=2.5 --ratio=4 --levels=70,75,72
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, RangeCompression: &vsapi.RangeCompressionEffect{}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			1  range_compression  
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestCaptioning() {
	s.Run("WithLang", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			2  captioning  --lang=en-US
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			2  captioning  
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestPlugin() {
	s.Run("WithUID", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 2, Plugin: &vsapi.PluginEffect{PluginUID: "pn:d14c2:9df42:e4750:0b375", CustomConfig: nil}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			2  plugin  --uid=pn:d14c2:9df42:e4750:0b375
		`)[1:], s.buf.String())
	})

	s.Run("WithConfig", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 2, Plugin: &vsapi.PluginEffect{
				PluginUID: "pn:d14c2:9df42:e4750:0b375",
				CustomConfig: &anypb.Any{
					TypeUrl: "type.googleapis.com/vivetest.Config",
					Value:   []byte{0x0a, 0x02, 0x68, 0x69},
				},
			}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			2  plugin  --uid=pn:d14c2:9df42:e4750:0b375 --msg-type=type.googleapis.com/vivetest.Config
		`)[1:], s.buf.String())
	})

	s.Run("Empty", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 2, Plugin: &vsapi.PluginEffect{}},
		}, false, "")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			2  plugin  
		`)[1:], s.buf.String())
	})
}

func (s *PrintEffectChainShortSuite) TestIndent() {
	s.Run("Prefix", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
			{EffectKey: 2, Captioning: &vsapi.CaptioningEffect{LanguageCode: "en-US"}},
		}, false, ">>")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			>>1  noise_reduction  --mode=rnn
			>>2  captioning       --lang=en-US
		`)[1:], s.buf.String())
	})

	s.Run("WithHeader", func() {
		err := effects.PrintEffectChainShort([]vsapi.EffectConfig{
			{EffectKey: 1, NoiseReduction: &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN}},
		}, true, ">>")
		s.Require().NoError(err)
		s.Equal(dedent.Dedent(`
			>>KEY  TYPE             CONFIG
			>>1    noise_reduction  --mode=rnn
		`)[1:], s.buf.String())
	})
}
