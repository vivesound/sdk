# Contributing

Thank you for your interest in improving the ViveSound SDK.

## Frameworks and tools

The SDK is built with the following external libraries and tools:

- **Build**
    - [pixi](https://pixi.sh/) — manages the pinned toolchain.
    - [Task](https://taskfile.dev/) — drives the builds.
- **Go**
    - [gRPC](https://grpc.io/) and [Protocol Buffers](https://protobuf.dev/) — control interface.
    - [Cobra](https://github.com/spf13/cobra) — CLI commands.
    - [go-logging](https://github.com/op/go-logging) — logging.
    - [testify](https://github.com/stretchr/testify) and [gotestsum](https://github.com/gotestyourself/gotestsum) — tests.
    - [mockery](https://github.com/vektra/mockery) — mocks.
    - [golangci-lint](https://golangci-lint.run/) — linting.
- **C#**
    - [Grpc.Net.Client](https://github.com/grpc/grpc-dotnet) and [Google.Protobuf](https://protobuf.dev/) — control interface.
    - [NUnit](https://nunit.org/) — tests.
    - [FakeItEasy](https://fakeiteasy.github.io/) — mocks.

## Development environment

### pixi

The SDK uses [pixi](https://pixi.sh/) to manage the toolchain (Go, .NET, protobuf, and other build tools). pixi installs pinned versions of these tools into a local environment, so you do not need to install them globally.

Install pixi by following the [official instructions](https://pixi.sh/latest/#installation), for example with Homebrew:

    brew install pixi

Install the `dev` environment:

    pixi install -e dev

Set up the environment:

    pixi run -e dev setup

Run a command inside the `dev` environment:

    pixi run -e dev <command>

See the next section for common Task commands.

### task

Builds are driven by [Task](https://taskfile.dev/), a task runner configured through the `Taskfile.yml` files in the repository.

There is no need to install Task separately, as it is provided by the pixi environment. Run tasks through pixi so they use the correct toolchain:

    pixi run -e dev task <target>

### Common commands

| Target                 | Command                              |
|------------------------|--------------------------------------|
| Everything             | `pixi run -e dev task`               |
| Go (vsctl, vive-ctl)   | `pixi run -e dev task go`            |
| .NET (Sdk.Ctl)         | `pixi run -e dev task net`           |
| Examples (dotnet-app)  | `pixi run -e dev task examples`      |
| Format code            | `pixi run -e dev task fmt`           |
| Clean build artifacts  | `pixi run -e dev task clean`         |
| Clean everything local | `pixi run -e dev task clobber`       |

Each target builds, lints, and tests the corresponding component. To see the more granular tasks for building or testing individual components, list all available tasks:

    pixi run -e dev task --list-all

## License

By submitting a pull request to this repository, you agree to license your contribution under the [Apache License 2.0](LICENSE).
