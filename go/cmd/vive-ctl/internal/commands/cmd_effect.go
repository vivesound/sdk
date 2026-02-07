// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/effects"
)

type cmdEffect struct {
	*cobra.Command

	add    *cmdEffectAdd
	get    *cmdEffectGet
	set    *cmdEffectSet
	delete *cmdEffectDelete
	move   *cmdEffectMove
}

func newCmdEffect(common *commonFlags) *cmdEffect {
	c := &cmdEffect{}
	c.Command = &cobra.Command{
		Use:     "effect",
		Aliases: []string{"fx"},
		Short:   "Manage individual effects",
		Long: `Query and configure individual effects in a flow's effect chain.

Unlike flow configure, which replaces the whole chain at once, these subcommands
change one effect at a time. An effect is addressed by the flow it belongs to
(--dir and --scope) and its effect key.

An effect argument is written as an effect name followed by its flags, for
example "gain -c 6". Run "vive-ctl flow configure --help" for the list of
available effects, or pass -h after an effect name to list that effect's flags.`,
		Args: cobra.NoArgs,
	}

	c.add = newCmdEffectAdd(common)
	c.get = newCmdEffectGet(common)
	c.set = newCmdEffectSet(common)
	c.delete = newCmdEffectDelete(common)
	c.move = newCmdEffectMove(common)

	c.AddCommand(c.add.Command)
	c.AddCommand(c.get.Command)
	c.AddCommand(c.set.Command)
	c.AddCommand(c.delete.Command)
	c.AddCommand(c.move.Command)

	return c
}

func printEffectResult(common *commonFlags, effect *vsapi.EffectConfig) error {
	if common.json {
		if effect == nil {
			return console.PrintJSON(vsapi.EffectConfig{}, console.Indented)
		}
		return console.PrintJSON(effect, console.Indented)
	}
	if effect == nil {
		return fmt.Errorf("no effect returned")
	}
	return effects.PrintEffect(*effect)
}

// cmdEffectAdd implements "effect add".

type cmdEffectAdd struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string
	pos   int

	parsedDir    vsapi.FlowDirection
	parsedScope  vsapi.FlowScope
	parsedEffect vsapi.EffectConfig
	helpShown    bool
}

func newCmdEffectAdd(common *commonFlags) *cmdEffectAdd {
	c := &cmdEffectAdd{common: common}
	c.Command = &cobra.Command{
		Use:     "add",
		Aliases: []string{"a"},
		Short:   "Add an effect",
		Long: `Insert a new effect into the flow's effect chain.

The effect is given as positional arguments: an effect name followed by its
flags (for example "gain -c 6"). Run "vive-ctl flow configure --help" for the
list of available effects, or pass -h after an effect name to list that effect's
flags.

By default the effect is appended; use --pos to insert at a zero-based position.
A key is auto-assigned unless the effect carries -k/--key. --dir is required,
and all command flags must appear before the effect name.

Example:

    vive-ctl effect add --dir output --pos 0 eq -b 100,8000 -g 3,-2`,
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
	c.Flags().IntVarP(&c.pos,
		"pos", "p", -1,
		"position in effect chain (default: append)")

	return c
}

func (c *cmdEffectAdd) preRun(args []string) error {
	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	c.parsedEffect, err = effects.ParseEffect(args)
	if err != nil {
		var errHelp *effects.ErrHelp
		if errors.As(err, &errHelp) {
			_, _ = fmt.Fprint(console.Output, effects.HelpEffect(errHelp.EffectName))
			c.helpShown = true
			return nil
		}
		return err
	}

	return nil
}

func (c *cmdEffectAdd) run() error {
	if c.helpShown {
		return nil
	}

	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	// Query current chain to determine position and key assignment.
	flowConfig, err := client.QueryFlow(context.Background(), selector)
	if err != nil {
		return err
	}

	var currentChain []vsapi.EffectConfig
	if flowConfig != nil {
		currentChain = flowConfig.EffectChain
	}

	pos := c.pos
	if pos == -1 {
		pos = len(currentChain)
	}

	effectCfg := c.parsedEffect
	if effectCfg.EffectKey == 0 {
		// Auto-assign a non-colliding key.
		combined := append(currentChain, effectCfg)
		effects.AssignKeys(combined)
		effectCfg = combined[len(combined)-1]
	}

	result, err := client.InsertEffect(context.Background(), selector, effectCfg, uint32(pos))
	if err != nil {
		return err
	}

	return printEffectResult(c.common, result)
}

// cmdEffectGet implements "effect get".

type cmdEffectGet struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string
	key   string

	parsedDir   vsapi.FlowDirection
	parsedScope vsapi.FlowScope
	parsedKey   uint32
}

func newCmdEffectGet(common *commonFlags) *cmdEffectGet {
	c := &cmdEffectGet{common: common}
	c.Command = &cobra.Command{
		Use:     "get",
		Aliases: []string{"g"},
		Short:   "Get an effect",
		Long: `Query a single effect from the flow's effect chain by key.

Locates the effect by --dir/--scope and --key and prints its configuration.
Fails if no effect with that key exists.

Both --dir and --key are required.`,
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
	c.Flags().StringVarP(&c.key,
		"key", "k", "",
		"effect key")

	return c
}

func (c *cmdEffectGet) preRun() error {
	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	c.parsedKey, err = effects.ParseKey(c.key, "--key")
	if err != nil {
		return err
	}

	return nil
}

func (c *cmdEffectGet) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	result, err := client.QueryEffect(context.Background(), selector, c.parsedKey)
	if err != nil {
		return err
	}

	return printEffectResult(c.common, result)
}

// cmdEffectSet implements "effect set".

type cmdEffectSet struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string

	parsedDir    vsapi.FlowDirection
	parsedScope  vsapi.FlowScope
	parsedEffect vsapi.EffectConfig
	helpShown    bool
}

func newCmdEffectSet(common *commonFlags) *cmdEffectSet {
	c := &cmdEffectSet{common: common}
	c.Command = &cobra.Command{
		Use:     "set",
		Aliases: []string{"s"},
		Short:   "Set an effect",
		Long: `Reconfigure an existing effect in the flow's effect chain.

The replacement effect is given as positional arguments, the same way as for
effect add, and must carry -k/--key to identify the effect to replace; its
position is kept. Run "vive-ctl flow configure --help" for the list of available
effects, or pass -h after an effect name to list that effect's flags.

--dir is required, and the effect must include -k/--key. All command flags must
appear before the effect name.

Example:

    vive-ctl effect set --dir output gain -k 5 -c 3`,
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

	return c
}

func (c *cmdEffectSet) preRun(args []string) error {
	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	c.parsedEffect, err = effects.ParseEffect(args)
	if err != nil {
		var errHelp *effects.ErrHelp
		if errors.As(err, &errHelp) {
			_, _ = fmt.Fprint(console.Output, effects.HelpEffect(errHelp.EffectName))
			c.helpShown = true
			return nil
		}
		return err
	}

	if c.parsedEffect.EffectKey == 0 {
		return fmt.Errorf(
			"effect key is required for 'set' " +
				"(pass -k/--key on the effect, e.g. \"gain -k 5 ...\")")
	}

	return nil
}

func (c *cmdEffectSet) run() error {
	if c.helpShown {
		return nil
	}

	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	result, err := client.ConfigureEffect(context.Background(), selector, c.parsedEffect)
	if err != nil {
		return err
	}

	return printEffectResult(c.common, result)
}

// cmdEffectDelete implements "effect delete".

type cmdEffectDelete struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string
	key   string

	parsedDir   vsapi.FlowDirection
	parsedScope vsapi.FlowScope
	parsedKey   uint32
}

func newCmdEffectDelete(common *commonFlags) *cmdEffectDelete {
	c := &cmdEffectDelete{common: common}
	c.Command = &cobra.Command{
		Use:     "delete",
		Aliases: []string{"del", "rm"},
		Short:   "Delete an effect",
		Long: `Remove an effect from the flow's effect chain by key.

Locates the effect by --dir/--scope and --key and removes it, shifting later
effects toward the start. Fails if no effect with that key exists.

Both --dir and --key are required.`,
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
	c.Flags().StringVarP(&c.key,
		"key", "k", "",
		"effect key")

	return c
}

func (c *cmdEffectDelete) preRun() error {
	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	c.parsedKey, err = effects.ParseKey(c.key, "--key")
	if err != nil {
		return err
	}

	return nil
}

func (c *cmdEffectDelete) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	if err := client.DeleteEffect(context.Background(), selector, c.parsedKey); err != nil {
		return err
	}

	if c.common.json {
		return nil
	}

	_, err = fmt.Fprintf(console.Output, "Effect %d deleted\n", c.parsedKey)
	return err
}

// cmdEffectMove implements "effect move".

type cmdEffectMove struct {
	*cobra.Command

	common *commonFlags

	dir   string
	scope string
	key   string
	pos   int

	parsedDir   vsapi.FlowDirection
	parsedScope vsapi.FlowScope
	parsedKey   uint32
}

func newCmdEffectMove(common *commonFlags) *cmdEffectMove {
	c := &cmdEffectMove{common: common}
	c.Command = &cobra.Command{
		Use:     "move",
		Aliases: []string{"mv"},
		Short:   "Move an effect",
		Long: `Reorder an effect within the flow's effect chain.

Moves the effect identified by --key to the zero-based --pos. The move is not
atomic: it queries, deletes, then reinserts the effect, with no rollback if a
step fails.

--dir, --key, and --pos are all required.

Example:

    vive-ctl effect move --dir output --key 5 --pos 0`,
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
	c.Flags().StringVarP(&c.key,
		"key", "k", "",
		"effect key")
	c.Flags().IntVarP(&c.pos,
		"pos", "p", -1,
		"target position in effect chain")

	return c
}

func (c *cmdEffectMove) preRun() error {
	var err error

	c.parsedDir, err = effects.ParseDirection(c.dir)
	if err != nil {
		return err
	}

	c.parsedScope, err = effects.ParseScope(c.scope)
	if err != nil {
		return err
	}

	c.parsedKey, err = effects.ParseKey(c.key, "--key")
	if err != nil {
		return err
	}

	if c.pos == -1 {
		return fmt.Errorf("--pos is required")
	}

	return nil
}

func (c *cmdEffectMove) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	selector := vsapi.FlowSelector{
		Scope:     c.parsedScope,
		Direction: c.parsedDir,
	}

	// Non-atomic move: query -> delete -> insert.
	// No rollback on failure; this is intentional per design decision.
	cfg, err := client.QueryEffect(context.Background(), selector, c.parsedKey)
	if err != nil {
		return err
	}

	if err := client.DeleteEffect(context.Background(), selector, c.parsedKey); err != nil {
		return err
	}

	result, err := client.InsertEffect(context.Background(), selector, *cfg, uint32(c.pos))
	if err != nil {
		return err
	}

	return printEffectResult(c.common, result)
}
