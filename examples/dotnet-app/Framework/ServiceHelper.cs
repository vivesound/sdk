using System;
using Microsoft.Extensions.DependencyInjection;

namespace ViveSound.Sdk.DemoApp.Framework;

// Resolves services from the MAUI dependency injection container for types that
// are created by XAML and therefore cannot use constructor injection.
public static class ServiceHelper
{
    public static T GetRequiredService<T>() where T : notnull
        => Services.GetRequiredService<T>();

    private static IServiceProvider Services =>
        IPlatformApplication.Current?.Services
        ?? throw new InvalidOperationException("Service provider is not available.");
}
