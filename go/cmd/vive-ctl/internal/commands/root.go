// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"fmt"

	"github.com/op/go-logging"
	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsctl"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

var rootLog = logging.MustGetLogger("vive-ctl")

type errWriter struct{}

func (errWriter) Write(p []byte) (int, error) {
	return console.Error.Write(p)
}

func init() {
	cobra.EnableCommandSorting = false
}

type cmdRoot struct {
	*cobra.Command

	common  commonFlags
	engine  *cmdEngine
	license *cmdLicense
	plugin  *cmdPlugin
	mode    *cmdMode
	flow    *cmdFlow
	effect  *cmdEffect
	caption *cmdCaption
	device  *cmdDevice
	event   *cmdEvent
	manual  *cmdManual

	validUsage bool
}

func newCmdRoot(cfg Config) *cmdRoot {
	c := &cmdRoot{}
	c.Command = &cobra.Command{
		Use:              "vive-ctl",
		Short:            "ViveEngine control CLI",
		Long:             "Command-line interface for controlling ViveEngine via gRPC",
		Args:             cobra.NoArgs,
		SilenceUsage:     true,
		SilenceErrors:    true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) { c.validUsage = true },
	}

	c.SetHelpCommand(&cobra.Command{Hidden: true})

	c.PersistentFlags().StringVarP(&c.common.address,
		"address", "A", "", "engine rpc address (auto-discover if empty)")
	c.PersistentFlags().DurationVarP(&c.common.timeout,
		"timeout", "T", vsctl.DefaultRequestTimeout, "rpc timeout")
	c.PersistentFlags().BoolVarP(&c.common.json,
		"json", "j", false, "output in json format")

	c.engine = newCmdEngine(&c.common)
	c.license = newCmdLicense(&c.common)
	c.plugin = newCmdPlugin(&c.common)
	c.mode = newCmdMode(&c.common)
	c.flow = newCmdFlow(&c.common)
	c.effect = newCmdEffect(&c.common)
	c.caption = newCmdCaption(&c.common)
	c.device = newCmdDevice(&c.common)
	c.event = newCmdEvent(&c.common)
	c.manual = newCmdManual()

	c.AddCommand(c.engine.Command)
	c.AddCommand(c.license.Command)
	c.AddCommand(c.plugin.Command)
	c.AddCommand(c.mode.Command)
	c.AddCommand(c.flow.Command)
	c.AddCommand(c.effect.Command)
	c.AddCommand(c.caption.Command)
	c.AddCommand(c.device.Command)
	c.AddCommand(c.event.Command)
	c.AddCommand(c.manual.Command)

	c.Version = cfg.LibVersion
	c.SetVersionTemplate(
		fmt.Sprintf("vive-ctl %s\nBuilt with VsEngine RPC %s\n",
			cfg.LibVersion, cfg.RpcVersion))

	c.SetOut(console.Output)
	c.SetArgs(cfg.Argv)

	c.postInit(c.Command)

	format := `%{level:.4s} %{message}`
	if console.IsTerminal() {
		format = `%{color}%{level:.4s}%{color:reset} %{message}`
	}
	logging.SetBackend(
		logging.NewBackendFormatter(
			logging.NewLogBackend(errWriter{}, "", 0),
			logging.MustStringFormatter(format)))

	return c
}

func (c *cmdRoot) postInit(cmd *cobra.Command) {
	cmd.Flags().SortFlags = false
	cmd.PersistentFlags().SortFlags = false
	cmd.InheritedFlags().SortFlags = false

	for _, subCmd := range cmd.Commands() {
		c.postInit(subCmd)
	}
}

// Config holds the configuration for the commands package.
type Config struct {
	LibVersion string
	RpcVersion string
	Argv       []string
}

func Execute(cfg Config) int {
	root := newCmdRoot(cfg)

	if err := root.Execute(); err != nil {
		if !root.validUsage {
			rootLog.Errorf("%s\nRun '%s --help' for usage.",
				err.Error(), root.CommandPath())
			return 2
		}

		rootLog.Error(err.Error())
		return 1
	}

	return 0
}
