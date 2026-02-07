// Copyright (c) ViveSound, LLC.
// All rights reserved.

// Package vsctl is a Go client library for ViveEngine.
//
// ViveEngine is an audio orchestration engine for desktop. It sits between
// audio applications and the operating system, and lets you inject real-time
// effects into audio streams, capture audio, reroute streams between
// applications and devices, and add live captions.
//
// The package wraps the generated gRPC client and exposes the engine Control
// API as an idiomatic Go interface.
//
// Start here:
//
//   - [EngineClient]: connects to the engine and exposes each RPC as a method.
//   - [DiscoverEngines] and [DefaultEngine]: locate installed engines.
//   - [Error]: inspect and categorize failures returned by the client.
package vsctl
