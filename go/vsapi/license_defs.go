// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"encoding/json"
	"time"
)

// ActivationType is the activation type, used both to request an activation
// method and to report the current one in LicenseState.
//
// Which types an engine accepts depends on its edition. During activation the
// engine contacts the licensing service, which grants or denies the request; a
// granted activation stays in effect across restarts until it expires or is
// deactivated. Editions that require no license report ActivationNone and run
// without activation.
type ActivationType int

const (
	// ActivationNone means no license is active. In LicenseState this means the
	// engine runs without activation or has not been activated yet.
	ActivationNone ActivationType = iota
	// ActivationTrial is a time-limited trial bound to this computer. Requires no
	// credentials and expires after a fixed period.
	ActivationTrial
	// ActivationKey is a full activation using a license key. The activation is
	// granted to this computer and counts against the license's available
	// activations.
	ActivationKey
	// ActivationCreds is a full activation using user account credentials. The
	// activation is granted to this computer and counts against the license's
	// available activations.
	ActivationCreds
)

// MarshalJSON encodes the ActivationType as its snake_case name.
func (i ActivationType) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// FullActivation holds the details of a full (key or credentials) license,
// reported in LicenseState.
type FullActivation struct {
	// Number of activations currently in use across all computers.
	UsedActivations int `json:"used_activations"`
	// Total number of activations the license permits.
	AvailableActivations int `json:"available_activations"`
	// Point in time when the license was issued.
	IssueDate time.Time `json:"issue_date,omitempty"`
	// Point in time when this computer was activated.
	ActivationDate time.Time `json:"activation_date,omitempty"`
	// Point in time after which the license expires.
	ExpirationDate time.Time `json:"expiration_date,omitempty"`
}

// TrialActivation holds the details of a trial license, reported in
// LicenseState.
type TrialActivation struct {
	// Point in time after which the trial expires.
	ExpirationDate time.Time `json:"expiration_date,omitempty"`
}

// LicenseState is the return value of GetLicense, ActivateTrial,
// ActivateWithKey, ActivateWithCreds, and DeactivateLicense.
//
// The details are present only when a license is active, and the populated
// field matches Type: a trial activation reports TrialActivation, a full (key
// or credentials) activation reports FullActivation. When Type is
// ActivationNone no license is active and both details are nil.
type LicenseState struct {
	// Current activation type, or ActivationNone when no license is active. See
	// ActivationType.
	Type ActivationType `json:"type"`
	// Details of a full license, set when Type is ActivationKey or
	// ActivationCreds.
	FullActivation *FullActivation `json:"full_activation,omitempty"`
	// Details of a trial license, set when Type is ActivationTrial.
	TrialActivation *TrialActivation `json:"trial_activation,omitempty"`
}
