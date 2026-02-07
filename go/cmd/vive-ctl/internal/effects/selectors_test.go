// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
	"vivesound.com/sdk/go/vsapi"
)

type SelectorsSuite struct {
	suite.Suite
}

func TestSelectors(t *testing.T) {
	suite.Run(t, new(SelectorsSuite))
}

func (s *SelectorsSuite) TestParseDirection() {
	tests := []struct {
		input   string
		want    vsapi.FlowDirection
		wantErr string
	}{
		{"input", vsapi.FlowDirectionInput, ""},
		{"output", vsapi.FlowDirectionOutput, ""},
		{"", 0, "--dir is required"},
		{"bogus", 0, `invalid --dir "bogus": must be input or output`},
	}

	for _, tc := range tests {
		s.Run(tc.input, func() {
			got, err := effects.ParseDirection(tc.input)
			if tc.wantErr != "" {
				s.EqualError(err, tc.wantErr)
			} else {
				s.NoError(err)
				s.Equal(tc.want, got)
			}
		})
	}
}

func (s *SelectorsSuite) TestParseScope() {
	tests := []struct {
		input   string
		want    vsapi.FlowScope
		wantErr string
	}{
		{"default", vsapi.FlowScopeDefault, ""},
		{"", vsapi.FlowScopeDefault, ""},
		{"bogus", 0, `invalid --scope "bogus": must be default`},
	}

	for _, tc := range tests {
		name := tc.input
		if name == "" {
			name = "(empty)"
		}
		s.Run(name, func() {
			got, err := effects.ParseScope(tc.input)
			if tc.wantErr != "" {
				s.EqualError(err, tc.wantErr)
			} else {
				s.NoError(err)
				s.Equal(tc.want, got)
			}
		})
	}
}

func (s *SelectorsSuite) TestParseKey() {
	tests := []struct {
		input    string
		flagName string
		want     uint32
		wantErr  string
	}{
		{"5", "--key", 5, ""},
		{"", "--key", 0, "--key is required"},
		{"0", "--key", 0, `invalid --key "0": must be non-zero`},
		{"abc", "--key", 0, `invalid --key "abc": must be a non-negative integer`},
	}

	for _, tc := range tests {
		name := tc.input
		if name == "" {
			name = "(empty)"
		}
		s.Run(name, func() {
			got, err := effects.ParseKey(tc.input, tc.flagName)
			if tc.wantErr != "" {
				s.EqualError(err, tc.wantErr)
			} else {
				s.NoError(err)
				s.Equal(tc.want, got)
			}
		})
	}
}
