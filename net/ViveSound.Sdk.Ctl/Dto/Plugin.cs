// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using System.Linq;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// The kind of a plugin binary, selecting how the engine loads and runs it.
/// </summary>
public enum PluginType
{
    /// <summary>
    /// Unset. Not a valid value in a
    /// <see cref="IAsyncEngineClient.LoadPluginAsync"/> request.
    /// </summary>
    Unspecified,

    /// <summary>
    /// A native plugin, a shared library loaded directly into the engine's
    /// address space for the lowest overhead. The binary is a shared library
    /// with a platform-specific extension: .dll on Windows, .so on Linux and
    /// macOS.
    /// </summary>
    Native,

    /// <summary>
    /// A managed plugin written in Go using the vsplug package. The plugin is
    /// compiled into a regular executable that the engine runs as a separate
    /// process and communicates with over IPC. The binary is an executable with
    /// a platform-specific extension: .exe on Windows, no extension on Linux and
    /// macOS.
    /// </summary>
    Golang
}

/// <summary>
/// A plugin loaded in the engine.
///
/// Returned by <see cref="IAsyncEngineClient.LoadPluginAsync"/> and listed by
/// <see cref="IAsyncEngineClient.ListPluginsAsync"/>. This describes a loaded
/// plugin binary, not an instance of it; instances are
/// <see cref="PluginEffect"/> effects placed into flows.
/// </summary>
public sealed record Plugin
{
    /// <summary>
    /// Identifier of the plugin. Derived from the plugin and stable across
    /// unload and reload, so the same plugin keeps the same UID. Used to create
    /// instances and to address the plugin in messaging calls.
    /// </summary>
    public required string Uid { get; init; }

    /// <summary>
    /// Kind of plugin binary. See <see cref="PluginType"/>.
    /// </summary>
    public required PluginType Type { get; init; }

    /// <summary>
    /// Filesystem path the plugin was loaded from, as passed to
    /// <see cref="IAsyncEngineClient.LoadPluginAsync"/>.
    /// </summary>
    public required string Location { get; init; }

    /// <summary>
    /// Number of instances currently created from this plugin across all flows.
    /// </summary>
    public required uint InstanceCount { get; init; }

    private static readonly Dictionary<VsPluginType, PluginType> _typeFromRpc = new()
    {
        { VsPluginType.VsPluginUnspecified, PluginType.Unspecified },
        { VsPluginType.VsPluginNative, PluginType.Native },
        { VsPluginType.VsPluginGolang, PluginType.Golang }
    };

    private static readonly Dictionary<PluginType, VsPluginType> _typeToRpc =
        _typeFromRpc.ToDictionary(kvp => kvp.Value, kvp => kvp.Key);

    internal static Plugin FromRpc(VsPlugin rpc)
    {
        return new Plugin
        {
            Uid = rpc.Uid,
            Type = _typeFromRpc.GetValueOrDefault(rpc.Type, PluginType.Unspecified),
            Location = rpc.Location,
            InstanceCount = rpc.InstanceCount
        };
    }

    internal static VsPluginType ToRpcType(PluginType type) =>
        _typeToRpc.GetValueOrDefault(type, VsPluginType.VsPluginUnspecified);
}

/// <summary>
/// A message produced by a plugin instance.
///
/// Streamed by <see cref="IAsyncEngineClient.ReceiveMessagesAsync"/>.
/// </summary>
public sealed record PluginMessage
{
    /// <summary>
    /// Plugin that produced the message, as returned by
    /// <see cref="IAsyncEngineClient.LoadPluginAsync"/>.
    /// </summary>
    public required string SourcePluginUid { get; init; }

    /// <summary>
    /// Instance that produced the message, addressed by its effect within a
    /// flow. See <see cref="EffectSelector"/>.
    /// </summary>
    public EffectSelector? SourceEffect { get; init; }

    /// <summary>
    /// Message payload. An opaque protobuf message whose schema is defined by the
    /// plugin developer and shared with the application.
    /// </summary>
    public Google.Protobuf.WellKnownTypes.Any? MessagePayload { get; init; }

    internal static PluginMessage FromRpc(VsMessage rpc)
    {
        return new PluginMessage
        {
            SourcePluginUid = rpc.SourcePluginUid,
            SourceEffect = EffectSelector.FromRpc(rpc.SourceEffect),
            MessagePayload = rpc.MessagePayload
        };
    }
}
