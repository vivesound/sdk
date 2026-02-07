// Copyright (c) ViveSound, LLC.
// All rights reserved.

//go:build ignore

// NOTE: This file is excluded from build.
// It is invoked via `go run` from tools.go during build.

// We want `protoc` to use:
//
//	go run google.golang.org/protobuf/cmd/protoc-gen-go
//	go run google.golang.org/grpc/cmd/protoc-gen-go-grpc
//
// instead of:
//
//	protoc-gen-go
//	protoc-gen-go-grpc
//
// ..so that these tools and their versions are managed by our go.mod
// and don't need to be pre-installed system-wide.
//
// `protoc` allows to specify plugin paths via `--plugin` flag, but it
// accepts only executable path but not a shell command.
//
// This script works that around by generating temporary trampoline scripts
// and passing their paths to `protoc`.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const ProtocGenGoSh = `#!/bin/sh
exec go run google.golang.org/protobuf/cmd/protoc-gen-go "$@"
`

const ProtocGenGoGrpcSh = `#!/bin/sh
exec go run google.golang.org/grpc/cmd/protoc-gen-go-grpc "$@"
`

const ProtocGenGoBat = `@echo off
go run google.golang.org/protobuf/cmd/protoc-gen-go %*
`

const ProtocGenGoGrpcBat = `@echo off
go run google.golang.org/grpc/cmd/protoc-gen-go-grpc %*
`

func run() int {
	tempDir, err := os.MkdirTemp("", "vsctl-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tempDir)

	var protocGenGo, protocGenGoGrpc string
	var protocGenGoContent, protocGenGoGrpcContent []byte

	if runtime.GOOS == "windows" {
		protocGenGo = filepath.Join(tempDir, "protoc-gen-go.bat")
		protocGenGoGrpc = filepath.Join(tempDir, "protoc-gen-go-grpc.bat")
		protocGenGoContent = []byte(ProtocGenGoBat)
		protocGenGoGrpcContent = []byte(ProtocGenGoGrpcBat)
	} else {
		protocGenGo = filepath.Join(tempDir, "protoc-gen-go.sh")
		protocGenGoGrpc = filepath.Join(tempDir, "protoc-gen-go-grpc.sh")
		protocGenGoContent = []byte(ProtocGenGoSh)
		protocGenGoGrpcContent = []byte(ProtocGenGoGrpcSh)
	}

	err = os.WriteFile(protocGenGo, protocGenGoContent, 0755)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(protocGenGoGrpc, protocGenGoGrpcContent, 0755)
	if err != nil {
		panic(err)
	}

	args := []string{
		"--plugin=protoc-gen-go=" + protocGenGo,
		"--plugin=protoc-gen-go-grpc=" + protocGenGoGrpc,
	}
	args = append(args, os.Args[1:]...)

	cmd := exec.Command("protoc", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err = cmd.Run()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return exitError.ExitCode()
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
