// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using System.Linq;
using Google.Protobuf.WellKnownTypes;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// The activation type, used both to request an activation method and to report
/// the current one in <see cref="LicenseState"/>.
///
/// Which types an engine accepts depends on its edition. During activation the
/// engine contacts the licensing service, which grants or denies the request; a
/// granted activation stays in effect across restarts until it expires or is
/// deactivated. Editions that require no license report <see cref="None"/> and
/// run without activation.
/// </summary>
public enum ActivationType
{
    /// <summary>
    /// No license is active. In <see cref="LicenseState"/> this means the engine
    /// runs without activation or has not been activated yet.
    /// </summary>
    None,

    /// <summary>
    /// A time-limited trial bound to this computer. Requires no credentials and
    /// expires after a fixed period.
    /// </summary>
    Trial,

    /// <summary>
    /// A full activation using a license key. The activation is granted to this
    /// computer and counts against the license's available activations.
    /// </summary>
    Key,

    /// <summary>
    /// A full activation using user account credentials. The activation is
    /// granted to this computer and counts against the license's available
    /// activations.
    /// </summary>
    Creds
}

/// <summary>
/// Details of a full (key or credentials) license, reported in
/// <see cref="LicenseState"/>.
/// </summary>
public sealed record FullActivation
{
    /// <summary>
    /// Number of activations currently in use across all computers.
    /// </summary>
    public required int UsedActivations { get; init; }

    /// <summary>
    /// Total number of activations the license permits.
    /// </summary>
    public required int AvailableActivations { get; init; }

    /// <summary>
    /// Point in time when the license was issued.
    /// </summary>
    public required DateTimeOffset? IssueDate { get; init; }

    /// <summary>
    /// Point in time when this computer was activated.
    /// </summary>
    public required DateTimeOffset? ActivationDate { get; init; }

    /// <summary>
    /// Point in time after which the license expires.
    /// </summary>
    public required DateTimeOffset? ExpirationDate { get; init; }

    internal static FullActivation? FromRpc(VsFullActivation? rpc)
    {
        if (rpc == null) return null;
        return new FullActivation
        {
            UsedActivations = SaturatedCast(rpc.UsedActivations),
            AvailableActivations = SaturatedCast(rpc.AvailableActivations),
            IssueDate = TimestampToDateTimeOffset(rpc.IssueDate),
            ActivationDate = TimestampToDateTimeOffset(rpc.ActivationDate),
            ExpirationDate = TimestampToDateTimeOffset(rpc.ExpirationDate)
        };
    }

    private static int SaturatedCast(ulong value)
    {
        if (value > int.MaxValue)
            return int.MaxValue;
        return (int)value;
    }

    private static DateTimeOffset? TimestampToDateTimeOffset(Timestamp? timestamp)
    {
        if (timestamp == null)
            return null;

        return DateTimeOffset.FromUnixTimeSeconds(timestamp.Seconds)
            .AddTicks(timestamp.Nanos / 100L);
    }
}

/// <summary>
/// Details of a trial license, reported in <see cref="LicenseState"/>.
/// </summary>
public sealed record TrialActivation
{
    /// <summary>
    /// Point in time after which the trial expires.
    /// </summary>
    public required DateTimeOffset? ExpirationDate { get; init; }

    internal static TrialActivation? FromRpc(VsTrialActivation? rpc)
    {
        if (rpc == null) return null;
        return new TrialActivation { ExpirationDate = TimestampToDateTimeOffset(rpc.ExpirationDate) };
    }

    private static DateTimeOffset? TimestampToDateTimeOffset(Timestamp? timestamp)
    {
        if (timestamp == null)
            return null;

        return DateTimeOffset.FromUnixTimeSeconds(timestamp.Seconds)
            .AddTicks(timestamp.Nanos / 100L);
    }
}

/// <summary>
/// Return value of <see cref="IAsyncEngineClient.GetLicenseAsync"/>,
/// <see cref="IAsyncEngineClient.ActivateTrialAsync"/>,
/// <see cref="IAsyncEngineClient.ActivateWithKeyAsync"/>,
/// <see cref="IAsyncEngineClient.ActivateWithCredentialsAsync"/>, and
/// <see cref="IAsyncEngineClient.DeactivateLicenseAsync"/>.
///
/// The details are present only when a license is active, and the populated
/// field matches <see cref="Type"/>: a trial activation reports
/// <see cref="TrialActivation"/>, a full (key or credentials) activation reports
/// <see cref="FullActivation"/>. When <see cref="Type"/> is
/// <see cref="ActivationType.None"/> no license is active and both details are
/// <c>null</c>.
/// </summary>
public sealed record LicenseState
{
    /// <summary>
    /// Current activation type, or <see cref="ActivationType.None"/> when no
    /// license is active. See <see cref="ActivationType"/>.
    /// </summary>
    public required ActivationType Type { get; init; }

    /// <summary>
    /// Details of a full license, set when <see cref="Type"/> is
    /// <see cref="ActivationType.Key"/> or <see cref="ActivationType.Creds"/>.
    /// </summary>
    public required FullActivation? FullActivation { get; init; }

    /// <summary>
    /// Details of a trial license, set when <see cref="Type"/> is
    /// <see cref="ActivationType.Trial"/>.
    /// </summary>
    public required TrialActivation? TrialActivation { get; init; }

    private static readonly Dictionary<VsActivationType, ActivationType> _activationTypeFromRpc = new()
    {
        { VsActivationType.VsActivationNone, ActivationType.None },
        { VsActivationType.VsActivationTrial, ActivationType.Trial },
        { VsActivationType.VsActivationKey, ActivationType.Key },
        { VsActivationType.VsActivationCreds, ActivationType.Creds }
    };

    private static readonly Dictionary<ActivationType, VsActivationType> _activationTypeToRpc =
        _activationTypeFromRpc.ToDictionary(kvp => kvp.Value, kvp => kvp.Key);

    internal static LicenseState FromRpc(VsLicenseState rpc)
    {
        var type = _activationTypeFromRpc.GetValueOrDefault(rpc.ActivationType, ActivationType.None);

        FullActivation? fullActivation = null;
        TrialActivation? trialActivation = null;

        switch (rpc.DetailsCase)
        {
            case VsLicenseState.DetailsOneofCase.FullActivation:
                fullActivation = FullActivation.FromRpc(rpc.FullActivation);
                break;
            case VsLicenseState.DetailsOneofCase.TrialActivation:
                trialActivation = TrialActivation.FromRpc(rpc.TrialActivation);
                break;
        }

        return new LicenseState
        {
            Type = type,
            FullActivation = fullActivation,
            TrialActivation = trialActivation
        };
    }

    internal static VsActivationType ActivationTypeToRpc(ActivationType type)
    {
        return _activationTypeToRpc.GetValueOrDefault(type, VsActivationType.VsActivationNone);
    }
}
