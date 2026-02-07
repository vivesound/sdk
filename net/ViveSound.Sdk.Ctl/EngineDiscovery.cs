// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Discovers ViveEngine instances from local metadata files.
/// </summary>
public static class EngineDiscovery
{
    private const string SharedEngineIdentifier = "com.vivesound.viveengine-shared";

    private const string MetadataPrefix = "com.vivesound.";
    private const string MetadataSuffix = ".metadata.json";

    // Overridden in tests via SetDiscoveryDir.
    private static string? _discoveryDir;

    /// <summary>
    /// Overrides the discovery directory used by all discovery methods.
    /// Pass <c>null</c> to restore the platform-specific default.
    /// </summary>
    internal static void SetDiscoveryDir(string? dir) => _discoveryDir = dir;

    private static string GetSearchDir() => _discoveryDir ?? GetDefaultSearchDir();

    private static string GetDefaultSearchDir()
    {
        if (OperatingSystem.IsMacOS())
            return "/Library/Application Support";

        if (OperatingSystem.IsWindows())
            return Path.Combine(
                Environment.GetFolderPath(Environment.SpecialFolder.CommonApplicationData),
                "ViveSound");

        return "/var/lib/vivesound";
    }

    /// <summary>
    /// Finds all engine metadata files on the system and returns info about each
    /// running engine. Returns an empty list if no engines are found.
    /// </summary>
    public static IReadOnlyList<EngineMetadata> DiscoverEngines()
    {
        var dir = GetSearchDir();

        if (!Directory.Exists(dir))
            return [];

        var result = new List<EngineMetadata>();

        foreach (var path in Directory.EnumerateFiles(dir)
                     .OrderBy(Path.GetFileName, StringComparer.Ordinal))
        {
            var name = Path.GetFileName(path);

            if (!name.StartsWith(MetadataPrefix, StringComparison.Ordinal) ||
                !name.EndsWith(MetadataSuffix, StringComparison.Ordinal))
                continue;

            var identifier = name[..^MetadataSuffix.Length];

            if (TryParseFile(path, identifier, out var meta))
                result.Add(meta);
        }

        return result;
    }

    /// <summary>
    /// Tries to locate the default shared engine.
    /// Returns <c>true</c> and sets <paramref name="meta"/> if the shared engine
    /// metadata file is present and valid; otherwise returns <c>false</c>.
    /// </summary>
    public static bool TryGetDefaultEngine(out EngineMetadata meta)
    {
        var path = Path.Combine(GetSearchDir(),
            SharedEngineIdentifier + MetadataSuffix);

        if (!File.Exists(path))
        {
            meta = default!;
            return false;
        }

        return TryParseFile(path, SharedEngineIdentifier, out meta);
    }

    /// <summary>
    /// Returns metadata for the default shared engine.
    /// Throws <see cref="EngineConnectionException"/> with
    /// <see cref="EngineConnectionError.NotDiscovered"/> if no engine is found.
    /// </summary>
    public static EngineMetadata GetDefaultEngine()
    {
        if (!TryGetDefaultEngine(out var meta))
            throw new EngineConnectionException(
                EngineConnectionError.NotDiscovered, "no engine discovered");

        return meta;
    }

    private static bool TryParseFile(string path, string identifier, out EngineMetadata meta)
    {
        try
        {
            var json = File.ReadAllText(path);
            var raw = JsonSerializer.Deserialize<MetadataJson>(json);

            if (raw is null ||
                string.IsNullOrEmpty(raw.Edition) ||
                string.IsNullOrEmpty(raw.Version) ||
                string.IsNullOrEmpty(raw.RpcAddress))
            {
                meta = default!;
                return false;
            }

            meta = new EngineMetadata
            {
                Identifier = identifier,
                Edition = raw.Edition,
                Version = raw.Version,
                RpcAddress = raw.RpcAddress,
            };
            return true;
        }
        catch
        {
            meta = default!;
            return false;
        }
    }

    private sealed record MetadataJson
    {
        [JsonPropertyName("edition")]
        public string? Edition { get; init; }

        [JsonPropertyName("version")]
        public string? Version { get; init; }

        [JsonPropertyName("rpc_address")]
        public string? RpcAddress { get; init; }
    }
}
