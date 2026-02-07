// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"testing"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type RootSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestRoot(t *testing.T) {
	suite.Run(t, new(RootSuite))
}

func (s *RootSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *RootSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *RootSuite) TestVersion() {
	commands.Execute(commands.Config{
		LibVersion: "1.2.3",
		RpcVersion: "4.5.6",
		Argv:       []string{"--version"},
	})
	s.Equal(
		dedent.Dedent(`
			vive-ctl 1.2.3
			Built with VsEngine RPC 4.5.6
		`)[1:],
		s.buf.String())
}
