// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Threading.Tasks;
using Grpc.Net.Client;
using NUnit.Framework;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AsyncClientConstructorTests
{
    // Create client with default options.
    [Test]
    public async Task DefaultOptions()
    {
        var options = new EngineClientOptions
        {
            Address = new Uri("http://localhost:1111"),
        };

        await using var client = new AsyncEngineClient(options);

        Assert.That(client.Channel, Is.Not.Null);
        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.Not.Empty);
    }

    // Create client with custom address and username.
    [Test]
    public async Task CustomOptions()
    {
        var options = new EngineClientOptions
        {
            Address = new Uri("http://localhost:1111"),
            UserName = "custom-user"
        };

        await using var client = new AsyncEngineClient(options);

        Assert.That(client.Channel, Is.Not.Null);
        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.EqualTo("custom-user"));
    }

    // Create client with custom channel, without options.
    [Test]
    public async Task CustomChannelWithoutOptions()
    {
        using var channel = GrpcChannel.ForAddress("http://localhost:1111");

        await using var client = new AsyncEngineClient(channel);

        Assert.That(client.Channel, Is.SameAs(channel));
        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.Not.Empty);
    }

    // Create client with custom channel, custom options.
    [Test]
    public async Task CustomChannelWithOptions()
    {
        using var channel = GrpcChannel.ForAddress("http://localhost:1111");

        var options = new EngineClientOptions
        {
            Address = new Uri("http://localhost:2222"),
            UserName = "test-user"
        };

        await using var client = new AsyncEngineClient(channel, options);

        Assert.That(client.Channel, Is.SameAs(channel));
        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.EqualTo("test-user"));
    }

    // Verify that options are copied, not referenced.
    [Test]
    public async Task OptionsAreCopied()
    {
        var options = new EngineClientOptions
        {
            Address = new Uri("http://localhost:1111")
        };

        await using var client = new AsyncEngineClient(options);

        options.Address = new Uri("http://localhost:2222");

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
    }

    // Constructor throws if channel is null.
    [Test]
    public void ThrowIfChannelIsNull()
    {
        Assert.Throws<ArgumentNullException>(() =>
            _ = new AsyncEngineClient((GrpcChannel)null!));
    }
}
