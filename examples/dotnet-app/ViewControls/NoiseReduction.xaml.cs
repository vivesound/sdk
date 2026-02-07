using ViveSound.Sdk.DemoApp.Framework.UI;
using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp.ViewControls;

public partial class NoiseReduction : ContentView
{
    public event EventHandler<ToggledEventArgs> Toggled = (s, e) => { };
    public event EventHandler<Services.NoiseReduction> ModeChanged = (s, e) => { };

    private Services.NoiseReduction mode = Services.NoiseReduction.Moderate;
    private string groupName = "NoiseReductionMode";
    private bool suppressEvents;

    public Services.NoiseReduction Mode => mode;

    public string GroupName 
    { 
        get => groupName; 
        set 
        { 
            groupName = value;
            UpdateRadioButtonGroupNames();
        }
    }

    public NoiseReduction()
    {
        InitializeComponent();
        NoiseReductionSwitch.Type = SwitchType.Secondary;

        UpdateRadioButtonGroupNames();
        ModerateRadio.IsChecked = true;

        // TODO: Think how to do this without delay
        Dispatcher.DispatchDelayed(TimeSpan.FromMilliseconds(100), () => {
            ModeStack.IsEnabled = NoiseReductionSwitch.IsToggled;
        });
    }

    // Applies engine state without raising events back to the service.
    public void Initialize(bool enabled, Services.NoiseReduction mode)
    {
        suppressEvents = true;
        try
        {
            this.mode = mode;
            if (mode == Services.NoiseReduction.Moderate)
                ModerateRadio.IsChecked = true;
            else
                AdvancedRadio.IsChecked = true;

            NoiseReductionSwitch.IsToggled = enabled;
            ModeStack.IsEnabled = enabled;
        }
        finally
        {
            suppressEvents = false;
        }
    }

    private void UpdateRadioButtonGroupNames()
    {
        if (ModerateRadio != null && AdvancedRadio != null)
        {
            ModerateRadio.GroupName = groupName;
            AdvancedRadio.GroupName = groupName;
        }
    }

    public bool IsSwitchEnabled()
    {
        return NoiseReductionSwitch.IsToggled;
    }

    void NoiseReduction_Toggled(object sender, ToggledEventArgs e)
    {
        ModeStack.IsEnabled = e.Value;

        if (suppressEvents)
            return;

        Toggled?.Invoke(this, e);
    }

    void ModeRadio_CheckedChanged(object sender, CheckedChangedEventArgs e)
    {
        if (!e.Value)
            return;

        var radioButton = sender as RadioButton;

        if (radioButton == ModerateRadio)
            mode = Services.NoiseReduction.Moderate;
        else if (radioButton == AdvancedRadio)
            mode = Services.NoiseReduction.Advanced;

        if (suppressEvents)
            return;

        ModeChanged?.Invoke(this, mode);
    }
}
