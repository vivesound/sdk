// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using System.Linq;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// A single caption produced by captioning.
///
/// Streamed by <see cref="IAsyncEngineClient.ReceiveCaptionsAsync"/>.
/// </summary>
public sealed record CaptionMessage
{
    /// <summary>
    /// Device whose audio stream this caption was transcribed from.
    /// </summary>
    public required string DeviceUid { get; init; }

    /// <summary>
    /// Position of the caption within the audio stream, measured from the
    /// moment captioning started.
    /// </summary>
    public required TimeSpan Timecode { get; init; }

    /// <summary>
    /// Label of the detected speaker, when speaker identification is available.
    /// Only populated by providers that support it, and otherwise left empty.
    /// </summary>
    public required string Speaker { get; init; }

    /// <summary>
    /// Whether this is a partial caption. While a phrase is being spoken, it is
    /// delivered as a series of partial captions, each of which may hold an
    /// incomplete phrase, be inaccurate, and change as the speaker continues.
    /// The phrase ends with a single final caption (with <see cref="IsPartial"/>
    /// set to <c>false</c>) that holds its settled text.
    /// </summary>
    public required bool IsPartial { get; init; }

    /// <summary>
    /// Transcribed text of the caption.
    /// </summary>
    public required string Text { get; init; }

    internal static CaptionMessage FromRpc(VsCaption rpc)
    {
        var timecode = rpc.Timecode != null
            ? TimeSpan.FromTicks((rpc.Timecode.Seconds * TimeSpan.TicksPerSecond)
                                 + (rpc.Timecode.Nanos / 100L))
            : TimeSpan.Zero;

        return new CaptionMessage
        {
            DeviceUid = rpc.DeviceUid,
            Timecode = timecode,
            Speaker = rpc.Speaker,
            IsPartial = rpc.IsPartial,
            Text = rpc.Text
        };
    }
}

/// <summary>
/// The captioning provider.
/// </summary>
public enum CaptionsProvider
{
    /// <summary>
    /// The built-in provider billed by ViveSound. Requires no credentials, but
    /// is only available when the license allows it.
    /// </summary>
    Billed,

    /// <summary>
    /// The Bring Your Own Cloud provider that uses the user's own cloud
    /// account. Requires credentials to be supplied in
    /// <see cref="CaptionsConfig.ByocAuth"/>.
    /// </summary>
    Byoc
}

/// <summary>
/// Holds credentials for the Bring Your Own Cloud captioning provider.
///
/// Supplies the keys of the user's own AWS account, used to access AWS
/// Transcribe.
/// </summary>
public sealed record CaptionsAuth
{
    /// <summary>
    /// AWS access key ID. Required and must be non-empty.
    /// </summary>
    public required string AwsAccessKey { get; init; }

    /// <summary>
    /// AWS secret access key. Required and must be non-empty.
    /// </summary>
    public required string AwsSecretKey { get; init; }

    internal static CaptionsAuth? FromRpc(VsCaptionsAuth? rpc)
    {
        if (rpc == null) return null;
        return new CaptionsAuth { AwsAccessKey = rpc.AwsAccessKey, AwsSecretKey = rpc.AwsSecretKey };
    }

    internal VsCaptionsAuth ToRpc()
    {
        return new VsCaptionsAuth { AwsAccessKey = AwsAccessKey ?? string.Empty, AwsSecretKey = AwsSecretKey ?? string.Empty };
    }
}

/// <summary>
/// The captioning provider configuration.
///
/// Return value of <see cref="IAsyncEngineClient.ConfigureCaptionsAsync"/>, also
/// carried by its input argument. In a return value <see cref="ByocAuth"/> is
/// never set, because the credentials are write-only.
/// </summary>
public sealed record CaptionsConfig
{
    /// <summary>
    /// Captioning provider to use. See <see cref="CaptionsProvider"/>.
    /// </summary>
    public required CaptionsProvider Provider { get; init; }

    /// <summary>
    /// Cloud credentials for the Bring Your Own Cloud provider. Required when
    /// <see cref="Provider"/> is <see cref="CaptionsProvider.Byoc"/>, and must
    /// be omitted otherwise. See <see cref="CaptionsAuth"/>.
    /// </summary>
    public CaptionsAuth? ByocAuth { get; init; }

    private static readonly Dictionary<VsCaptionsProvider, CaptionsProvider> _providerFromRpc = new()
    {
        { VsCaptionsProvider.Billed, CaptionsProvider.Billed },
        { VsCaptionsProvider.Byoc, CaptionsProvider.Byoc }
    };

    private static readonly Dictionary<CaptionsProvider, VsCaptionsProvider> _providerToRpc =
        _providerFromRpc.ToDictionary(kvp => kvp.Value, kvp => kvp.Key);

    internal static CaptionsConfig FromRpc(VsCaptionsConfig rpc)
    {
        return new CaptionsConfig
        {
            Provider = _providerFromRpc.GetValueOrDefault(rpc.Provider, CaptionsProvider.Billed),
            ByocAuth = CaptionsAuth.FromRpc(rpc.ByocAuth)
        };
    }

    internal VsCaptionsConfig ToRpc()
    {
        var config = new VsCaptionsConfig
        {
            Provider = _providerToRpc.GetValueOrDefault(Provider, VsCaptionsProvider.Billed)
        };
        if (ByocAuth != null) config.ByocAuth = ByocAuth.ToRpc();
        return config;
    }
}
