// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"strings"

	"github.com/jessevdk/go-flags"

	"vivesound.com/sdk/go/vsapi"
)

// ParseEffect parses a single effect from args.
// Returns error if zero or more than one effect is specified.
func ParseEffect(args []string) (vsapi.EffectConfig, error) {
	if len(args) == 0 {
		return vsapi.EffectConfig{}, makeErr("",
			"Unexpected end of string\n"+
				"Expected: {effect_name} {effect_flags}...")
	}

	effectName := args[0]
	effectArgs := args[1:]

	e := effectByName[effectName]
	if e == nil {
		return vsapi.EffectConfig{}, makeErr("",
			"Unexpected token %q: not an effect name\n"+
				"Expected: {effect_name} {effect_flags}...\n"+
				"Got: %s\n"+
				"Allowed effects: %s",
			effectName,
			strings.Join(args, " "),
			strings.Join(availableEffects(), ", "))
	}
	opts := e.factory()

	effectParser, remainder, err := parseFlags(opts, effectArgs)
	if err != nil {
		if isFlagsErr(err, flags.ErrHelp) {
			return vsapi.EffectConfig{}, helpErr(effectName)
		}
		return vsapi.EffectConfig{}, patchErr(effectParser, effectName, err)
	}

	if len(remainder) > 0 {
		return vsapi.EffectConfig{}, makeErr(effectName,
			"Unexpected token %q: not a flag name\n"+
				"Expected: %s {effect_flags}...\n"+
				"Got: %s\n"+
				"Allowed flags: %s",
			remainder[0],
			effectName,
			strings.Join(args, " "),
			strings.Join(availableFlags(effectParser), ", "))
	}

	effect, err := opts.ToEffect()
	if err != nil {
		return vsapi.EffectConfig{}, patchErr(effectParser, effectName, err)
	}

	return effect, nil
}

// ParseEffectChain parses a sequence of effects from args.
// Returns error if no effects specified.
func ParseEffectChain(args []string) ([]vsapi.EffectConfig, error) {
	if len(args) == 0 {
		return nil, makeErr("",
			"Unexpected end of string\n"+
				"Expected: {effect_name} {effect_flags}...")
	}

	effectChain := make([]vsapi.EffectConfig, 0)

	for len(args) > 0 {
		effectName := args[0]

		effectEntry := effectByName[effectName]
		if effectEntry == nil {
			return nil, makeErr("",
				"Unexpected token %q: not an effect name\n"+
					"Expected: {effect_name} {effect_flags}...\n"+
					"Got: %s\n"+
					"Allowed effects: %s",
				effectName,
				strings.Join(args, " "),
				strings.Join(availableEffects(), ", "))
		}
		effectOpts := effectEntry.factory()

		effectParser, remainder, err := parseFlags(effectOpts, args[1:])
		if err != nil {
			if isFlagsErr(err, flags.ErrHelp) {
				return nil, helpErr(effectName)
			}
			return nil, patchErr(effectParser, effectName, err)
		}

		effect, err := effectOpts.ToEffect()
		if err != nil {
			return nil, patchErr(effectParser, effectName, err)
		}

		effectChain = append(effectChain, effect)
		args = remainder
	}

	return effectChain, nil
}

func parseFlags(opts any, args []string) (*flags.Parser, []string, error) {
	parser := flags.NewParser(opts, flags.PassAfterNonOption|flags.HelpFlag)
	remainder, err := parser.ParseArgs(args)
	if err != nil {
		// These errors indicate problems with struct tags in options.go,
		// not with user input.
		if isFlagsErr(err, flags.ErrShortNameTooLong) ||
			isFlagsErr(err, flags.ErrDuplicatedFlag) ||
			isFlagsErr(err, flags.ErrTag) ||
			isFlagsErr(err, flags.ErrInvalidTag) {
			panic(err)
		}
		return parser, nil, err
	}
	return parser, remainder, nil
}
