# vive-ctl

`vive-ctl` is a command-line client for ViveEngine.

This tool is a full command-line equivalent of the ViveEngine control API. It exposes the same set of methods as the engine's gRPC API, but as commands, so
you can talk to the engine from a console or scripts.

The tool is written in Go using the [`vsctl`](../../vsctl) library.

## Requirements

- ViveEngine installed on the system ([instructions](https://docs.vivesound.com/setting-up/))
- Go 1.23.7 or newer ([instructions](https://go.dev/doc/install))

## Documentation

- [Command-line reference](https://docs.vivesound.com/reference/cli-tools/client-tool/)
- [Step-by-step tutorial](https://docs.vivesound.com/guides/command-line/vive-ctl-tutorial/)

## Quick start

### Install the tool

Install `vive-ctl` with `go install`:

```
go install vivesound.com/sdk/go/cmd/vive-ctl@latest
```

### Show help

List all available commands:

```
vive-ctl --help
```

### Check the engine status

Show the default engine and whether it is online:

```
$ vive-ctl engine status
Edition:     ViveEngine (Shared)
Identifier:  com.vivesound.viveengine-shared
Version:     1.1.92
Address:     127.0.0.1:52731
Status:      online
```

### Show the run mode

Inspect the current input and output processing state:

```
$ vive-ctl mode get
Input:   off
Output:  off
```

### Enable output processing

Turn on output processing:

```
$ vive-ctl mode set --output on
Input:   off
Output:  on
```

### List audio devices

Print the available input and output devices:

```
$ vive-ctl device list
UID                         NAME                 DRIVER  FEATURES
di:a3f2c:1b8e4:00000:7e91b  Built-in Microphone  WASAPI  Input|Default|Builtin
di:7b904:2c5f1:00000:c5d38  Headset Microphone   WASAPI  Input|Headset
do:c1e49:4f8b2:00000:8a7f3  Built-in Speaker     WASAPI  Output|Default|Builtin
do:6a3f7:5d0c9:00000:b0d52  Headset Speaker      WASAPI  Output|Headset
```

### Set the output route

Route the default output flow to a device:

```
$ vive-ctl flow configure --dir output --route do:c1e49:4f8b2:00000:8a7f3
Route: do:c1e49:4f8b2:00000:8a7f3
Effects: (none)
```

### Set the output effect chain

Configure the output flow with noise suppression, dynamic range
compression, and gain:

```
$ vive-ctl flow configure --dir output \
    nr --mode rnn \
    drc --boost 0.5 --ratio 4 \
    gain --chans 0.9,0.9
Route: do:c1e49:4f8b2:00000:8a7f3
Effects:
  1  noise_reduction    --mode=rnn
  2  range_compression  --boost=0.5 --ratio=4
  3  gain               --chans=0.9,0.9
```

### Print the output flow as JSON

Query the default output flow in machine-readable form:

```
$ vive-ctl --json flow query --dir output
{
  "route": {
    "device_uid": "do:c1e49:4f8b2:00000:8a7f3"
  },
  "effect_chain": [
    {
      "effect_key": 1,
      "noise_reduction": {
        "mode": "rnn"
      }
    },
    {
      "effect_key": 2,
      "range_compression": {
        "boost_level": 0.5,
        "compression_ratio": 4
      }
    },
    {
      "effect_key": 3,
      "gain": {
        "channel_gains": [
          0.9,
          0.9
        ]
      }
    }
  ]
}
```
