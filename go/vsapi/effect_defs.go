// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"encoding/json"

	"google.golang.org/protobuf/types/known/anypb"
)

// FlowSelector addresses a single flow by scope and direction.
type FlowSelector struct {
	// Which flow the selector refers to. See [FlowScope].
	Scope FlowScope `json:"scope"`
	// Whether the input or the output flow is selected. See [FlowDirection].
	Direction FlowDirection `json:"direction"`
}

// EffectSelector addresses a single effect within a flow.
//
// Combines a FlowSelector with the EffectKey of one effect in that flow's
// effect chain.
type EffectSelector struct {
	// Which flow the effect belongs to. See [FlowScope].
	Scope FlowScope `json:"scope"`
	// Whether the effect belongs to the input or output flow. See [FlowDirection].
	Direction FlowDirection `json:"direction"`
	// Key of the effect within the flow's effect chain.
	EffectKey uint32 `json:"effect_key"`
}

// FlowScope is the scope of a flow: which entity it applies to.
type FlowScope int

const (
	// FlowScopeDefault is the default flow, applied to applications that have no
	// flow of their own.
	FlowScopeDefault FlowScope = iota
)

// MarshalJSON encodes the FlowScope as its snake_case name.
func (i FlowScope) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// FlowDirection is the direction of a flow: capture or playback.
type FlowDirection int

const (
	// FlowDirectionInput is the input (capture) flow, for audio captured from an
	// input device.
	FlowDirectionInput FlowDirection = iota
	// FlowDirectionOutput is the output (playback) flow, for audio played to an
	// output device.
	FlowDirectionOutput
)

// MarshalJSON encodes the FlowDirection as its snake_case name.
func (i FlowDirection) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// FlowConfig is the configuration of a single flow.
//
// Return value of QueryFlow and ConfigureFlow, and the configuration passed to
// ConfigureFlow.
type FlowConfig struct {
	// Route that selects the device used by the flow. If omitted, the default
	// route is used. Only meaningful for application flows; ignored for device
	// flows. See [Route].
	Route *Route `json:"route,omitempty"`
	// Ordered list of effects applied to the audio, from first to last. An empty
	// chain means default processing, that is, no processing. See [EffectConfig].
	EffectChain []EffectConfig `json:"effect_chain,omitempty"`
}

// Route is the route of a flow: the device its audio is bound to.
type Route struct {
	// UID of the device the flow is routed to, as reported by ListDevices. See
	// Device.
	DeviceUID string `json:"device_uid,omitempty"`
}

// EffectConfig is the configuration of a single effect within an effect chain.
//
// An effect is either one of the built-in effects provided by the engine or a
// plugin effect. Exactly one of the effect fields selects the kind of effect
// and carries its parameters.
type EffectConfig struct {
	// Caller-assigned key that identifies the effect within its chain. Must be
	// unique within the chain. Used to address the effect in QueryEffect,
	// ConfigureEffect, and DeleteEffect.
	EffectKey uint32 `json:"effect_key,omitempty"`

	// When true, the effect is kept in the chain but bypassed, passing audio
	// through unchanged. Defaults to false (active).
	Disabled bool `json:"disabled,omitempty"`

	// Per-channel gain. See [GainEffect].
	Gain *GainEffect `json:"gain,omitempty"`

	// Multi-band equalizer. See [EqualizerEffect].
	Equalizer *EqualizerEffect `json:"equalizer,omitempty"`

	// Dynamic range compression. See [RangeCompressionEffect].
	RangeCompression *RangeCompressionEffect `json:"range_compression,omitempty"`

	// Noise reduction. See [NoiseReductionEffect].
	NoiseReduction *NoiseReductionEffect `json:"noise_reduction,omitempty"`

	// Speech captioning. See [CaptioningEffect].
	Captioning *CaptioningEffect `json:"captioning,omitempty"`

	// Plugin effect. See [PluginEffect].
	Plugin *PluginEffect `json:"plugin,omitempty"`
}

// GainEffect is a per-channel gain effect.
//
// Applies a constant gain to each channel independently, in decibels. A
// positive value amplifies, a negative value attenuates, and 0 leaves the
// channel unchanged.
type GainEffect struct {
	// Gain per channel, in dB. The n-th entry applies to the n-th channel. If
	// fewer entries are given than there are channels, the last entry applies to
	// all remaining channels. If empty, a gain of 0 dB (unity) is applied to
	// every channel. Typical range is roughly -60 to +30 dB.
	ChannelGains []float64 `json:"channel_gains"`
}

// EqualizerEffect is a multi-band equalizer effect.
//
// Shapes the spectrum by applying an independent gain to each of a series of
// contiguous frequency bands. BandFrequencies and BandGains are parallel
// arrays and must have the same length: entry i defines band i.
//
// The bands are ordered from low to high frequency. BandFrequencies gives the
// upper edge of each band in ascending order; a band covers from the previous
// band's edge (or DC for the first band) up to its own edge. The final band
// extends up to the Nyquist frequency, so its edge only needs to be at or above
// the highest reproduced frequency.
type EqualizerEffect struct {
	// Upper edge frequency of each band, in Hz, in strictly ascending order. If
	// empty, a default of eight octave-spaced bands is used (from about 177 Hz up
	// to about 22627 Hz).
	BandFrequencies []float64 `json:"band_frequencies"`
	// Gain applied within each band, in dB. Parallel to BandFrequencies. A
	// positive value boosts the band, a negative value cuts it, and 0 leaves it
	// flat. If empty, all bands default to 0 dB (flat response).
	BandGains []float64 `json:"band_gains"`
}

// RangeCompressionEffect is a dynamic range compression effect.
//
// A multi-band automatic gain control that raises the level of quiet signals
// and holds louder signals near a set of per-band target levels, reducing the
// overall dynamic range and evening out perceived loudness.
type RangeCompressionEffect struct {
	// Maximum gain applied to quiet signals, in dB. Bounds how much the effect
	// may boost signals below the target level. Range 0 to 40 dB; recommended
	// default 30 dB.
	BoostLevel float64 `json:"boost_level,omitempty"`
	// Compression ratio applied to signals that exceed the target level,
	// expressed as the input-to-output ratio (for example 10 means 10:1). A
	// higher ratio makes the level more even; a lower ratio sounds more natural.
	// Range 1 (no compression) to 20; recommended default 10.
	CompressionRatio float64 `json:"compression_ratio,omitempty"`
	// Per-band target loudness. If omitted, the default per-band targets are
	// used. See [RangeCompressionLevels].
	Levels *RangeCompressionLevels `json:"levels,omitempty"`
}

// RangeCompressionLevels is the per-band target loudness for
// RangeCompressionEffect.
//
// Each field sets the loudness the compressor aims for in one frequency band,
// in dBFS (decibels relative to full scale, so 0 is the loudest possible and
// negative values are quieter). Range for each field is -40 to 0 dBFS.
type RangeCompressionLevels struct {
	// Target loudness for the low band, in dBFS. Recommended default -20 dBFS.
	BassTargetLevel float64 `json:"bass_target_level,omitempty"`
	// Target loudness for the mid band, in dBFS. Recommended default -8 dBFS.
	MidsTargetLevel float64 `json:"mids_target_level,omitempty"`
	// Target loudness for the high band, in dBFS. Recommended default -12 dBFS.
	TrebleTargetLevel float64 `json:"treble_target_level,omitempty"`
}

// NoiseReductionMode is the noise reduction algorithm.
type NoiseReductionMode int

const (
	// NoiseReductionDSP is classic spectral noise reduction. This is the default.
	NoiseReductionDSP NoiseReductionMode = iota
	// NoiseReductionRNN is neural-network noise reduction. More aggressive than
	// NoiseReductionDSP and generally more effective on speech.
	NoiseReductionRNN
)

// MarshalJSON encodes the NoiseReductionMode as its snake_case name.
func (i NoiseReductionMode) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// NoiseReductionEffect is a noise reduction effect.
//
// Attenuates steady background noise while preserving the desired signal. The
// Mode selects the algorithm. See [NoiseReductionMode].
type NoiseReductionEffect struct {
	// Noise reduction algorithm to use. See [NoiseReductionMode].
	Mode NoiseReductionMode `json:"mode,omitempty"`
}

// CaptioningEffect is a speech captioning effect.
//
// Adding this effect to a flow's effect chain enables live transcription of
// speech in that flow.
type CaptioningEffect struct {
	// BCP-47 language code of the spoken language to transcribe, for example
	// "en-US". If empty, the provider's default language is used.
	LanguageCode string `json:"language_code,omitempty"`
}

// PluginEffect is a plugin effect.
//
// Runs an instance of a loaded plugin as an effect in the chain.
type PluginEffect struct {
	// UID of the plugin to instantiate, as returned by LoadPlugin. The plugin
	// must be currently loaded.
	PluginUID string `json:"plugin_uid"`
	// Optional plugin-specific configuration passed to the plugin instance
	// constructor. An opaque protobuf message whose schema is defined by the
	// plugin developer and shared with the application.
	CustomConfig *anypb.Any `json:"custom_config,omitempty"`
}
