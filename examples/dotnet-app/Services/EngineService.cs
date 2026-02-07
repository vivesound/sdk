using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.Extensions.Logging;
using ViveSound.Sdk.Ctl;
using Dto = ViveSound.Sdk.Ctl.Dto;

namespace ViveSound.Sdk.DemoApp.Services;

// The app talks to the engine only through EngineService. The service layer is
// the only layer that references the SDK client library (ViveSound.Sdk.Ctl): it
// wraps the SDK's DTOs and exceptions and exposes plain primitives and app-local
// enums, so the UI layer never depends on the SDK.

public enum ProcessingDirection
{
    Input,
    Output
}

public enum NoiseReduction
{
    Moderate,
    Advanced
}

// Lifecycle of the connection to the engine, as observed by the UI. The service
// drives these transitions from its background reconnect loop:
//
//   Disconnected -> Connecting -> Connected
//                       ^            |
//                       |            v
//                    Waiting <- Disconnecting
//
// Disconnected is the terminal state after the service is disposed.
public enum ConnectionState
{
    Disconnected,
    Connecting,
    Connected,
    Disconnecting,
    Waiting
}

// A read-only view of one direction's processing configuration, projected to
// primitives and app-local enums for the UI to bind to.
public sealed record ProcessingSettings
{
    public bool ProcessingEnabled { get; init; }
    public string? DeviceName { get; init; }
    public double VolumeBoostLeft { get; init; }
    public double VolumeBoostRight { get; init; }
    public bool ReduceLoudSoundEnabled { get; init; }
    public double ReduceLoudSoundLevel { get; init; }
    public bool EqualizerEnabled { get; init; }
    public double[] EqualizerBands { get; init; } = Array.Empty<double>();
    public bool NoiseReductionEnabled { get; init; }
    public NoiseReduction NoiseReductionMode { get; init; }
}

// EngineService owns the audio processing configuration for both directions and
// keeps it in sync with the engine.
//
// It also owns the connection lifecycle. A single background loop drives the
// state machine (see ConnectionState): it creates a fresh SDK client, connects,
// and on failure or connection loss disposes the client, waits briefly, and
// retries. The UI never touches the client; it observes ConnectionState through
// the State property and the StateChanged event.
//
// The SDK models each direction as a "flow": a route (which device) plus an
// ordered "effect chain". The app manages a fixed chain of four effects (gain,
// equalizer, range compression, noise reduction). Every mutation re-sends the
// whole flow, matching the SDK's flow-config model.
public sealed class EngineService : IAsyncDisposable
{
    // Standard equalizer bands shown in the UI. Frequencies are the upper edge
    // of each band, in Hz.
    public static readonly (string Label, double Frequency)[] StandardEqualizerBands =
    [
        ("80", 80),
        ("260", 260),
        ("530", 530),
        ("1k", 1000),
        ("2k", 2000),
        ("4k", 4000),
        ("8k", 8000),
        ("16k", 16000)
    ];

    // Each effect in a chain has a stable key, unique within the chain. We assign
    // fixed keys once and reuse them for the app's lifetime.
    private const uint GainKey = 1;
    private const uint EqualizerKey = 2;
    private const uint RangeCompressionKey = 3;
    private const uint NoiseReductionKey = 4;

    // Recommended range compression defaults.
    private const double DefaultBoostLevel = 30.0;
    private const double DefaultCompressionRatio = 10.0;

    // How long to wait after a failed connect or a lost connection before the
    // reconnect loop tries again.
    private static readonly TimeSpan ReconnectDelay = TimeSpan.FromMilliseconds(100);

    // Creates a fresh SDK client for each connection attempt. The service owns
    // the created client and disposes it when the attempt ends.
    private readonly Func<IAsyncEngineClient> _clientFactory;
    private readonly ILogger<EngineService>? _logger;

    // The client for the current connection, or null while disconnected. Only the
    // reconnect loop assigns it; RPC helpers read it through RequireClient.
    private IAsyncEngineClient? _client;

    // Drives and stops the background reconnect loop.
    private readonly CancellationTokenSource _lifetimeCts = new();
    private Task? _loopTask;

    // Current connection state, published to the UI via StateChanged.
    private volatile ConnectionState _state = ConnectionState.Disconnected;

    // Serializes flow mutations so rapid UI changes cannot interleave and send a
    // stale flow config to the engine.
    private readonly SemaphoreSlim _lock = new(1, 1);

    private readonly FlowState _inputState = FlowState.CreateDefault();
    private readonly FlowState _outputState = FlowState.CreateDefault();

    private IReadOnlyList<Dto.DeviceInfo> _inputDevices = Array.Empty<Dto.DeviceInfo>();
    private IReadOnlyList<Dto.DeviceInfo> _outputDevices = Array.Empty<Dto.DeviceInfo>();

    private Dto.RunMode _runMode = new();

    private readonly TaskCompletionSource _ready =
        new(TaskCreationOptions.RunContinuationsAsynchronously);

    // The client factory is injected via DI (see AddEngineService), which keeps
    // the service testable and its transport configuration out of this class.
    public EngineService(
        Func<IAsyncEngineClient> clientFactory, ILogger<EngineService>? logger = null)
    {
        _clientFactory = clientFactory ?? throw new ArgumentNullException(nameof(clientFactory));
        _logger = logger;
    }

    // Completes once the service first connects and local state has been
    // reconciled with the engine. UI controls await it before reading settings.
    public Task Ready => _ready.Task;

    // Current connection state. Updated only by the reconnect loop.
    public ConnectionState State => _state;

    // Raised whenever State changes. Handlers may run on a background thread, so
    // UI subscribers must marshal to the UI thread themselves. Subscribing is
    // enough to receive future transitions; read State for the current value.
    public event Action<ConnectionState>? StateChanged;

    // Starts the background reconnect loop. Idempotent: the first call kicks off
    // connecting; later calls are ignored.
    public void Start()
    {
        if (_loopTask != null)
            return;

        _loopTask = Task.Run(() => RunConnectionLoopAsync(_lifetimeCts.Token));
    }

    public async ValueTask DisposeAsync()
    {
        _lifetimeCts.Cancel();

        if (_loopTask != null)
        {
            try
            {
                await _loopTask;
            }
            catch (Exception ex)
            {
                _logger?.LogWarning(ex, "Reconnect loop faulted during shutdown");
            }
        }

        _lifetimeCts.Dispose();
        _lock.Dispose();
    }

    // Runs until the service is disposed, keeping a connection to the engine
    // alive. Each iteration is one connection attempt: create a client, connect,
    // stay connected until the link drops, then dispose and (after a short delay)
    // retry.
    private async Task RunConnectionLoopAsync(CancellationToken ct)
    {
        while (!ct.IsCancellationRequested)
        {
            SetState(ConnectionState.Connecting);

            var client = _clientFactory();

            // Signalled when the connection is lost or the service is stopping.
            var disconnected = new TaskCompletionSource(
                TaskCreationOptions.RunContinuationsAsynchronously);
            Task OnClosedAsync(object sender, EventArgs args)
            {
                disconnected.TrySetResult();
                return Task.CompletedTask;
            }

            try
            {
                client.ClosedAsync += OnClosedAsync;

                await client.ConnectAsync(ct);
                _client = client;

                await ReconcileEngineStateAsync();
                _ready.TrySetResult();

                SetState(ConnectionState.Connected);

                // The client may have closed before we subscribed; ClosedAsync is
                // one-shot, so cover that race explicitly.
                if (client.IsClosed)
                    disconnected.TrySetResult();

                using (ct.Register(() => disconnected.TrySetResult()))
                    await disconnected.Task;
            }
            catch (OperationCanceledException) when (ct.IsCancellationRequested)
            {
                // Service is stopping; fall through to tear the client down.
            }
            catch (Exception ex)
            {
                _logger?.LogWarning(ex, "Engine connection attempt failed");
            }
            finally
            {
                client.ClosedAsync -= OnClosedAsync;
                _client = null;

                SetState(ConnectionState.Disconnecting);
                await DisposeClientAsync(client);
            }

            if (ct.IsCancellationRequested)
                break;

            SetState(ConnectionState.Waiting);
            try
            {
                await Task.Delay(ReconnectDelay, ct);
            }
            catch (OperationCanceledException)
            {
                break;
            }
        }

        SetState(ConnectionState.Disconnected);
    }

    // Disconnects and drops a client. Swallows teardown errors: the loop will
    // create a new client on the next attempt regardless.
    private async Task DisposeClientAsync(IAsyncEngineClient client)
    {
        try
        {
            await client.CloseAsync();
        }
        catch (Exception ex)
        {
            _logger?.LogWarning(ex, "Failed to close engine client");
        }

        try
        {
            await client.DisposeAsync();
        }
        catch (Exception ex)
        {
            _logger?.LogWarning(ex, "Failed to dispose engine client");
        }
    }

    // Publishes a new connection state and notifies subscribers.
    private void SetState(ConnectionState state)
    {
        if (_state == state)
            return;

        _state = state;

        try
        {
            StateChanged?.Invoke(state);
        }
        catch (Exception ex)
        {
            _logger?.LogWarning(ex, "StateChanged handler threw");
        }
    }

    // Reconciles local state with the engine's current configuration right after
    // connecting.
    private async Task ReconcileEngineStateAsync()
    {
        _runMode = await RequireClient().GetRunModeAsync();

        await ListDevicesAsync();

        await ReconcileAsync(ProcessingDirection.Input);
        await ReconcileAsync(ProcessingDirection.Output);
    }

    // Returns the active client or throws if the service is not connected. UI
    // callers already treat such failures as transient and catch them.
    private IAsyncEngineClient RequireClient() =>
        _client ?? throw new InvalidOperationException("Engine is not connected.");

    // Reads the engine's current flow config and merges it into the local default
    // chain, matching effects by (key, type), then re-sends the merged result so
    // the engine and the app agree on the full chain.
    private async Task ReconcileAsync(ProcessingDirection direction)
    {
        var state = StateFor(direction);
        var selector = SelectorFor(direction);

        Dto.FlowConfig engineConfig;
        try
        {
            engineConfig = await RequireClient().QueryFlowAsync(selector);
        }
        catch (EngineException ex)
        {
            _logger?.LogWarning(ex, "Failed to query {Direction} flow", direction);
            return;
        }

        state.Route = engineConfig.Route;

        if (!engineConfig.EffectChain.IsDefaultOrEmpty)
        {
            foreach (var effect in engineConfig.EffectChain)
            {
                switch (effect.EffectKey)
                {
                    case GainKey when effect.Gain != null:
                        state.Gain = effect;
                        break;
                    case EqualizerKey when effect.Equalizer != null:
                        state.Equalizer = effect;
                        break;
                    case RangeCompressionKey when effect.RangeCompression != null:
                        state.RangeCompression = effect;
                        break;
                    case NoiseReductionKey when effect.NoiseReduction != null:
                        state.NoiseReduction = effect;
                        break;
                    // Effects the app does not manage are dropped.
                }
            }
        }

        try
        {
            await RequireClient().ConfigureFlowAsync(selector, state.ToConfig());
        }
        catch (EngineException ex)
        {
            _logger?.LogWarning(ex, "Failed to reconcile {Direction} flow", direction);
        }
    }

    // Refreshes the cached device lists and returns the display names for the
    // given direction.
    public async Task<IReadOnlyList<string>> GetDeviceNamesAsync(ProcessingDirection direction)
    {
        await ListDevicesAsync();
        var devices = direction == ProcessingDirection.Input ? _inputDevices : _outputDevices;
        return devices.Select(d => d.DisplayName).ToList();
    }

    private async Task ListDevicesAsync()
    {
        var devices = await RequireClient().ListDevicesAsync();
        _inputDevices = devices.Where(d => d.IsInput).ToList();
        _outputDevices = devices.Where(d => d.IsOutput).ToList();
    }

    public bool GetProcessingEnabled(ProcessingDirection direction)
    {
        var mode = direction == ProcessingDirection.Input
            ? _runMode.InputProcessing
            : _runMode.OutputProcessing;
        return mode?.Enabled ?? false;
    }

    public async Task SetProcessingEnabledAsync(ProcessingDirection direction, bool enabled)
    {
        var mode = new Dto.ProcessingMode { Enabled = enabled };
        var request = direction == ProcessingDirection.Input
            ? new Dto.RunMode { InputProcessing = mode }
            : new Dto.RunMode { OutputProcessing = mode };
        _runMode = await RequireClient().SetRunModeAsync(request);
    }

    public async Task SetDeviceAsync(ProcessingDirection direction, string deviceName)
    {
        Dto.Route? route = null;
        if (!string.IsNullOrEmpty(deviceName))
        {
            var devices = direction == ProcessingDirection.Input ? _inputDevices : _outputDevices;
            var device = devices.FirstOrDefault(d => d.DisplayName == deviceName);
            if (device != null)
                route = new Dto.Route { DeviceUid = device.Uid };
        }

        await UpdateFlowAsync(direction, state => state.Route = route);
    }

    public Task SetReduceLoudSoundAsync(ProcessingDirection direction, bool enabled, double? level = null)
    {
        return UpdateFlowAsync(direction, state =>
        {
            var effect = state.RangeCompression.RangeCompression ?? DefaultRangeCompression();
            if (level.HasValue)
                effect = effect with { BoostLevel = level.Value };

            // Effects are immutable records; toggling swaps in an updated copy
            // while keeping the same key and chain position.
            state.RangeCompression = state.RangeCompression with
            {
                Disabled = !enabled,
                RangeCompression = effect
            };
        });
    }

    public Task SetVolumeBoostAsync(ProcessingDirection direction, double leftBoostLevel, double rightBoostLevel)
    {
        return UpdateFlowAsync(direction, state =>
        {
            state.Gain = state.Gain with
            {
                Disabled = false,
                Gain = new Dto.GainEffect
                {
                    ChannelGains = ImmutableArray.Create(leftBoostLevel, rightBoostLevel)
                }
            };
        });
    }

    public Task SetEqualizerAsync(ProcessingDirection direction, bool enabled, double[]? bandGains = null)
    {
        return UpdateFlowAsync(direction, state =>
        {
            // Preserve the current band gains when just toggling the effect.
            var effect = state.Equalizer.Equalizer ?? DefaultEqualizer();
            if (bandGains != null)
                effect = effect with { BandGains = bandGains.ToImmutableArray() };

            state.Equalizer = state.Equalizer with
            {
                Disabled = !enabled,
                Equalizer = effect
            };
        });
    }

    public Task SetNoiseReductionAsync(
        ProcessingDirection direction, bool enabled, NoiseReduction? mode = null)
    {
        return UpdateFlowAsync(direction, state =>
        {
            var current = state.NoiseReduction.NoiseReduction;
            var wireMode = mode.HasValue
                ? ToWireMode(mode.Value)
                : current?.Mode ?? Dto.NoiseReductionMode.RNN;

            state.NoiseReduction = state.NoiseReduction with
            {
                Disabled = !enabled,
                NoiseReduction = new Dto.NoiseReductionEffect { Mode = wireMode }
            };
        });
    }

    // Projects the current flow state for a direction into a UI-facing snapshot.
    public ProcessingSettings GetSettings(ProcessingDirection direction)
    {
        var state = StateFor(direction);
        var devices = direction == ProcessingDirection.Input ? _inputDevices : _outputDevices;

        var gainsArray = state.Gain.Gain?.ChannelGains ?? ImmutableArray<double>.Empty;
        var gains = gainsArray.IsDefault ? ImmutableArray<double>.Empty : gainsArray;
        var left = gains.Length > 0 ? gains[0] : 0;
        var right = gains.Length > 1 ? gains[1] : left;

        var bands = state.Equalizer.Equalizer?.BandGains ?? ImmutableArray<double>.Empty;

        var deviceUid = state.Route?.DeviceUid;
        var deviceName = deviceUid == null
            ? null
            : devices.FirstOrDefault(d => d.Uid == deviceUid)?.DisplayName;

        var nrMode = state.NoiseReduction.NoiseReduction?.Mode ?? Dto.NoiseReductionMode.RNN;

        return new ProcessingSettings
        {
            ProcessingEnabled = GetProcessingEnabled(direction),
            DeviceName = deviceName,
            VolumeBoostLeft = left,
            VolumeBoostRight = right,
            ReduceLoudSoundEnabled = !state.RangeCompression.Disabled,
            ReduceLoudSoundLevel = state.RangeCompression.RangeCompression?.BoostLevel ?? DefaultBoostLevel,
            EqualizerEnabled = !state.Equalizer.Disabled,
            EqualizerBands = bands.IsDefaultOrEmpty
                ? new double[StandardEqualizerBands.Length]
                : bands.ToArray(),
            NoiseReductionEnabled = !state.NoiseReduction.Disabled,
            NoiseReductionMode = ToAppMode(nrMode)
        };
    }

    // Applies a mutation to a direction's flow under the lock, then pushes the
    // whole flow to the engine.
    private async Task UpdateFlowAsync(ProcessingDirection direction, Action<FlowState> mutate)
    {
        await _lock.WaitAsync();
        try
        {
            var state = StateFor(direction);
            mutate(state);
            await RequireClient().ConfigureFlowAsync(SelectorFor(direction), state.ToConfig());
        }
        finally
        {
            _lock.Release();
        }
    }

    private FlowState StateFor(ProcessingDirection direction) =>
        direction == ProcessingDirection.Input ? _inputState : _outputState;

    private static Dto.FlowSelector SelectorFor(ProcessingDirection direction) => new()
    {
        Scope = Dto.FlowScope.Default,
        Direction = direction == ProcessingDirection.Input
            ? Dto.FlowDirection.Input
            : Dto.FlowDirection.Output
    };

    private static Dto.NoiseReductionMode ToWireMode(NoiseReduction mode) => mode switch
    {
        NoiseReduction.Moderate => Dto.NoiseReductionMode.RNN,
        NoiseReduction.Advanced => Dto.NoiseReductionMode.DSP,
        _ => Dto.NoiseReductionMode.RNN
    };

    private static NoiseReduction ToAppMode(Dto.NoiseReductionMode mode) => mode switch
    {
        Dto.NoiseReductionMode.RNN => NoiseReduction.Moderate,
        Dto.NoiseReductionMode.DSP => NoiseReduction.Advanced,
        _ => NoiseReduction.Moderate
    };

    private static Dto.RangeCompressionEffect DefaultRangeCompression() => new()
    {
        BoostLevel = DefaultBoostLevel,
        CompressionRatio = DefaultCompressionRatio
    };

    private static Dto.EqualizerEffect DefaultEqualizer() => new()
    {
        BandFrequencies = StandardEqualizerBands.Select(b => b.Frequency).ToImmutableArray(),
        BandGains = new double[StandardEqualizerBands.Length].ToImmutableArray()
    };

    // Mutable per-direction model of the flow. Effects are held as immutable
    // Dto.EffectConfig records in a fixed order; ToConfig turns them into the
    // Dto.FlowConfig sent to the engine.
    private sealed class FlowState
    {
        public Dto.Route? Route;
        public Dto.EffectConfig Gain = null!;
        public Dto.EffectConfig Equalizer = null!;
        public Dto.EffectConfig RangeCompression = null!;
        public Dto.EffectConfig NoiseReduction = null!;

        // Everything starts disabled; the engine's real state is merged in during
        // reconciliation on connect.
        public static FlowState CreateDefault() => new()
        {
            Route = null,
            Gain = new Dto.EffectConfig
            {
                EffectKey = GainKey,
                Disabled = true,
                Gain = new Dto.GainEffect { ChannelGains = ImmutableArray.Create(0.0, 0.0) }
            },
            Equalizer = new Dto.EffectConfig
            {
                EffectKey = EqualizerKey,
                Disabled = true,
                Equalizer = DefaultEqualizer()
            },
            RangeCompression = new Dto.EffectConfig
            {
                EffectKey = RangeCompressionKey,
                Disabled = true,
                RangeCompression = DefaultRangeCompression()
            },
            NoiseReduction = new Dto.EffectConfig
            {
                EffectKey = NoiseReductionKey,
                Disabled = true,
                NoiseReduction = new Dto.NoiseReductionEffect { Mode = Dto.NoiseReductionMode.RNN }
            }
        };

        public Dto.FlowConfig ToConfig() => new()
        {
            Route = Route,
            EffectChain = ImmutableArray.Create(Gain, Equalizer, RangeCompression, NoiseReduction)
        };
    }
}
