// Copyright (c) ViveSound, LLC.
// All rights reserved.

package main

import (
	"os"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/internal/vsbuild"
)

func main() {
	code := commands.Execute(commands.Config{
		LibVersion: vsbuild.LibVersion,
		RpcVersion: vsbuild.RpcVersion,
		Argv:       os.Args[1:],
	})
	os.Exit(code)
}
