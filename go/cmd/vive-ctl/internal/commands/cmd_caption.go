// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/vsctl"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
)

type cmdCaption struct {
	*cobra.Command

	receive   *cmdCaptionReceive
	configure *cmdCaptionConfigure
}

func newCmdCaption(common *commonFlags) *cmdCaption {
	c := &cmdCaption{}
	c.Command = &cobra.Command{
		Use:     "caption",
		Aliases: []string{"cap"},
		Short:   "Live captions",
		Long: `Real-time speech-to-text.

Captioning transcribes speech in an audio stream into live text captions. It is
enabled by adding a captioning effect to a flow's effect chain; these
subcommands select the provider and stream the resulting captions.`,
		Args: cobra.NoArgs,
	}

	c.receive = newCmdCaptionReceive(common)
	c.configure = newCmdCaptionConfigure(common)

	c.AddCommand(c.receive.Command)
	c.AddCommand(c.configure.Command)

	return c
}

type cmdCaptionReceive struct {
	*cobra.Command

	common *commonFlags
	device string
	long   bool
}

func newCmdCaptionReceive(common *commonFlags) *cmdCaptionReceive {
	c := &cmdCaptionReceive{common: common}
	c.Command = &cobra.Command{
		Use:     "receive",
		Aliases: []string{"recv", "r"},
		Short:   "Receive captions",
		Long: `Receive captions from ViveEngine until interrupted (Ctrl+C).

Streams captions from every flow that has captioning enabled, printing each as
it arrives until interrupted. Captions include partial results, refined while a
phrase is spoken, followed by a final result.

Use --device to show only captions from one device UID, --long for detailed
output, or --json for machine-readable output.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().StringVarP(&c.device,
		"device", "d", "",
		"filter captions by device UID")
	c.Flags().BoolVarP(&c.long,
		"long", "l", false,
		"enable long output format")

	return c
}

func (c *cmdCaptionReceive) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	printer, err := newCaptionPrinter(ctx, client, c.common, c.long)
	if err != nil {
		return err
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel(errors.New("interrupted"))
	}()

	captionChan, errChan := client.ReceiveCaptions(ctx)

	for captionChan != nil || errChan != nil {
		select {
		case caption, ok := <-captionChan:
			if !ok {
				captionChan = nil
			} else {
				if c.device != "" &&
					caption.DeviceUID != c.device {
					continue
				}

				if err := printer.printCaption(caption); err != nil {
					return err
				}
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

const captionTemplate = `* {{"Timecode" | key}}:  {{.Timecode | timecode | value}}
  {{"Device" | key}}:    {{.DeviceTitle | dimmed}}
  {{"Speaker" | key}}:   {{.Speaker | accented}}
  {{"Partial" | key}}:   {{.IsPartial}}
  {{"Text" | key}}:      {{.Text}}

`

type captionPrinter struct {
	ctx         context.Context
	client      *vsctl.EngineClient
	common      *commonFlags
	deviceCache map[string]string
	ttyFlag     bool
	partialFlag bool
	long        bool
}

func newCaptionPrinter(
	ctx context.Context,
	client *vsctl.EngineClient,
	common *commonFlags,
	long bool,
) (*captionPrinter, error) {
	p := &captionPrinter{
		ctx:         ctx,
		client:      client,
		common:      common,
		deviceCache: make(map[string]string),
		ttyFlag:     console.IsTerminal(),
		partialFlag: false,
		long:        long,
	}

	if err := p.updateDeviceCache(); err != nil {
		rootLog.Warningf("failed to enumerate devices: %v", err)
	}

	return p, nil
}

func (p *captionPrinter) updateDeviceCache() error {
	devices, err := p.client.ListDevices(p.ctx)
	if err != nil {
		return err
	}

	for _, device := range devices {
		p.deviceCache[device.UID] = device.DisplayName
	}

	return nil
}

func (p *captionPrinter) getDeviceName(uid string) string {
	if name := p.deviceCache[uid]; name != "" {
		return name
	}

	if err := p.updateDeviceCache(); err != nil {
		rootLog.Warningf("failed to update device cache: %v", err)
		return ""
	}

	return p.deviceCache[uid]
}

func (p *captionPrinter) printCaption(caption vsapi.Caption) error {
	if p.common.json {
		return console.PrintJSON(caption, console.OneLine)
	}

	if p.long {
		return p.printLong(caption)
	}

	return p.printShort(caption)
}

func (p *captionPrinter) printLong(caption vsapi.Caption) error {
	deviceName := p.getDeviceName(caption.DeviceUID)
	if deviceName == "" {
		deviceName = "Unknown Device"
	}

	view := struct {
		vsapi.Caption
		DeviceTitle string
	}{
		Caption:     caption,
		DeviceTitle: fmt.Sprintf("%s (%s)", caption.DeviceUID, deviceName),
	}

	return console.PrintTemplate(captionTemplate, view)
}

func (p *captionPrinter) printShort(caption vsapi.Caption) error {
	if p.ttyFlag && p.partialFlag {
		if err := console.EraseLine(); err != nil {
			return err
		}
	}

	p.partialFlag = caption.IsPartial

	var b strings.Builder

	fmt.Fprintf(&b, "[%s] ", formatTimecode(caption.Timecode))

	if caption.Speaker != "" {
		fmt.Fprintf(&b, "%s: ", caption.Speaker)
	}

	fmt.Fprintf(&b, "%s", washText(caption.Text))

	if caption.IsPartial {
		fmt.Fprintf(&b, " [...]")
	}

	_, err := fmt.Fprintln(console.Output, b.String())
	return err
}

func formatTimecode(d time.Duration) string {
	d = d.Truncate(time.Second)

	hh := int(d.Hours())
	mm := int(d.Minutes()) % 60
	ss := int(d.Seconds()) % 60

	return fmt.Sprintf("%02d:%02d:%02d", hh, mm, ss)
}

var wsRegex = regexp.MustCompile(`\s+`)

func washText(text string) string {
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	text = wsRegex.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	return text
}

type cmdCaptionConfigure struct {
	*cobra.Command

	common       *commonFlags
	provider     string
	awsAccessKey string
	awsSecretKey string

	parsedProvider vsapi.CaptionsProvider
}

func newCmdCaptionConfigure(common *commonFlags) *cmdCaptionConfigure {
	c := &cmdCaptionConfigure{common: common}
	c.Command = &cobra.Command{
		Use:     "configure",
		Aliases: []string{"conf", "c"},
		Short:   "Configure captioning",
		Long: `Configure captioning provider and credentials.

Selects the captioning provider. The "billed" provider uses the built-in service
and needs no credentials. The "byoc" provider (Bring Your Own Cloud) uses your
own cloud account and requires credentials.

--provider is required. --aws-access-key and --aws-secret-key are required for
"byoc" and must not be used with "billed".

Example:

    vive-ctl caption configure --provider billed
    vive-ctl caption configure --provider byoc \
        --aws-access-key KEY --aws-secret-key SECRET`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().StringVarP(&c.provider,
		"provider", "p", "",
		"captioning provider: billed or byoc")
	c.Flags().StringVar(&c.awsAccessKey,
		"aws-access-key", "",
		"AWS access key (BYOC only)")
	c.Flags().StringVar(&c.awsSecretKey,
		"aws-secret-key", "",
		"AWS secret key (BYOC only)")

	return c
}

func (c *cmdCaptionConfigure) preRun() error {
	var err error
	c.parsedProvider, err = parseCaptionsProvider(c.provider)
	if err != nil {
		return err
	}

	switch c.parsedProvider {
	case vsapi.CaptionsProviderBYOC:
		if c.awsAccessKey == "" {
			return fmt.Errorf("--aws-access-key is required for byoc provider")
		}
		if c.awsSecretKey == "" {
			return fmt.Errorf("--aws-secret-key is required for byoc provider")
		}
	case vsapi.CaptionsProviderBilled:
		if c.awsAccessKey != "" {
			return fmt.Errorf("--aws-access-key cannot be used with billed provider")
		}
		if c.awsSecretKey != "" {
			return fmt.Errorf("--aws-secret-key cannot be used with billed provider")
		}
	}

	return nil
}

func (c *cmdCaptionConfigure) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	config := vsapi.CaptionsConfig{
		Provider: c.parsedProvider,
		ByocAuth: nil,
	}
	if c.parsedProvider == vsapi.CaptionsProviderBYOC {
		config.ByocAuth = &vsapi.CaptionsAuth{
			AWSAccessKey: c.awsAccessKey,
			AWSSecretKey: c.awsSecretKey,
		}
	}

	result, err := client.ConfigureCaptions(context.Background(), config)
	if err != nil {
		return err
	}

	if c.common.json {
		return printCaptionsConfigJSON(result)
	}
	return printCaptionsConfig(result)
}

func parseCaptionsProvider(p string) (vsapi.CaptionsProvider, error) {
	switch p {
	case "billed":
		return vsapi.CaptionsProviderBilled, nil
	case "byoc":
		return vsapi.CaptionsProviderBYOC, nil
	default:
		return 0, fmt.Errorf("invalid --provider %q: must be billed or byoc", p)
	}
}

func printCaptionsConfigJSON(config *vsapi.CaptionsConfig) error {
	if config == nil {
		return console.PrintJSON(vsapi.CaptionsConfig{}, console.Indented)
	}
	return console.PrintJSON(config, console.Indented)
}

func printCaptionsConfig(config *vsapi.CaptionsConfig) error {
	provider := "billed"
	byoc := "(none)"
	if config != nil {
		provider = strings.ToLower(config.Provider.String())
		if config.ByocAuth != nil {
			byoc = "configured"
		}
	}

	_, err := fmt.Fprintf(console.Output,
		"Provider: %s\nBYOC:     %s\n", provider, byoc)
	return err
}
