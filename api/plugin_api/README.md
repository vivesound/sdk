# ViveEngine Plugin API

This is the C specification for the ViveEngine native plugin interface.

It is the API you use to write a native plugin: a shared library the engine loads to run your own audio processing inside its real-time pipeline. Integration happens through a plain C header, so no linking against the engine is required.

## Contents

- [`vive_plugin.h`](vive_plugin.h)

  C header defining the native plugin interface. Include it to implement the functions the engine calls, and to call back into the engine through the provided context.

## Documentation

- [Full API reference](https://docs.vivesound.com/reference/api-specs/native-plugin/)
- [Step-by-step tutorial](https://docs.vivesound.com/guides/plugin-development/native-plugin-tutorial/)

## Quick start

### If you use C or C++

1. Include [`vive_plugin.h`](vive_plugin.h) in your project. No other engine headers or libraries are needed.
2. Implement the functions the engine calls: create an instance, process audio, handle messages, etc.
3. Build your code as a shared library.
4. Use the [Control API](../control_api) to load the plugin and add it to the effect chain.

### If you use another ABI-compatible language

You can write a native plugin in any language that can produce a C-compatible shared library. We don't provide ready-made adapters yet, so you use your language's own tools to adapt the C API to your language.

For example, in Rust you can generate bindings from the header with [`bindgen`](https://github.com/rust-lang/rust-bindgen), implement the exported functions, and build the crate as a `cdylib`.
