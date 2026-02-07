// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

type effectEntry struct {
	name        string
	alias       string
	description string
	factory     func() effectOptions
}

func (e *effectEntry) displayName() string {
	if e.alias != "" {
		return e.alias
	}
	return e.name
}

// displayHeader returns the effect name, with its alias in parentheses when set,
// e.g. "equalizer (eq)".
func (e *effectEntry) displayHeader() string {
	if e.alias != "" {
		return e.name + " (" + e.alias + ")"
	}
	return e.name
}

var effectTable = []effectEntry{
	{
		name:        "gain",
		alias:       "",
		description: "channel gain adjustment",
		factory:     func() effectOptions { return &gainOptions{} },
	},
	{
		name:        "equalizer",
		alias:       "eq",
		description: "equalizer with frequency bands",
		factory:     func() effectOptions { return &equalizerOptions{} },
	},
	{
		name:        "noise_reduction",
		alias:       "nr",
		description: "noise reduction filter",
		factory:     func() effectOptions { return &noiseReductionOptions{} },
	},
	{
		name:        "range_compression",
		alias:       "drc",
		description: "dynamic range compression",
		factory:     func() effectOptions { return &rangeCompressionOptions{} },
	},
	{
		name:        "captioning",
		alias:       "cap",
		description: "real-time speech-to-text",
		factory:     func() effectOptions { return &captioningOptions{} },
	},
	{
		name:        "plugin",
		alias:       "plug",
		description: "third-party plugin effect",
		factory:     func() effectOptions { return &pluginOptions{} },
	},
}

// effectByName maps effect names and aliases to their table entries.
var effectByName map[string]*effectEntry

func init() {
	effectByName = make(map[string]*effectEntry, len(effectTable)*2)
	for i := range effectTable {
		e := &effectTable[i]
		effectByName[e.name] = e
		if e.alias != "" {
			effectByName[e.alias] = e
		}
	}
}
