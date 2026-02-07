// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"fmt"
	"strconv"

	"vivesound.com/sdk/go/vsapi"
)

// ParseDirection parses a flow direction string ("input" or "output").
func ParseDirection(dir string) (vsapi.FlowDirection, error) {
	switch dir {
	case "input":
		return vsapi.FlowDirectionInput, nil
	case "output":
		return vsapi.FlowDirectionOutput, nil
	case "":
		return 0, fmt.Errorf("--dir is required")
	default:
		return 0, fmt.Errorf("invalid --dir %q: must be input or output", dir)
	}
}

// ParseScope parses a flow scope string ("default").
func ParseScope(scopeName string) (vsapi.FlowScope, error) {
	switch scopeName {
	case "default", "":
		return vsapi.FlowScopeDefault, nil
	default:
		return 0, fmt.Errorf("invalid --scope %q: must be default", scopeName)
	}
}

// ParseKey parses a required, non-zero effect key from the given flag value.
// flagName is used to render error messages (e.g. "--key").
func ParseKey(value string, flagName string) (uint32, error) {
	if value == "" {
		return 0, fmt.Errorf("%s is required", flagName)
	}
	n, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: must be a non-negative integer", flagName, value)
	}
	if n == 0 {
		return 0, fmt.Errorf("invalid %s %q: must be non-zero", flagName, value)
	}
	return uint32(n), nil
}
