using Microsoft.Maui.Controls;
using Microsoft.Maui.Controls.Shapes;
using Microsoft.Maui.Graphics;
using ViveSound.Sdk.DemoApp.Framework;
using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp.Components;

// A small status widget (colored dot + text) that reflects the engine
// connection. It cares about only two cases: connected, or anything else
// ("waiting for connection"). It updates automatically whenever EngineService
// reports a new state.
public partial class ConnectionIndicator : ContentView
{
    private static readonly Color ConnectedColor = Color.FromArgb("#2ECC71");
    private static readonly Color WaitingColor = Color.FromArgb("#F7B548");

    private readonly EngineService _engine = ServiceHelper.GetRequiredService<EngineService>();

    public ConnectionIndicator()
    {
        InitializeComponent();

        Loaded += OnLoaded;
        Unloaded += OnUnloaded;
    }

    private void OnLoaded(object? sender, EventArgs e)
    {
        _engine.StateChanged += OnStateChanged;

        // Show the current state right away; StateChanged only covers transitions
        // that happen after we subscribe.
        Render(_engine.State);
    }

    private void OnUnloaded(object? sender, EventArgs e)
    {
        _engine.StateChanged -= OnStateChanged;
    }

    private void OnStateChanged(ConnectionState state)
    {
        // StateChanged may fire on a background thread; touch the UI on the main
        // thread only.
        MainThread.BeginInvokeOnMainThread(() => Render(state));
    }

    private void Render(ConnectionState state)
    {
        var connected = state == ConnectionState.Connected;

        StatusDot.Fill = new SolidColorBrush(connected ? ConnectedColor : WaitingColor);
        StatusLabel.Text = connected ? "Connected" : "Waiting for connection\u2026";
    }
}
