// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console

import (
	"fmt"
	"strings"

	"golang.org/x/term"
)

func ReadSecret(prompt string) (string, error) {
	if !term.IsTerminal(InputFD) || !term.IsTerminal(ErrorFD) {
		line, err := Input.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("failed to read secret: %w", err)
		}
		return strings.TrimSpace(line), nil
	}

	for {
		_, _ = fmt.Fprint(Error, prompt)
		b, err := term.ReadPassword(InputFD)
		_, _ = fmt.Fprintln(Error)

		if err != nil {
			return "", fmt.Errorf("failed to read secret: %w", err)
		}

		secret := strings.TrimSpace(string(b))
		if secret != "" {
			return secret, nil
		}

		_, _ = fmt.Fprintln(Error, "Secret cannot be empty. Please try again.")
	}
}
