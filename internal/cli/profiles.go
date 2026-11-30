package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/getlago/lago-cli/internal/apperr"
	"github.com/getlago/lago-cli/internal/config"
	"github.com/spf13/cobra"
)

func newProfileCommand(app *App) *cobra.Command {
	profile := &cobra.Command{Use: "profile", Short: "Manage configured Lago profiles"}
	profile.AddCommand(newProfileAddCommand(app))
	profile.AddCommand(newProfileDeleteCommand(app))
	profile.AddCommand(&cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List configured profiles without their API keys",
		Example: "  lago profile list\n  lago profile list --output json",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			path, err := config.DefaultPath()
			if err != nil {
				return apperr.Wrap(apperr.ExitGeneral, "resolve configuration path", err)
			}
			cfg, err := config.Load(path)
			if err != nil {
				return apperr.Wrap(apperr.ExitGeneral, "load configuration", err)
			}
			// The active profile follows the same precedence as config.Resolve, so the
			// marker names the profile the next command would actually use.
			active := firstNonBlank(app.profile, os.Getenv("LAGO_PROFILE"), cfg.CurrentProfile, "default")
			rows := make([]any, 0, len(cfg.Profiles))
			for _, name := range sortedStringKeys(cfg.Profiles) {
				p := cfg.Profiles[name]
				// The API key is never part of the row: listing profiles is something
				// people paste into tickets and screen shares.
				row := map[string]any{
					"name":         name,
					"active":       name == active,
					"region":       p.Region,
					"mode":         p.Mode,
					"api_url":      p.APIURL,
					"organization": firstNonBlank(p.Organization, p.OrganizationID),
				}
				if p.Insecure {
					row["insecure"] = true
				}
				rows = append(rows, row)
			}
			if len(rows) == 0 && app.outputMode() == "table" {
				fmt.Fprintln(app.Out, "No profiles configured. Run `lago profile add <name>` to create one.")
				return nil
			}
			return app.Renderer().Render(rows)
		},
	})
	return profile
}

// newProfileAddCommand is `lago init` with the profile name as an argument: the same
// prompts, credential check, and --use semantics, so the two never drift apart.
func newProfileAddCommand(app *App) *cobra.Command {
	cmd := newInitCommand(app)
	initPreRun := cmd.PreRun
	cmd.Use = "add NAME"
	cmd.Short = "Add or update a named profile and validate its credentials"
	cmd.Example = "  lago profile add staging\n" +
		"  lago profile add staging --api-key \"$LAGO_API_KEY\" --region eu --mode test --use"
	cmd.Args = cobra.ExactArgs(1)
	cmd.PreRun = nil
	cmd.PreRunE = func(c *cobra.Command, args []string) error {
		name := args[0]
		if err := validateProfileName(name); err != nil {
			return err
		}
		if app.profile != "" && app.profile != name {
			return apperr.New(apperr.ExitUsage, fmt.Sprintf("--profile %q conflicts with profile name %q", app.profile, name), "Pass the profile name once, as the argument.")
		}
		app.profile = name
		if initPreRun != nil {
			initPreRun(c, args)
		}
		return nil
	}
	return cmd
}

// newProfileDeleteCommand removes a profile and its stored API key from the local
// configuration. It never calls the API, so it works for a profile whose key was
// revoked, and it is gated like any other destructive command: --confirm NAME in
// scripts, a y/N prompt in a terminal.
func newProfileDeleteCommand(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete NAME",
		Aliases: []string{"remove", "rm"},
		Short:   "Delete a named profile and its stored API key",
		Long: "Delete a named profile and its stored API key from the local configuration.\n\n" +
			"Nothing is changed in Lago: the API key stays valid until it is revoked in the Lago app.\n" +
			"Deleting asks for confirmation; pass --confirm NAME in scripts. Deleting the current\n" +
			"profile leaves no profile current until one is selected again.",
		Example: "  lago profile delete staging\n  lago profile delete staging --confirm staging",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			path, err := config.DefaultPath()
			if err != nil {
				return apperr.Wrap(apperr.ExitGeneral, "resolve configuration path", err)
			}
			cfg, err := config.Load(path)
			if err != nil {
				return apperr.Wrap(apperr.ExitGeneral, "load configuration", err)
			}
			if _, exists := cfg.Profiles[name]; !exists {
				return apperr.New(apperr.ExitNotFound, fmt.Sprintf("profile %q does not exist", name), "Run `lago profile list` to see configured profiles.")
			}
			if app.dryRun {
				fmt.Fprintf(app.Out, "Would delete profile %q from %s.\n", name, path)
				return nil
			}
			if err := confirmProfileDelete(app, name); err != nil {
				return err
			}
			delete(cfg.Profiles, name)
			wasCurrent := cfg.CurrentProfile == name
			if wasCurrent {
				cfg.CurrentProfile = ""
			}
			if err := config.Save(path, cfg); err != nil {
				return apperr.Wrap(apperr.ExitGeneral, "save configuration", err)
			}
			fmt.Fprintf(app.Out, "Profile %q deleted.\n", name)
			if wasCurrent {
				fmt.Fprintf(app.Err, "%q was the current profile; no profile is current now. Pass --profile NAME or run `lago profile add NAME --use`.\n", name)
			}
			return nil
		},
	}
}

// confirmProfileDelete does not go through App.Confirm: that resolves credentials
// first, and deleting a broken or revoked profile must not require a working one.
func confirmProfileDelete(app *App, name string) error {
	if app.confirm == name {
		return nil
	}
	if app.confirm != "" {
		return apperr.New(apperr.ExitUsage, fmt.Sprintf("--confirm %q does not match profile %q", app.confirm, name), fmt.Sprintf("Pass --confirm %q.", name))
	}
	if !isInteractive(app) {
		return apperr.New(apperr.ExitUsage, fmt.Sprintf("confirmation required to delete profile %q", name), fmt.Sprintf("Pass --confirm %q or rerun in an interactive terminal.", name))
	}
	return promptProfileDelete(app.In, app.Err, name)
}

func promptProfileDelete(in io.Reader, errOut io.Writer, name string) error {
	fmt.Fprintf(errOut, "Delete profile %q and its stored API key? [y/N]: ", name)
	value, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return apperr.Wrap(apperr.ExitGeneral, "read confirmation", err)
	}
	if answer := strings.ToLower(strings.TrimSpace(value)); answer != "y" && answer != "yes" {
		return apperr.New(apperr.ExitUsage, "operation cancelled", "No changes were made.")
	}
	return nil
}
