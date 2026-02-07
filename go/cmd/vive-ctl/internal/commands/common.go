// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"vivesound.com/sdk/go/vsctl"
)

// indentBlock prefixes every non-empty line of text with four spaces so that it
// renders as a code block in the generated markdown manual and as an indented
// block in terminal help.
func indentBlock(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "    " + line
		}
	}
	return strings.Join(lines, "\n")
}

type commonFlags struct {
	address string
	timeout time.Duration
	json    bool
}

func connectClient(common *commonFlags) (*vsctl.EngineClient, error) {
	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:        common.address,
		ConnectTimeout: common.timeout,
		RequestTimeout: common.timeout,
		CloseTimeout:   common.timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to engine: %w", err)
	}

	return client, nil
}

func closeClient(client *vsctl.EngineClient) {
	if err := client.Close(); err != nil {
		rootLog.Errorf("failed to close client: %v", err)
	}
}
