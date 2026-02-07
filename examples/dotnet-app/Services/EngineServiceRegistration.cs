using System;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;
using ViveSound.Sdk.Ctl;

namespace ViveSound.Sdk.DemoApp.Services;

// Registers EngineService in the DI container. The SDK client is not registered
// as a shared instance: EngineService creates and disposes a fresh client for
// every connection attempt, so it is given a factory instead. Keeping the
// ViveSound.Sdk.Ctl dependency here confines it to the service layer.
public static class EngineServiceRegistration
{
    public static IServiceCollection AddEngineService(this IServiceCollection services)
    {
        services.AddSingleton<EngineService>(sp =>
        {
            var loggerFactory = sp.GetService<ILoggerFactory>();

            // Each call builds a brand-new client that auto-discovers the default
            // engine (Address left unset) and opens the session for the current
            // OS user.
            IAsyncEngineClient CreateClient()
            {
                var options = new EngineClientOptions { UserName = Environment.UserName };
                return new AsyncEngineClient(
                    options, loggerFactory?.CreateLogger<AsyncEngineClient>());
            }

            return new EngineService(
                CreateClient, loggerFactory?.CreateLogger<EngineService>());
        });

        return services;
    }
}
