// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jessevdk/go-flags"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/vsapi"
)

// PrintEffect prints a single effect as multi-line key-value output
// using console.PrintTemplate.
func PrintEffect(effect vsapi.EffectConfig) error {
	name := effectNameForConfig(effect)
	if name == "" {
		return fmt.Errorf("unknown effect type")
	}
	return console.PrintTemplate(effectTemplates[name], effect)
}

// PrintEffectChainShort prints a sequence of effects as a compact table
// using console.PrintTable. If header is true, prints table header.
// If indent is non-empty, prepends it to each line.
func PrintEffectChainShort(chain []vsapi.EffectConfig, header bool, indent string) error {
	var headerRow []string
	if header {
		headerRow = []string{"KEY", "TYPE", "CONFIG"}
	}

	rows := make([][]string, 0, len(chain))
	for _, effect := range chain {
		name := effectNameForConfig(effect)
		if name == "" {
			return fmt.Errorf("unknown effect type")
		}
		e := effectByName[name]
		opts := e.factory()
		opts.FromEffect(effect)

		rows = append(rows, []string{
			strconv.FormatUint(uint64(effect.EffectKey), 10),
			name,
			formatOptionsAsFlags(opts),
		})
	}

	return console.PrintTable(headerRow, rows, indent)
}

// PrintEffectChainLong prints a sequence of effects in long format, each rendered
// as a multi-line block with a leading "* " marker and indented continuation lines.
// Effects are separated by blank lines.
func PrintEffectChainLong(chain []vsapi.EffectConfig) error {
	for i, effect := range chain {
		name := effectNameForConfig(effect)
		if name == "" {
			return fmt.Errorf("unknown effect type")
		}

		if i > 0 {
			if _, err := fmt.Fprintln(console.Output); err != nil {
				return err
			}
		}

		if err := console.PrintTemplate(effectTemplates[name], effect); err != nil {
			return err
		}
	}
	return nil
}

const gainTemplate = `* {{"Type" | key}}:   {{"gain" | value}}
  {{"Key" | accented}}:    {{.EffectKey}}
  Chans:  {{.Gain.ChannelGains | floatlist}}
`

const equalizerTemplate = `* {{"Type" | key}}:   {{"equalizer" | value}}
  {{"Key" | accented}}:    {{.EffectKey}}
  Bands:  {{.Equalizer.BandFrequencies | floatlist}}
  Gains:  {{.Equalizer.BandGains | floatlist}}
`

const noiseReductionTemplate = `* {{"Type" | key}}:  {{"noise_reduction" | value}}
  {{"Key" | accented}}:   {{.EffectKey}}
  Mode:  {{.NoiseReduction.Mode.String | lower | quote}}
`

const rangeCompressionTemplate = `* {{"Type" | key}}:    {{"range_compression" | value}}
  {{"Key" | accented}}:     {{.EffectKey}}
  Boost:   {{.RangeCompression.BoostLevel | float}}
  Ratio:   {{.RangeCompression.CompressionRatio | float}}
  Levels:{{if .RangeCompression.Levels}}
    Bass:    {{.RangeCompression.Levels.BassTargetLevel | float}}
    Mids:    {{.RangeCompression.Levels.MidsTargetLevel | float}}
    Treble:  {{.RangeCompression.Levels.TrebleTargetLevel | float}}
{{- else}}  (none){{end}}
`

const captioningTemplate = `* {{"Type" | key}}:  {{"captioning" | value}}
  {{"Key" | accented}}:   {{.EffectKey}}
  Lang:  {{.Captioning.LanguageCode | quote}}
`

const pluginTemplate = `* {{"Type" | key}}:    {{"plugin" | value}}
  {{"Key" | accented}}:     {{.EffectKey}}
  UID:     {{if .Plugin.PluginUID}}{{.Plugin.PluginUID}}{{else}}(none){{end}}
  Config:{{if .Plugin.CustomConfig}}
    MsgType:  {{.Plugin.CustomConfig.TypeUrl}}
    MsgData:  ({{.Plugin.CustomConfig.Value | len}} bytes){{else}}  (none){{end}}
`

var effectTemplates = map[string]string{
	"gain":              gainTemplate,
	"equalizer":         equalizerTemplate,
	"noise_reduction":   noiseReductionTemplate,
	"range_compression": rangeCompressionTemplate,
	"captioning":        captioningTemplate,
	"plugin":            pluginTemplate,
}

func effectNameForConfig(effect vsapi.EffectConfig) string {
	switch {
	case effect.Gain != nil:
		return "gain"
	case effect.Equalizer != nil:
		return "equalizer"
	case effect.NoiseReduction != nil:
		return "noise_reduction"
	case effect.RangeCompression != nil:
		return "range_compression"
	case effect.Captioning != nil:
		return "captioning"
	case effect.Plugin != nil:
		return "plugin"
	default:
		return ""
	}
}

// formatOptionsAsFlags formats non-zero option fields as "--flag=value" strings
// joined by space. The parser is used only to enumerate option metadata and
// current values; no args are parsed.
func formatOptionsAsFlags(opts effectOptions) string {
	parser := flags.NewParser(opts, flags.None)

	var allOpts []*flags.Option
	collectOpts(parser.Command.Group, &allOpts)

	var parts []string
	for _, opt := range allOpts {
		if opt.LongName == "key" || opt.LongName == "help" {
			continue
		}
		str := formatFlagValue(opt.Value())
		if str == "" {
			continue
		}
		parts = append(parts, "--"+opt.LongName+"="+str)
	}
	return strings.Join(parts, " ")
}

func formatFlagValue(val any) string {
	switch v := val.(type) {
	case string:
		return v
	case float64:
		if v == 0 {
			return ""
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case floatList:
		return formatFloatList(v)
	default:
		return ""
	}
}

func formatFloatList(fl floatList) string {
	if len(fl) == 0 {
		return ""
	}
	parts := make([]string, len(fl))
	for i, f := range fl {
		parts[i] = strconv.FormatFloat(f, 'f', -1, 64)
	}
	return strings.Join(parts, ",")
}
