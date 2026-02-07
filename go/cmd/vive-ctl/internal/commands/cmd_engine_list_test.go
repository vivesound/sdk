// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/vsctl"
)

type EngineListSuite struct {
	suite.Suite
	dir        string
	buf        *bytes.Buffer
	restoreDir func()
}

func TestEngineList(t *testing.T) {
	suite.Run(t, new(EngineListSuite))
}

func (s *EngineListSuite) SetupSuite() {
	dir, err := os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	s.dir = dir
	s.T().Cleanup(func() { _ = os.RemoveAll(dir) })

	s.writeMetadata("com.vivesound.viveengine-shared", map[string]string{
		"edition":     "ViveEngine (Shared)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52731",
	})
	s.writeMetadata("com.vivesound.viveengine-enterprise", map[string]string{
		"edition":     "ViveEngine (Enterprise)",
		"version":     "1.1.92",
		"rpc_address": "127.0.0.1:52732",
	})
}


func (s *EngineListSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = s.dir
	s.restoreDir = func() { vsctl.DiscoveryDir = old }
}

func (s *EngineListSuite) TearDownTest() {
	console.RestoreOutput()
	s.restoreDir()
}

func (s *EngineListSuite) writeMetadata(identifier string, meta map[string]string) {
	data, err := json.Marshal(meta)
	s.Require().NoError(err)
	path := filepath.Join(s.dir, identifier+".metadata.json")
	s.Require().NoError(os.WriteFile(path, data, 0o644))
}

func (s *EngineListSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"engine", "list"}, args...),
	})
}

// ReadDir returns entries in alphabetical order; "enterprise" < "shared".
func (s *EngineListSuite) TestShort() {
	s.run()
	s.Equal(dedent.Dedent(`
		EDITION                  VERSION  ADDRESS          IDENTIFIER
		ViveEngine (Enterprise)  1.1.92   127.0.0.1:52732  com.vivesound.viveengine-enterprise
		ViveEngine (Shared)      1.1.92   127.0.0.1:52731  com.vivesound.viveengine-shared
	`)[1:], s.buf.String())
}

func (s *EngineListSuite) TestShortNoHeader() {
	s.run("--no-header")
	s.Equal(dedent.Dedent(`
		ViveEngine (Enterprise)  1.1.92  127.0.0.1:52732  com.vivesound.viveengine-enterprise
		ViveEngine (Shared)      1.1.92  127.0.0.1:52731  com.vivesound.viveengine-shared
	`)[1:], s.buf.String())
}

func (s *EngineListSuite) TestJSON() {
	s.run("--json")
	s.Equal(dedent.Dedent(`
		[
		  {
		    "edition": "ViveEngine (Enterprise)",
		    "identifier": "com.vivesound.viveengine-enterprise",
		    "version": "1.1.92",
		    "rpc_address": "127.0.0.1:52732"
		  },
		  {
		    "edition": "ViveEngine (Shared)",
		    "identifier": "com.vivesound.viveengine-shared",
		    "version": "1.1.92",
		    "rpc_address": "127.0.0.1:52731"
		  }
		]
	`)[1:], s.buf.String())
}

func (s *EngineListSuite) TestEmptyNoError() {
	dir, err := os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	defer func() { _ = os.RemoveAll(dir) }()

	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	s.run()
	s.Equal("", s.buf.String())
}

func (s *EngineListSuite) TestEmptyJSON() {
	dir, err := os.MkdirTemp("", "vivetest_")
	s.Require().NoError(err)
	defer func() { _ = os.RemoveAll(dir) }()

	old := vsctl.DiscoveryDir
	vsctl.DiscoveryDir = dir
	defer func() { vsctl.DiscoveryDir = old }()

	s.run("--json")
	s.Equal(dedent.Dedent(`
		[]
	`)[1:], s.buf.String())
}
