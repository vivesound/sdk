// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"encoding/json"

	"google.golang.org/protobuf/types/known/anypb"
)

// PluginType is the kind of a plugin binary, selecting how the engine loads
// and runs it.
type PluginType int

const (
	// PluginTypeUnspecified is unset. Not a valid value in a LoadPlugin request.
	PluginTypeUnspecified PluginType = iota
	// PluginTypeNative is a native plugin, a shared library loaded directly into
	// the engine's address space for the lowest overhead. The binary is a shared
	// library with a platform-specific extension: .dll on Windows, .so on Linux
	// and macOS.
	PluginTypeNative
	// PluginTypeGolang is a managed plugin written in Go using the vsplug
	// package. The plugin is compiled into a regular executable that the engine
	// runs as a separate process and communicates with over IPC. The binary is
	// an executable with a platform-specific extension: .exe on Windows, no
	// extension on Linux and macOS.
	PluginTypeGolang
)

// MarshalJSON encodes the PluginType as its snake_case name.
func (i PluginType) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// Plugin is a plugin loaded in the engine.
//
// Returned by LoadPlugin and listed by ListPlugins. This describes a loaded
// plugin binary, not an instance of it; instances are PluginEffect effects
// placed into flows.
type Plugin struct {
	// Identifier of the plugin. Derived from the plugin and stable across unload
	// and reload, so the same plugin keeps the same UID. Used to create
	// instances and to address the plugin in messaging calls.
	UID string `json:"uid"`
	// Kind of plugin binary. See [PluginType].
	Type PluginType `json:"type"`
	// Filesystem path the plugin was loaded from, as passed to LoadPlugin.
	Location string `json:"location"`
	// Number of instances currently created from this plugin across all flows.
	InstanceCount uint32 `json:"instance_count"`
}

// PluginMessage is a message produced by a plugin instance.
//
// Streamed by ReceiveMessages.
type PluginMessage struct {
	// Plugin that produced the message, as returned by LoadPlugin.
	SourcePluginUID string `json:"source_plugin_uid"`
	// Instance that produced the message, addressed by its effect within a flow.
	// See [EffectSelector].
	SourceEffect *EffectSelector `json:"source_effect,omitempty"`
	// Message payload. An opaque protobuf message whose schema is defined by the
	// plugin developer and shared with the application.
	MessagePayload *anypb.Any `json:"message_payload,omitempty"`
}
