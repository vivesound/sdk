// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type cmdMode struct {
	*cobra.Command

	get *cmdModeGet
	set *cmdModeSet
}

func newCmdMode(common *commonFlags) *cmdMode {
	c := &cmdMode{}
	c.Command = &cobra.Command{
		Use:     "mode",
		Aliases: []string{"m"},
		Short:   "Manage run mode",
		Long: `Query and control input/output processing run mode.

Run mode is the master switch that controls whether the engine is active on
audio input, output, or both. When a direction is disabled, audio passes through
the OS as if ViveEngine were not installed, while all configuration is preserved
and restored when it is enabled again.`,
		Args: cobra.NoArgs,
	}

	c.get = newCmdModeGet(common)
	c.set = newCmdModeSet(common)

	c.AddCommand(c.get.Command)
	c.AddCommand(c.set.Command)

	return c
}

type cmdModeGet struct {
	*cobra.Command

	common *commonFlags
}

func newCmdModeGet(common *commonFlags) *cmdModeGet {
	c := &cmdModeGet{common: common}
	c.Command = &cobra.Command{
		Use:     "get",
		Aliases: []string{"g"},
		Short:   "Get run mode",
		Long: `Retrieve the current run mode from ViveEngine.

Reports whether input and output processing are currently enabled.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	return c
}

func (c *cmdModeGet) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	mode, err := client.GetRunMode(context.Background())
	if err != nil {
		return err
	}

	if c.common.json {
		return console.PrintJSON(mode, console.Indented)
	}
	return printRunModeShort(mode)
}

type cmdModeSet struct {
	*cobra.Command

	common *commonFlags

	input  string
	output string
}

func newCmdModeSet(common *commonFlags) *cmdModeSet {
	c := &cmdModeSet{common: common}
	c.Command = &cobra.Command{
		Use:     "set",
		Aliases: []string{"s"},
		Short:   "Set run mode",
		Long: `Enable or disable input and/or output processing.

Only the directions passed are changed; the other keeps its current value. Each
value is "on" or "off".

At least one of --input or --output is required.

Examples:

    vive-ctl mode set --input on
    vive-ctl mode set --input on --output off`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun(cmd) },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run(cmd) },
	}

	c.Flags().StringVarP(&c.input,
		"input", "i", "",
		"set input processing: on or off")
	c.Flags().StringVarP(&c.output,
		"output", "o", "",
		"set output processing: on or off")

	return c
}

func (c *cmdModeSet) preRun(cmd *cobra.Command) error {
	inputChanged := cmd.Flags().Changed("input")
	outputChanged := cmd.Flags().Changed("output")

	if !inputChanged && !outputChanged {
		return fmt.Errorf("must specify at least one of: --input, --output")
	}

	if inputChanged {
		if _, err := parseOnOff("input", c.input); err != nil {
			return err
		}
	}

	if outputChanged {
		if _, err := parseOnOff("output", c.output); err != nil {
			return err
		}
	}

	return nil
}

func (c *cmdModeSet) run(cmd *cobra.Command) error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	var inputMode *vsapi.ProcessingMode
	if cmd.Flags().Changed("input") {
		enabled, _ := parseOnOff("input", c.input)
		inputMode = &vsapi.ProcessingMode{Enabled: enabled}
	}

	var outputMode *vsapi.ProcessingMode
	if cmd.Flags().Changed("output") {
		enabled, _ := parseOnOff("output", c.output)
		outputMode = &vsapi.ProcessingMode{Enabled: enabled}
	}

	mode, err := client.SetRunMode(context.Background(), inputMode, outputMode)
	if err != nil {
		return err
	}

	if c.common.json {
		return console.PrintJSON(mode, console.Indented)
	}
	return printRunModeShort(mode)
}

func parseOnOff(flagName, value string) (bool, error) {
	switch value {
	case "on":
		return true, nil
	case "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid --%s %q: must be on or off", flagName, value)
	}
}

func printRunModeShort(mode *vsapi.RunMode) error {
	inputStr := "off"
	if mode != nil && mode.InputProcessing.Enabled {
		inputStr = "on"
	}

	outputStr := "off"
	if mode != nil && mode.OutputProcessing.Enabled {
		outputStr = "on"
	}

	if _, err := fmt.Fprintf(console.Output, "Input:   %s\n", inputStr); err != nil {
		return err
	}
	_, err := fmt.Fprintf(console.Output, "Output:  %s\n", outputStr)
	return err
}
