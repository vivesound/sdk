# ViveEngine Control API

This is the gRPC specification for the ViveEngine control interface.

It is the API your application uses to talk to ViveEngine: route audio between apps and devices, apply real-time effects, or add live captions. Communication happens over [gRPC](https://grpc.io/), which lets you call these methods as if they were regular local functions in your language.

## Contents

- [`vive_engine.proto`](vive_engine.proto)

  Protobuf specification of the `VsEngine` gRPC service. From this file, gRPC clients can be generated for many programming languages.

## Documentation

- [Full API reference](https://docs.vivesound.com/reference/api-specs/control-rpc/)
- [Step-by-step tutorial](https://docs.vivesound.com/guides/app-integration/dotnet-demo-tutorial/)

## Quick start

### If you use C#

Use the [`ViveSound.Sdk.Ctl`](../../net/ViveSound.Sdk.Ctl) library. It provides bindings on top of the generated gRPC client — a convenient C# wrapper for talking to the engine, so you don't need to work with the `.proto` directly.

### If you use Go

Use the [`vivesound.com/sdk/go/vsctl`](../../go/vsctl) library. It provides bindings on top of the generated gRPC client — a convenient Go wrapper for talking to the engine, so you don't need to work with the `.proto` directly.

### If you use another language

1. Go to the [gRPC documentation](https://grpc.io/docs/languages/) and find the generator for your language.
2. Run it on [`vive_engine.proto`](vive_engine.proto) to generate a client class for your language.
3. Add the generated code to your project and use that class to communicate with the engine.
