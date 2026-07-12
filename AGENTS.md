AI agent instructions
=====================

About project
-------------

ViveSound SDK provides open-source client-side components for building apps and plugins for ViveEngine:

- **API specifications** - gRPC control interface and C plugin API for ViveEngine
- **Client libraries** - .NET and Go libraries for the control interface
- **Tooling** - CLI tools for interacting with the engine
- **Examples** - Sample projects demonstrating engine usage

The SDK consists of three independently versioned modules: API specs, .NET components, and Go components.

This repository is self-contained and does not depend on other ViveSound repositories.

Repository structure
--------------------

- `api/` - API specifications
  - `control_api/` - gRPC spec for ViveEngine control interface
  - `plugin_api/` - C header for native plugin development
- `go/` - Go components
  - `vsctl/` - Go client library for ViveEngine control interface
  - `vsapi/` - Go client API definitions (DTOs)
  - `cmd/vive-ctl/` - CLI tool for ViveEngine control interface
- `net/` - .NET components
  - `ViveSound.Sdk.Ctl/` - C# client library for ViveEngine control interface
- `examples/` - Example applications
  - `dotnet-app/` - .NET MAUI demo application

Golang code
-----------

### Golang code style

- Don't write comments and tests unless asked explicitly

- DO NOT WRITE TESTS UNLESS ASKED!

- File header:

  ```go
  // Copyright (c) ViveSound, LLC.
  // All rights reserved.

  package <name>

  import (
      <stdlib>

      <third-party>

      <local>
  )
  ```

- Prefer early return over deep nesting

### DTO enums in go/vsctl

Every DTO enum in the `go/vsctl` package must:

1. Have a `stringer` generation directive configured in `tools.go`.
2. Define a `MarshalJSON` method (following the pattern in `event_defs.go`).
3. Have the generated `stringer` output file committed to the repository.

For an example, refer to `event_defs.go`.

### Command layout in vive-ctl

Production code for a command and all its subcommands lives in a single file
named after the command, e.g. `cmd_event.go` for the `event` command and its
`event receive` subcommand.

Commands in `root.go` must be registered in the same order as the
corresponding `\defgroup` sections appear in
`api/control_api/vive_engine.proto`.

### Test file layout in vive-ctl

Each test suite must have its own file named after the command and subcommand
it covers, e.g. `cmd_event_receive_test.go` for `EventReceiveSuite`.
The suite name follows the same pattern: `<Command><Subcommand>Suite`.

Do not place multiple test suites in a single file.

### Test string assertions in vive-ctl

CLI tests must assert exact verbatim output using raw string literals with
`dedent`, following the pattern from `cmd_caption_configure_test.go`:

```go
s.Equal(
    dedent.Dedent(`
        line one
        line two
    `)[1:],
    s.buf.String())
```

The `[1:]` trims the leading newline added by the backtick-newline opening.
Import `"github.com/lithammer/dedent"` for this.

Use this pattern for all CLI output assertions — both multiline and single-line.
Do not use `json.Unmarshal` comparisons or `Contains` checks in place of exact
output assertions.

Error cases must also assert the exact verbatim error message with the `ERRO`
prefix, e.g.:

```go
s.Equal(
    dedent.Dedent(`
        ERRO --key is required
    `)[1:],
    s.buf.String())
```

Do not write tests that only check the exit code without asserting output.

### go-logging usage in vive-ctl

Use [go-logging](https://github.com/op/go-logging) for logs.

Define logger variable in every file like this:

```
var xxxLog = logging.MustGetLogger("xxx")
```

where `xxx` is the file name (e.g., in `root.go` use `rootLog`).

### Cobra usage in vive-ctl

CLI tools use [Cobra](https://github.com/spf13/cobra) library.

Naming and layout:

```go
package commands

import (
    "github.com/spf13/cobra"
)

var fooCmd = &cobra.Command{
    Use:     "foo",
    Aliases: []string{"f"},
    Short:   "Foo management",
    Args:    cobra.NoArgs,
}

var fooDoCmd = &cobra.Command{
    Use:     "do",
    Aliases: []string{"d"},
    Short:   "Do foo",
    PreRunE: preRunFooDo,
    RunE:    runFooDo,
    Args:    cobra.NoArgs,
}

var fooDoFlags struct {
    name string
}

func init() {
    rootCmd.AddCommand(fooCmd)
    fooCmd.AddCommand(fooDoCmd)

    fooDoCmd.Flags().StringVarP(&fooDoFlags.name,
        "name", "n", "", "Name")
}

func preRunFooDo(cmd *cobra.Command, args []string) error {
    // Validation logic
    if fooDoFlags.name == "" {
        return fmt.Errorf("name is required")
    }
    return nil
}

func runFooDo(cmd *cobra.Command, args []string) error {
    // ...
    return nil
}
```

C# code
-------

### C# code style

- File header:

  ```csharp
  // Copyright (c) ViveSound, LLC.
  // All rights reserved.

  using <directives>

  namespace <name>;
  ```

- Use file-scoped namespaces.

- Implicit usings are disabled; list every `using` directive explicitly.

- Nullable reference types are enabled; annotate nullability explicitly.

- Group related members with `#region` blocks, only in very long classes.

### C# tests code style

- In C#, name test methods without the `Async` suffix, e.g. `ConnectServerError` not `ConnectAsyncServerError`.

- In C# test assertions, do not add custom messages. Let the default assertion failure output speak for itself.

- Comment above each test is a very short story describing the test scenario and expected outcome.
  Use brief imperative sentences. Describe the action first, then the expectation.

  Example for C#:

  ```csharp
  GOOD:

  // Server returns error. ConnectAsync wraps it into ViveEngineException.
  [Test]
  public async Task ConnectServerError() { ... }
  ```

  Not:

  ```csharp
  BAD:

  // ConnectAsync wraps RpcException into ViveEngineException when server returns error.
  [Test]
  public async Task ConnectAsyncServerError() { ... }
  ```

### DTOs in ViveSound.Sdk.Ctl

- All DTOs are sealed non-positional immutable records

- If a record property is collection, it should have type ImmutableXxx and the record should override Equals and GetHasCode to preserve value semantics 

- All records with overridden equality should be covered in DtoEqualityTests

### RPC tests in ViveSound.Sdk.Ctl

- When you add or update RPC methods in AsyncEngineClient, you should also update every table in AsyncClientRequestsUnaryTests or AsyncClientRequestsStreamingTests (depending on RPC type)

Markdown files
--------------

- In Markdown files, avoid hard breaks and manual line wrapping. Write each paragraph as a single long line and let the renderer wrap it.

README files
------------

- When components are added, removed, or renamed, update README.md in all affected parent directories yup to the project root. Also update AGENTS.md in project root.

Commit and PR messages
----------------------

The same rules apply to both commit subjects and pull request titles.

- Compose a one-line subject under 70 characters. Use imperative mood. Summarize the overall change. No trailing period.

- Subject should have form: `<component>: <Description>`.

- Identify `<component>` using the first element of the relevant path, e.g.: `api`, `net`, `go`, `examples`.

- Summarize the dominant logical change only. Do not enumerate multiple small changes.

- Do not include a message body.

- Example:

    ```
    go: Add command 'vive-ctl foo'
    ```
