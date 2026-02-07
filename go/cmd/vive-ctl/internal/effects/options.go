// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"fmt"
	"strconv"
	"strings"

	"vivesound.com/sdk/go/vsapi"
)

type effectOptions interface {
	ToEffect() (vsapi.EffectConfig, error)
	FromEffect(vsapi.EffectConfig)
}

type baseOptions struct {
	Key effectKey `short:"k" long:"key" value-name:"UINT" description:"effect key"`
}

type gainOptions struct {
	baseOptions
	Chans floatList `short:"c" long:"chans" value-name:"FLOAT,..." description:"channel gains"`
}

func (o *gainOptions) ToEffect() (vsapi.EffectConfig, error) {
	return vsapi.EffectConfig{
		EffectKey: uint32(o.Key),
		Gain: &vsapi.GainEffect{
			ChannelGains: []float64(o.Chans),
		},
	}, nil
}

func (o *gainOptions) FromEffect(effect vsapi.EffectConfig) {
	o.Key = effectKey(effect.EffectKey)
	if effect.Gain != nil {
		o.Chans = floatList(effect.Gain.ChannelGains)
	}
}

type equalizerOptions struct {
	baseOptions
	Bands floatList `short:"b" long:"bands" value-name:"FLOAT,..." description:"band frequencies"`
	Gains floatList `short:"g" long:"gains" value-name:"FLOAT,..." description:"band gains"`
}

func (o *equalizerOptions) ToEffect() (vsapi.EffectConfig, error) {
	return vsapi.EffectConfig{
		EffectKey: uint32(o.Key),
		Equalizer: &vsapi.EqualizerEffect{
			BandFrequencies: []float64(o.Bands),
			BandGains:       []float64(o.Gains),
		},
	}, nil
}

func (o *equalizerOptions) FromEffect(effect vsapi.EffectConfig) {
	o.Key = effectKey(effect.EffectKey)
	if effect.Equalizer != nil {
		o.Bands = floatList(effect.Equalizer.BandFrequencies)
		o.Gains = floatList(effect.Equalizer.BandGains)
	}
}

type noiseReductionOptions struct {
	baseOptions
	Mode string `short:"m" long:"mode" choice:"dsp" choice:"rnn" description:"algorithm name"`
}

func (o *noiseReductionOptions) ToEffect() (vsapi.EffectConfig, error) {
	mode := vsapi.NoiseReductionDSP
	if o.Mode == "rnn" {
		mode = vsapi.NoiseReductionRNN
	}
	return vsapi.EffectConfig{
		EffectKey: uint32(o.Key),
		NoiseReduction: &vsapi.NoiseReductionEffect{
			Mode: mode,
		},
	}, nil
}

func (o *noiseReductionOptions) FromEffect(effect vsapi.EffectConfig) {
	o.Key = effectKey(effect.EffectKey)
	if effect.NoiseReduction != nil {
		switch effect.NoiseReduction.Mode {
		case vsapi.NoiseReductionRNN:
			o.Mode = "rnn"
		case vsapi.NoiseReductionDSP:
			// DSP is the default; leave Mode empty so it is omitted from flags.
		}
	}
}

type rangeCompressionOptions struct {
	baseOptions
	Boost  float64   `short:"b" long:"boost" value-name:"FLOAT" description:"boost level"`
	Ratio  float64   `short:"r" long:"ratio" value-name:"FLOAT" description:"compression ratio"`
	Levels floatList `short:"l" long:"levels" value-name:"FLOAT,FLOAT,FLOAT" description:"bass,mids,treble target levels"` //nolint:lll
}

func (o *rangeCompressionOptions) ToEffect() (vsapi.EffectConfig, error) {
	var levels *vsapi.RangeCompressionLevels
	switch len(o.Levels) {
	case 0:
		// levels remains nil
	case 3:
		levels = &vsapi.RangeCompressionLevels{
			BassTargetLevel:   o.Levels[0],
			MidsTargetLevel:   o.Levels[1],
			TrebleTargetLevel: o.Levels[2],
		}
	default:
		return vsapi.EffectConfig{}, fmt.Errorf("Invalid value %v for option '-l, --levels'\n"+
			"Levels must either be omitted or have exactly 3 elements",
			o.Levels)
	}
	return vsapi.EffectConfig{
		EffectKey: uint32(o.Key),
		RangeCompression: &vsapi.RangeCompressionEffect{
			BoostLevel:       o.Boost,
			CompressionRatio: o.Ratio,
			Levels:           levels,
		},
	}, nil
}

func (o *rangeCompressionOptions) FromEffect(effect vsapi.EffectConfig) {
	o.Key = effectKey(effect.EffectKey)
	if effect.RangeCompression != nil {
		o.Boost = effect.RangeCompression.BoostLevel
		o.Ratio = effect.RangeCompression.CompressionRatio
		if effect.RangeCompression.Levels != nil {
			o.Levels = floatList{
				effect.RangeCompression.Levels.BassTargetLevel,
				effect.RangeCompression.Levels.MidsTargetLevel,
				effect.RangeCompression.Levels.TrebleTargetLevel,
			}
		}
	}
}

type captioningOptions struct {
	baseOptions
	Lang string `short:"l" long:"lang" value-name:"STRING" description:"language code"`
}

func (o *captioningOptions) ToEffect() (vsapi.EffectConfig, error) {
	return vsapi.EffectConfig{
		EffectKey: uint32(o.Key),
		Captioning: &vsapi.CaptioningEffect{
			LanguageCode: o.Lang,
		},
	}, nil
}

func (o *captioningOptions) FromEffect(effect vsapi.EffectConfig) {
	o.Key = effectKey(effect.EffectKey)
	if effect.Captioning != nil {
		o.Lang = effect.Captioning.LanguageCode
	}
}

type pluginOptions struct {
	baseOptions
	UID      string `short:"u" long:"uid" value-name:"STRING" description:"plugin UID"`
	Protoset string `short:"p" long:"protoset" value-name:"PATH" description:"protoset file for custom config message"` //nolint:lll
	MsgType  string `short:"t" long:"msg-type" value-name:"NAME" description:"fully-qualified custom config message name"` //nolint:lll
	MsgJSON  string `short:"j" long:"msg-json" value-name:"JSON" description:"custom config message as JSON"` //nolint:lll
}

func (o *pluginOptions) ToEffect() (vsapi.EffectConfig, error) {
	plugin := &vsapi.PluginEffect{
		PluginUID:    o.UID,
		CustomConfig: nil,
	}

	// Custom config flags are all-or-nothing.
	setCount := 0
	for _, v := range []string{o.Protoset, o.MsgType, o.MsgJSON} {
		if v != "" {
			setCount++
		}
	}
	switch setCount {
	case 0:
		// no custom config
	case 3:
		anyMsg, err := buildCustomConfig(o.Protoset, o.MsgType, o.MsgJSON)
		if err != nil {
			return vsapi.EffectConfig{}, err
		}
		plugin.CustomConfig = anyMsg
	default:
		return vsapi.EffectConfig{}, fmt.Errorf(
			"Custom config requires all of --protoset, --msg-type, --msg-json (or none)")
	}

	return vsapi.EffectConfig{
		EffectKey: uint32(o.Key),
		Plugin:    plugin,
	}, nil
}

func (o *pluginOptions) FromEffect(effect vsapi.EffectConfig) {
	o.Key = effectKey(effect.EffectKey)
	if effect.Plugin != nil {
		o.UID = effect.Plugin.PluginUID
		// CustomConfig is opaque; only its type URL can be recovered,
		// which is surfaced through --msg-type. The protoset and JSON
		// payload can't be reconstructed, so they stay empty.
		if effect.Plugin.CustomConfig != nil {
			o.MsgType = effect.Plugin.CustomConfig.GetTypeUrl()
		}
	}
}

type effectKey uint32

func (k *effectKey) UnmarshalFlag(value string) error {
	n, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return fmt.Errorf("Expected uint, got %q", value)
	}
	if n == 0 {
		return fmt.Errorf("Key must be non-zero")
	}
	*k = effectKey(n)
	return nil
}

type floatList []float64

func (fl *floatList) UnmarshalFlag(value string) error {
	if len(*fl) > 0 {
		return fmt.Errorf("Flag specified more than once")
	}
	parts := strings.Split(value, ",")
	result := make(floatList, 0, len(parts))
	for _, part := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return fmt.Errorf("Expected float, got %q", part)
		}
		result = append(result, f)
	}
	*fl = result
	return nil
}
