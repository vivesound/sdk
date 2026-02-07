// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Linq;
using System.Net;
using System.Threading.Tasks;
using Grpc.AspNetCore.Server;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Hosting.Server;
using Microsoft.AspNetCore.Hosting.Server.Features;
using Microsoft.AspNetCore.Server.Kestrel.Core;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using FakeItEasy;
using NUnit.Framework;
using Grpc.Core;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Tests;

// Base class for AsyncClientXxxTests.
public abstract class AsyncClientTestBase
{
    private IHost? _host;

    protected VsEngine.VsEngineBase MockService { get; private set; } = null!;
    protected Uri ServerAddress { get; private set; } = null!;
    protected EngineClientOptions ClientOptions { get; private set; } = null!;

    [SetUp]
    public async Task SetUp()
    {
        MockService = A.Fake<VsEngine.VsEngineBase>(o => o.Strict());

        var builder = Host.CreateDefaultBuilder()
            .ConfigureWebHostDefaults(webBuilder =>
            {
                webBuilder
                    .ConfigureKestrel(options =>
                    {
                        options.Listen(IPAddress.Loopback, 0, listenOptions =>
                        {
                            listenOptions.Protocols = HttpProtocols.Http2;
                        });
                    })
                    .ConfigureServices(services =>
                    {
                        services.AddGrpc();
                        services.AddSingleton(MockService);
                    })
                    .Configure(app =>
                    {
                        app.UseRouting();
                        app.UseEndpoints(endpoints =>
                        {
                            endpoints.MapGrpcService<VsEngine.VsEngineBase>();
                        });
                    });
            });

        _host = await builder.StartAsync();

        var server = _host.Services.GetRequiredService<IServer>();
        var addressFeature = server.Features.Get<IServerAddressesFeature>();

        if (addressFeature?.Addresses.FirstOrDefault() is string address)
        {
            ServerAddress = new Uri(address);
            ClientOptions = new EngineClientOptions
            {
                Address = ServerAddress,
                // This timeouts should not trigger in tests unless there are bugs in tests.
                // Tests that trigger timeouts set specific timeouts to smaller value.
                ConnectTimeout = TimeSpan.FromMinutes(10),
                RequestTimeout = TimeSpan.FromMinutes(10),
                DisconnectTimeout = TimeSpan.FromMinutes(10),
            };
        }
        else
        {
            throw new InvalidOperationException("Failed to determine server address");
        }
    }

    [TearDown]
    public async Task TearDown()
    {
        if (_host != null)
        {
            await _host.StopAsync();
            _host.Dispose();
            _host = null;
        }
    }
}
