// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"strings"
	"unicode"
)

func pascalToSnake(s string) string {
	var result strings.Builder
	runes := []rune(s)

	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			// Check if this is not part of an abbreviation
			if i == len(runes)-1 || !unicode.IsUpper(runes[i+1]) {
				// Last char or next char is lowercase - add underscore
				if !(i > 1 && unicode.IsUpper(runes[i-1])) {
					result.WriteRune('_')
				}
			}
		}
		result.WriteRune(unicode.ToLower(r))
	}
	return result.String()
}
