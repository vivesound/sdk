// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// The scope of a flow: which entity it applies to.
/// </summary>
public enum FlowScope
{
    /// <summary>
    /// The default flow, applied to applications that have no flow of their own.
    /// </summary>
    Default
}

/// <summary>
/// The direction of a flow: capture or playback.
/// </summary>
public enum FlowDirection
{
    /// <summary>
    /// The input (capture) flow, for audio captured from an input device.
    /// </summary>
    Input,

    /// <summary>
    /// The output (playback) flow, for audio played to an output device.
    /// </summary>
    Output
}

/// <summary>
/// Addresses a single flow by scope and direction.
/// </summary>
public sealed record FlowSelector
{
    /// <summary>
    /// Which flow the selector refers to. See <see cref="FlowScope"/>.
    /// </summary>
    public required FlowScope Scope { get; init; }

    /// <summary>
    /// Whether the input or the output flow is selected. See
    /// <see cref="FlowDirection"/>.
    /// </summary>
    public required FlowDirection Direction { get; init; }

    internal VsFlowSelector ToRpc()
    {
        return new VsFlowSelector
        {
            Scope = Scope switch
            {
                FlowScope.Default => VsScope.Default,
                _ => throw new ArgumentOutOfRangeException(nameof(Scope), Scope, null)
            },
            Direction = Direction switch
            {
                FlowDirection.Input => VsDirection.Input,
                FlowDirection.Output => VsDirection.Output,
                _ => throw new ArgumentOutOfRangeException(nameof(Direction), Direction, null)
            }
        };
    }
}

/// <summary>
/// Addresses a single effect within a flow.
///
/// Combines a <see cref="FlowSelector"/> with the <see cref="EffectKey"/> of one
/// effect in that flow's effect chain.
/// </summary>
public sealed record EffectSelector
{
    /// <summary>
    /// Which flow the effect belongs to. See <see cref="FlowScope"/>.
    /// </summary>
    public required FlowScope Scope { get; init; }

    /// <summary>
    /// Whether the effect belongs to the input or output flow. See
    /// <see cref="FlowDirection"/>.
    /// </summary>
    public required FlowDirection Direction { get; init; }

    /// <summary>
    /// Key of the effect within the flow's effect chain.
    /// </summary>
    public required uint EffectKey { get; init; }

    internal VsEffectSelector ToRpc()
    {
        return new VsEffectSelector
        {
            Scope = Scope switch
            {
                FlowScope.Default => VsScope.Default,
                _ => throw new ArgumentOutOfRangeException(nameof(Scope), Scope, null)
            },
            Direction = Direction switch
            {
                FlowDirection.Input => VsDirection.Input,
                FlowDirection.Output => VsDirection.Output,
                _ => throw new ArgumentOutOfRangeException(nameof(Direction), Direction, null)
            },
            EffectKey = EffectKey
        };
    }

    internal static EffectSelector? FromRpc(VsEffectSelector? rpc)
    {
        if (rpc == null) return null;
        var scope = rpc.Scope switch
        {
            VsScope.Default => FlowScope.Default,
            _ => throw new ArgumentOutOfRangeException(nameof(rpc), rpc.Scope, null)
        };
        var direction = rpc.Direction == VsDirection.Output ? FlowDirection.Output : FlowDirection.Input;
        return new EffectSelector { Scope = scope, Direction = direction, EffectKey = rpc.EffectKey };
    }
}

/// <summary>
/// The configuration of a single flow.
///
/// Return value of <see cref="IAsyncEngineClient.QueryFlowAsync"/> and
/// <see cref="IAsyncEngineClient.ConfigureFlowAsync"/>, and the configuration
/// passed to <see cref="IAsyncEngineClient.ConfigureFlowAsync"/>.
/// </summary>
public sealed record FlowConfig
{
    /// <summary>
    /// Route that selects the device used by the flow. If omitted, the default
    /// route is used. Only meaningful for application flows; ignored for device
    /// flows. See <see cref="Route"/>.
    /// </summary>
    public Route? Route { get; init; }

    /// <summary>
    /// Ordered list of effects applied to the audio, from first to last. An
    /// empty chain means default processing, that is, no processing. See
    /// <see cref="EffectConfig"/>.
    /// </summary>
    public ImmutableArray<EffectConfig> EffectChain { get; init; }

    internal static FlowConfig FromRpc(VsFlowConfig rpc)
    {
        return new FlowConfig
        {
            Route = Route.FromRpc(rpc.Route),
            EffectChain = rpc.EffectChain.Select(EffectConfig.FromRpc).ToImmutableArray()
        };
    }

    internal VsFlowConfig ToRpc()
    {
        var rpc = new VsFlowConfig
        {
            Route = Route?.ToRpc()
        };
        var effectChain = EffectChain.IsDefault ? ImmutableArray<EffectConfig>.Empty : EffectChain;
        rpc.EffectChain.AddRange(effectChain.Select(e => e.ToRpc()));
        return rpc;
    }

    /// <summary>Compares by value, including the elements of the array fields.</summary>
    public bool Equals(FlowConfig? other) =>
        other is not null &&
        Route == other.Route &&
        ImmutableArrayEquality.SeqEqual(EffectChain, other.EffectChain);

    /// <summary>Hashes by value, including the elements of the array fields.</summary>
    public override int GetHashCode() =>
        HashCode.Combine(Route, ImmutableArrayEquality.SeqHash(EffectChain));
}

/// <summary>
/// The route of a flow: the device its audio is bound to.
/// </summary>
public sealed record Route
{
    /// <summary>
    /// UID of the device the flow is routed to, as reported by
    /// <see cref="IAsyncEngineClient.ListDevicesAsync"/>. See
    /// <see cref="DeviceInfo"/>.
    /// </summary>
    public required string DeviceUid { get; init; }

    internal static Route? FromRpc(VsRoute? rpc)
    {
        if (rpc == null) return null;
        return new Route { DeviceUid = rpc.DeviceUid };
    }

    internal VsRoute ToRpc()
    {
        return new VsRoute { DeviceUid = DeviceUid };
    }
}

/// <summary>
/// The configuration of a single effect within an effect chain.
///
/// An effect is either one of the built-in effects provided by the engine or a
/// plugin effect. Exactly one of the effect fields selects the kind of effect
/// and carries its parameters.
/// </summary>
public sealed record EffectConfig
{
    /// <summary>
    /// Caller-assigned key that identifies the effect within its chain. Must be
    /// unique within the chain. Used to address the effect in
    /// <see cref="IAsyncEngineClient.QueryEffectAsync"/>,
    /// <see cref="IAsyncEngineClient.ConfigureEffectAsync"/>, and
    /// <see cref="IAsyncEngineClient.DeleteEffectAsync"/>.
    /// </summary>
    public required uint EffectKey { get; init; }

    /// <summary>
    /// When <c>true</c>, the effect is kept in the chain but bypassed, passing
    /// audio through unchanged. Defaults to <c>false</c> (active).
    /// </summary>
    public bool Disabled { get; init; }

    /// <summary>
    /// Per-channel gain. See <see cref="GainEffect"/>.
    /// </summary>
    public GainEffect? Gain { get; init; }

    /// <summary>
    /// Multi-band equalizer. See <see cref="EqualizerEffect"/>.
    /// </summary>
    public EqualizerEffect? Equalizer { get; init; }

    /// <summary>
    /// Dynamic range compression. See <see cref="RangeCompressionEffect"/>.
    /// </summary>
    public RangeCompressionEffect? RangeCompression { get; init; }

    /// <summary>
    /// Noise reduction. See <see cref="NoiseReductionEffect"/>.
    /// </summary>
    public NoiseReductionEffect? NoiseReduction { get; init; }

    /// <summary>
    /// Speech captioning. See <see cref="CaptioningEffect"/>.
    /// </summary>
    public CaptioningEffect? Captioning { get; init; }

    /// <summary>
    /// Plugin effect. See <see cref="PluginEffect"/>.
    /// </summary>
    public PluginEffect? Plugin { get; init; }

    internal static EffectConfig FromRpc(VsEffectConfig rpc)
    {
        return new EffectConfig
        {
            EffectKey = rpc.EffectKey,
            Disabled = rpc.Disabled,
            Gain = rpc.EffectCase == VsEffectConfig.EffectOneofCase.Gain
                ? GainEffect.FromRpc(rpc.Gain) : null,
            Equalizer = rpc.EffectCase == VsEffectConfig.EffectOneofCase.Equalizer
                ? EqualizerEffect.FromRpc(rpc.Equalizer) : null,
            RangeCompression = rpc.EffectCase == VsEffectConfig.EffectOneofCase.RangeCompression
                ? RangeCompressionEffect.FromRpc(rpc.RangeCompression) : null,
            NoiseReduction = rpc.EffectCase == VsEffectConfig.EffectOneofCase.NoiseReduction
                ? NoiseReductionEffect.FromRpc(rpc.NoiseReduction) : null,
            Captioning = rpc.EffectCase == VsEffectConfig.EffectOneofCase.Captioning
                ? CaptioningEffect.FromRpc(rpc.Captioning) : null,
            Plugin = rpc.EffectCase == VsEffectConfig.EffectOneofCase.Plugin
                ? PluginEffect.FromRpc(rpc.Plugin) : null
        };
    }

    internal VsEffectConfig ToRpc()
    {
        var rpc = new VsEffectConfig { EffectKey = EffectKey, Disabled = Disabled };
        if (Gain != null)
            rpc.Gain = Gain.ToRpc();
        else if (Equalizer != null)
            rpc.Equalizer = Equalizer.ToRpc();
        else if (RangeCompression != null)
            rpc.RangeCompression = RangeCompression.ToRpc();
        else if (NoiseReduction != null)
            rpc.NoiseReduction = NoiseReduction.ToRpc();
        else if (Captioning != null)
            rpc.Captioning = Captioning.ToRpc();
        else if (Plugin != null)
            rpc.Plugin = Plugin.ToRpc();
        return rpc;
    }
}

/// <summary>
/// A per-channel gain effect.
///
/// Applies a constant gain to each channel independently, in decibels. A
/// positive value amplifies, a negative value attenuates, and 0 leaves the
/// channel unchanged.
/// </summary>
public sealed record GainEffect
{
    /// <summary>
    /// Gain per channel, in dB. The n-th entry applies to the n-th channel. If
    /// fewer entries are given than there are channels, the last entry applies to
    /// all remaining channels. If empty, a gain of 0 dB (unity) is applied to
    /// every channel. Typical range is roughly -60 to +30 dB.
    /// </summary>
    public ImmutableArray<double> ChannelGains { get; init; }

    internal static GainEffect? FromRpc(VsGainEffect? rpc)
    {
        if (rpc == null) return null;
        return new GainEffect { ChannelGains = rpc.ChannelGains.ToImmutableArray() };
    }

    internal VsGainEffect ToRpc()
    {
        var rpc = new VsGainEffect();
        rpc.ChannelGains.AddRange(ChannelGains);
        return rpc;
    }

    /// <summary>Compares by value, including the elements of the array field.</summary>
    public bool Equals(GainEffect? other) =>
        other is not null &&
        ImmutableArrayEquality.SeqEqual(ChannelGains, other.ChannelGains);

    /// <summary>Hashes by value, including the elements of the array field.</summary>
    public override int GetHashCode() => ImmutableArrayEquality.SeqHash(ChannelGains);
}

/// <summary>
/// A multi-band equalizer effect.
///
/// Shapes the spectrum by applying an independent gain to each of a series of
/// contiguous frequency bands. <see cref="BandFrequencies"/> and
/// <see cref="BandGains"/> are parallel arrays and must have the same length:
/// entry i defines band i.
///
/// The bands are ordered from low to high frequency. <see cref="BandFrequencies"/>
/// gives the upper edge of each band in ascending order; a band covers from the
/// previous band's edge (or DC for the first band) up to its own edge. The final
/// band extends up to the Nyquist frequency, so its edge only needs to be at or
/// above the highest reproduced frequency.
/// </summary>
public sealed record EqualizerEffect
{
    /// <summary>
    /// Upper edge frequency of each band, in Hz, in strictly ascending order. If
    /// empty, a default of eight octave-spaced bands is used (from about 177 Hz
    /// up to about 22627 Hz).
    /// </summary>
    public ImmutableArray<double> BandFrequencies { get; init; }

    /// <summary>
    /// Gain applied within each band, in dB. Parallel to
    /// <see cref="BandFrequencies"/>. A positive value boosts the band, a
    /// negative value cuts it, and 0 leaves it flat. If empty, all bands default
    /// to 0 dB (flat response).
    /// </summary>
    public ImmutableArray<double> BandGains { get; init; }

    internal static EqualizerEffect? FromRpc(VsEqualizerEffect? rpc)
    {
        if (rpc == null) return null;
        return new EqualizerEffect
        {
            BandFrequencies = rpc.BandFrequencies.ToImmutableArray(),
            BandGains = rpc.BandGains.ToImmutableArray()
        };
    }

    internal VsEqualizerEffect ToRpc()
    {
        var rpc = new VsEqualizerEffect();
        rpc.BandFrequencies.AddRange(BandFrequencies);
        rpc.BandGains.AddRange(BandGains);
        return rpc;
    }

    /// <summary>Compares by value, including the elements of the array fields.</summary>
    public bool Equals(EqualizerEffect? other) =>
        other is not null &&
        ImmutableArrayEquality.SeqEqual(BandFrequencies, other.BandFrequencies) &&
        ImmutableArrayEquality.SeqEqual(BandGains, other.BandGains);

    /// <summary>Hashes by value, including the elements of the array fields.</summary>
    public override int GetHashCode() =>
        HashCode.Combine(
            ImmutableArrayEquality.SeqHash(BandFrequencies),
            ImmutableArrayEquality.SeqHash(BandGains));
}

/// <summary>
/// A dynamic range compression effect.
///
/// A multi-band automatic gain control that raises the level of quiet signals
/// and holds louder signals near a set of per-band target levels, reducing the
/// overall dynamic range and evening out perceived loudness.
/// </summary>
public sealed record RangeCompressionEffect
{
    /// <summary>
    /// Maximum gain applied to quiet signals, in dB. Bounds how much the effect
    /// may boost signals below the target level. Range 0 to 40 dB; recommended
    /// default 30 dB.
    /// </summary>
    public required double BoostLevel { get; init; }

    /// <summary>
    /// Compression ratio applied to signals that exceed the target level,
    /// expressed as the input-to-output ratio (for example 10 means 10:1). A
    /// higher ratio makes the level more even; a lower ratio sounds more natural.
    /// Range 1 (no compression) to 20; recommended default 10.
    /// </summary>
    public required double CompressionRatio { get; init; }

    /// <summary>
    /// Per-band target loudness. If omitted, the default per-band targets are
    /// used. See <see cref="RangeCompressionLevels"/>.
    /// </summary>
    public RangeCompressionLevels? Levels { get; init; }

    internal static RangeCompressionEffect? FromRpc(VsRangeCompressionEffect? rpc)
    {
        if (rpc == null) return null;

        return new RangeCompressionEffect
        {
            BoostLevel = rpc.BoostLevel,
            CompressionRatio = rpc.CompressionRatio,
            Levels = RangeCompressionLevels.FromRpc(rpc.Levels)
        };
    }

    internal VsRangeCompressionEffect ToRpc()
    {
        return new VsRangeCompressionEffect
        {
            BoostLevel = BoostLevel,
            CompressionRatio = CompressionRatio,
            Levels = Levels?.ToRpc()
        };
    }
}

/// <summary>
/// The per-band target loudness for <see cref="RangeCompressionEffect"/>.
///
/// Each field sets the loudness the compressor aims for in one frequency band,
/// in dBFS (decibels relative to full scale, so 0 is the loudest possible and
/// negative values are quieter). Range for each field is -40 to 0 dBFS.
/// </summary>
public sealed record RangeCompressionLevels
{
    /// <summary>
    /// Target loudness for the low band, in dBFS. Recommended default -20 dBFS.
    /// </summary>
    public required double BassTargetLevel { get; init; }

    /// <summary>
    /// Target loudness for the mid band, in dBFS. Recommended default -8 dBFS.
    /// </summary>
    public required double MidsTargetLevel { get; init; }

    /// <summary>
    /// Target loudness for the high band, in dBFS. Recommended default -12 dBFS.
    /// </summary>
    public required double TrebleTargetLevel { get; init; }

    internal static RangeCompressionLevels? FromRpc(VsRangeCompressionLevels? rpc)
    {
        if (rpc == null) return null;
        return new RangeCompressionLevels
        {
            BassTargetLevel = rpc.BassTargetLevel,
            MidsTargetLevel = rpc.MidsTargetLevel,
            TrebleTargetLevel = rpc.TrebleTargetLevel
        };
    }

    internal VsRangeCompressionLevels ToRpc()
    {
        return new VsRangeCompressionLevels
        {
            BassTargetLevel = BassTargetLevel,
            MidsTargetLevel = MidsTargetLevel,
            TrebleTargetLevel = TrebleTargetLevel
        };
    }
}

/// <summary>
/// The noise reduction algorithm.
/// </summary>
public enum NoiseReductionMode
{
    /// <summary>Classic spectral noise reduction. This is the default.</summary>
    DSP,

    /// <summary>
    /// Neural-network noise reduction. More aggressive than <see cref="DSP"/> and
    /// generally more effective on speech.
    /// </summary>
    RNN
}

/// <summary>
/// A noise reduction effect.
///
/// Attenuates steady background noise while preserving the desired signal. The
/// <see cref="Mode"/> selects the algorithm. See <see cref="NoiseReductionMode"/>.
/// </summary>
public sealed record NoiseReductionEffect
{
    /// <summary>
    /// Noise reduction algorithm to use. See <see cref="NoiseReductionMode"/>.
    /// </summary>
    public required NoiseReductionMode Mode { get; init; }

    private static readonly Dictionary<VsNoiseReductionMode, NoiseReductionMode> _modeFromRpc = new()
    {
        { VsNoiseReductionMode.VsNoiseReductionDsp, NoiseReductionMode.DSP },
        { VsNoiseReductionMode.VsNoiseReductionRnn, NoiseReductionMode.RNN }
    };

    private static readonly Dictionary<NoiseReductionMode, VsNoiseReductionMode> _modeToRpc =
        _modeFromRpc.ToDictionary(kvp => kvp.Value, kvp => kvp.Key);

    internal static NoiseReductionEffect? FromRpc(VsNoiseReductionEffect? rpc)
    {
        if (rpc == null) return null;
        var mode = _modeFromRpc.GetValueOrDefault(rpc.Mode, NoiseReductionMode.DSP);
        return new NoiseReductionEffect { Mode = mode };
    }

    internal VsNoiseReductionEffect ToRpc()
    {
        return new VsNoiseReductionEffect
        {
            Mode = _modeToRpc.GetValueOrDefault(Mode, VsNoiseReductionMode.VsNoiseReductionDsp)
        };
    }
}

/// <summary>
/// A speech captioning effect.
///
/// Adding this effect to a flow's effect chain enables live transcription of
/// speech in that flow.
/// </summary>
public sealed record CaptioningEffect
{
    /// <summary>
    /// BCP-47 language code of the spoken language to transcribe, for example
    /// "en-US". If empty, the provider's default language is used.
    /// </summary>
    public required string LanguageCode { get; init; }

    internal static CaptioningEffect? FromRpc(VsCaptioningEffect? rpc)
    {
        if (rpc == null) return null;
        return new CaptioningEffect { LanguageCode = rpc.LanguageCode };
    }

    internal VsCaptioningEffect ToRpc()
    {
        return new VsCaptioningEffect
        {
            LanguageCode = LanguageCode ?? string.Empty
        };
    }
}

/// <summary>
/// A plugin effect.
///
/// Runs an instance of a loaded plugin as an effect in the chain.
/// </summary>
public sealed record PluginEffect
{
    /// <summary>
    /// UID of the plugin to instantiate, as returned by
    /// <see cref="IAsyncEngineClient.LoadPluginAsync"/>. The plugin must be
    /// currently loaded.
    /// </summary>
    public required string PluginUid { get; init; }

    /// <summary>
    /// Optional plugin-specific configuration passed to the plugin instance
    /// constructor. An opaque protobuf message whose schema is defined by the
    /// plugin developer and shared with the application.
    /// </summary>
    public Google.Protobuf.WellKnownTypes.Any? CustomConfig { get; init; }

    internal static PluginEffect? FromRpc(VsPluginEffect? rpc)
    {
        if (rpc == null) return null;
        return new PluginEffect { PluginUid = rpc.PluginUid, CustomConfig = rpc.CustomConfig };
    }

    internal VsPluginEffect ToRpc()
    {
        var rpc = new VsPluginEffect { PluginUid = PluginUid ?? string.Empty };
        if (CustomConfig != null) rpc.CustomConfig = CustomConfig;
        return rpc;
    }
}
