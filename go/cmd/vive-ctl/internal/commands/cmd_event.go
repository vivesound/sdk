// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type cmdEvent struct {
	*cobra.Command

	receive *cmdEventReceive
}

func newCmdEvent(common *commonFlags) *cmdEvent {
	c := &cmdEvent{}
	c.Command = &cobra.Command{
		Use:     "event",
		Aliases: []string{"ev"},
		Short:   "Subscribe to events",
		Long: `Stream events from ViveEngine.

Events report changes in the engine's state, caused either by user actions such
as changing the configuration, or by the operating system, such as a device
being connected or disconnected.`,
		Args: cobra.NoArgs,
	}

	c.receive = newCmdEventReceive(common)
	c.AddCommand(c.receive.Command)

	return c
}

type cmdEventReceive struct {
	*cobra.Command

	common *commonFlags
	long   bool
}

func newCmdEventReceive(common *commonFlags) *cmdEventReceive {
	c := &cmdEventReceive{common: common}
	c.Command = &cobra.Command{
		Use:     "receive",
		Aliases: []string{"recv", "r"},
		Short:   "Receive events stream",
		Long: `Receive events from ViveEngine until interrupted (Ctrl+C).

Streams engine events, printing each as it arrives until interrupted. Each event
carries a code identifying what changed; read the new state through the relevant
command.

Use --long for detailed output or --json for machine-readable output.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().BoolVarP(&c.long,
		"long", "l", false,
		"enable long output format")

	return c
}

func (c *cmdEventReceive) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel(errors.New("interrupted"))
	}()

	eventChan, errChan := client.ReceiveEvents(ctx)

	printer := newEventPrinter(c.common, c.long)

	for eventChan != nil || errChan != nil {
		select {
		case event, ok := <-eventChan:
			if !ok {
				eventChan = nil
			} else if err := printer.printEvent(event); err != nil {
				return err
			}

		case err, ok := <-errChan:
			if !ok {
				errChan = nil
			} else if err != nil {
				return err
			}
		}
	}
	return nil
}

type eventPrinter struct {
	common *commonFlags
	long   bool
}

func newEventPrinter(common *commonFlags, long bool) *eventPrinter {
	return &eventPrinter{common: common, long: long}
}

func (p *eventPrinter) printEvent(event vsapi.Event) error {
	if p.common.json {
		return console.PrintJSON(event, console.OneLine)
	}

	if p.long {
		return console.PrintTemplate(eventTemplate, event)
	}

	timestamp := event.Time.Local().Format("2006-01-02 15:04:05.000")

	_, err := fmt.Fprintf(console.Output, "[%s] %s\n",
		timestamp, event.Code.String())
	return err
}

const eventTemplate = `* {{"Code" | key}}:  {{.Code.String | value}}
  {{"Time" | key}}:  {{.Time | timestamp}}

`
