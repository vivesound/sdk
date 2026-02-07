// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type ConfigSuite struct {
	suite.Suite
}

func TestConfig(t *testing.T) {
	suite.Run(t, new(ConfigSuite))
}

func (s *ConfigSuite) TestUserName() {
	s.Run("Empty", func() {
		config := EngineConfig{}
		err := config.setDefaults()
		s.Require().NoError(err)
		s.NotEmpty(config.UserName)
	})

	s.Run("NonEmpty", func() {
		config := EngineConfig{UserName: "test-user"}
		err := config.setDefaults()
		s.Require().NoError(err)
		s.Equal("test-user", config.UserName)
	})
}

func (s *ConfigSuite) TestTimeouts() {
	s.Run("Zero", func() {
		config := EngineConfig{}
		err := config.setDefaults()
		s.Require().NoError(err)
		s.Equal(DefaultConnectTimeout, config.ConnectTimeout)
		s.Equal(DefaultRequestTimeout, config.RequestTimeout)
		s.Equal(DefaultCloseTimeout, config.CloseTimeout)
	})

	s.Run("NonZero", func() {
		config := EngineConfig{
			ConnectTimeout: 1 * time.Second,
			RequestTimeout: 2 * time.Second,
			CloseTimeout:   3 * time.Second,
		}
		err := config.setDefaults()
		s.Require().NoError(err)
		s.Equal(1*time.Second, config.ConnectTimeout)
		s.Equal(2*time.Second, config.RequestTimeout)
		s.Equal(3*time.Second, config.CloseTimeout)
	})
}
