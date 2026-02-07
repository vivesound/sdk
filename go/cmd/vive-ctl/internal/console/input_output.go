// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console

import (
	"bufio"
	"io"
	"os"

	"github.com/fatih/color"
)

var (
	InputFD  = int(os.Stdin.Fd())
	OutputFD = int(os.Stdout.Fd())
	ErrorFD  = int(os.Stderr.Fd())
)

var (
	Input  = bufio.NewReader(os.Stdin)
	Output io.Writer = color.Output
	Error  io.Writer = os.Stderr
)

func RedirectOutput(w io.Writer) {
	Output = w
	Error = w
	color.NoColor = true
}

func RestoreOutput() {
	Output = color.Output
	Error = os.Stderr
	color.NoColor = false
}
