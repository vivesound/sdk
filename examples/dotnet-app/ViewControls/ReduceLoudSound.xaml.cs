using ViveSound.Sdk.DemoApp.Framework.UI;

namespace ViveSound.Sdk.DemoApp.ViewControls;

public partial class ReduceLoudSound : ContentView
{
    private bool _suppressEvents;

    public ReduceLoudSound()
    {
        InitializeComponent();

        ReduceLoudSoundSwitch.Type = SwitchType.Secondary;

        ReductionSlider.IsEnabled = ReduceLoudSoundSwitch.IsToggled;
    }

    public double ReductionLevel 
    {
        get => ReductionSlider.Value;
        set => ReductionSlider.Value = value;
    }

    public bool IsReductionEnabled
    {
        get => ReduceLoudSoundSwitch.IsToggled;
        set => ReduceLoudSoundSwitch.IsToggled = value;
    }

    public event EventHandler<bool> ReductionEnabledChanged = (s, e) => { };
    public event EventHandler<double> ReductionLevelChanged = (s, e) => { };

    public bool IsSwitchEnabled()
    {
        return ReduceLoudSoundSwitch.IsToggled;
    }

    // Applies engine state without raising events back to the service.
    public void Initialize(bool enabled, double level)
    {
        _suppressEvents = true;
        try
        {
            ReductionSlider.Value = level;
            ReduceLoudSoundSwitch.IsToggled = enabled;
            ReductionSlider.IsEnabled = enabled;
        }
        finally
        {
            _suppressEvents = false;
        }
    }

    private void ReduceLoudSoundSwitch_Toggled(object sender, ToggledEventArgs e)
    {
        ReductionSlider.IsEnabled = e.Value;

        if (_suppressEvents)
            return;

        ReductionEnabledChanged?.Invoke(this, e.Value);
    }

    private void ReductionSlider_ValueChanged(object sender, ValueChangedEventArgs e)
    {
        if (_suppressEvents)
            return;

        if (ReduceLoudSoundSwitch.IsToggled)
        {
            ReductionLevelChanged?.Invoke(this, e.NewValue);
        }
    }
}
