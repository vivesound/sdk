# ViveSound.Sdk.Ctl

`ViveSound.Sdk.Ctl` is a C# client library for ViveEngine.

It provides bindings on top of the generated gRPC client — a convenient C# wrapper for talking to the engine, so you don't need to work with gRPC directly.

Features added on top of gRPC:

- engine discovery and session management: keepalive and connection-loss detection;
- exposes each RPC as a task-based method with convenient record DTOs;
- surfaces streaming RPCs as `IAsyncEnumerable`;
- translates gRPC failures into typed `EngineException`s;
- integrates with `Microsoft.Extensions.DependencyInjection` and `Microsoft.Extensions.Logging`.

## Requirements

- ViveEngine installed on the system ([instructions](https://docs.vivesound.com/setting-up/))
- .NET 8.0 SDK or newer ([instructions](https://dotnet.microsoft.com/download))

## Documentation

- [.NET client library (ViveSound.Sdk.Ctl)](https://docs.vivesound.com/reference/dev-libraries/dotnet-client-library/)
- [.NET client exceptions](https://docs.vivesound.com/reference/dev-libraries/dotnet-client-exceptions/)
- [Step-by-step tutorial](https://docs.vivesound.com/guides/app-integration/dotnet-demo-tutorial/)

## Quick start

### Install the library

Add the library to your project:

```
dotnet add package ViveSound.Sdk.Ctl
```

### Connect to the engine

Connect to the default engine, query the run mode, and close the connection:

```csharp
using ViveSound.Sdk.Ctl;

await using var client = new AsyncEngineClient();

await client.ConnectAsync();

var mode = await client.GetRunModeAsync();

Console.WriteLine(
    $"input: {mode.InputProcessing?.Enabled}, output: {mode.OutputProcessing?.Enabled}");

await client.CloseAsync();
```

Leave `Address` unset in `EngineClientOptions` to auto-detect the default engine, or set it explicitly (for example, `http://127.0.0.1:52731`).

The remaining examples are code snippets that operate on a connected `client`.

### Register the client with dependency injection

Alternatively, register the client in an `IServiceCollection` and resolve it as
`IAsyncEngineClient`:

```csharp
using Microsoft.Extensions.DependencyInjection;
using ViveSound.Sdk.Ctl;

var services = new ServiceCollection();

services.AddViveEngineAsyncClient(options =>
{
    options.Mode = EngineClientOptions.ConnectMode.FailFast;
    options.RequestTimeout = TimeSpan.FromSeconds(10);
});

await using var provider = services.BuildServiceProvider();
await using var client = provider.GetRequiredService<IAsyncEngineClient>();

await client.ConnectAsync();
```

If an `ILogger<AsyncEngineClient>` is registered in the container, it is used
for logging.

### Connect with a custom config

Set an explicit address, fail fast if the engine is not reachable, and use a
shorter request timeout:

```csharp
var client = new AsyncEngineClient(new EngineClientOptions
{
    Address = new Uri("http://127.0.0.1:52731"),
    Mode = EngineClientOptions.ConnectMode.FailFast,
    RequestTimeout = TimeSpan.FromSeconds(10),
});
```

### Check the engine status

Look up the default engine and print its edition, version, and address:

```csharp
var meta = EngineDiscovery.GetDefaultEngine();

Console.WriteLine(
    $"edition: {meta.Edition}, version: {meta.Version}, address: {meta.RpcAddress}");
```

### Show the run mode

Query the current input and output processing state:

```csharp
var mode = await client.GetRunModeAsync();

Console.WriteLine(
    $"input: {mode.InputProcessing?.Enabled}, output: {mode.OutputProcessing?.Enabled}");
```

### Enable output processing

Turn on output processing and leave input processing unchanged:

```csharp
var mode = await client.SetRunModeAsync(new RunMode
{
    OutputProcessing = new ProcessingMode { Enabled = true },
});

Console.WriteLine(
    $"input: {mode.InputProcessing?.Enabled}, output: {mode.OutputProcessing?.Enabled}");
```

### List audio devices

Print the available input and output devices:

```csharp
var devices = await client.ListDevicesAsync();

foreach (var d in devices)
{
    Console.WriteLine($"{d.Uid}  {d.DisplayName}  {d.Features}");
}
```

### Set the output route

Route the default output flow to a device:

```csharp
var selector = new FlowSelector
{
    Scope = FlowScope.Default,
    Direction = FlowDirection.Output,
};

var config = await client.ConfigureFlowAsync(selector, new FlowConfig
{
    Route = new Route { DeviceUid = "do:c1e49:4f8b2:00000:8a7f3" },
});
```

### Set the output effect chain

Configure the output flow with noise reduction, dynamic range compression, and
gain:

```csharp
var selector = new FlowSelector
{
    Scope = FlowScope.Default,
    Direction = FlowDirection.Output,
};

var config = await client.ConfigureFlowAsync(selector, new FlowConfig
{
    EffectChain =
    [
        new EffectConfig
        {
            EffectKey = 1,
            NoiseReduction = new NoiseReductionEffect
            {
                Mode = NoiseReductionMode.RNN,
            },
        },
        new EffectConfig
        {
            EffectKey = 2,
            RangeCompression = new RangeCompressionEffect
            {
                BoostLevel = 0.5,
                CompressionRatio = 4,
            },
        },
        new EffectConfig
        {
            EffectKey = 3,
            Gain = new GainEffect
            {
                ChannelGains = [0.9, 0.9],
            },
        },
    ],
});
```
