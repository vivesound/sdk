// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl

import (
	"fmt"
	"os/user"
	"time"
)

const (
	// NoTimeout disables the timeout when used as a ConnectTimeout,
	// RequestTimeout, or CloseTimeout. The operation then waits indefinitely.
	NoTimeout time.Duration = -1

	// DefaultConnectTimeout is the ConnectTimeout used when it is left zero.
	// It is [NoTimeout], so connecting waits indefinitely by default.
	DefaultConnectTimeout = NoTimeout

	// DefaultRequestTimeout is the RequestTimeout used when it is left zero.
	DefaultRequestTimeout = 1 * time.Minute

	// DefaultCloseTimeout is the CloseTimeout used when it is left zero.
	DefaultCloseTimeout = 10 * time.Second
)

// ConnectMode selects how connecting behaves when the requested UserName is not
// the currently active OS user.
type ConnectMode int

const (
	// ConnectWaitUser blocks connecting until the requested user becomes the
	// active user. This is the default.
	ConnectWaitUser ConnectMode = iota
	// ConnectFailFast makes connecting fail immediately when the requested user
	// is not the active user.
	ConnectFailFast
)

// EngineConfig configures an [EngineClient]. The zero value is valid: every unset
// field falls back to the default documented on it.
type EngineConfig struct {
	// Address is the gRPC address of the engine, e.g. "127.0.0.1:52731".
	// If empty, the engine is auto-detected via [DefaultEngine].
	Address string

	// ConnectMode selects the behavior when UserName is not the active OS user.
	// Defaults to [ConnectWaitUser].
	ConnectMode ConnectMode
	// UserName is the OS user the session is opened for. If empty, the current
	// process user is used.
	UserName string

	// ConnectTimeout bounds establishing the connection and opening the session.
	// Zero selects [DefaultConnectTimeout]; [NoTimeout] or negative waits
	// indefinitely.
	ConnectTimeout time.Duration
	// RequestTimeout bounds a single request to the engine. Zero selects
	// [DefaultRequestTimeout]; [NoTimeout] or negative waits indefinitely.
	RequestTimeout time.Duration
	// CloseTimeout bounds closing the client and its session. Zero, NoTimeout,
	// or negative selects [DefaultCloseTimeout], because a blocked Close cannot be
	// canceled, and timeout is the only way to interrupt it.
	CloseTimeout time.Duration
}

func (config *EngineConfig) setDefaults() error {
	if config.UserName == "" {
		currentUser, err := user.Current()
		if err != nil {
			return fmt.Errorf("%w: can't determine user: %w", ErrEngineNotDiscovered, err)
		}
		config.UserName = currentUser.Username
	}

	if config.ConnectTimeout == 0 {
		config.ConnectTimeout = DefaultConnectTimeout
	}

	if config.RequestTimeout == 0 {
		config.RequestTimeout = DefaultRequestTimeout
	}

	// NOTE: we don't allow infinite close timeout because we don't provide
	// a way to cancel blocked Close().
	if config.CloseTimeout <= 0 {
		config.CloseTimeout = DefaultCloseTimeout
	}

	return nil
}
