using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp;

public partial class App : Application
{
	private readonly EngineService _engine;

	// EngineService is injected by the DI container (registered via AddEngineService).
	public App(EngineService engine)
	{
		InitializeComponent();
		_engine = engine;
	}

	protected override Window CreateWindow(IActivationState? activationState)
	{
		var shell = new AppShell();
		var window = new Window(shell);

		window.Destroying += OnWindowDestroying;

		// Kick off the background connect loop. It keeps retrying on its own, so
		// there is nothing to await and no connection error to surface here; the
		// UI reflects the current state through the connection indicator.
		_engine.Start();

		return window;
	}

	private void OnWindowDestroying(object? sender, EventArgs e)
	{
		Task.Run(async () =>
		{
			try
			{
				await _engine.DisposeAsync();
			}
			catch (Exception ex)
			{
				Console.WriteLine($"Error during window cleanup: {ex.Message}");
			}
		});
	}
}
