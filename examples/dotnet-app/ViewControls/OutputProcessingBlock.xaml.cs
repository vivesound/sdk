using System.Diagnostics;
using ViveSound.Sdk.DemoApp.Framework;
using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp.ViewControls;

// Output-direction counterpart of InputProcessingBlock; see that class for how
// the block bridges child-control events to EngineService.
public partial class OutputProcessingBlock : ContentView
{
    private const ProcessingDirection Direction = ProcessingDirection.Output;

    private readonly EngineService _engine = ServiceHelper.GetRequiredService<EngineService>();

    // Guards this block's handlers while Initialize populates controls from
    // engine state, so applying that state does not echo back as a new change.
    private bool _initializing;

    public OutputProcessingBlock()
    {
        InitializeComponent();

        // Set group name for output processing
        NoiseReductionControl.GroupName = "OutputNoiseReduction";

        // Wire up the child controls' events
        ReduceLoudSoundControl.ReductionEnabledChanged += ReduceLoudSound_EnabledChanged;
        ReduceLoudSoundControl.ReductionLevelChanged += ReduceLoudSound_LevelChanged;
        VolumeBoostControl.VolumeBoostChanged += VolumeBoost_Changed;
        EqualizerControl.EqualizerEnabledChanged += Equalizer_EnabledChanged;
        EqualizerControl.EqualizerBandsChanged += Equalizer_BandsChanged;
        NoiseReductionControl.Toggled += NoiseReduction_Toggled;
        NoiseReductionControl.ModeChanged += NoiseReduction_ModeChanged;

        InitializeAsync();
    }

    // Populates the UI from the engine's current state once the service is ready.
    private async void InitializeAsync()
    {
        try
        {
            await _engine.Ready;

            var deviceNames = await _engine.GetDeviceNamesAsync(Direction);
            var settings = _engine.GetSettings(Direction);

            MainThread.BeginInvokeOnMainThread(() =>
            {
                _initializing = true;
                try
                {
                    OutputDevicePicker.ItemsSource = deviceNames.ToList();
                    if (settings.DeviceName != null)
                        OutputDevicePicker.SelectedItem = settings.DeviceName;

                    VolumeBoostControl.Initialize(settings.VolumeBoostLeft, settings.VolumeBoostRight);
                    ReduceLoudSoundControl.Initialize(
                        settings.ReduceLoudSoundEnabled, settings.ReduceLoudSoundLevel);
                    NoiseReductionControl.Initialize(
                        settings.NoiseReductionEnabled, settings.NoiseReductionMode);
                    EqualizerControl.Initialize(settings.EqualizerEnabled, settings.EqualizerBands);
                    ProcessingSwitch.IsToggled = settings.ProcessingEnabled;
                }
                finally
                {
                    _initializing = false;
                }
            });
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error initializing output controls: {ex.Message}");
        }
    }

    async void Picker_SelectedIndexChanged(object? sender, EventArgs e)
    {
        if (_initializing)
            return;

        if (OutputDevicePicker.SelectedItem is not string selectedValue || string.IsNullOrEmpty(selectedValue))
            return;

        try
        {
            await _engine.SetDeviceAsync(Direction, selectedValue);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting output device: {ex.Message}");
        }
    }

    async void OutputProcessing_Toggled(object? sender, ToggledEventArgs e)
    {
        if (_initializing)
            return;

        var isToggled = e.Value;

        try
        {
            await _engine.SetProcessingEnabledAsync(Direction, isToggled);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error toggling output processing: {ex.Message}");

            // Revert the switch on failure; suppress events so the revert isn't
            // sent back to the engine as another change.
            _initializing = true;
            ProcessingSwitch.IsToggled = !isToggled;
            _initializing = false;
        }
    }

    async void ReduceLoudSound_EnabledChanged(object? sender, bool isEnabled)
    {
        try
        {
            await _engine.SetReduceLoudSoundAsync(Direction, isEnabled, ReduceLoudSoundControl.ReductionLevel);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting output reduce loud sound: {ex.Message}");
        }
    }

    async void ReduceLoudSound_LevelChanged(object? sender, double level)
    {
        if (!ReduceLoudSoundControl.IsReductionEnabled)
            return;

        try
        {
            await _engine.SetReduceLoudSoundAsync(Direction, true, level);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting output reduce loud sound level: {ex.Message}");
        }
    }

    async void VolumeBoost_Changed(object? sender, (double left, double right) levels)
    {
        try
        {
            await _engine.SetVolumeBoostAsync(Direction, levels.left, levels.right);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting output volume boost: {ex.Message}");
        }
    }

    async void Equalizer_EnabledChanged(object? sender, bool isEnabled)
    {
        try
        {
            if (isEnabled)
                await _engine.SetEqualizerAsync(Direction, true, EqualizerControl.BandGains);
            else
                await _engine.SetEqualizerAsync(Direction, false);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error toggling output equalizer: {ex.Message}");
        }
    }

    async void Equalizer_BandsChanged(object? sender, double[] bandValues)
    {
        try
        {
            await _engine.SetEqualizerAsync(Direction, true, bandValues);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting output equalizer bands: {ex.Message}");
        }
    }

    async void NoiseReduction_Toggled(object? sender, ToggledEventArgs e)
    {
        try
        {
            await _engine.SetNoiseReductionAsync(Direction, e.Value, NoiseReductionControl.Mode);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error toggling output noise reduction: {ex.Message}");
        }
    }

    async void NoiseReduction_ModeChanged(object? sender, Services.NoiseReduction mode)
    {
        if (!NoiseReductionControl.IsSwitchEnabled())
            return;

        try
        {
            await _engine.SetNoiseReductionAsync(Direction, true, mode);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting output noise reduction mode: {ex.Message}");
        }
    }
}
