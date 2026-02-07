// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"bytes"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/jessevdk/go-flags"
)

// HelpEffect returns a help message for the named effect.
// Returns empty string if the effect is not found.
func HelpEffect(effectName string) string {
	entry, ok := effectByName[effectName]
	if !ok {
		return ""
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 6, ' ', 0)

	if entry.alias != "" {
		_, _ = fmt.Fprintf(w, "Effect Aliases:\n  %s\n\n", entry.alias)
	}

	_, _ = fmt.Fprintln(w, "Effect Flags:")
	for _, opt := range effectOptionList(entry) {
		_, _ = fmt.Fprintf(w, "  %s\t%s\n", optFlagString(opt), opt.Description)
	}
	_, _ = fmt.Fprintf(w, "  -h, --help\t%s\n", "help for effect")
	_ = w.Flush()

	return buf.String()
}

// HelpEffectsTable returns a formatted listing of all available effects, each
// followed by its options and their descriptions. Options are aligned within
// each effect and effects are separated by a blank line for readability.
func HelpEffectsTable() string {
	var buf bytes.Buffer
	_, _ = fmt.Fprintln(&buf, "Available Effects:")

	for i := range effectTable {
		entry := &effectTable[i]

		_, _ = fmt.Fprintf(&buf, "\n  %s  -  %s\n", entry.displayHeader(), entry.description)

		w := tabwriter.NewWriter(&buf, 0, 0, 3, ' ', 0)
		for _, opt := range effectOptionList(entry) {
			_, _ = fmt.Fprintf(w, "    %s\t%s\n", optFlagString(opt), opt.Description)
		}
		_ = w.Flush()
	}

	return buf.String()
}

// effectOptions returns the parsed flag options of an effect, excluding the
// implicit help flag.
func effectOptionList(entry *effectEntry) []*flags.Option {
	parser := flags.NewParser(entry.factory(), flags.HelpFlag)

	var allOpts []*flags.Option
	collectOpts(parser.Command.Group, &allOpts)
	return allOpts
}

// optFlagString formats an option's short/long names and value hint, e.g.
// "-k, --key UINT".
func optFlagString(opt *flags.Option) string {
	var flagStr string
	switch {
	case opt.ShortName != 0 && opt.LongName != "":
		flagStr = fmt.Sprintf("-%c, --%s", opt.ShortName, opt.LongName)
	case opt.ShortName != 0:
		flagStr = fmt.Sprintf("-%c", opt.ShortName)
	default:
		flagStr = fmt.Sprintf("--%s", opt.LongName)
	}
	if hint := optValueHint(opt); hint != "" {
		flagStr = flagStr + " " + hint
	}
	return flagStr
}

func optValueHint(opt *flags.Option) string {
	if len(opt.Choices) > 0 {
		return strings.Join(opt.Choices, "|")
	}
	return opt.ValueName
}
