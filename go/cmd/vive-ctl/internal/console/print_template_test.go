// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type PrintTemplateSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func TestPrintTemplate(t *testing.T) {
	suite.Run(t, new(PrintTemplateSuite))
}

func (s *PrintTemplateSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *PrintTemplateSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *PrintTemplateSuite) TestPrintTemplate() {
	s.Run("Struct", func() {
		type Data struct {
			Name string
		}
		err := console.PrintTemplate("hello {{.Name}}", Data{Name: "world"})
		s.NoError(err)
		s.Equal("hello world", s.buf.String())
	})
	s.Run("Map", func() {
		err := console.PrintTemplate("hello {{.Name}}", map[string]string{"Name": "world"})
		s.NoError(err)
		s.Equal("hello world", s.buf.String())
	})
}

func (s *PrintTemplateSuite) TestTemplateFuncs() {
	t0 := time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC)
	dur := 2*time.Hour + 3*time.Minute + 4*time.Second + 500*time.Millisecond

	subtests := []struct {
		name     string
		tmpl     string
		data     any
		expected string
	}{
		{
			name:     "Title",
			tmpl:     `{{title "Hello"}}`,
			data:     nil,
			expected: "Hello",
		},
		{
			name:     "Key",
			tmpl:     `{{key "mykey"}}`,
			data:     nil,
			expected: "mykey",
		},
		{
			name:     "Value",
			tmpl:     `{{value "myval"}}`,
			data:     nil,
			expected: "myval",
		},
		{
			name:     "Accented",
			tmpl:     `{{accented "accent"}}`,
			data:     nil,
			expected: "accent",
		},
		{
			name:     "Dimmed",
			tmpl:     `{{dimmed "dim"}}`,
			data:     nil,
			expected: "dim",
		},
		{
			name:     "Lower",
			tmpl:     `{{lower "HELLO"}}`,
			data:     nil,
			expected: "hello",
		},
		{
			name:     "Upper",
			tmpl:     `{{upper "hello"}}`,
			data:     nil,
			expected: "HELLO",
		},
		{
			name:     "Quote",
			tmpl:     `{{quote "hello"}}`,
			data:     nil,
			expected: `"hello"`,
		},
		{
			name:     "FloatWhole",
			tmpl:     `{{float .}}`,
			data:     float64(3),
			expected: "3",
		},
		{
			name:     "FloatDecimal",
			tmpl:     `{{float .}}`,
			data:     float64(2.5),
			expected: "2.5",
		},
		{
			name:     "FloatZero",
			tmpl:     `{{float .}}`,
			data:     float64(0),
			expected: "0",
		},
		{
			name:     "FloatlistEmpty",
			tmpl:     `{{floatlist .}}`,
			data:     []float64{},
			expected: "[]",
		},
		{
			name:     "FloatlistSingle",
			tmpl:     `{{floatlist .}}`,
			data:     []float64{1.5},
			expected: "[1.5]",
		},
		{
			name:     "FloatlistMultiple",
			tmpl:     `{{floatlist .}}`,
			data:     []float64{1.0, 0.5, 0.8},
			expected: "[1, 0.5, 0.8]",
		},
		{
			name:     "DatetimeNonzero",
			tmpl:     `{{datetime .}}`,
			data:     t0,
			expected: t0.Local().Format(time.RFC1123Z),
		},
		{
			name:     "DatetimeZero",
			tmpl:     `{{datetime .}}`,
			data:     time.Time{},
			expected: "",
		},
		{
			name:     "TimestampNonzero",
			tmpl:     `{{timestamp .}}`,
			data:     t0,
			expected: t0.Local().Format("2006-01-02 15:04:05.000"),
		},
		{
			name:     "TimestampZero",
			tmpl:     `{{timestamp .}}`,
			data:     time.Time{},
			expected: "",
		},
		{
			name:     "Timecode",
			tmpl:     `{{timecode .}}`,
			data:     dur,
			expected: "02:03:04",
		},
	}

	for _, tc := range subtests {
		s.Run(tc.name, func() {
			err := console.PrintTemplate(tc.tmpl, tc.data)
			s.NoError(err)
			s.Equal(tc.expected, s.buf.String())
		})
	}
}
