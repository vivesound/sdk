// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"fmt"

	"github.com/gavv/cobradoc"
	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

const (
	manualFormatMarkdown = "markdown"
	manualFormatTroff    = "troff"
)

type cmdManual struct {
	*cobra.Command

	format string
	title  string
}

func newCmdManual() *cmdManual {
	c := &cmdManual{}
	c.Command = &cobra.Command{
		Use:     "manual",
		Aliases: []string{"man"},
		Short:   "Generate command manual",
		Long: `Generate manual for vive-ctl commands in markdown or troff (man page) format.

Writes a single document covering all commands to standard output. Use --format
markdown (the default) for documentation, or --format troff for a man page.
Use --title to override the document title.

Example:

    vive-ctl manual --format troff > vive-ctl.1`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run(cmd) },
	}

	c.Flags().StringVarP(&c.format,
		"format", "f", manualFormatMarkdown,
		"output format: markdown or troff")
	c.Flags().StringVarP(&c.title,
		"title", "t", "",
		"document title")

	return c
}

func (c *cmdManual) preRun() error {
	switch c.format {
	case manualFormatMarkdown, manualFormatTroff:
		return nil
	default:
		return fmt.Errorf("invalid --format %q: must be markdown or troff", c.format)
	}
}

func (c *cmdManual) run(cmd *cobra.Command) error {
	root := cmd.Root()

	var format cobradoc.Format
	switch c.format {
	case manualFormatMarkdown:
		format = cobradoc.Markdown
	case manualFormatTroff:
		format = cobradoc.Troff
	}

	// Most fields are left empty so cobradoc derives them from the command
	// tree; they are set explicitly to satisfy exhaustruct.
	return cobradoc.WriteDocument(console.Output, root, format, cobradoc.Options{
		SectionNumber:    "1",
		Name:             root.Name(),
		Date:             "",
		Language:         "",
		Header:           c.title,
		Footer:           "",
		ShortDescription: "",
		LongDescription:  "",
		ExtraSections:    nil,
		HideCommands:     nil,
		HideParents:      true,
		HideCompletion:   false,
		HideHelp:         true,
		RenderHierarchy:  true,
	})
}
