// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	// Allows to hard-code formatted dates in tests.
	time.Local = time.UTC

	os.Exit(m.Run())
}
