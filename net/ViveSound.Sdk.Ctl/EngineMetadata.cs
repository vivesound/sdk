// Copyright (c) ViveSound, LLC.
// All rights reserved.

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Describes a running ViveEngine instance, as reported by its local metadata file.
/// </summary>
public sealed record EngineMetadata
{
    /// <summary>Human-readable edition title, e.g. "ViveEngine (Shared)".</summary>
    public required string Edition { get; init; }

    /// <summary>Edition identifier derived from the metadata filename.</summary>
    public required string Identifier { get; init; }

    /// <summary>Engine version, e.g. "1.1.92".</summary>
    public required string Version { get; init; }

    /// <summary>gRPC address of the engine, e.g. "127.0.0.1:52731".</summary>
    public required string RpcAddress { get; init; }
}
