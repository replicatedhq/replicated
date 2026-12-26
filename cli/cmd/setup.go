package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/replicatedhq/replicated/cli/cmd/imagepolicy"
	replicatedcache "github.com/replicatedhq/replicated/pkg/cache"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/client"
	"github.com/replicatedhq/replicated/pkg/credentials"
	"github.com/replicatedhq/replicated/pkg/version"
	"github.com/spf13/cobra"
)

// prepare only runs for the selected command. Local commands, help and
// documentation do not open the cache or load credentials.
func (r *Commands) prepare(cmd *cobra.Command, need cmdutil.Requirement) (err error) {
	deps := r.Dependencies
	if cmd.SilenceErrors {
		defer func() { cmdutil.PrintIfError(cmd, err) }()
	}
	deps.ResolveOutputFormat(cmd)
	switch deps.OutputFormat {
	case "table", "json", "wide":
	default:
		return errors.Errorf("unsupported --output %q (use table, json or wide)", deps.OutputFormat)
	}
	if need == cmdutil.WithLint {
		// Explicit local lint reads manifests directly. RunLocal consumes no app or cache.
		if os.Getenv("REPLICATED_RELEASE_VALIDATION_V2") == "1" && !cmd.Flags().Changed("file") && !cmd.Flags().Changed("dir") && !cmd.Flags().Changed("chart") {
			return nil
		}
		need = cmdutil.WithApp
	}
	if need != cmdutil.WithAPI && deps.Cache == nil {
		deps.Cache, err = replicatedcache.InitCache()
		if err != nil {
			return errors.Wrap(err, "initialize cache")
		}
	}
	if need == cmdutil.WithCache {
		return nil
	}
	if err := r.setupAPIs(); err != nil {
		return err
	}
	switch need {
	case cmdutil.WithPolicyApp:
		return imagepolicy.New(deps).ResolveImageAccessPolicyApp(cmd, deps.ResolveAppSlugOrID(deps.AppSelector))
	case cmdutil.WithApp:
		return r.setupApp(cmd)
	case cmdutil.WithAPI, cmdutil.WithCachedAPI:
		return nil
	default:
		return errors.Errorf("unknown command requirement %q", need)
	}
}

func (r *Commands) setupAPIs() error {
	deps := r.Dependencies
	if deps.KotsAPI != nil {
		return nil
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

func (r *Commands) setupApp(cmd *cobra.Command) error {
	deps := r.Dependencies
	deps.AppSelector = deps.ResolveAppSlugOrID(deps.AppSelector)
	if deps.AppSelector == "" {
		return nil
	}
	// Slugs can identify different apps on different origins. Only reuse IDs.
	app, err := deps.Cache.GetAppByID(deps.AppSelector)
	if err != nil {
		return errors.Wrap(err, "get app from cache")
	}
	if app == nil {
		app, err = deps.KotsAPI.GetApp(cmd.Context(), deps.AppSelector, true)
		if err != nil {
			return errors.Wrap(err, "get app")
		}
		if err := deps.Cache.SetApp(app); err != nil {
			return errors.Wrap(err, "set app in cache")
		}
	}
	deps.AppID, deps.AppSlug = app.ID, app.Slug
	return nil
}
