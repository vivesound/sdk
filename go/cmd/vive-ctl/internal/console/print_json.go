// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console

import (
	"encoding/json"

	"github.com/fatih/color"
	"github.com/neilotoole/jsoncolor"
)

type IndentMode int

const (
	Indented IndentMode = iota
	OneLine  IndentMode = iota
)

func PrintJSON(v any, mode IndentMode) error {
	if color.NoColor {
		encoder := json.NewEncoder(Output)
		if mode == Indented {
			encoder.SetIndent("", "  ")
		}
		if err := encoder.Encode(v); err != nil {
			return err
		}
	} else {
		enc := jsoncolor.NewEncoder(Output)
		if mode == Indented {
			enc.SetIndent("", "  ")
		}
		enc.SetColors(&jsoncolor.Colors{
			Null:          jsoncolor.Color{},             // -
			Bool:          jsoncolor.Color("\x1b[35;1m"), // bold magenta
			Number:        jsoncolor.Color{},             // -
			String:        jsoncolor.Color("\x1b[32m"),   // green
			Key:           jsoncolor.Color("\x1b[34;1m"), // bold blue
			Bytes:         jsoncolor.Color{},             // -
			Time:          jsoncolor.Color("\x1b[32m"),   // green
			Punc:          jsoncolor.Color{},             // -
			TextMarshaler: jsoncolor.Color("\x1b[32m"),   // green
		})
		if err := enc.Encode(v); err != nil {
			return err
		}
	}
	return nil
}
