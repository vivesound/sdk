// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Threading.Tasks;
using Grpc.Net.Client;
using Microsoft.Extensions.DependencyInjection;
using NUnit.Framework;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class ServiceCollectionExtensionsTests
{
    // Provide client options via AddOptions().
    [Test]
    public async Task ConfigureFromIOptions()
    {
        var services = new ServiceCollection();

        services.AddOptions<EngineClientOptions>().Configure(
            o => o.Address = new Uri("http://localhost:1111"));

        services.AddViveEngineAsyncClient();

        await using var sp = services.BuildServiceProvider();
        await using var client = sp.GetRequiredService<IAsyncEngineClient>();

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.Not.Empty);
        Assert.That(client.Channel, Is.Not.Null);
    }

    // Provide client options via registration Action.
    [Test]
    public async Task ConfigureFromRegistrationAction()
    {
        var services = new ServiceCollection();

        services.AddViveEngineAsyncClient(
            o => o.Address = new Uri("http://localhost:1111"));

        await using var sp = services.BuildServiceProvider();
        await using var client = sp.GetRequiredService<IAsyncEngineClient>();

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.Not.Empty);
        Assert.That(client.Channel, Is.Not.Null);
    }

    // Provide custom gRPC channel.
    [Test]
    public async Task ConfigureWithCustomChannel()
    {
        var services = new ServiceCollection();

        using var channel = GrpcChannel.ForAddress("http://localhost:1111");

        services.AddViveEngineAsyncClient(
            channel, o => o.Address = new Uri("http://localhost:2222"));

        await using var sp = services.BuildServiceProvider();
        await using var client = sp.GetRequiredService<IAsyncEngineClient>();

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:1111")));
        Assert.That(client.Options.UserName, Is.Not.Empty);
        Assert.That(client.Channel, Is.SameAs(channel));
    }

    // When using both AddOptions and registration Action, the latter takes priority.
    [Test]
    public async Task ConfigureActionOverridesIOptions()
    {
        var services = new ServiceCollection();

        services.AddOptions<EngineClientOptions>().Configure(
            o => o.Address = new Uri("http://localhost:1111"));

        services.AddViveEngineAsyncClient(
            o => o.Address = new Uri("http://localhost:2222"));

        await using var sp = services.BuildServiceProvider();
        await using var client = sp.GetRequiredService<IAsyncEngineClient>();

        Assert.That(client.Options.Address, Is.EqualTo(new Uri("http://localhost:2222")));
    }

    // Configure action is executed only when options are resolved, not during registration.
    [Test]
    public async Task ConfigureActionIsDeferred()
    {
        bool called = false;
        var services = new ServiceCollection();

        services.AddViveEngineAsyncClient(o =>
        {
            called = true;
            o.Address = new Uri("http://localhost:1111");
        });
        Assert.That(called, Is.False);

        await using var sp = services.BuildServiceProvider();
        Assert.That(called, Is.False);

        await using var client = sp.GetRequiredService<IAsyncEngineClient>();
        Assert.That(called, Is.True);
    }

    // Subsequent registrations overwrite options.
    [Test]
    public async Task RepeatedRegistration()
    {
        var services = new ServiceCollection();

        services.AddViveEngineAsyncClient(o => o.Address = new Uri("http://localhost:1111"));
        services.AddViveEngineAsyncClient(o => o.Address = new Uri("http://localhost:2222"));

        await using var sp = services.BuildServiceProvider();
        await using var client1 = sp.GetRequiredService<IAsyncEngineClient>();
        await using var client2 = sp.GetRequiredService<IAsyncEngineClient>();

        // Client is singletone.
        Assert.That(client1, Is.SameAs(client2));
        // Subsequent registrations overwrite options.
        Assert.That(client1.Options.Address, Is.EqualTo(new Uri("http://localhost:2222")));
    }

    // Constructor throws EngineConnectionException if Address is null and no engine is discovered.
    [Test]
    public void ThrowIfAddressIsNull()
    {
        var services = new ServiceCollection();

        services.AddViveEngineAsyncClient();

        using var sp = services.BuildServiceProvider();

        var ex = Assert.Throws<EngineConnectionException>(() =>
            sp.GetRequiredService<IAsyncEngineClient>());

        Assert.That(ex!.Error, Is.EqualTo(EngineConnectionError.NotDiscovered));
    }

    // Registration throws if channel is null.
    [Test]
    public void ThrowIfChannelIsNull()
    {
        var services = new ServiceCollection();

        Assert.Throws<ArgumentNullException>(() =>
            services.AddViveEngineAsyncClient((GrpcChannel)null!));
    }
}
