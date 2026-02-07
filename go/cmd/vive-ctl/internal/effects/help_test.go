// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects_test

import (
	"testing"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
)

type HelpSuite struct {
	suite.Suite
}

func TestHelp(t *testing.T) {
	suite.Run(t, new(HelpSuite))
}

func (s *HelpSuite) TestHelpEffectsTable() {
	s.Equal(
		dedent.Dedent(`
			Available Effects:

			  gain  -  channel gain adjustment
			    -k, --key UINT          effect key
			    -c, --chans FLOAT,...   channel gains

			  equalizer (eq)  -  equalizer with frequency bands
			    -k, --key UINT          effect key
			    -b, --bands FLOAT,...   band frequencies
			    -g, --gains FLOAT,...   band gains

			  noise_reduction (nr)  -  noise reduction filter
			    -k, --key UINT       effect key
			    -m, --mode dsp|rnn   algorithm name

			  range_compression (drc)  -  dynamic range compression
			    -k, --key UINT                   effect key
			    -b, --boost FLOAT                boost level
			    -r, --ratio FLOAT                compression ratio
			    -l, --levels FLOAT,FLOAT,FLOAT   bass,mids,treble target levels

			  captioning (cap)  -  real-time speech-to-text
			    -k, --key UINT      effect key
			    -l, --lang STRING   language code

			  plugin (plug)  -  third-party plugin effect
			    -k, --key UINT        effect key
			    -u, --uid STRING      plugin UID
			    -p, --protoset PATH   protoset file for custom config message
			    -t, --msg-type NAME   fully-qualified custom config message name
			    -j, --msg-json JSON   custom config message as JSON
		`)[1:],
		effects.HelpEffectsTable(),
	)
}

func (s *HelpSuite) TestHelpEffect() {
	s.Run("Gain", func() {
		s.Equal(
			dedent.Dedent(`
				Effect Flags:
				  -k, --key UINT             effect key
				  -c, --chans FLOAT,...      channel gains
				  -h, --help                 help for effect
			`)[1:],
			effects.HelpEffect("gain"),
		)
	})

	s.Run("Equalizer", func() {
		s.Equal(
			dedent.Dedent(`
				Effect Aliases:
				  eq

				Effect Flags:
				  -k, --key UINT             effect key
				  -b, --bands FLOAT,...      band frequencies
				  -g, --gains FLOAT,...      band gains
				  -h, --help                 help for effect
			`)[1:],
			effects.HelpEffect("equalizer"),
		)
	})

	s.Run("EqualizerAlias", func() {
		s.Equal(effects.HelpEffect("equalizer"), effects.HelpEffect("eq"))
	})

	s.Run("NoiseReduction", func() {
		s.Equal(
			dedent.Dedent(`
				Effect Aliases:
				  nr

				Effect Flags:
				  -k, --key UINT          effect key
				  -m, --mode dsp|rnn      algorithm name
				  -h, --help              help for effect
			`)[1:],
			effects.HelpEffect("noise_reduction"),
		)
	})

	s.Run("NoiseReductionAlias", func() {
		s.Equal(effects.HelpEffect("noise_reduction"), effects.HelpEffect("nr"))
	})

	s.Run("RangeCompression", func() {
		s.Equal(
			dedent.Dedent(`
				Effect Aliases:
				  drc

				Effect Flags:
				  -k, --key UINT                      effect key
				  -b, --boost FLOAT                   boost level
				  -r, --ratio FLOAT                   compression ratio
				  -l, --levels FLOAT,FLOAT,FLOAT      bass,mids,treble target levels
				  -h, --help                          help for effect
			`)[1:],
			effects.HelpEffect("range_compression"),
		)
	})

	s.Run("RangeCompressionAlias", func() {
		s.Equal(effects.HelpEffect("range_compression"), effects.HelpEffect("drc"))
	})

	s.Run("Captioning", func() {
		s.Equal(
			dedent.Dedent(`
				Effect Aliases:
				  cap

				Effect Flags:
				  -k, --key UINT         effect key
				  -l, --lang STRING      language code
				  -h, --help             help for effect
			`)[1:],
			effects.HelpEffect("captioning"),
		)
	})

	s.Run("CaptioningAlias", func() {
		s.Equal(effects.HelpEffect("captioning"), effects.HelpEffect("cap"))
	})

	s.Run("Plugin", func() {
		s.Equal(
			dedent.Dedent(`
				Effect Aliases:
				  plug

				Effect Flags:
				  -k, --key UINT           effect key
				  -u, --uid STRING         plugin UID
				  -p, --protoset PATH      protoset file for custom config message
				  -t, --msg-type NAME      fully-qualified custom config message name
				  -j, --msg-json JSON      custom config message as JSON
				  -h, --help               help for effect
			`)[1:],
			effects.HelpEffect("plugin"),
		)
	})

	s.Run("PluginAlias", func() {
		s.Equal(effects.HelpEffect("plugin"), effects.HelpEffect("plug"))
	})

	s.Run("Unknown", func() {
		s.Equal("", effects.HelpEffect("unknown"))
	})
}
