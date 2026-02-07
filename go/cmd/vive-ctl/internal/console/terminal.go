// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console

import (
	"fmt"

	"golang.org/x/term"
)

func IsTerminal() bool {
	return term.IsTerminal(OutputFD)
}

func EraseLine() error {
	_, err := fmt.Fprint(Output, "\033[1A\033[2K\r")
	return err
}
