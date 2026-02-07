// Copyright (c) ViveSound, LLC.
// All rights reserved.

using Grpc.Net.Client;
using Microsoft.Extensions.DependencyInjection.Extensions;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using System;

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Extension methods for registering an <see cref="IAsyncEngineClient"/> in a
/// dependency injection container.
/// </summary>
public static class EngineServiceCollectionExtensions
{
    /// <summary>
    /// Registers an <see cref="IAsyncEngineClient"/> as a singleton. The optional
    /// <paramref name="configure"/> callback customizes the
    /// <see cref="EngineClientOptions"/> used to create it.
    /// </summary>
    public static IServiceCollection AddViveEngineAsyncClient(
        this IServiceCollection services, Action<EngineClientOptions>? configure = null)
    {
        return AddAsyncClient(services, configure);
    }

    /// <summary>
    /// Registers an <see cref="IAsyncEngineClient"/> as a singleton that uses the
    /// supplied <paramref name="channel"/>. The optional
    /// <paramref name="configure"/> callback customizes the
    /// <see cref="EngineClientOptions"/> used to create it.
    /// </summary>
    public static IServiceCollection AddViveEngineAsyncClient(
        this IServiceCollection services,
        GrpcChannel channel, Action<EngineClientOptions>? configure = null)
    {
        ArgumentNullException.ThrowIfNull(channel);

        return AddAsyncClient(services, configure, channel);
    }

    private static IServiceCollection AddAsyncClient(
        IServiceCollection services,
        Action<EngineClientOptions>? configure, GrpcChannel? channel = null)
    {
        services.AddOptions<EngineClientOptions>().Configure(configure ?? (_ => { }));

        services.TryAddSingleton<IAsyncEngineClient>(sp =>
        {
            var options = sp.GetService<IOptions<EngineClientOptions>>();
            var logger = sp.GetService<ILogger<AsyncEngineClient>>();

            if (channel != null)
            {
                return new AsyncEngineClient(channel, options?.Value, logger);
            }
            else
            {
                return new AsyncEngineClient(options?.Value, logger);
            }
        });

        return services;
    }
}
