using Microsoft.Maui;
using Microsoft.Maui.Controls;
using ViveSound.Sdk.DemoApp.Framework.UI;

namespace ViveSound.Sdk.DemoApp.Components;
    
public partial class LabeledSwitcher : ContentView
{
    public static readonly BindableProperty TitleProperty = BindableProperty.Create(
        propertyName: nameof(Title),
        returnType: typeof(string),
        declaringType: typeof(LabeledSwitcher),
        defaultValue: null,
        propertyChanged: TitlePropertyChanged);

    public static readonly BindableProperty TypeProperty = BindableProperty.Create(
        propertyName: nameof(Type),
        returnType: typeof(SwitchType),
        declaringType: typeof(LabeledSwitcher),
        defaultValue: SwitchType.Main,
        propertyChanged: TypePropertyChanged);

    public static readonly BindableProperty IsToggledProperty = BindableProperty.Create(nameof(IsToggled), typeof(bool), typeof(LabeledSwitcher), false, propertyChanged: (bindable, oldValue, newValue) =>
    {
        var control = (LabeledSwitcher)bindable;
        control.Switcher.IsToggled = (bool)newValue;
        control.Toggled?.Invoke(bindable, new ToggledEventArgs((bool)newValue));
        ((IView)bindable)?.Handler?.UpdateValue(nameof(Switch.IsToggled));

    }, defaultBindingMode: BindingMode.TwoWay);

    public string Title
    {
        get { return (string)GetValue(TitleProperty); }
        set { SetValue(TitleProperty, value); }
    }

    public SwitchType Type
    {
        get { return (SwitchType)GetValue(TypeProperty); }
        set { SetValue(TypeProperty, value); }
    }

    public bool IsToggled
    {
        get { return (bool)GetValue(IsToggledProperty); }
        set { SetValue(IsToggledProperty, value); }
    }

    // Ensure non-nullable event has a value to avoid CS8618
    public event EventHandler<ToggledEventArgs> Toggled = delegate { };

    public LabeledSwitcher()
    {
        InitializeComponent();
        Switcher.Toggled += (s, e) => {
            IsToggled = e.Value;
            Toggled?.Invoke(s, e);
        };
    }

    private static void TitlePropertyChanged(BindableObject bindable, object oldValue, object newValue)
    {
        var control = (LabeledSwitcher)bindable;
        control.TitleLabel.Text = (string)newValue;
    }

    private static void TypePropertyChanged(BindableObject bindable, object oldValue, object newValue)
    {
        var control = (LabeledSwitcher)bindable;
        
        if ((SwitchType)newValue == SwitchType.Secondary)
        {
            control.Switcher.Scale = 0.8;
            control.TitleLabel.FontSize = 20;
        }
    }
}
