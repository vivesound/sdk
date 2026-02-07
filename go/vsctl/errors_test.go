// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"vivesound.com/sdk/go/vsctl"
)

// Assert that err satisfies the umbrella Error interface, matches the expected
// category via errors.As, and matches no other category.
func assertErrorCategory(t *testing.T, err error, category string) {
	t.Helper()

	var umbrella vsctl.Error
	assert.Truef(t, errors.As(err, &umbrella),
		"expected %v to satisfy the umbrella Error interface", err)

	var (
		cfgErr  vsctl.ConfigurationError
		connErr vsctl.ConnectionError
		compErr vsctl.CompatibilityError
		rtErr   vsctl.RuntimeError
		reqErr  vsctl.RequestError
		lifeErr vsctl.LifecycleError
	)
	matches := map[string]bool{
		"Configuration": errors.As(err, &cfgErr),
		"Connection":    errors.As(err, &connErr),
		"Compatibility": errors.As(err, &compErr),
		"Runtime":       errors.As(err, &rtErr),
		"Request":       errors.As(err, &reqErr),
		"Lifecycle":     errors.As(err, &lifeErr),
	}
	for name, matched := range matches {
		if name == category {
			assert.Truef(t, matched, "expected %v to match %s category", err, name)
		} else {
			assert.Falsef(t, matched, "expected %v not to match %s category", err, name)
		}
	}
}

// ConfigurationError sentinels satisfy Error and the Configuration category only.
func TestConfigurationErrors(t *testing.T) {
	for _, err := range []error{
		vsctl.ErrClientConfigInvalid,
	} {
		assertErrorCategory(t, err, "Configuration")
	}
}

// ConnectionError sentinels satisfy Error and the Connection category only.
func TestConnectionErrors(t *testing.T) {
	for _, err := range []error{
		vsctl.ErrEngineNotDiscovered,
		vsctl.ErrEngineUnavailable,
	} {
		assertErrorCategory(t, err, "Connection")
	}
}

// CompatibilityError sentinels satisfy Error and the Compatibility category only.
func TestCompatibilityErrors(t *testing.T) {
	for _, err := range []error{
		vsctl.ErrEngineVersionMismatch,
		vsctl.ErrEngineUnexpectedResponse,
	} {
		assertErrorCategory(t, err, "Compatibility")
	}
}

// RuntimeError sentinels satisfy Error and the Runtime category only.
func TestRuntimeErrors(t *testing.T) {
	for _, err := range []error{
		vsctl.ErrEngineFault,
	} {
		assertErrorCategory(t, err, "Runtime")
	}
}

// RequestError sentinels satisfy Error and the Request category only.
func TestRequestErrors(t *testing.T) {
	for _, err := range []error{
		vsctl.ErrRequestInvalid,
		vsctl.ErrResourceNotFound,
		vsctl.ErrResourceAlreadyExists,
		vsctl.ErrResourceExhausted,
		vsctl.ErrPermissionDenied,
	} {
		assertErrorCategory(t, err, "Request")
	}
}

// LifecycleError sentinels satisfy Error and the Lifecycle category only.
func TestLifecycleErrors(t *testing.T) {
	for _, err := range []error{
		vsctl.ErrClientClosed,
		vsctl.ErrRequestTimeout,
		vsctl.ErrRequestCanceled,
	} {
		assertErrorCategory(t, err, "Lifecycle")
	}
}
