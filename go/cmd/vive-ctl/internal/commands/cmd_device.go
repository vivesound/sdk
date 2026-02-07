// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type cmdDevice struct {
	*cobra.Command

	list *cmdDeviceList
}

func newCmdDevice(common *commonFlags) *cmdDevice {
	c := &cmdDevice{}
	c.Command = &cobra.Command{
		Use:     "device",
		Aliases: []string{"dev"},
		Short:   "Manage audio devices",
		Long: `Manage audio devices in ViveEngine.

Devices are the audio endpoints provided by the operating system, such as
microphones and speakers. Each has a stable UID that is used to select it as a
flow's route.`,
		Args: cobra.NoArgs,
	}

	c.list = newCmdDeviceList(common)
	c.AddCommand(c.list.Command)

	return c
}

type cmdDeviceList struct {
	*cobra.Command

	common *commonFlags

	long     bool
	noHeader bool

	match   []string
	exclude []string

	matchFeatures   []vsapi.DeviceFeature
	excludeFeatures []vsapi.DeviceFeature
}

func newCmdDeviceList(common *commonFlags) *cmdDeviceList {
	c := &cmdDeviceList{common: common}
	c.Command = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls", "l"},
		Short:   "List audio devices",
		Long: `List all available audio devices from ViveEngine.

Reports input and output devices, each with its UID, name, driver, and features.
Exactly one input and one output device are marked as the current system
default.

--match keeps only devices having at least one of the given features, while
--exclude drops devices having any of them; both are repeatable. Features
include input, output, default, virtual, builtin, headset, and bluetooth. Use
--long for detailed output or --json for machine-readable output.

Example:

    vive-ctl device list --match headset
    vive-ctl device list --exclude virtual`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().BoolVarP(&c.long,
		"long", "l", false,
		"enable long output format")
	c.Flags().BoolVarP(&c.noHeader,
		"no-header", "H", false,
		"hide table header")
	c.Flags().StringSliceVarP(&c.match,
		"match", "m", nil,
		"show only devices that has at least one of given features (repeatable)")
	c.Flags().StringSliceVarP(&c.exclude,
		"exclude", "x", nil,
		"show only devices that don't have any of given features (repeatable)")

	return c
}

func (c *cmdDeviceList) preRun() error {
	if c.common.json && c.long {
		return fmt.Errorf("--json and --long can't be used together")
	}

	var err error

	c.matchFeatures, err = parseFeatures(c.match)
	if err != nil {
		return fmt.Errorf("invalid --match value: %w", err)
	}

	c.excludeFeatures, err = parseFeatures(c.exclude)
	if err != nil {
		return fmt.Errorf("invalid --exclude value: %w", err)
	}

	return nil
}

func (c *cmdDeviceList) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	devices, err := client.ListDevices(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list devices: %w", err)
	}

	if len(c.matchFeatures) > 0 {
		devices = slices.DeleteFunc(devices, func(device vsapi.Device) bool {
			return !slices.ContainsFunc(c.matchFeatures, device.HasFeature)
		})
	}

	if len(c.excludeFeatures) > 0 {
		devices = slices.DeleteFunc(devices, func(device vsapi.Device) bool {
			return slices.ContainsFunc(c.excludeFeatures, device.HasFeature)
		})
	}

	slices.SortFunc(devices, compareDevices)

	inputDevices := slices.DeleteFunc(slices.Clone(devices),
		func(device vsapi.Device) bool {
			return !device.IsInput()
		})
	outputDevices := slices.DeleteFunc(slices.Clone(devices),
		func(device vsapi.Device) bool {
			return !device.IsOutput()
		})

	if c.common.json {
		return c.printDevicesJSON(inputDevices, outputDevices)
	}

	if c.long {
		return c.printDevicesList(inputDevices, outputDevices)
	}

	return c.printDevicesTable(devices)
}

func (c *cmdDeviceList) printDevicesJSON(inputDevices, outputDevices []vsapi.Device) error {
	json := map[string][]vsapi.Device{
		"input":  inputDevices,
		"output": outputDevices,
	}

	return console.PrintJSON(json, console.Indented)
}

func (c *cmdDeviceList) printDevicesTable(devices []vsapi.Device) error {
	var header []string
	if !c.noHeader {
		header = []string{"UID", "NAME", "DRIVER", "FEATURES"}
	}
	rows := make([][]string, 0, len(devices))

	for _, device := range devices {
		rows = append(rows, []string{
			device.UID,
			device.DisplayName,
			device.Driver.String(),
			device.FeatureMask.String(),
		})
	}

	return console.PrintTable(header, rows, "")
}

const devicesTemplate = `{{.Title | title}}:
{{range $i, $device := .Devices}}{{if $i}}

{{end}}    {{"UID" | key}}:           {{$device.UID | value}}
    {{"Display Name" | key}}:  {{$device.DisplayName}}
    {{"System Name" | key}}:   {{$device.SystemName}}
    {{"Driver" | key}}:        {{$device.Driver.String}}
    {{"Features" | key}}:      {{$device.FeatureMask.String}}{{end}}
`

type devicesSection struct {
	Title   string
	Devices []vsapi.Device
}

func (c *cmdDeviceList) printDevicesList(inputDevices, outputDevices []vsapi.Device) error {
	if len(inputDevices) == 0 && len(outputDevices) == 0 {
		_, err := fmt.Fprintln(console.Output, "No matching devices.")
		return err
	}

	if len(inputDevices) > 0 {
		if err := console.PrintTemplate(devicesTemplate,
			devicesSection{"* Input devices", inputDevices}); err != nil {
			return err
		}
	}

	if len(inputDevices) > 0 && len(outputDevices) > 0 {
		if _, err := fmt.Fprintln(console.Output); err != nil {
			return err
		}
	}

	if len(outputDevices) > 0 {
		if err := console.PrintTemplate(devicesTemplate,
			devicesSection{"* Output devices", outputDevices}); err != nil {
			return err
		}
	}

	return nil
}

func parseFeatures(names []string) ([]vsapi.DeviceFeature, error) {
	features := make([]vsapi.DeviceFeature, 0, len(names))

	for _, name := range names {
		var feature vsapi.DeviceFeature
		for feature = vsapi.DeviceFeature(1); feature < vsapi.MaxDeviceFeature; feature <<= 1 {
			if strings.EqualFold(feature.String(), name) {
				break
			}
		}

		if feature >= vsapi.MaxDeviceFeature {
			return nil, fmt.Errorf("invalid feature %q", name)
		}

		features = append(features, feature)
	}

	return features, nil
}

func compareDevices(a, b vsapi.Device) int {
	if a.IsInput() != b.IsInput() {
		if a.IsInput() {
			return -1
		} else {
			return 1
		}
	}

	if a.DisplayName != b.DisplayName {
		return cmp.Compare(a.DisplayName, b.DisplayName)
	}

	return cmp.Compare(a.UID, b.UID)
}
