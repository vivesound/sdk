// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"encoding/json"
	"time"
)

// CaptionsProvider is the captioning provider.
type CaptionsProvider int

const (
	// CaptionsProviderBilled is the built-in provider billed by ViveSound.
	// Requires no credentials, but is only available when the license allows it.
	CaptionsProviderBilled CaptionsProvider = iota
	// CaptionsProviderBYOC is the Bring Your Own Cloud provider that uses the
	// user's own cloud account. Requires credentials to be supplied in
	// CaptionsConfig.ByocAuth.
	CaptionsProviderBYOC
)

// MarshalJSON encodes the CaptionsProvider as its snake_case name.
func (i CaptionsProvider) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// CaptionsAuth holds credentials for the Bring Your Own Cloud captioning
// provider.
//
// Supplies the keys of the user's own AWS account, used to access AWS
// Transcribe.
type CaptionsAuth struct {
	// AWS access key ID. Required and must be non-empty.
	AWSAccessKey string `json:"aws_access_key"`
	// AWS secret access key. Required and must be non-empty.
	AWSSecretKey string `json:"aws_secret_key"`
}

// CaptionsConfig is the captioning provider configuration.
//
// Return value of ConfigureCaptions, also carried by its input argument. In a
// return value ByocAuth is never set, because the credentials are write-only.
type CaptionsConfig struct {
	// Captioning provider to use. See [CaptionsProvider].
	Provider CaptionsProvider `json:"provider"`
	// Cloud credentials for the Bring Your Own Cloud provider. Required when
	// Provider is CaptionsProviderBYOC, and must be omitted otherwise. See
	// CaptionsAuth.
	ByocAuth *CaptionsAuth `json:"byoc_auth,omitempty"`
}

// Caption is a single caption produced by captioning.
//
// Streamed by ReceiveCaptions.
type Caption struct {
	// Device whose audio stream this caption was transcribed from.
	DeviceUID string `json:"device_uid"`
	// Position of the caption within the audio stream, measured from the moment
	// captioning started.
	Timecode time.Duration `json:"timecode"`
	// Label of the detected speaker, when speaker identification is available.
	// Only populated by providers that support it, and otherwise left empty.
	Speaker string `json:"speaker"`
	// Whether this is a partial caption. While a phrase is being spoken, it is
	// delivered as a series of partial captions, each of which may hold an
	// incomplete phrase, be inaccurate, and change as the speaker continues. The
	// phrase ends with a single final caption (with IsPartial set to false) that
	// holds its settled text.
	IsPartial bool `json:"is_partial"`
	// Transcribed text of the caption.
	Text string `json:"text"`
}
