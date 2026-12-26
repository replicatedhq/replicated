package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/client"
	"github.com/replicatedhq/replicated/pkg/credentials"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/replicatedhq/replicated/pkg/version"
	"github.com/spf13/cobra"
)

func (r *Commands) setupAPIs(cmd *cobra.Command, args []string) error {
	deps := r.Dependencies
	deps.ResolveOutputFormat(cmd)
	switch deps.OutputFormat {
	case "table", "json", "wide":
	default:
		return errors.Errorf("unsupported --output %q (use table, json or wide)", deps.OutputFormat)
	}
	if deps.Token == "" {
		// Try to load profile from --profile flag, then default profile
		var profileName string
		if deps.Profile != "" {
			// Command-line flag takes precedence
			profileName = deps.Profile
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

		deps.Token = creds.APIToken

		// If using a profile, resolve origins (namespace-based or explicit)
		if creds.IsProfile && profileName != "" {
			origins, err := credentials.ResolveOriginsFromProfileName(profileName)
			if err == nil {
				// Use resolved vendor API origin
				deps.PlatformOrigin = strings.TrimRight(origins.VendorAPI, "/")
				if origins.Registry != "" {
					deps.RegistryOrigin = strings.TrimRight(origins.Registry, "/")
				}
				if origins.Linter != "" {
					deps.LinterOrigin = origins.Linter
				}
				if origins.KurlSH != "" {
					deps.KurlOrigin = origins.KurlSH
				}

				if deps.Debug {
					if origins.UsingNamespace {
						fmt.Fprintf(deps.Stderr, "[DEBUG] Using namespace-based origins\n")
					}
					fmt.Fprintf(deps.Stderr, "[DEBUG] Vendor API origin: %s\n", deps.PlatformOrigin)
					fmt.Fprintf(deps.Stderr, "[DEBUG] Registry origin: %s\n", origins.Registry)
					fmt.Fprintf(deps.Stderr, "[DEBUG] Linter origin: %s\n", origins.Linter)
				}
			}
		}

		// If running inside a CMX VM, use the api_url from the MMDS so the CLI
		// talks to the same vendor-api instance that issued the token. Only
		// applies when REPLICATED_API_ORIGIN is not explicitly set by the user.
		if creds.IsCMX && creds.APIOrigin != "" && os.Getenv("REPLICATED_API_ORIGIN") == "" {
			deps.PlatformOrigin = strings.TrimRight(creds.APIOrigin, "/")
			if deps.Debug {
				fmt.Fprintf(deps.Stderr, "[DEBUG] Using CMX MMDS vendor API origin: %s\n", deps.PlatformOrigin)
			}
		}

		if deps.Debug {
			fmt.Fprintf(deps.Stderr, "[DEBUG] Platform API origin: %s\n", deps.PlatformOrigin)
		}
	}

	// allow override
	if os.Getenv("KURL_SH_ORIGIN") != "" {
		deps.KurlOrigin = os.Getenv("KURL_SH_ORIGIN")
	}

	deps.API = client.NewClient(deps.PlatformOrigin, deps.Token, deps.KurlOrigin)
	deps.KotsAPI = deps.API.KotsClient
	deps.KotsAPI.LinterOrigin = deps.LinterOrigin
	if deps.Debug {
		deps.KotsAPI.DebugWriter = deps.Stderr
	}
	deps.PlatformAPI = &deps.KotsAPI.HTTPClient

	// Print update info from cache, then start background update for next time
	version.PrintUpgradeTo(deps.Stderr)
	version.Updates{Debug: deps.Debug}.CheckForUpdatesInBackground(version.Version(), "replicatedhq/replicated/cli")

	return nil
}

func (r *Commands) setupApp(cmd *cobra.Command, args []string) (err error) {
	deps := r.Dependencies
	deps.ResolveOutputFormat(cmd)
	if cmd.SilenceErrors { // when SilenceErrors is set, command wants to use custom error printer
		defer func() {
			cmdutil.PrintIfError(cmd, err)
		}()
	}

	// release lint with REPLICATED_RELEASE_VALIDATION_V2=1 (local lint) reads
	// .replicated independently for lint config and doesn't need app context.
	// Skip .replicated app resolution only in that specific case to avoid
	// unnecessary API calls when the app slug in .replicated doesn't exist.
	isV2Lint := cmd.Name() == "lint" && cmd.Parent() != nil && cmd.Parent().Name() == "release" &&
		os.Getenv("REPLICATED_RELEASE_VALIDATION_V2") == "1" &&
		!cmd.Flags().Changed("file") && !cmd.Flags().Changed("dir") && !cmd.Flags().Changed("chart")

	// v2 lint runs locally and intentionally works without API credentials.
	if !isV2Lint {
		if err = r.setupAPIs(cmd, args); err != nil {
			return errors.Wrap(err, "set up APIs")
		}
	}
	if isV2Lint {
		if deps.AppSelector == "" {
			deps.AppSelector = os.Getenv("REPLICATED_APP")
		}
		if deps.AppSelector == "" && deps.Cache.DefaultApp != "" {
			deps.AppSelector = deps.Cache.DefaultApp
		}
	} else {
		deps.AppSelector = deps.ResolveAppSlugOrID(deps.AppSelector)
	}

	// attempt to load the app from cache
	if deps.AppSelector != "" {
		var app *types.App
		var err error
		if isV2Lint {
			// Local v2 lint intentionally works without an API. It is the only
			// path allowed to resolve an app slug from the origin-agnostic cache.
			app, err = deps.Cache.GetApp(deps.AppSelector)
		} else {
			// IDs are globally unique enough to cache. Slugs are not: the same
			// slug can identify different apps when switching API origins.
			app, err = deps.Cache.GetAppByID(deps.AppSelector)
		}
		if err != nil {
			return errors.Wrap(err, "get app from cache")
		}

		if app != nil {
			deps.AppID = app.ID
			deps.AppSlug = app.Slug
		}
	}

	if !isV2Lint && deps.AppSelector != "" && (deps.AppID == "" || deps.AppSlug == "") {
		app, err := deps.KotsAPI.GetApp(cmd.Context(), deps.AppSelector, true)
		if err != nil {
			return errors.Wrap(err, "get app")
		}

		if err := deps.Cache.SetApp(app); err != nil {
			return errors.Wrap(err, "set app in cache")
		}

		deps.AppID = app.ID
		deps.AppSlug = app.Slug
	}

	return nil
}
