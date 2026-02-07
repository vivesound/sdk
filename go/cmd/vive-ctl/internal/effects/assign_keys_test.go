// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
	"vivesound.com/sdk/go/vsapi"
)

type AssignKeysSuite struct {
	suite.Suite
}

func TestAssignKeys(t *testing.T) {
	suite.Run(t, new(AssignKeysSuite))
}

func (s *AssignKeysSuite) TestAllImplicit() {
	chain := []vsapi.EffectConfig{
		{
			EffectKey: 0,
			Gain:      &vsapi.GainEffect{},
		},
		{
			EffectKey:      0,
			NoiseReduction: &vsapi.NoiseReductionEffect{},
		},
		{
			EffectKey:     0,
			Captioning: &vsapi.CaptioningEffect{}},
	}

	effects.AssignKeys(chain)

	s.Equal(uint32(1), chain[0].EffectKey)
	s.Equal(uint32(2), chain[1].EffectKey)
	s.Equal(uint32(3), chain[2].EffectKey)
}

func (s *AssignKeysSuite) TestAllExplicit() {
	chain := []vsapi.EffectConfig{
		{
			EffectKey: 10,
			Gain:      &vsapi.GainEffect{},
		},
		{
			EffectKey:     20,
			Captioning: &vsapi.CaptioningEffect{}},
	}

	effects.AssignKeys(chain)

	s.Equal(uint32(10), chain[0].EffectKey)
	s.Equal(uint32(20), chain[1].EffectKey)
}

func (s *AssignKeysSuite) TestMixed() {
	// chain[0] explicit=10
	// chain[1] implicit (min unused=1)
	// chain[2] explicit=20

	chain := []vsapi.EffectConfig{
		{
			EffectKey: 10,
			Gain:      &vsapi.GainEffect{},
		},
		{
			EffectKey:      0,
			NoiseReduction: &vsapi.NoiseReductionEffect{},
		},
		{
			EffectKey:     20,
			Captioning: &vsapi.CaptioningEffect{}},
	}

	effects.AssignKeys(chain)

	s.Equal(uint32(10), chain[0].EffectKey)
	s.Equal(uint32(1), chain[1].EffectKey)
	s.Equal(uint32(20), chain[2].EffectKey)
}

func (s *AssignKeysSuite) TestSkipExisting() {
	// explicit keys 1 and 3
	// implicit should be 2 and 4

	chain := []vsapi.EffectConfig{
		{
			EffectKey: 1,
			Gain:      &vsapi.GainEffect{},
		},
		{
			EffectKey:      0,
			NoiseReduction: &vsapi.NoiseReductionEffect{},
		},
		{
			EffectKey:     3,
			Captioning: &vsapi.CaptioningEffect{}},
		{
			EffectKey: 0,
			Equalizer: &vsapi.EqualizerEffect{},
		},
	}

	effects.AssignKeys(chain)

	s.Equal(uint32(1), chain[0].EffectKey)
	s.Equal(uint32(2), chain[1].EffectKey)
	s.Equal(uint32(3), chain[2].EffectKey)
	s.Equal(uint32(4), chain[3].EffectKey)
}

func (s *AssignKeysSuite) TestEmpty() {
	var chain []vsapi.EffectConfig

	effects.AssignKeys(chain)

	s.Nil(chain)
}
