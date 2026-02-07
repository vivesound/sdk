// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

// RunMode is the return value of GetRunMode and SetRunMode.
//
// Reports whether the engine is currently active on the input and output audio
// paths.
type RunMode struct {
	// Current state of input processing.
	InputProcessing ProcessingMode `json:"input_processing"`
	// Current state of output processing.
	OutputProcessing ProcessingMode `json:"output_processing"`
}

// ProcessingMode is the state of the engine for a single audio direction
// (input or output).
type ProcessingMode struct {
	// Whether the engine is active on this direction. When false, the engine
	// detaches from the corresponding audio path and audio flows through the OS
	// unmodified.
	Enabled bool `json:"enabled"`
}
