// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/vsctl"
)

type cmdEngine struct {
	*cobra.Command

	list   *cmdEngineList
	status *cmdEngineStatus
}

func newCmdEngine(common *commonFlags) *cmdEngine {
	c := &cmdEngine{}
	c.Command = &cobra.Command{
		Use:     "engine",
		Aliases: []string{"eng"},
		Short:   "Manage engines",
		Long: `List and check status of discovered ViveEngine instances.

Each running engine publishes a local metadata file on startup. These
subcommands read those files to enumerate the instances and probe the default
one, without requiring an explicit address.`,
		Args: cobra.NoArgs,
	}

	c.list = newCmdEngineList(common)
	c.status = newCmdEngineStatus(common)

	c.AddCommand(c.list.Command)
	c.AddCommand(c.status.Command)

	return c
}

type cmdEngineList struct {
	*cobra.Command

	common   *commonFlags
	noHeader bool
}

func newCmdEngineList(common *commonFlags) *cmdEngineList {
	c := &cmdEngineList{common: common}
	c.Command = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls", "l"},
		Short:   "List engines",
		Long: `List all discovered ViveEngine instances from local metadata files.

Each running engine publishes a metadata file locally; this command reads those
files and reports the instances without connecting to any engine. Use --json
for machine-readable output.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().BoolVarP(&c.noHeader,
		"no-header", "H", false,
		"hide table header")

	return c
}

func (c *cmdEngineList) run() error {
	engines, err := vsctl.DiscoverEngines()
	if err != nil {
		return fmt.Errorf("failed to discover engines: %w", err)
	}

	if c.common.json {
		if engines == nil {
			engines = []vsctl.EngineMetadata{}
		}
		return console.PrintJSON(engines, console.Indented)
	}

	return printEnginesTable(engines, c.noHeader)
}

type cmdEngineStatus struct {
	*cobra.Command

	common *commonFlags
}

func newCmdEngineStatus(common *commonFlags) *cmdEngineStatus {
	c := &cmdEngineStatus{common: common}
	c.Command = &cobra.Command{
		Use:     "status",
		Aliases: []string{"st", "s"},
		Short:   "Show engine status",
		Long: `Show status of the default ViveEngine instance.

Reads the default engine's metadata and connects to its RPC address to report
whether it is currently online.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	return c
}

type engineStatusView struct {
	vsctl.EngineMetadata
	Online bool `json:"online"`
}

func (c *cmdEngineStatus) run() error {
	meta, err := vsctl.DefaultEngine()
	if err != nil {
		return fmt.Errorf("no default engine detected: %w", err)
	}

	online := c.checkOnline(meta.RpcAddress)

	view := engineStatusView{
		EngineMetadata: meta,
		Online:         online,
	}

	if c.common.json {
		return console.PrintJSON(view, console.Indented)
	}

	return console.PrintTemplate(engineStatusTemplate, view)
}

func (c *cmdEngineStatus) checkOnline(address string) bool {
	client, err := vsctl.ConnectEngine(context.Background(), vsctl.EngineConfig{
		Address:        address,
		ConnectMode:    vsctl.ConnectFailFast,
		ConnectTimeout: c.common.timeout,
		RequestTimeout: c.common.timeout,
		CloseTimeout:   c.common.timeout,
	})
	if err != nil {
		return false
	}
	closeClient(client)
	return true
}

const engineStatusTemplate = `{{"Edition" | key}}:     {{.Edition}}
{{"Identifier" | key}}:  {{.Identifier}}
{{"Version" | key}}:     {{.Version}}
{{"Address" | key}}:     {{.RpcAddress}}
{{"Status" | key}}:      {{if .Online}}online{{else}}offline{{end}}
`

func printEnginesTable(engines []vsctl.EngineMetadata, noHeader bool) error {
	if len(engines) == 0 {
		return nil
	}

	var header []string
	if !noHeader {
		header = []string{"EDITION", "VERSION", "ADDRESS", "IDENTIFIER"}
	}

	rows := make([][]string, 0, len(engines))
	for _, e := range engines {
		rows = append(rows, []string{
			e.Edition,
			e.Version,
			e.RpcAddress,
			e.Identifier,
		})
	}

	return console.PrintTable(header, rows, "")
}
