using Microsoft.Maui.Controls;
using ViveSound.Sdk.DemoApp.Framework.UI;

namespace ViveSound.Sdk.DemoApp.ViewControls;

public partial class VolumeBoost : ContentView
{
    private bool _isLinked = false;
    private bool _suppressEvents;

    public event EventHandler<(double left, double right)> VolumeBoostChanged = (s, e) => { };

    public VolumeBoost()
    {
        InitializeComponent();
        UpdateLinkButtonIcon();
    }

    public bool IsLinked
    {
        get => _isLinked;
        set
        {
            _isLinked = value;
            UpdateLinkButtonIcon();
        }
    }

    // Applies engine state without raising events back to the service.
    public void Initialize(double left, double right)
    {
        _suppressEvents = true;
        try
        {
            LeftVolumeBoostSlider.Value = left;
            RightVolumeBoostSlider.Value = right;
        }
        finally
        {
            _suppressEvents = false;
        }
    }

    private void LinkButton_Clicked(object sender, EventArgs e)
    {
        IsLinked = !IsLinked;
    }

    private void UpdateLinkButtonIcon()
    {
        LinkButton.Text = _isLinked ? "🔒" : "🔓";
    }

    private void LeftVolumeSlider_ValueChanged(object sender, ValueChangedEventArgs e)
    {
        var value = e.NewValue;
        
        if (_isLinked)
        {
            RightVolumeBoostSlider.Value = value;
        }

        if (_suppressEvents)
            return;

        VolumeBoostChanged?.Invoke(this, (value, RightVolumeBoostSlider.Value));
    }

    private void RightVolumeSlider_ValueChanged(object sender, ValueChangedEventArgs e)
    {
        var value = e.NewValue;
        
        if (_isLinked)
        {
            LeftVolumeBoostSlider.Value = value;
        }

        if (_suppressEvents)
            return;

        VolumeBoostChanged?.Invoke(this, (LeftVolumeBoostSlider.Value, value));
    }
}
