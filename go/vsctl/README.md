# vsctl

`vsctl` is a Go client library for ViveEngine.

It provides bindings on top of the generated gRPC client — a convenient Go wrapper for talking to the engine, so you don't need to work with gRPC directly.

Features added on top of gRPC:

- engine discovery and session management: keepalive and connection-loss detection;
- exposes each RPC as a method with convenient DTO structs;
- surfaces streaming RPCs as Go channels;
- reports failures as sentinel error values matched with `errors.Is`.

## Requirements

- ViveEngine installed on the system ([instructions](https://docs.vivesound.com/setting-up/))
- Go 1.23.7 or newer ([instructions](https://go.dev/doc/install))

## Documentation

- [Go client library (vsctl)](https://docs.vivesound.com/reference/dev-libraries/go-client-library/)
- [Go client API definitions (vsapi)](https://docs.vivesound.com/reference/dev-libraries/go-client-definitions/)
- [Go client error codes](https://docs.vivesound.com/reference/dev-libraries/go-client-errors/)

## Quick start

### Install the library

Add the library to your module:

```
go get vivesound.com/sdk/go/vsctl
```

### Connect to the engine

Connect to the default engine, query the run mode, and close the connection:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"vivesound.com/sdk/go/vsctl"
)

func main() {
	ctx := context.Background()

	client, err := vsctl.ConnectEngine(ctx, vsctl.EngineConfig{})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	mode, err := client.GetRunMode(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("input: %v, output: %v\n",
		mode.InputProcessing.Enabled, mode.OutputProcessing.Enabled)
}
```

Leave `Address` empty in `EngineConfig` to auto-detect the default engine, or set it explicitly (for example, `127.0.0.1:52731`).

The remaining examples are code snippets that operate on a connected `client`.

### Connect with a custom config

Set an explicit address, fail fast if the engine is not reachable, and use a
shorter request timeout:

```go
client, err := vsctl.ConnectEngine(ctx, vsctl.EngineConfig{
	Address:        "127.0.0.1:52731",
	ConnectMode:    vsctl.ConnectFailFast,
	RequestTimeout: 10 * time.Second,
})
```

### Check the engine status

Look up the default engine and print its edition, version, and address:

```go
meta, err := vsctl.DefaultEngine()
if err != nil {
	log.Fatal(err)
}

fmt.Printf("edition: %s, version: %s, address: %s\n",
	meta.Edition, meta.Version, meta.RpcAddress)
```

### Show the run mode

Query the current input and output processing state:

```go
mode, err := client.GetRunMode(ctx)
if err != nil {
	log.Fatal(err)
}

fmt.Printf("input: %v, output: %v\n",
	mode.InputProcessing.Enabled, mode.OutputProcessing.Enabled)
```

### Enable output processing

Turn on output processing and leave input processing unchanged:

```go
mode, err := client.SetRunMode(ctx, nil, &vsctl.ProcessingMode{Enabled: true})
if err != nil {
	log.Fatal(err)
}

fmt.Printf("input: %v, output: %v\n",
	mode.InputProcessing.Enabled, mode.OutputProcessing.Enabled)
```

### List audio devices

Print the available input and output devices:

```go
devices, err := client.ListDevices(ctx)
if err != nil {
	log.Fatal(err)
}

for _, d := range devices {
	fmt.Printf("%s  %s  %s\n", d.UID, d.DisplayName, d.FeatureMask)
}
```

### Set the output route

Route the default output flow to a device:

```go
selector := vsctl.FlowSelector{Direction: vsctl.FlowDirectionOutput}

config, err := client.ConfigureFlow(ctx, selector, vsctl.FlowConfig{
	Route: &vsctl.Route{DeviceUID: "do:c1e49:4f8b2:00000:8a7f3"},
})
```

### Set the output effect chain

Configure the output flow with noise reduction, dynamic range compression, and
gain:

```go
selector := vsctl.FlowSelector{Direction: vsctl.FlowDirectionOutput}

config, err := client.ConfigureFlow(ctx, selector, vsctl.FlowConfig{
	EffectChain: []vsctl.EffectConfig{
		{
			NoiseReduction: &vsctl.NoiseReductionEffect{
				Mode: vsctl.NoiseReductionRNN,
			},
		},
		{
			RangeCompression: &vsctl.RangeCompressionEffect{
				BoostLevel:       0.5,
				CompressionRatio: 4,
			},
		},
		{
			Gain: &vsctl.GainEffect{
				ChannelGains: []float64{0.9, 0.9},
			},
		},
	},
})
```
