# ViveEngine .NET Demo Application

A cross-platform .NET MAUI application demonstrating system-wide real-time audio processing with [ViveEngine](https://docs.vivesound.com/). The engine processes system audio input and output, applying effects to audio streams from running applications.

The demo is built on top of the [`ViveSound.Sdk.Ctl`](../../net/ViveSound.Sdk.Ctl) client library.

<img height="500" alt="Screenshot" src="./Resources/Images/dotnet_example.png" />

## Features

- **Audio device management**: Select input/output devices from dropdown menus
- **Processing control**: Toggle audio processing on/off with master switch
- **Connection status**: Indicator shows whether the app is connected to the engine, and the app reconnects automatically when the engine becomes available
- **Real-time audio effects**:
  - Noise reduction
  - 8-band equalizer
  - Volume boost
  - Range compressor
- **Cross-platform support** (macOS, Windows)
- **Real-time updates**: Changes apply immediately to system audio

## Prerequisites

- ViveEngine installed on system
- .NET 10.0 SDK or newer
- .NET MAUI workload
- **Windows**: Windows 10/11 (version 1809 or newer)
- **macOS**: macOS 15.6 (Sequoia) or newer, Xcode 26 or newer

## How to build

### Install .NET

On **macOS**, install [Xcode 26 or newer](https://developer.apple.com/xcode/) and select it as the active toolchain:

```bash
sudo xcode-select -s /Applications/Xcode.app
```

Install the [.NET 10.0 SDK](https://dotnet.microsoft.com/en-us/download/dotnet/).

Additionally, install [.NET MAUI workload](https://learn.microsoft.com/dotnet/maui/get-started/installation):

```bash
dotnet workload install maui
```

### Install ViveEngine

Download and install ViveEngine, following our [Setting up guide](https://docs.vivesound.com/setting-up/).

### Download ViveSound SDK

Then download the ViveSound SDK (this repo):

```bash
git clone git@github.com:vivesound/sdk.git
```

### Build and run demo

Build demo app:

```bash
cd ./sdk/examples/dotnet-app
dotnet restore
dotnet build
```

Run:

```bash
# Windows  
dotnet run --framework net10.0-windows10.0.19041.0

# macOS
dotnet run --framework net10.0-maccatalyst
```

## How to use

1. **Start the app** using commands provided above
2. **Enable processing**: Toggle the master switch to start processing all system audio
3. **Select audio devices**: Choose input/output devices from the dropdown menus
4. **Open any audio application** (YouTube, Spotify, games, video calls, etc.)
5. **Apply effects in real-time**:
   - Switch input/output devices while the application is running
   - Adjust volume with boost and compression controls
   - Tune noise reduction, equalizer, and other effects
6. **Observe effects**: All effects apply immediately to system audio

The application processes audio from all running applications simultaneously, including music, videos, games, and calls, while different effect combinations are applied.

## Project structure

| Path | Description |
|------|-------------|
| `MauiProgram.cs` | Application bootstrap: builds the MAUI app, registers fonts, and configures logging. |
| `App.xaml(.cs)` | Application root object; defines global resources and creates the main window. |
| `AppShell.xaml(.cs)` | Shell that hosts the application's visual tree and navigation. |
| `MainPage.xaml(.cs)` | Main page that lays out the device selectors, processing switch, and effect controls. |
| `Services/` | Client built on the [`ViveSound.Sdk.Ctl`](../../net/ViveSound.Sdk.Ctl) library that opens a session with ViveEngine and sends processing and device commands. |
| `ViewControls/` | UI controls for individual audio effects (noise reduction, equalizer, volume boost, compressor). |
| `Components/` | Small reusable UI widgets (labeled switch, divider) shared across pages. |
| `Framework/` | UI helper types used by the controls, such as switch state enums. |
| `Platforms/` | Platform-specific startup code and configuration for macOS and Windows. |
| `Resources/` | Application assets: fonts, images, icons, and XAML styles. |