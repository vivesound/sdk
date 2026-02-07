// Copyright (c) ViveSound, LLC.
// All rights reserved.

using Grpc.Net.Client;
using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using System.Threading;
using ViveSound.Sdk.Ctl.Dto;

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Interface implemented by <see cref="AsyncEngineClient"/>. It exists to allow
/// convenient mocking of the client in tests.
///
/// See <see cref="AsyncEngineClient"/> for documentation of the client and its
/// members.
/// </summary>
public interface IAsyncEngineClient : IAsyncDisposable
{
    #region Configuration

    /// <summary>
    /// See <see cref="AsyncEngineClient.Channel"/>.
    /// </summary>
    GrpcChannel Channel { get; }

    /// <summary>
    /// See <see cref="AsyncEngineClient.Options"/>.
    /// </summary>
    EngineClientOptions Options { get; }
    #endregion

    #region Connection state

    /// <summary>
    /// See <see cref="AsyncEngineClient.IsConnected"/>.
    /// </summary>
    bool IsConnected { get; }

    /// <summary>
    /// See <see cref="AsyncEngineClient.IsClosed"/>.
    /// </summary>
    bool IsClosed { get; }

    /// <summary>
    /// See <see cref="AsyncEngineClient.ConnectedAsync"/>.
    /// </summary>
    event Func<object, EventArgs, Task>? ConnectedAsync;

    /// <summary>
    /// See <see cref="AsyncEngineClient.ClosedAsync"/>.
    /// </summary>
    event Func<object, EventArgs, Task>? ClosedAsync;
    #endregion

    #region Connection

    /// <summary>
    /// See <see cref="AsyncEngineClient.ConnectAsync"/>.
    /// </summary>
    Task ConnectAsync(CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.CloseAsync"/>.
    /// </summary>
    Task CloseAsync();
    #endregion

    #region License

    /// <summary>
    /// See <see cref="AsyncEngineClient.GetLicenseAsync"/>.
    /// </summary>
    Task<LicenseState> GetLicenseAsync(CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ActivateTrialAsync"/>.
    /// </summary>
    Task<LicenseState> ActivateTrialAsync(CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ActivateWithKeyAsync"/>.
    /// </summary>
    Task<LicenseState> ActivateWithKeyAsync(
        string licenseKey, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ActivateWithCredentialsAsync"/>.
    /// </summary>
    Task<LicenseState> ActivateWithCredentialsAsync(
        string email, string password, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.DeactivateLicenseAsync"/>.
    /// </summary>
    Task<LicenseState> DeactivateLicenseAsync(CancellationToken ct = default);
    #endregion

    #region Plugins

    /// <summary>
    /// See <see cref="AsyncEngineClient.ListPluginsAsync"/>.
    /// </summary>
    Task<IReadOnlyList<Plugin>> ListPluginsAsync(
        CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.LoadPluginAsync"/>.
    /// </summary>
    Task<Plugin> LoadPluginAsync(
        PluginType type, string location, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.UnloadPluginAsync"/>.
    /// </summary>
    Task UnloadPluginAsync(string pluginUid, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.SendMessageAsync"/>.
    /// </summary>
    Task SendMessageAsync(
        EffectSelector targetEffect,
        Google.Protobuf.WellKnownTypes.Any? messagePayload = null,
        CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.BroadcastMessageAsync"/>.
    /// </summary>
    Task BroadcastMessageAsync(
        string targetPluginUid,
        Google.Protobuf.WellKnownTypes.Any? messagePayload = null,
        CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ReceiveMessagesAsync"/>.
    /// </summary>
    Task<IAsyncEnumerable<PluginMessage>> ReceiveMessagesAsync(
        string sourcePluginUid, IEnumerable<EffectSelector> sourceEffects,
        CancellationToken ct = default);
    #endregion

    #region Processing

    /// <summary>
    /// See <see cref="AsyncEngineClient.GetRunModeAsync"/>.
    /// </summary>
    Task<RunMode> GetRunModeAsync(CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.SetRunModeAsync"/>.
    /// </summary>
    Task<RunMode> SetRunModeAsync(RunMode mode, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.QueryFlowAsync"/>.
    /// </summary>
    Task<FlowConfig> QueryFlowAsync(
        FlowSelector selector, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ConfigureFlowAsync"/>.
    /// </summary>
    Task<FlowConfig> ConfigureFlowAsync(
        FlowSelector selector, FlowConfig config,
        CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.QueryEffectAsync"/>.
    /// </summary>
    Task<EffectConfig> QueryEffectAsync(
        FlowSelector selector, uint effectKey, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.InsertEffectAsync"/>.
    /// </summary>
    Task<EffectConfig> InsertEffectAsync(
        FlowSelector selector, EffectConfig effectConfig,
        uint chainPosition, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ConfigureEffectAsync"/>.
    /// </summary>
    Task<EffectConfig> ConfigureEffectAsync(
        FlowSelector selector, EffectConfig effectConfig,
        CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.DeleteEffectAsync"/>.
    /// </summary>
    Task DeleteEffectAsync(
        FlowSelector selector, uint effectKey, CancellationToken ct = default);
    #endregion

    #region Captions

    /// <summary>
    /// See <see cref="AsyncEngineClient.ConfigureCaptionsAsync"/>.
    /// </summary>
    Task<CaptionsConfig> ConfigureCaptionsAsync(
        CaptionsConfig config, CancellationToken ct = default);

    /// <summary>
    /// See <see cref="AsyncEngineClient.ReceiveCaptionsAsync"/>.
    /// </summary>
    Task<IAsyncEnumerable<CaptionMessage>> ReceiveCaptionsAsync(
        CancellationToken ct = default);
    #endregion

    #region Devices

    /// <summary>
    /// See <see cref="AsyncEngineClient.ListDevicesAsync"/>.
    /// </summary>
    Task<IReadOnlyList<DeviceInfo>> ListDevicesAsync(
        CancellationToken ct = default);
    #endregion

    #region Events

    /// <summary>
    /// See <see cref="AsyncEngineClient.ReceiveEventsAsync"/>.
    /// </summary>
    Task<IAsyncEnumerable<EventMessage>> ReceiveEventsAsync(
        CancellationToken ct = default);
    #endregion
}
