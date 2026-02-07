using System;
using ViveSound.Sdk.DemoApp.Framework.UI;
using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp.ViewControls;

public partial class Equalizer : ContentView
{
    public event EventHandler<bool> EqualizerEnabledChanged = (s, e) => { };
    public event EventHandler<double[]> EqualizerBandsChanged = (s, e) => { };

    private Slider[] _bandSliders = Array.Empty<Slider>();
    private bool _suppressEvents;

    public Equalizer()
    {
        InitializeComponent();

        EqualizerSwitch.Type = SwitchType.Secondary;

        CreateSliders();
        UpdateSlidersEnabled();
    }
    
    public bool IsSwitchEnabled()
    {
        return EqualizerSwitch.IsToggled;
    }

    // Current band gains, from low to high frequency.
    public double[] BandGains => _bandSliders.Select(s => s.Value).ToArray();

    // Applies engine state without raising events back to the service.
    public void Initialize(bool enabled, double[] bandGains)
    {
        _suppressEvents = true;
        try
        {
            for (int i = 0; i < _bandSliders.Length && i < bandGains.Length; i++)
            {
                _bandSliders[i].Value = bandGains[i];
            }

            EqualizerSwitch.IsToggled = enabled;
            UpdateSlidersEnabled();
        }
        finally
        {
            _suppressEvents = false;
        }
    }

    private void CreateSliders()
    {
        _bandSliders = new Slider[EngineService.StandardEqualizerBands.Length];
        
        for (int i = 0; i < EngineService.StandardEqualizerBands.Length; i++)
        {
            var outerGrid = new Grid
            {
                WidthRequest = 30,
                RowSpacing = 4
            };
            
            outerGrid.RowDefinitions.Add(new RowDefinition { Height = new GridLength(200) });
            outerGrid.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
            
            var sliderGrid = new Grid
            {
                HeightRequest = 200,
                WidthRequest = 30
            };
            
            var slider = new Slider
            {
                Minimum = -10,
                Maximum = 10,
                Value = 0,
                Rotation = -90,
                WidthRequest = 200,
                HeightRequest = 30,
                HorizontalOptions = LayoutOptions.Center,
                VerticalOptions = LayoutOptions.Center
            };
            
            slider.ValueChanged += BandSlider_ValueChanged;
            
            var label = new Label
            {
                Text = EngineService.StandardEqualizerBands[i].Label,
                HorizontalOptions = LayoutOptions.Center,
                FontSize = 12
            };
            
            sliderGrid.Children.Add(slider);
            
            Grid.SetRow(sliderGrid, 0);
            Grid.SetRow(label, 1);
            
            outerGrid.Children.Add(sliderGrid);
            outerGrid.Children.Add(label);
            
            SlidersContainer.Children.Add(outerGrid);
            
            _bandSliders[i] = slider;
        }
    }

    private void Equalizer_Toggled(object sender, ToggledEventArgs e)
    {
        UpdateSlidersEnabled();

        if (_suppressEvents)
            return;

        EqualizerEnabledChanged?.Invoke(this, e.Value);
    }

    private void UpdateSlidersEnabled()
    {
        var isEnabled = EqualizerSwitch.IsToggled;
        foreach (var slider in _bandSliders)
        {
            slider.IsEnabled = isEnabled;
        }
    }

    private void BandSlider_ValueChanged(object? sender, ValueChangedEventArgs e)
    {
        if (_suppressEvents)
            return;

        if (EqualizerSwitch.IsToggled)
        {
            EqualizerBandsChanged?.Invoke(this, BandGains);
        }
    }

    private void ResetButton_Clicked(object sender, EventArgs e)
    {
        foreach (var slider in _bandSliders)
        {
            slider.Value = 0;
        }
    }
}
