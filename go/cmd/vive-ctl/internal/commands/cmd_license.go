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

type cmdLicense struct {
	*cobra.Command

	status     *cmdLicenseStatus
	activate   *cmdLicenseActivate
	deactivate *cmdLicenseDeactivate
}

func newCmdLicense(common *commonFlags) *cmdLicense {
	c := &cmdLicense{}
	c.Command = &cobra.Command{
		Use:     "license",
		Aliases: []string{"lic"},
		Short:   "Manage license activation",
		Long: `Query activation status, activate and deactivate license.

Licensing controls whether the engine may run audio processing, and the license
type governs which features are available. A successful activation is
persistent: it survives restarts until the license expires, is revoked, or is
deactivated.`,
		Args: cobra.NoArgs,
	}

	c.status = newCmdLicenseStatus(common)
	c.activate = newCmdLicenseActivate(common)
	c.deactivate = newCmdLicenseDeactivate(common)

	c.AddCommand(c.status.Command)
	c.AddCommand(c.activate.Command)
	c.AddCommand(c.deactivate.Command)

	return c
}

type cmdLicenseStatus struct {
	*cobra.Command

	common *commonFlags
}

func newCmdLicenseStatus(common *commonFlags) *cmdLicenseStatus {
	c := &cmdLicenseStatus{common: common}
	c.Command = &cobra.Command{
		Use:     "status",
		Aliases: []string{"st"},
		Short:   "Get license status",
		Long: `Retrieve the current license state from ViveEngine.

Reports the activation type and, when a license is active, its full or trial
activation details, without changing the license.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	return c
}

func (c *cmdLicenseStatus) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	state, err := client.GetLicense(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get license state: %w", err)
	}

	if c.common.json {
		return console.PrintJSON(state, console.Indented)
	}

	return console.PrintTemplate(licenseStatusTemplate, state)
}

type cmdLicenseActivate struct {
	*cobra.Command

	common *commonFlags

	trial    bool
	key      string
	email    string
	password string
}

func newCmdLicenseActivate(common *commonFlags) *cmdLicenseActivate {
	c := &cmdLicenseActivate{common: common}
	c.Command = &cobra.Command{
		Use:     "activate",
		Aliases: []string{"act", "a"},
		Short:   "Activate license",
		Long: `Activate ViveEngine license using either --trial, --key, or --email.

Contacts the licensing service and may take noticeably longer than other
commands. A successful activation persists across restarts.

Exactly one activation method is required. With --email a password is also
needed: it is taken from --password, or read from the terminal when --password
is omitted or set to "-". Likewise --key reads the key from the terminal when
given no value or "-".

Examples:

    vive-ctl license activate --trial
    vive-ctl license activate --key XXXX-XXXX-XXXX
    vive-ctl license activate --key -
    vive-ctl license activate --email user@example.com --password secret`,
		Args: cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error { return c.preRun() },
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	c.Flags().BoolVarP(&c.trial,
		"trial", "t", false,
		"activate trial license")
	c.Flags().StringVarP(&c.key,
		"key", "k", "",
		"activate with license key (read from stdin if \"-\" or no value)")
	c.Flags().StringVarP(&c.email,
		"email", "e", "",
		"activate with user email (also needs password)")
	c.Flags().StringVarP(&c.password,
		"password", "p", "",
		"password for email activation (read from stdin if \"-\" or omitted)")

	c.Flags().Lookup("key").NoOptDefVal = "-"

	return c
}

func (c *cmdLicenseActivate) preRun() error {
	methodCount := 0
	if c.Flags().Changed("trial") {
		methodCount++
	}
	if c.Flags().Changed("key") {
		methodCount++
	}
	if c.Flags().Changed("email") {
		methodCount++
	}

	if methodCount == 0 {
		return fmt.Errorf("must specify one of: --trial, --key, or --email")
	}
	if methodCount > 1 {
		return fmt.Errorf("only one activation method allowed: --trial, --key, or --email")
	}

	return nil
}

func (c *cmdLicenseActivate) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	var state *vsapi.LicenseState

	// Trial activation
	if c.Flags().Changed("trial") {
		state, err = client.ActivateTrial(context.Background())
		if err != nil {
			return fmt.Errorf("failed to activate trial: %w", err)
		}
	} else if c.Flags().Changed("key") {
		// Key activation
		key := c.key
		if key == "" || key == "-" {
			key, err = console.ReadSecret("Enter activation key: ")
			if err != nil {
				return fmt.Errorf("failed to read activation key: %w", err)
			}
		}
		state, err = client.ActivateWithKey(context.Background(), key)
		if err != nil {
			return fmt.Errorf("failed to activate with key: %w", err)
		}
	} else if c.Flags().Changed("email") {
		// Credentials activation
		email, password := c.email, c.password
		if password == "" || password == "-" {
			password, err = console.ReadSecret("Enter password: ")
			if err != nil {
				return fmt.Errorf("failed to read password: %w", err)
			}
		}
		state, err = client.ActivateWithCreds(context.Background(), email, password)
		if err != nil {
			return fmt.Errorf("failed to activate with credentials: %w", err)
		}
	} else {
		return fmt.Errorf("unexpected error: no activation method processed")
	}

	if c.common.json {
		return console.PrintJSON(state, console.Indented)
	}

	return console.PrintTemplate(licenseStatusTemplate, state)
}

type cmdLicenseDeactivate struct {
	*cobra.Command

	common *commonFlags
}

func newCmdLicenseDeactivate(common *commonFlags) *cmdLicenseDeactivate {
	c := &cmdLicenseDeactivate{common: common}
	c.Command = &cobra.Command{
		Use:     "deactivate",
		Aliases: []string{"deact", "d"},
		Short:   "Deactivate license",
		Long: `Deactivate the current ViveEngine license.

Releases the current activation so it can be used on another computer. The
engine stops audio processing until a license is activated again.`,
		Args: cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return c.run() },
	}

	return c
}

func (c *cmdLicenseDeactivate) run() error {
	client, err := connectClient(c.common)
	if err != nil {
		return err
	}
	defer closeClient(client)

	state, err := client.DeactivateLicense(context.Background())
	if err != nil {
		return fmt.Errorf("failed to deactivate license: %w", err)
	}

	if c.common.json {
		return console.PrintJSON(state, console.Indented)
	}

	return console.PrintTemplate(licenseStatusTemplate, state)
}

// nolint
const licenseStatusTemplate = `{{"* Activation state" | title}}:
{{"    Type" | key}}:   {{.Type.String | value}}
{{- if .FullActivation}}
{{"    Usage" | key}}:  {{.FullActivation.UsedActivations}} used, {{.FullActivation.AvailableActivations}} available
{{- end}}
{{- if .TrialActivation}}
{{- if .TrialActivation.ExpirationDate}}

{{"* Activation times" | title}}:
{{"    Expiration" | key}}:  {{.TrialActivation.ExpirationDate | datetime}}
{{- end}}
{{- end}}
{{- if .FullActivation}}
{{- if or .FullActivation.IssueDate .FullActivation.ActivationDate .FullActivation.ExpirationDate}}

{{"* Activation times" | title}}:
{{- if .FullActivation.IssueDate}}
{{"    Issue" | key}}:       {{.FullActivation.IssueDate | datetime}}
{{- end}}
{{- if .FullActivation.ActivationDate}}
{{"    Activation" | key}}:  {{.FullActivation.ActivationDate | datetime}}
{{- end}}
{{- if .FullActivation.ExpirationDate}}
{{"    Expiration" | key}}:  {{.FullActivation.ExpirationDate | datetime}}
{{- end}}
{{- end}}
{{- end}}
`
