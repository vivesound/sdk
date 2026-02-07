// Copyright (c) ViveSound, LLC.
// All rights reserved.

using Google.Protobuf.Collections;
using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// A single audio device.
/// </summary>
public sealed record DeviceInfo
{
    /// <summary>
    /// Stable, engine-specific device identifier. This is not an
    /// operating-system device name. It has a platform-independent format and is
    /// derived by the engine so that the same physical device always keeps the
    /// same UID, even after it is disconnected and connected again. Use it in
    /// <see cref="Route"/> to route a flow to this device.
    /// </summary>
    public required string Uid { get; init; }

    /// <summary>
    /// Operating-system audio backend that provides the device: Core Audio on
    /// macOS, WASAPI on Windows.
    /// </summary>
    public required DeviceDriver Driver { get; init; }

    /// <summary>
    /// Platform-specific device identifier assigned by the operating system. On
    /// macOS this is the Core Audio device UID; on Windows it is the WASAPI
    /// endpoint ID. Its format is driver-dependent and may contain special
    /// characters. This is a low-level identifier, not a name meant for display;
    /// use <see cref="Uid"/> to identify a device and <see cref="DisplayName"/>
    /// to present it to the user.
    /// </summary>
    public required string SystemName { get; init; }

    /// <summary>
    /// Human-readable, one-line device title suitable for display. On macOS it
    /// is derived from the Core Audio data source or device name; on Windows it
    /// is the WASAPI endpoint friendly name. Not guaranteed to be unique.
    /// </summary>
    public required string DisplayName { get; init; }

    /// <summary>
    /// Device properties, as a combination of <see cref="DeviceFeatures"/>
    /// flags.
    /// </summary>
    public required DeviceFeatures Features { get; init; }

    /// <summary>Whether the device has the <see cref="DeviceFeatures.Input"/> flag.</summary>
    public bool IsInput => HasFeatures(DeviceFeatures.Input);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Output"/> flag.</summary>
    public bool IsOutput => HasFeatures(DeviceFeatures.Output);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Default"/> flag.</summary>
    public bool IsDefault => HasFeatures(DeviceFeatures.Default);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Virtual"/> flag.</summary>
    public bool IsVirtual => HasFeatures(DeviceFeatures.Virtual);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Builtin"/> flag.</summary>
    public bool IsBuiltin => HasFeatures(DeviceFeatures.Builtin);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Headset"/> flag.</summary>
    public bool IsHeadset => HasFeatures(DeviceFeatures.Headset);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Bluetooth"/> flag.</summary>
    public bool IsBluetooth => HasFeatures(DeviceFeatures.Bluetooth);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Airplay"/> flag.</summary>
    public bool IsAirplay => HasFeatures(DeviceFeatures.Airplay);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.USB"/> flag.</summary>
    public bool IsUsb => HasFeatures(DeviceFeatures.USB);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.Thunderbolt"/> flag.</summary>
    public bool IsThunderbolt => HasFeatures(DeviceFeatures.Thunderbolt);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.HDMI"/> flag.</summary>
    public bool IsHdmi => HasFeatures(DeviceFeatures.HDMI);
    /// <summary>Whether the device has the <see cref="DeviceFeatures.DisplayPort"/> flag.</summary>
    public bool IsDisplayPort => HasFeatures(DeviceFeatures.DisplayPort);

    private static readonly Dictionary<VsDeviceDriver, DeviceDriver> _driverFromRpc = new()
    {
        { VsDeviceDriver.Unspecified, DeviceDriver.Unspecified },
        { VsDeviceDriver.Coreaudio, DeviceDriver.CoreAudio },
        { VsDeviceDriver.Wasapi, DeviceDriver.WASAPI }
    };

    private static readonly Dictionary<VsDeviceFeature, DeviceFeatures> _featuresMapping = new()
    {
        { VsDeviceFeature.Input, DeviceFeatures.Input },
        { VsDeviceFeature.Output, DeviceFeatures.Output },
        { VsDeviceFeature.Default, DeviceFeatures.Default },
        { VsDeviceFeature.Virtual, DeviceFeatures.Virtual },
        { VsDeviceFeature.Builtin, DeviceFeatures.Builtin },
        { VsDeviceFeature.Headset, DeviceFeatures.Headset },
        { VsDeviceFeature.Bluetooth, DeviceFeatures.Bluetooth },
        { VsDeviceFeature.Airplay, DeviceFeatures.Airplay },
        { VsDeviceFeature.Usb, DeviceFeatures.USB },
        { VsDeviceFeature.Thunderbolt, DeviceFeatures.Thunderbolt },
        { VsDeviceFeature.Hdmi, DeviceFeatures.HDMI },
        { VsDeviceFeature.Displayport, DeviceFeatures.DisplayPort }
    };

    /// <summary>
    /// Whether the device has any of the given <paramref name="features"/> flags
    /// set.
    /// </summary>
    public bool HasFeatures(DeviceFeatures features) => (Features & features) != 0;

    internal static DeviceInfo FromRpc(VsDevice rpc)
    {
        var driver = _driverFromRpc.GetValueOrDefault(rpc.Driver, DeviceDriver.Unspecified);
        var features = DeviceFeatures.None;

        foreach (var kvp in _featuresMapping)
        {
            if ((rpc.FeatureMask & (uint)kvp.Key) != 0)
                features |= kvp.Value;
        }

        return new DeviceInfo
        {
            Uid = rpc.Uid,
            Driver = driver,
            SystemName = rpc.SystemName,
            DisplayName = rpc.DisplayName,
            Features = features
        };
    }

    internal static ImmutableArray<DeviceInfo> ListFromRpc(RepeatedField<VsDevice> devices)
    {
        return devices.Select(FromRpc).ToImmutableArray();
    }
}

/// <summary>
/// The operating-system audio backend a device belongs to.
/// </summary>
public enum DeviceDriver
{
    /// <summary>The backend is unknown or unspecified.</summary>
    Unspecified,

    /// <summary>Core Audio, used on macOS.</summary>
    CoreAudio,

    /// <summary>WASAPI, used on Windows.</summary>
    WASAPI
}

/// <summary>
/// Individual flags of <see cref="DeviceInfo.Features"/>.
///
/// The connection and type flags (for example <see cref="Bluetooth"/> or
/// <see cref="USB"/>) are best-effort hints reported by the operating system.
/// </summary>
[Flags]
public enum DeviceFeatures
{
    /// <summary>No flags set.</summary>
    None = 0,

    /// <summary>
    /// An input (capture) device. Set for every device in the input list.
    /// </summary>
    Input = 1 << 0,

    /// <summary>
    /// An output (playback) device. Set for every device in the output list.
    /// </summary>
    Output = 1 << 1,

    /// <summary>
    /// The current system default device for its direction. Set on exactly one
    /// input and one output device.
    /// </summary>
    Default = 1 << 2,

    /// <summary>
    /// A virtual device not backed by physical hardware.
    /// </summary>
    Virtual = 1 << 3,

    /// <summary>
    /// A microphone or speaker integrated into the computer itself, rather than
    /// an external or removable device.
    /// </summary>
    Builtin = 1 << 4,

    /// <summary>
    /// Headphones or a headset. Headphones provide playback only, while a
    /// headset combines headphones with a microphone. May be connected in any
    /// way, such as a wired jack, USB, or Bluetooth.
    /// </summary>
    Headset = 1 << 5,

    /// <summary>A device connected via Bluetooth.</summary>
    Bluetooth = 1 << 6,

    /// <summary>A device connected via AirPlay.</summary>
    Airplay = 1 << 7,

    /// <summary>
    /// A device connected via USB. This may be a USB audio device such as a USB
    /// headset, or a USB sound card, in which case the attached hardware
    /// (headset, speakers, and so on) is usually unknown.
    /// </summary>
    USB = 1 << 8,

    /// <summary>A device connected via Thunderbolt.</summary>
    Thunderbolt = 1 << 9,

    /// <summary>A device connected via HDMI.</summary>
    HDMI = 1 << 10,

    /// <summary>A device connected via DisplayPort.</summary>
    DisplayPort = 1 << 11
}
