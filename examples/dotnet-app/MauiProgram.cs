using Microsoft.Extensions.Logging;
using ViveSound.Sdk.DemoApp.Services;

namespace ViveSound.Sdk.DemoApp;

public static class MauiProgram
{
	public static MauiApp CreateMauiApp()
	{
		var builder = MauiApp.CreateBuilder();
		builder
			.UseMauiApp<App>()
			.ConfigureFonts(fonts =>
			{
				fonts.AddFont("OpenSans-Regular.ttf", "OpenSansRegular");
				fonts.AddFont("OpenSans-Semibold.ttf", "OpenSansSemibold");
			});

		// Registers the engine client and EngineService. The SDK dependency is
		// confined to the service layer (see EngineServiceRegistration).
		builder.Services.AddEngineService();

#if DEBUG
		builder.Logging.AddDebug();
#endif

		return builder.Build();
	}
}
