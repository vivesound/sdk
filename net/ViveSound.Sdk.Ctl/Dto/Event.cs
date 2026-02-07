// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// The kind of change reported by an <see cref="EventMessage"/>.
/// </summary>
public enum EventCode
{
    /// <summary>
    /// The run mode changed; read the new value with
    /// <see cref="IAsyncEngineClient.GetRunModeAsync"/>. This can happen after
    /// user interaction, for example a call to
    /// <see cref="IAsyncEngineClient.SetRunModeAsync"/>, or on its own, for
    /// example when a license expires and the engine disables itself.
    /// </summary>
    RunModeChanged,

    /// <summary>
    /// The license state changed; read the new state with
    /// <see cref="IAsyncEngineClient.GetLicenseAsync"/>. This can happen after
    /// user interaction, for example a call to
    /// <see cref="IAsyncEngineClient.ActivateTrialAsync"/>,
    /// <see cref="IAsyncEngineClient.ActivateWithKeyAsync"/>,
    /// <see cref="IAsyncEngineClient.ActivateWithCredentialsAsync"/>, or
    /// <see cref="IAsyncEngineClient.DeactivateLicenseAsync"/>, or on its own,
    /// for example when a license expires or the engine re-verifies it in the
    /// background.
    /// </summary>
    LicenseStateChanged,

    /// <summary>
    /// The set of loaded plugins changed; read the new list with
    /// <see cref="IAsyncEngineClient.ListPluginsAsync"/>. This can happen after
    /// user interaction, for example a call to
    /// <see cref="IAsyncEngineClient.LoadPluginAsync"/> or
    /// <see cref="IAsyncEngineClient.UnloadPluginAsync"/>, or on its own, for
    /// example when a plugin fails or its process exits.
    /// </summary>
    PluginListChanged,

    /// <summary>
    /// The set of available devices changed; read the new list with
    /// <see cref="IAsyncEngineClient.ListDevicesAsync"/>. This can happen after
    /// user interaction, for example connecting or disconnecting a device, or on
    /// its own, for example when the system default input or output device
    /// changes.
    /// </summary>
    DeviceListChanged
}

/// <summary>
/// A single event reporting a change in the engine's state.
///
/// Streamed by <see cref="IAsyncEngineClient.ReceiveEventsAsync"/>. An event
/// carries no payload beyond its <see cref="Code"/> and <see cref="Time"/>; it
/// only signals that something changed. Subscribing reports later changes but
/// not the current state.
/// </summary>
public sealed record EventMessage
{
    /// <summary>
    /// Point in time at which the engine emitted the event.
    /// </summary>
    public required DateTime Time { get; init; }

    /// <summary>
    /// What changed. See <see cref="EventCode"/>.
    /// </summary>
    public required EventCode Code { get; init; }

    private static readonly Dictionary<VsEventCode, EventCode> _codeFromRpc = new()
    {
        { VsEventCode.VsEventRunModeChanged, EventCode.RunModeChanged },
        { VsEventCode.VsEventLicenseStateChanged, EventCode.LicenseStateChanged },
        { VsEventCode.VsEventPluginListChanged, EventCode.PluginListChanged },
        { VsEventCode.VsEventDeviceListChanged, EventCode.DeviceListChanged }
    };

    internal static EventMessage FromRpc(VsEvent rpc)
    {
        var code = _codeFromRpc.GetValueOrDefault(rpc.EventCode, EventCode.RunModeChanged);
        var time = rpc.Timestamp?.ToDateTime() ?? default;
        return new EventMessage { Time = time, Code = code };
    }
}
