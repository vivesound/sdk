// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"encoding/json"
	"time"
)

// EventCode is the kind of change reported by an Event.
type EventCode int

const (
	// EventRunModeChanged means the run mode changed; read the new value with
	// GetRunMode. This can happen after user interaction, for example a call to
	// SetRunMode, or on its own, for example when a license expires and the
	// engine disables itself.
	EventRunModeChanged EventCode = iota
	// EventLicenseStateChanged means the license state changed; read the new
	// state with GetLicense. This can happen after user interaction, for example
	// a call to ActivateTrial, ActivateWithKey, ActivateWithCreds, or
	// DeactivateLicense, or on its own, for example when a license expires or the
	// engine re-verifies it in the background.
	EventLicenseStateChanged
	// EventPluginListChanged means the set of loaded plugins changed; read the
	// new list with ListPlugins. This can happen after user interaction, for
	// example a call to LoadPlugin or UnloadPlugin, or on its own, for example
	// when a plugin fails or its process exits.
	EventPluginListChanged
	// EventDeviceListChanged means the set of available devices changed; read the
	// new list with ListDevices. This can happen after user interaction, for
	// example connecting or disconnecting a device, or on its own, for example
	// when the system default input or output device changes.
	EventDeviceListChanged
)

// MarshalJSON encodes the EventCode as its snake_case name.
func (i EventCode) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// Event is a single event reporting a change in the engine's state.
//
// Streamed by ReceiveEvents. An event carries no payload beyond its Code and
// Time; it only signals that something changed. Subscribing reports later
// changes but not the current state.
type Event struct {
	// Point in time at which the engine emitted the event.
	Time time.Time `json:"time"`
	// What changed. See [EventCode].
	Code EventCode `json:"code"`
}
