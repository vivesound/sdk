using System.Diagnostics;
using ViveSound.Sdk.DemoApp.Framework;
using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp.ViewControls;

// Binds one processing direction to EngineService. Child effect controls raise
// plain events (primitives and app enums); this block translates them into
// EngineService calls. OutputProcessingBlock is the mirror image, differing only
// in Direction.
public partial class InputProcessingBlock : ContentView
{
    private const ProcessingDirection Direction = ProcessingDirection.Input;

    private readonly EngineService _engine = ServiceHelper.GetRequiredService<EngineService>();

    // Guards this block's handlers while Initialize populates controls from
    // engine state, so applying that state does not echo back as a new change.
    private bool _initializing;

    public InputProcessingBlock()
    {
        InitializeComponent();

        // Set group name for input processing
        NoiseReductionControl.GroupName = "InputNoiseReduction";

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
                    InputDevicePicker.ItemsSource = deviceNames.ToList();
                    if (settings.DeviceName != null)
                        InputDevicePicker.SelectedItem = settings.DeviceName;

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
            Debug.WriteLine($"Error initializing input controls: {ex.Message}");
        }
    }

    async void Picker_SelectedIndexChanged(object? sender, EventArgs e)
    {
        if (_initializing)
            return;

        if (InputDevicePicker.SelectedItem is not string selectedValue || string.IsNullOrEmpty(selectedValue))
            return;

        try
        {
            await _engine.SetDeviceAsync(Direction, selectedValue);
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Error setting input device: {ex.Message}");
        }
    }

    async void InputProcessing_Toggled(object? sender, ToggledEventArgs e)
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
            Debug.WriteLine($"Error toggling input processing: {ex.Message}");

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
            Debug.WriteLine($"Error setting input reduce loud sound: {ex.Message}");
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
            Debug.WriteLine($"Error setting input reduce loud sound level: {ex.Message}");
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
            Debug.WriteLine($"Error setting input volume boost: {ex.Message}");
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
            Debug.WriteLine($"Error toggling input equalizer: {ex.Message}");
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
            Debug.WriteLine($"Error setting input equalizer bands: {ex.Message}");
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
            Debug.WriteLine($"Error toggling input noise reduction: {ex.Message}");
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
            Debug.WriteLine($"Error setting input noise reduction mode: {ex.Message}");
        }
    }
}
