// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsapi

import (
	"encoding/json"
	"strings"
)

// Device is a single audio device.
type Device struct {
	// Stable, engine-specific device identifier. This is not an operating-system
	// device name. It has a platform-independent format and is derived by the
	// engine so that the same physical device always keeps the same UID, even
	// after it is disconnected and connected again. Use it in Route to route a
	// flow to this device.
	UID string `json:"uid"`
	// Operating-system audio backend that provides the device: Core Audio on
	// macOS, WASAPI on Windows.
	Driver DeviceDriver `json:"driver"`
	// Platform-specific device identifier assigned by the operating system. On
	// macOS this is the Core Audio device UID; on Windows it is the WASAPI
	// endpoint ID. Its format is driver-dependent and may contain special
	// characters. This is a low-level identifier, not a name meant for display;
	// use UID to identify a device and DisplayName to present it to the user.
	SystemName string `json:"system_name"`
	// Human-readable, one-line device title suitable for display. On macOS it is
	// derived from the Core Audio data source or device name; on Windows it is
	// the WASAPI endpoint friendly name. Not guaranteed to be unique.
	DisplayName string `json:"display_name"`
	// Device properties, as a bitwise OR of DeviceFeature flags.
	FeatureMask DeviceFeature `json:"features"`
}

// HasFeature reports whether the given feature flag is set in FeatureMask.
func (d Device) HasFeature(feature DeviceFeature) bool {
	return d.FeatureMask&feature != 0
}

// IsInput reports whether the device is an input (capture) device.
func (d Device) IsInput() bool {
	return d.HasFeature(DeviceFeatureInput)
}

// IsOutput reports whether the device is an output (playback) device.
func (d Device) IsOutput() bool {
	return d.HasFeature(DeviceFeatureOutput)
}

// IsDefault reports whether the device is the system default for its direction.
func (d Device) IsDefault() bool {
	return d.HasFeature(DeviceFeatureDefault)
}

// IsVirtual reports whether the device is virtual (not backed by hardware).
func (d Device) IsVirtual() bool {
	return d.HasFeature(DeviceFeatureVirtual)
}

// IsBuiltin reports whether the device is built into the computer.
func (d Device) IsBuiltin() bool {
	return d.HasFeature(DeviceFeatureBuiltin)
}

// IsHeadset reports whether the device is headphones or a headset.
func (d Device) IsHeadset() bool {
	return d.HasFeature(DeviceFeatureHeadset)
}

// IsBluetooth reports whether the device is connected via Bluetooth.
func (d Device) IsBluetooth() bool {
	return d.HasFeature(DeviceFeatureBluetooth)
}

// IsAirplay reports whether the device is connected via AirPlay.
func (d Device) IsAirplay() bool {
	return d.HasFeature(DeviceFeatureAirplay)
}

// IsUSB reports whether the device is connected via USB.
func (d Device) IsUSB() bool {
	return d.HasFeature(DeviceFeatureUSB)
}

// IsThunderbolt reports whether the device is connected via Thunderbolt.
func (d Device) IsThunderbolt() bool {
	return d.HasFeature(DeviceFeatureThunderbolt)
}

// IsHDMI reports whether the device is connected via HDMI.
func (d Device) IsHDMI() bool {
	return d.HasFeature(DeviceFeatureHDMI)
}

// IsDisplayPort reports whether the device is connected via DisplayPort.
func (d Device) IsDisplayPort() bool {
	return d.HasFeature(DeviceFeatureDisplayPort)
}

// DeviceDriver is the operating-system audio backend a device belongs to.
type DeviceDriver int

const (
	// DeviceDriverUnspecified means the backend is unknown or unspecified.
	DeviceDriverUnspecified DeviceDriver = iota
	// DeviceDriverCoreAudio is Core Audio, used on macOS.
	DeviceDriverCoreAudio
	// DeviceDriverWASAPI is WASAPI, used on Windows.
	DeviceDriverWASAPI
)

// MarshalJSON encodes the DeviceDriver as its snake_case name.
func (i DeviceDriver) MarshalJSON() ([]byte, error) {
	return json.Marshal(pascalToSnake(i.String()))
}

// DeviceFeature holds the individual flags of Device FeatureMask.
//
// The connection and type flags (for example DeviceFeatureBluetooth or
// DeviceFeatureUSB) are best-effort hints reported by the operating system.
type DeviceFeature uint64

const (
	// DeviceFeatureInput marks an input (capture) device. Set for every device in
	// the input list.
	DeviceFeatureInput DeviceFeature = 1 << iota
	// DeviceFeatureOutput marks an output (playback) device. Set for every device
	// in the output list.
	DeviceFeatureOutput
	// DeviceFeatureDefault marks the current system default device for its
	// direction. Set on exactly one input and one output device.
	DeviceFeatureDefault
	// DeviceFeatureVirtual marks a virtual device not backed by physical
	// hardware.
	DeviceFeatureVirtual
	// DeviceFeatureBuiltin marks a microphone or speaker integrated into the
	// computer itself, rather than an external or removable device.
	DeviceFeatureBuiltin
	// DeviceFeatureHeadset marks headphones or a headset. Headphones provide
	// playback only, while a headset combines headphones with a microphone. May
	// be connected in any way, such as a wired jack, USB, or Bluetooth.
	DeviceFeatureHeadset
	// DeviceFeatureBluetooth marks a device connected via Bluetooth.
	DeviceFeatureBluetooth
	// DeviceFeatureAirplay marks a device connected via AirPlay.
	DeviceFeatureAirplay
	// DeviceFeatureUSB marks a device connected via USB. This may be a USB audio
	// device such as a USB headset, or a USB sound card, in which case the
	// attached hardware (headset, speakers, and so on) is usually unknown.
	DeviceFeatureUSB
	// DeviceFeatureThunderbolt marks a device connected via Thunderbolt.
	DeviceFeatureThunderbolt
	// DeviceFeatureHDMI marks a device connected via HDMI.
	DeviceFeatureHDMI
	// DeviceFeatureDisplayPort marks a device connected via DisplayPort.
	DeviceFeatureDisplayPort
	// MaxDeviceFeature is the exclusive upper bound of the DeviceFeature flags,
	// used to iterate over them. It is not itself a valid feature.
	MaxDeviceFeature
)

var deviceFeatureNames = map[DeviceFeature]string{
	DeviceFeatureInput:       "Input",
	DeviceFeatureOutput:      "Output",
	DeviceFeatureDefault:     "Default",
	DeviceFeatureVirtual:     "Virtual",
	DeviceFeatureBuiltin:     "Builtin",
	DeviceFeatureHeadset:     "Headset",
	DeviceFeatureBluetooth:   "Bluetooth",
	DeviceFeatureAirplay:     "Airplay",
	DeviceFeatureUSB:         "USB",
	DeviceFeatureThunderbolt: "Thunderbolt",
	DeviceFeatureHDMI:        "HDMI",
	DeviceFeatureDisplayPort: "DisplayPort",
	MaxDeviceFeature:         "",
}

// String returns the set flags joined by "|", or "Unspecified" if none are set.
func (f DeviceFeature) String() string {
	if f == 0 {
		return "Unspecified"
	}
	var b strings.Builder
	first := true
	for feature := DeviceFeature(1); feature < MaxDeviceFeature; feature <<= 1 {
		if f&feature != 0 {
			if name, ok := deviceFeatureNames[feature]; ok {
				if !first {
					b.WriteString("|")
				}
				b.WriteString(name)
				first = false
			}
		}
	}
	if b.Len() == 0 {
		return "Unspecified"
	}
	return b.String()
}

// MarshalJSON encodes the DeviceFeature as an array of set flags, each as its
// snake_case name.
func (f DeviceFeature) MarshalJSON() ([]byte, error) {
	var features []string
	for feature := DeviceFeature(1); feature < MaxDeviceFeature; feature <<= 1 {
		if f&feature != 0 {
			if name, ok := deviceFeatureNames[feature]; ok {
				features = append(features, pascalToSnake(name))
			}
		}
	}
	if features == nil {
		features = []string{}
	}
	return json.Marshal(features)
}
