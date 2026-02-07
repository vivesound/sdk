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

type PrintTableSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestPrintTable(t *testing.T) {
	suite.Run(t, new(PrintTableSuite))
}

func (s *PrintTableSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PrintTableSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *PrintTableSuite) TestPrintTable() {
	subtests := []struct {
		name     string
		header   []string
		rows     [][]string
		expected string
	}{
		{
			name:   "TwoColumns",
			header: []string{"NAME", "VALUE"},
			rows: [][]string{
				{"foo", "bar"},
				{"baz", "qux"},
			},
			expected: dedent.Dedent(`
				NAME  VALUE
				foo   bar
				baz   qux
			`)[1:],
		},
		{
			name:     "HeaderOnly",
			header:   []string{"NAME", "VALUE"},
			rows:     nil,
			expected: "NAME  VALUE\n",
		},
		{
			name:   "LongValues",
			header: []string{"NAME", "VALUE"},
			rows: [][]string{
				{"short", "x"},
				{"a", "very-long-value"},
			},
			expected: dedent.Dedent(`
				NAME   VALUE
				short  x
				a      very-long-value
			`)[1:],
		},
		{
			name:   "ThreeColumns",
			header: []string{"A", "B", "C"},
			rows: [][]string{
				{"1", "2", "3"},
			},
			expected: dedent.Dedent(`
				A  B  C
				1  2  3
			`)[1:],
		},
	}

	for _, tc := range subtests {
		s.Run(tc.name, func() {
			err := console.PrintTable(tc.header, tc.rows, "")
			s.NoError(err)
			s.Equal(tc.expected, s.buf.String())
		})
	}
}

func (s *PrintTableSuite) TestPrintTablePrefix() {
	subtests := []struct {
		name     string
		prefix   string
		header   []string
		rows     [][]string
		expected string
	}{
		{
			name:   "PrefixTwoColumns",
			prefix: ">> ",
			header: []string{"NAME", "VALUE"},
			rows: [][]string{
				{"foo", "bar"},
				{"baz", "qux"},
			},
			expected: dedent.Dedent(`
				>> NAME  VALUE
				>> foo   bar
				>> baz   qux
			`)[1:],
		},
		{
			name:   "PrefixHeaderOnly",
			prefix: "  ",
			header: []string{"NAME", "VALUE"},
			rows:   nil,
			expected: "  NAME  VALUE\n",
		},
		{
			name:   "PrefixThreeColumns",
			prefix: "* ",
			header: []string{"A", "B", "C"},
			rows: [][]string{
				{"1", "2", "3"},
			},
			expected: dedent.Dedent(`
				* A  B  C
				* 1  2  3
			`)[1:],
		},
	}

	for _, tc := range subtests {
		s.Run(tc.name, func() {
			err := console.PrintTable(tc.header, tc.rows, tc.prefix)
			s.NoError(err)
			s.Equal(tc.expected, s.buf.String())
		})
	}
}
