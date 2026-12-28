package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/cmd/imagepolicy"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/api"
	replicatedcache "github.com/replicatedhq/replicated/pkg/cache"
	"github.com/replicatedhq/replicated/pkg/credentials"
	"github.com/replicatedhq/replicated/pkg/version"
	"github.com/spf13/cobra"
)

// prepare only runs for the selected command. Local commands, help and
// documentation do not open the cache or load credentials.
func (r *Commands) prepare(cmd *cobra.Command, need cmdutil.Requirement) (err error) {
	if cmd.SilenceErrors {
		defer func() { cmdutil.PrintIfError(cmd, err) }()
	}
	r.ResolveOutputFormat(cmd)
	switch r.OutputFormat {
	case "table", "json":
	case "wide":
		if !cmdutil.SupportsWide(cmd) {
			return errors.Errorf("%s supports --output table or json", cmd.CommandPath())
		}
	default:
		return errors.Errorf("unsupported --output %q (use table, json or wide)", r.OutputFormat)
	}
	if r.Quiet {
		if cmd.Flags().Changed("output") {
			return errors.New("choose either --quiet or --output")
		}
		for _, name := range []string{"dry-run", "no-upload"} {
			if v, _ := cmd.Flags().GetBool(name); v {
				return errors.Errorf("--quiet requires a created identifier and cannot be used with --%s", name)
			}
		}
		r.OutputFormat = "table"
	}
	if need == cmdutil.WithLint {
		// Explicit local lint reads manifests directly. RunLocal consumes no app or cache.
		if os.Getenv("REPLICATED_RELEASE_VALIDATION_V2") == "1" && !cmd.Flags().Changed("file") && !cmd.Flags().Changed("dir") && !cmd.Flags().Changed("chart") {
			return nil
		}
		need = cmdutil.WithApp
	}
	if need != cmdutil.WithAPI && r.Cache == nil {
		r.Cache, err = replicatedcache.InitCache()
		if err != nil {
			return errors.Wrap(err, "initialize cache")
		}
	}
	if need == cmdutil.WithCache {
		return nil
	}
	if err := r.setupAPI(); err != nil {
		return err
	}
	// Print update info from cache, then start background update for next time
	if !r.Quiet && r.OutputFormat != "json" && !r.NonInteractive && os.Getenv("CI") == "" && cmdutil.IsTerminalOutput(r.Stderr) {
		version.PrintUpgradeTo(r.Stderr)
		version.Updates{Debug: r.Debug}.CheckForUpdatesInBackground(version.Version(), "replicatedhq/replicated/cli")
	}

	switch need {
	case cmdutil.WithPolicyApp:
		return imagepolicy.New(&r.IOStreams, &r.Remote, &r.Application).ResolveImageAccessPolicyApp(cmd, r.ResolveAppSlugOrID(r.AppSelector))
	case cmdutil.WithApp:
		return r.setupApp(cmd)
	case cmdutil.WithAPI, cmdutil.WithCachedAPI:
		return nil
	default:
		return errors.Errorf("unknown command requirement %q", need)
	}
}

func (r *Commands) setupAPI() error {
	if r.API != nil {
		return nil
	}
	if r.Token == "" {
		// Try to load profile from --profile flag, then default profile
		var profileName string
		if r.Profile != "" {
			// Command-line flag takes precedence
			profileName = r.Profile
		} else {
			// Fall back to default profile from ~/.replicated/config.yaml
			defaultProfileName, err := credentials.GetDefaultProfile()
			if err == nil && defaultProfileName != "" {
				profileName = defaultProfileName
			}
		}
		// Get credentials with profile support
		creds, err := credentials.GetCredentialsWithProfile(profileName)
		if err != nil {
			if err == credentials.ErrCredentialsNotFound || err == credentials.ErrProfileNotFound {
				msg := "Please provide your API token or log in with `replicated login`"
				if profileName != "" {
					msg = fmt.Sprintf("%s (profile '%s' not found; run `replicated profile add %s --token=<your-token>`)", msg, profileName, profileName)
				}
				return errors.New(msg)
			}
			return errors.Wrap(err, "get current credentials")
		}

		r.Token = creds.APIToken

		// If using a profile, resolve origins (namespace-based or explicit)
		if creds.IsProfile && profileName != "" {
			origins, err := credentials.ResolveOriginsFromProfileName(profileName)
			if err == nil {
				// Use resolved vendor API origin
				r.PlatformOrigin = strings.TrimRight(origins.VendorAPI, "/")
				if origins.Registry != "" {
					r.RegistryOrigin = strings.TrimRight(origins.Registry, "/")
				}
				if origins.Linter != "" {
					r.LinterOrigin = origins.Linter
				}

				if r.Debug {
					if origins.UsingNamespace {
						fmt.Fprintf(r.Stderr, "[DEBUG] Using namespace-based origins\n")
					}
					fmt.Fprintf(r.Stderr, "[DEBUG] Vendor API origin: %s\n", r.PlatformOrigin)
					fmt.Fprintf(r.Stderr, "[DEBUG] Registry origin: %s\n", origins.Registry)
					fmt.Fprintf(r.Stderr, "[DEBUG] Linter origin: %s\n", origins.Linter)
				}
			}
		}

		// If running inside a CMX VM, use the api_url from the MMDS so the CLI
		// talks to the same vendor-api instance that issued the token. Only
		// applies when REPLICATED_API_ORIGIN is not explicitly set by the user.
		if creds.IsCMX && creds.APIOrigin != "" && os.Getenv("REPLICATED_API_ORIGIN") == "" {
			r.PlatformOrigin = strings.TrimRight(creds.APIOrigin, "/")
			if r.Debug {
				fmt.Fprintf(r.Stderr, "[DEBUG] Using CMX MMDS vendor API origin: %s\n", r.PlatformOrigin)
			}
		}

		if r.Debug {
			fmt.Fprintf(r.Stderr, "[DEBUG] Platform API origin: %s\n", r.PlatformOrigin)
		}
	}

	r.API = api.New(r.PlatformOrigin, r.Token)
	r.API.LinterOrigin = r.LinterOrigin
	if r.Debug {
		r.API.DebugWriter = r.Stderr
	}

	return nil
}

func (r *Commands) setupApp(cmd *cobra.Command) error {
	r.AppSelector = r.ResolveAppSlugOrID(r.AppSelector)
	if r.AppSelector == "" {
		return nil
	}
	// Slugs can identify different apps on different origins. Only reuse IDs.
	app, err := r.Cache.GetAppByID(r.AppSelector)
	if err != nil {
		return errors.Wrap(err, "get app from cache")
	}
	if app == nil {
		app, err = r.API.GetApp(cmd.Context(), r.AppSelector, true)
		if err != nil {
			return errors.Wrap(err, "get app")
		}
		if err := r.Cache.SetApp(app); err != nil {
			return errors.Wrap(err, "set app in cache")
		}
	}
	r.AppID, r.AppSlug = app.ID, app.Slug
	return nil
}
