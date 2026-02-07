// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.IO;
using System.Text.Json;
using System.Threading.Tasks;
using NUnit.Framework;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class EngineDiscoveryTests
{
    private string _dir = null!;

    [SetUp]
    public void SetUp()
    {
        _dir = Path.Combine(Path.GetTempPath(), Path.GetRandomFileName());
        Directory.CreateDirectory(_dir);
        EngineDiscovery.SetDiscoveryDir(_dir);
    }

    [TearDown]
    public void TearDown()
    {
        EngineDiscovery.SetDiscoveryDir(null);

        if (Directory.Exists(_dir))
            Directory.Delete(_dir, recursive: true);
    }

    private void WriteMetadata(string identifier, string edition, string version, string rpcAddress)
    {
        var json = JsonSerializer.Serialize(new { edition, version, rpc_address = rpcAddress });
        File.WriteAllText(Path.Combine(_dir, identifier + ".metadata.json"), json);
    }

    // Empty directory returns empty list.
    [Test]
    public void DiscoverEnginesEmpty()
    {
        var engines = EngineDiscovery.DiscoverEngines();

        Assert.That(engines, Is.Empty);
    }

    // Non-existent directory returns empty list.
    [Test]
    public void DiscoverEnginesDirNotExist()
    {
        EngineDiscovery.SetDiscoveryDir(Path.Combine(Path.GetTempPath(), "nonexistent_" + Guid.NewGuid()));

        var engines = EngineDiscovery.DiscoverEngines();

        Assert.That(engines, Is.Empty);
    }

    // Finds all engines sorted by filename (alphabetical order).
    [Test]
    public void DiscoverEnginesMultiple()
    {
        WriteMetadata("com.vivesound.viveengine-enterprise", "ViveEngine (Enterprise)", "1.1.92", "127.0.0.1:52732");
        WriteMetadata("com.vivesound.viveengine-shared", "ViveEngine (Shared)", "1.1.92", "127.0.0.1:52731");

        var engines = EngineDiscovery.DiscoverEngines();

        Assert.That(engines.Count, Is.EqualTo(2));
        Assert.That(engines[0].Identifier, Is.EqualTo("com.vivesound.viveengine-enterprise"));
        Assert.That(engines[0].Edition, Is.EqualTo("ViveEngine (Enterprise)"));
        Assert.That(engines[0].RpcAddress, Is.EqualTo("127.0.0.1:52732"));
        Assert.That(engines[1].Identifier, Is.EqualTo("com.vivesound.viveengine-shared"));
        Assert.That(engines[1].Edition, Is.EqualTo("ViveEngine (Shared)"));
        Assert.That(engines[1].RpcAddress, Is.EqualTo("127.0.0.1:52731"));
    }

    // Files not matching the naming convention are ignored.
    [Test]
    public void DiscoverEnginesFiltersUnrelatedFiles()
    {
        WriteMetadata("com.vivesound.viveengine-shared", "ViveEngine (Shared)", "1.1.92", "127.0.0.1:52731");
        File.WriteAllText(Path.Combine(_dir, "other-file.json"), "{}");
        File.WriteAllText(Path.Combine(_dir, "com.vivesound.viveengine-shared.txt"), "{}");

        var engines = EngineDiscovery.DiscoverEngines();

        Assert.That(engines.Count, Is.EqualTo(1));
        Assert.That(engines[0].Identifier, Is.EqualTo("com.vivesound.viveengine-shared"));
    }

    // Malformed JSON file is skipped without error.
    [Test]
    public void DiscoverEnginesSkipsMalformedJson()
    {
        File.WriteAllText(Path.Combine(_dir, "com.vivesound.viveengine-shared.metadata.json"), "not json");

        var engines = EngineDiscovery.DiscoverEngines();

        Assert.That(engines, Is.Empty);
    }

    // File missing required fields is skipped without error.
    [Test]
    public void DiscoverEnginesSkipsMissingFields()
    {
        var json = JsonSerializer.Serialize(new { edition = "ViveEngine (Shared)" });
        File.WriteAllText(Path.Combine(_dir, "com.vivesound.viveengine-shared.metadata.json"), json);

        var engines = EngineDiscovery.DiscoverEngines();

        Assert.That(engines, Is.Empty);
    }

    // TryGetDefaultEngine returns the shared engine when present.
    [Test]
    public void TryGetDefaultEngineFound()
    {
        WriteMetadata("com.vivesound.viveengine-shared", "ViveEngine (Shared)", "1.1.92", "127.0.0.1:52731");

        var found = EngineDiscovery.TryGetDefaultEngine(out var meta);

        Assert.That(found, Is.True);
        Assert.That(meta.Identifier, Is.EqualTo("com.vivesound.viveengine-shared"));
        Assert.That(meta.Edition, Is.EqualTo("ViveEngine (Shared)"));
        Assert.That(meta.Version, Is.EqualTo("1.1.92"));
        Assert.That(meta.RpcAddress, Is.EqualTo("127.0.0.1:52731"));
    }

    // TryGetDefaultEngine returns false when only non-shared engines are present.
    [Test]
    public void TryGetDefaultEngineNotFound()
    {
        WriteMetadata("com.vivesound.viveengine-enterprise", "ViveEngine (Enterprise)", "1.1.92", "127.0.0.1:52732");

        var found = EngineDiscovery.TryGetDefaultEngine(out _);

        Assert.That(found, Is.False);
    }

    // GetDefaultEngine throws EngineConnectionException when no shared engine is found.
    [Test]
    public void GetDefaultEngineThrowsWhenNotFound()
    {
        var ex = Assert.Throws<EngineConnectionException>(() => EngineDiscovery.GetDefaultEngine());

        Assert.That(ex!.Error, Is.EqualTo(EngineConnectionError.NotDiscovered));
    }

    // AsyncEngineClient auto-discovers address when Address is null.
    [Test]
    public async Task AsyncEngineClientAutoDiscovery()
    {
        WriteMetadata("com.vivesound.viveengine-shared", "ViveEngine (Shared)", "1.1.92", "127.0.0.1:52731");

        await using var client = new AsyncEngineClient(new EngineClientOptions());

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://127.0.0.1:52731")));
    }

    // AsyncEngineClient uses explicit address when Address is set.
    [Test]
    public async Task AsyncEngineClientExplicitAddress()
    {
        WriteMetadata("com.vivesound.viveengine-shared", "ViveEngine (Shared)", "1.1.92", "127.0.0.1:52731");

        var options = new EngineClientOptions { Address = new Uri("http://127.0.0.1:9999") };
        await using var client = new AsyncEngineClient(options);

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://127.0.0.1:9999")));
    }

    // AsyncEngineClient throws when Address is null and no engine is discovered.
    [Test]
    public void AsyncEngineClientThrowsWhenNotDiscovered()
    {
        var ex = Assert.Throws<EngineConnectionException>(
            () => _ = new AsyncEngineClient(new EngineClientOptions()));

        Assert.That(ex!.Error, Is.EqualTo(EngineConnectionError.NotDiscovered));
    }
}
