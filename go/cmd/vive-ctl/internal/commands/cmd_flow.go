// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/vsctl"
)

type cmdFlow struct {
	*cobra.Command

	query     *cmdFlowQuery
	configure *cmdFlowConfigure
}

func newCmdFlow(common *commonFlags) *cmdFlow {
	c := &cmdFlow{}
	c.Command = &cobra.Command{
		Use:     "flow",
		Aliases: []string{"fl"},
		Short:   "Manage audio flow",
		Long: `Query and configure audio flow (route and effect chain).

A flow is the configuration of one logical input or output of an application or
device. It consists of a route, selecting which device is used, and an effect
chain that processes the audio. A flow is selected by its direction (--dir) and
scope (--scope).`,
		Args: cobra.NoArgs,
	}

	c.query = newCmdFlowQuery(common)
	c.configure = newCmdFlowConfigure(common)

	c.AddCommand(c.query.Command)
	c.AddCommand(c.configure.Command)

	return c
}

type cmdFlowQuery struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string
	long  bool

	parsedDir   vsapi.FlowDirection
	parsedScope vsapi.FlowScope
}

func newCmdFlowQuery(common *commonFlags) *cmdFlowQuery {
	c := &cmdFlowQuery{common: common}
	c.Command = &cobra.Command{
		Use:     "query",
		Aliases: []string{"q"},
		Short:   "Query flow configuration",
		Long: `Query current audio flow configuration (route and effect chain).

Locates the flow by --dir and --scope and prints its current route and effect
chain. Use --long for a detailed listing or --json for machine-readable output.

--dir is required.`,
		Args:    cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().StringVarP(&c.dir,
		"dir", "D", "",
		"flow direction: input or output")
	c.Flags().StringVarP(&c.scope,
		"scope", "s", "default",
		"flow scope: default")
	c.Flags().BoolVarP(&c.long,
		"long", "l", false,
		"use long output format")

	return c
}

func (c *cmdFlowQuery) preRun() error {
	if c.common.json && c.long {
		return fmt.Errorf("--json and --long can't be used together")
	}

	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	return nil
}

func (c *cmdFlowQuery) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	config, err := client.QueryFlow(context.Background(), selector)
	if err != nil {
		return err
	}

	if c.common.json {
		return printFlowConfigJSON(config)
	}
	if c.long {
		routeDeviceName := lookupRouteDeviceName(config, client)
		return printFlowConfigLong(config, routeDeviceName)
	}
	return printFlowConfigShort(config)
}

type cmdFlowConfigure struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string
	long  bool
	route string

	parsedDir   vsapi.FlowDirection
	parsedScope vsapi.FlowScope
	chain       []vsapi.EffectConfig
}

// flowConfigureLong builds the long help for "flow configure", including the
// effect chain syntax and the table of available effects.
func flowConfigureLong() string {
	return `Configure audio flow route and/or effect chain.

Replaces the configuration of the flow selected by --dir and --scope, setting
its route and effect chain in a single call. Omitting --route resets the route
to the default device, and omitting the effect chain clears all effects; use the
effect subcommands to change individual effects one at a time instead.

--dir is required.

The effect chain is given as positional arguments after the flags, as a sequence
of effects. Each effect is an effect name followed by its flags:

` + indentBlock("{effect} [flag]... [{effect} [flag]...]...") + `

Effects are applied in the order listed, and each accepts -k/--key to set its
key (auto-assigned when omitted). Because flags are not interspersed with the
chain, all command flags must appear before the first effect name.

Example:

` + indentBlock("vive-ctl flow configure --dir output gain -c 6 eq -b 100,8000 -g 3,-2") + `

The effects available for the chain, along with the options each accepts, are
listed below. The same options for a single effect are shown by "{effect} -h".

` + indentBlock(effects.HelpEffectsTable())
}

func newCmdFlowConfigure(common *commonFlags) *cmdFlowConfigure {
	c := &cmdFlowConfigure{common: common}
	c.Command = &cobra.Command{
		Use:     "configure",
		Aliases: []string{"conf", "c"},
		Short:   "Configure flow",
		Long:    flowConfigureLong(),
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun(args) },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().SetInterspersed(false)

	c.Flags().StringVarP(&c.dir,
		"dir", "D", "",
		"flow direction: input or output")
	c.Flags().StringVarP(&c.scope,
		"scope", "s", "default",
		"flow scope: default")
	c.Flags().BoolVarP(&c.long,
		"long", "l", false,
		"use long output format")
	c.Flags().StringVarP(&c.route,
		"route", "r", "",
		"device UID for route")

	return c
}

func (c *cmdFlowConfigure) preRun(args []string) error {
	if c.common.json && c.long {
		return fmt.Errorf("--json and --long can't be used together")
	}

	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	if len(args) > 0 {
		c.chain, err = effects.ParseEffectChain(args)
		if err != nil {
			return fmt.Errorf("invalid effect chain: %w", err)
		}
		effects.AssignKeys(c.chain)
	}

	return nil
}

func (c *cmdFlowConfigure) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	var route *vsapi.Route
	if c.route != "" {
		route = &vsapi.Route{DeviceUID: c.route}
	}

	config := vsapi.FlowConfig{
		Route:       route,
		EffectChain: c.chain,
	}

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	result, err := client.ConfigureFlow(context.Background(), selector, config)
	if err != nil {
		return err
	}

	if c.common.json {
		return printFlowConfigJSON(result)
	}
	if c.long {
		routeDeviceName := lookupRouteDeviceName(result, client)
		return printFlowConfigLong(result, routeDeviceName)
	}
	return printFlowConfigShort(result)
}

func lookupRouteDeviceName(config *vsapi.FlowConfig, client *vsctl.EngineClient) string {
	if config == nil || config.Route == nil || config.Route.DeviceUID == "" {
		return ""
	}

	devices, err := client.ListDevices(context.Background())
	if err != nil {
		return ""
	}

	for _, d := range devices {
		if d.UID == config.Route.DeviceUID {
			return d.DisplayName
		}
	}

	return ""
}

func printFlowConfigJSON(config *vsapi.FlowConfig) error {
	if config == nil {
		return console.PrintJSON(vsapi.FlowConfig{}, console.Indented)
	}
	return console.PrintJSON(config, console.Indented)
}

func printFlowConfigShort(config *vsapi.FlowConfig) error {
	routeStr := "(none)"
	if config != nil && config.Route != nil && config.Route.DeviceUID != "" {
		routeStr = config.Route.DeviceUID
	}

	if _, err := fmt.Fprintf(console.Output, "Route: %s\n", routeStr); err != nil {
		return err
	}

	var chain []vsapi.EffectConfig
	if config != nil {
		chain = config.EffectChain
	}

	if len(chain) == 0 {
		_, err := fmt.Fprintln(console.Output, "Effects: (none)")
		return err
	}

	if _, err := fmt.Fprintln(console.Output, "Effects:"); err != nil {
		return err
	}

	return effects.PrintEffectChainShort(chain, false, "  ")
}

func printFlowConfigLong(config *vsapi.FlowConfig, routeDeviceName string) error {
	routeStr := "(none)"
	if config != nil && config.Route != nil && config.Route.DeviceUID != "" {
		uid := config.Route.DeviceUID
		if routeDeviceName != "" {
			routeStr = fmt.Sprintf("%s (%s)", uid, routeDeviceName)
		} else {
			routeStr = uid
		}
	}

	if _, err := fmt.Fprintf(console.Output, "Route: %s\n", routeStr); err != nil {
		return err
	}

	var chain []vsapi.EffectConfig
	if config != nil {
		chain = config.EffectChain
	}

	if len(chain) == 0 {
		_, err := fmt.Fprintln(console.Output, "Effects: (none)")
		return err
	}

	if _, err := fmt.Fprintln(console.Output, "Effects:"); err != nil {
		return err
	}

	return effects.PrintEffectChainLong(chain)
}
