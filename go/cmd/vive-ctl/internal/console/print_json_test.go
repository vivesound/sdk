// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console_test

import (
	"bytes"
	"testing"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type PrintJSONSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestPrintJSON(t *testing.T) {
	suite.Run(t, new(PrintJSONSuite))
}

func (s *PrintJSONSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PrintJSONSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *PrintJSONSuite) TestPrintJSON() {
	subtests := []struct {
		name     string
		mode     console.IndentMode
		expected string
	}{
		{
			name: "Indented",
			mode: console.Indented,
			expected: dedent.Dedent(`
				{
				  "key": "value"
				}
			`)[1:],
		},
		{
			name:     "OneLine",
			mode:     console.OneLine,
			expected: `{"key":"value"}` + "\n",
		},
	}

	for _, tc := range subtests {
		s.Run(tc.name, func() {
			err := console.PrintJSON(map[string]string{"key": "value"}, tc.mode)
			s.NoError(err)
			s.Equal(tc.expected, s.buf.String())
		})
	}
}
