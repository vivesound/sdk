# ViveSound SDK

[![CI](https://github.com/vivesound/sdk/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/vivesound/sdk/actions/workflows/build.yml?query=branch%3Amain)

This is the SDK for building apps and plugins for [ViveEngine](https://docs.vivesound.com/).

ViveEngine is an audio orchestration engine for desktop that sits between audio apps and the OS to intercept, process, and reroute audio streams.

This SDK provides open-source client-side components for application integration, custom audio processing plugins, and developer tooling.

## SDK components

### API specifications

<table>
  <tr>
    <td>Version</td>
    <td>
      <!-- VERSION: api/VERSION.json --> 1.1.92
    </td>
  </tr>
</table>

- [**`vive_engine.proto`**](api/control_api/vive_engine.proto) • [API docs](https://docs.vivesound.com/reference/api-specs/control-rpc/)

  gRPC spec for ViveEngine control interface.

- [**`vive_plugin.h`**](api/plugin_api/vive_plugin.h) • [API docs](https://docs.vivesound.com/reference/api-specs/native-plugin/)

  C header for native plugin development.

### .NET components

<table>
  <tr>
    <td>Version</td>
    <td>
      <!-- VERSION: net/VERSION.json --> 1.2.0
    </td>
  </tr>
</table>

- [**`ViveSound.Sdk.Ctl`**](net/ViveSound.Sdk.Ctl) • [API docs](https://docs.vivesound.com/reference/dev-libraries/dotnet-client-library/)

  C# client library for ViveEngine control interface.

### Go components

<table>
  <tr>
    <td>Version</td>
    <td>
      <!-- VERSION: go/VERSION.json --> 1.2.0
    </td>
  </tr>
</table>

- [**`vivesound.com/sdk/go/vsctl`**](go/vsctl) • [API docs](https://docs.vivesound.com/reference/dev-libraries/go-client-library/)

  Go client library for ViveEngine control interface.

- [**`vivesound.com/sdk/go/vsapi`**](go/vsapi) • [API docs](https://docs.vivesound.com/reference/dev-libraries/go-client-definitions/)

  API definitions for ViveEngine control interface, used by `vsctl`.

- [**`vive-ctl`**](go/cmd/vive-ctl) • [CLI docs](https://docs.vivesound.com/reference/cli-tools/client-tool/)

  Utility for controlling ViveEngine from terminal and scripts.

### Sample projects

- [**`dotnet-app`**](examples/dotnet-app) • [Sample docs](https://docs.vivesound.com/examples/dotnet-app/)

  Cross-platform .NET MAUI application demonstrating real-time audio processing with ViveEngine.

## Quick start

1. **Install the engine**

   Download and install ViveEngine, then download the SDK. See the [Setting up](https://docs.vivesound.com/setting-up/) guide.

2. **Control the engine from the command line**

   Use `vive-ctl` to send commands to the engine from a terminal or scripts. See the [vive-ctl tutorial](https://docs.vivesound.com/guides/command-line/vive-ctl-tutorial/).

3. **Interact with the engine from an application**

   Use a client library (`ViveSound.Sdk.Ctl` for .NET or `vsctl` for Go) or the gRPC API to control the engine from your own code. See the [control API reference](https://docs.vivesound.com/reference/api-specs/control-rpc/) and the [C# demo app tutorial](https://docs.vivesound.com/guides/app-integration/dotnet-demo-tutorial/).

4. **Extend the engine with plugins**

   Use the plugin API (`vive_plugin.h`) to add custom processing to the engine. See the [native plugin tutorial](https://docs.vivesound.com/guides/plugin-development/native-plugin-tutorial/).

## Release model

ViveEngine is versioned and released separately from the SDK.

The SDK consists of three independently versioned modules:

* API specs
* .NET components
* Go components

Each module has its own release cycle and Git tags. Modules are usually released individually within a short time frame.

Bith engine and SDK use [Semantic Versioning](https://semver.org/) with 3 components: `major.minor.patch`.

* Major is increased for a new generation that is not compatible with the previous one.
* Minor is increased when new features are added.
* Patch is increased for bug fixes that do not affect compatibility.

## Compatibility policy

To check compatibility, compare the major and minor versions:

    SDK module 1.3.x  ->  ViveEngine 1.3.x or newer

For example, SDK module 1.3.2 is compatible with engine 1.3.0, 1.3.5, 1.4.x, and newer versions within the same major version. Patch versions are independent. They do not affect engine compatibility.

When the minor version changes, there are two update paths:

**Engine update:**

* Existing user code continues to work.
* Existing SDK versions continue to work.
* New API features are not available until the corresponding SDK module is updated.

**SDK update:**

* Existing user code continues to work.
* The minimum required engine version increases.
* New API features become available.

## Git tags

SDK modules are versioned independently, so each module uses its own Git tag prefix. Instead of a single `v1.0.0` tag for the whole SDK, releases are tagged per module.

| Module             | Tag format   |
|--------------------|--------------|
| API specifications | `api/v1.0.0` |
| Go components      | `go/v1.0.0`  |
| .NET components    | `net/v1.0.0` |

## Changelog

ViveEngine changelog can be found on [Release Notes](https://docs.vivesound.com/resources/release-notes/) page.

Releases of individual SDK modules are documented in [CHANGELOG.md](CHANGELOG.md).

## Contributing

Issues and pull requests in this repository are for the ViveSound SDK specifically — client-side code that sits on top of ViveEngine.

You are welcome to open issues and pull requests to improve the SDK. To get dedicated support, please refer to the [Contact us](https://docs.vivesound.com/support/contact-us/) page in the documentation instead of opening an issue here.

By submitting a pull request to this repository, you agree to license your contribution under the [Apache License 2.0](LICENSE).

## License

ViveEngine is proprietary software distributed under a commercial license. See [Licensing options](https://docs.vivesound.com/guides/licensing/licensing-options/) for details.

This SDK acts as a client to ViveEngine and is open source, licensed under the [Apache License 2.0](LICENSE).
