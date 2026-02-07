// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jessevdk/go-flags"
)

// ErrHelp is returned by ParseEffect and ParseEffectChain when
// -h or --help is requested for an effect.
type ErrHelp struct {
	EffectName string
}

func (e *ErrHelp) Error() string {
	return "help requested for effect: " + e.EffectName
}

func helpErr(effectName string) error {
	return &ErrHelp{EffectName: effectName}
}

func makeErr(prefix, str string, args ...any) error {
	text := fmt.Sprintf(str, args...)

	if prefix != "" {
		text = prefixText(prefix, text)
	}

	return errors.New(text)
}

// This function takes error from go-flags and slightly re-formats it.
// It mostly consists of ugly hacks that improves console UX a bit.
// A proper solution would be to send a patch to go-flags to support structural
// error reporting, and use that here. Maybe will happen some day.
// All substitutions are pretty conservative, so if go-flags changes formatting,
// they won't trigger and we'll just revert to original error messages (and
// also our tests will fail).
func patchErr(parser *flags.Parser, prefix string, err error) error {
	text := err.Error()

	switch {
	case isFlagsErr(err, flags.ErrMarshal):
		// Error reported from UnmarshalFlag().
		// Remove type name from message, split long line.
		re := regexp.MustCompile(`^(.+\S)\s*\(expected [^)]+\):\s*(.+)$`)
		if m := re.FindStringSubmatch(text); m != nil {
			text = fmt.Sprintf("%s\n%s", m[1], m[2])
		}

	case isFlagsErr(err, flags.ErrInvalidChoice):
		// Error triggered by "choice" tag.
		// Split long line.
		text = strings.ReplaceAll(text, ". Allowed", "\nAllowed")

	case isFlagsErr(err, flags.ErrUnknownFlag):
		// Error triggered by invalid --flag.
		// Add a hint with valid flags for current effect.
		text = fmt.Sprintf("%s\nAllowed flags: %s",
			text,
			strings.Join(availableFlags(parser), ", "))
	}

	// Uniform formatting for all errors.
	text = sanitizeText(text)
	if prefix != "" {
		// Add effect prefix.
		text = prefixText(prefix, text)
	}

	// Create a new multi-line error from re-formatted text. All we need to do
	// with it is to print it, so there is no need to wrap original error.
	return errors.New(text)
}

func isFlagsErr(err error, errType flags.ErrorType) bool {
	var flagsErr *flags.Error
	return errors.As(err, &flagsErr) && flagsErr.Type == errType
}

func sanitizeText(text string) string {
	text = strings.ReplaceAll(text, "`", "'")

	var sb strings.Builder
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(strings.ToUpper(line[0:1]))
		sb.WriteString(line[1:])
	}

	return sb.String()
}

func prefixText(prefix, text string) string {
	var sb strings.Builder
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(prefix)
		sb.WriteString(": ")
		sb.WriteString(line)
	}
	return sb.String()
}

func availableEffects() []string {
	names := make([]string, 0, len(effectTable))
	for i := range effectTable {
		names = append(names, effectTable[i].displayName())
	}
	return names
}

func availableFlags(parser *flags.Parser) []string {
	var allOpts []*flags.Option
	collectOpts(parser.Command.Group, &allOpts)

	var parts []string
	for _, opt := range allOpts {
		if opt.LongName == "help" {
			continue
		}
		if opt.ShortName != 0 {
			parts = append(parts, fmt.Sprintf("-%c", opt.ShortName))
		} else if opt.LongName != "" {
			parts = append(parts, fmt.Sprintf("--%s", opt.LongName))
		}
	}

	return parts
}

func collectOpts(g *flags.Group, result *[]*flags.Option) {
	*result = append(*result, g.Options()...)
	for _, sg := range g.Groups() {
		collectOpts(sg, result)
	}
}
