// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type cmdPlugin struct {
	*cobra.Command

	list   *cmdPluginList
	load   *cmdPluginLoad
	unload *cmdPluginUnload
}

func newCmdPlugin(common *commonFlags) *cmdPlugin {
	c := &cmdPlugin{}
	c.Command = &cobra.Command{
		Use:     "plugin",
		Aliases: []string{"plug"},
		Short:   "Manage plugins",
		Long: `List, load, and unload ViveEngine plugins.

Plugins are external binaries that add custom audio effects. One loaded plugin
can back any number of effect instances placed in flows. Loading is persistent:
plugins are loaded again automatically after an engine restart.`,
		Args: cobra.NoArgs,
	}

	c.list = newCmdPluginList(common)
	c.load = newCmdPluginLoad(common)
	c.unload = newCmdPluginUnload(common)

	c.AddCommand(c.list.Command)
	c.AddCommand(c.load.Command)
	c.AddCommand(c.unload.Command)

	return c
}

type cmdPluginList struct {
	*cobra.Command

	common   *commonFlags
	long     bool
	noHeader bool
}

func newCmdPluginList(common *commonFlags) *cmdPluginList {
	c := &cmdPluginList{common: common}
	c.Command = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls", "l"},
		Short:   "List plugins",
		Long: `List all loaded plugins from ViveEngine.

Lists loaded plugin binaries, not the individual effect instances created from
them. Use --long for full details or --json for machine-readable output.`,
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

	return c
}

func (c *cmdPluginList) preRun() error {
	if c.common.json && c.long {
		return fmt.Errorf("--json and --long can't be used together")
	}
	return nil
}

func (c *cmdPluginList) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	plugins, err := client.ListPlugins(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list plugins: %w", err)
	}

	if c.common.json {
		return console.PrintJSON(plugins, console.Indented)
	}

	if c.long {
		return printPluginsLong(plugins)
	}

	return printPluginsTable(plugins, c.noHeader)
}

type cmdPluginLoad struct {
	*cobra.Command

	common   *commonFlags
	typeName string
	location string

	parsedType vsapi.PluginType
}

func newCmdPluginLoad(common *commonFlags) *cmdPluginLoad {
	c := &cmdPluginLoad{common: common}
	c.Command = &cobra.Command{
		Use:     "load",
		Aliases: []string{"ld"},
		Short:   "Load plugin",
		Long: `Load a plugin into ViveEngine.

Loads the binary at --location as the given --type and reports the assigned
plugin UID, which is then used to add plugin effects and to address the plugin
in messaging. Loading is persistent and idempotent: loading an already loaded
plugin returns its existing UID, which is stable across unload and reload.

Both --type and --location are required. --type is either "native", a shared
library loaded into the engine process, or "golang", a managed plugin run as a
separate process.

Example:

    vive-ctl plugin load --type native --location /path/to/plugin.so`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().StringVarP(&c.typeName,
		"type", "t", "",
		"plugin type: native or golang")
	c.Flags().StringVarP(&c.location,
		"location", "L", "",
		"plugin location/path")

	return c
}

func (c *cmdPluginLoad) preRun() error {
	pt, err := parsePluginType(c.typeName)
	if err != nil {
		return err
	}
	c.parsedType = pt

	if c.location == "" {
		return fmt.Errorf("--location is required")
	}

	return nil
}

func (c *cmdPluginLoad) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	plugin, err := client.LoadPlugin(context.Background(), c.parsedType, c.location)
	if err != nil {
		return fmt.Errorf("failed to load plugin: %w", err)
	}

	if c.common.json {
		return console.PrintJSON(plugin, console.Indented)
	}

	return printPluginsTable([]vsapi.Plugin{*plugin}, false)
}

type cmdPluginUnload struct {
	*cobra.Command

	common *commonFlags
	uid    string
}

func newCmdPluginUnload(common *commonFlags) *cmdPluginUnload {
	c := &cmdPluginUnload{common: common}
	c.Command = &cobra.Command{
		Use:     "unload",
		Aliases: []string{"ul"},
		Short:   "Unload plugin",
		Long: `Unload a plugin from ViveEngine.

Removes the plugin identified by --uid from the persistent set, so it is not
loaded again after a restart. All effect instances created from it are destroyed
and removed from the flows that contained them.

--uid is required.`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().StringVarP(&c.uid,
		"uid", "u", "",
		"UID of the plugin to unload")

	return c
}

func (c *cmdPluginUnload) preRun() error {
	if c.uid == "" {
		return fmt.Errorf("--uid is required")
	}
	return nil
}

func (c *cmdPluginUnload) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	if err := client.UnloadPlugin(context.Background(), c.uid); err != nil {
		return fmt.Errorf("failed to unload plugin: %w", err)
	}

	if c.common.json {
		return nil
	}

	_, err = fmt.Fprintf(console.Output, "Plugin %s unloaded\n", c.uid)
	return err
}

func parsePluginType(name string) (vsapi.PluginType, error) {
	switch strings.ToLower(name) {
	case "native":
		return vsapi.PluginTypeNative, nil
	case "golang":
		return vsapi.PluginTypeGolang, nil
	case "":
		return 0, fmt.Errorf("--type is required")
	default:
		return 0, fmt.Errorf("invalid --type %q: must be native or golang", name)
	}
}

const pluginTemplate = `{{"UID" | key}}:        {{.UID | value}}
{{"Type" | key}}:       {{.Type.String}}
{{"Location" | key}}:   {{.Location}}
{{"Instances" | key}}:  {{.InstanceCount}}
`

func printPluginsTable(plugins []vsapi.Plugin, noHeader bool) error {
	var header []string
	if !noHeader {
		header = []string{"UID", "TYPE", "INSTANCES", "LOCATION"}
	}
	rows := make([][]string, 0, len(plugins))

	for _, p := range plugins {
		rows = append(rows, []string{
			p.UID,
			p.Type.String(),
			fmt.Sprintf("%d", p.InstanceCount),
			p.Location,
		})
	}

	return console.PrintTable(header, rows, "")
}

func printPluginsLong(plugins []vsapi.Plugin) error {
	for i, p := range plugins {
		if i > 0 {
			if _, err := fmt.Fprintln(console.Output); err != nil {
				return err
			}
		}
		if err := console.PrintTemplate(pluginTemplate, p); err != nil {
			return err
		}
	}
	return nil
}
