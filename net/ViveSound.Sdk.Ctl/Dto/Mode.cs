// Copyright (c) ViveSound, LLC.
// All rights reserved.

using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Dto;

/// <summary>
/// Return value of <see cref="IAsyncEngineClient.GetRunModeAsync"/> and
/// <see cref="IAsyncEngineClient.SetRunModeAsync"/>.
///
/// Reports whether the engine is currently active on the input and output audio
/// paths.
/// </summary>
public sealed record RunMode
{
    /// <summary>
    /// Current state of input processing. When passed to
    /// <see cref="IAsyncEngineClient.SetRunModeAsync"/>, a <c>null</c> value
    /// leaves input processing unchanged. See <see cref="ProcessingMode"/>.
    /// </summary>
    public ProcessingMode? InputProcessing { get; init; }

    /// <summary>
    /// Current state of output processing. When passed to
    /// <see cref="IAsyncEngineClient.SetRunModeAsync"/>, a <c>null</c> value
    /// leaves output processing unchanged. See <see cref="ProcessingMode"/>.
    /// </summary>
    public ProcessingMode? OutputProcessing { get; init; }

    internal static RunMode FromRpc(VsRunMode rpc)
    {
        return new RunMode
        {
            InputProcessing = ProcessingMode.FromRpc(rpc.InputProcessing),
            OutputProcessing = ProcessingMode.FromRpc(rpc.OutputProcessing)
        };
    }

    internal VsSetModeRequest ToRpc()
    {
        var request = new VsSetModeRequest();
        if (InputProcessing != null)
            request.InputProcessing = InputProcessing.ToRpc();
        if (OutputProcessing != null)
            request.OutputProcessing = OutputProcessing.ToRpc();
        return request;
    }
}

/// <summary>
/// The state of the engine for a single audio direction (input or output).
/// </summary>
public sealed record ProcessingMode
{
    /// <summary>
    /// Whether the engine is active on this direction. When <c>false</c>, the
    /// engine detaches from the corresponding audio path and audio flows through
    /// the OS unmodified.
    /// </summary>
    public required bool Enabled { get; init; }

    internal static ProcessingMode? FromRpc(VsProcessingMode? rpc)
    {
        if (rpc == null) return null;
        return new ProcessingMode { Enabled = rpc.Enabled };
    }

    internal VsProcessingMode ToRpc()
    {
        return new VsProcessingMode { Enabled = Enabled };
    }
}
