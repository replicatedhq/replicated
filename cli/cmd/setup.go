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
	case "table", "json", "wide":
	default:
		return errors.Errorf("unsupported --output %q (use table, json or wide)", r.OutputFormat)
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
	version.PrintUpgradeTo(r.Stderr)
	version.Updates{Debug: r.Debug}.CheckForUpdatesInBackground(version.Version(), "replicatedhq/replicated/cli")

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
	settings, err := r.localSettings()
	if err != nil {
		return errors.Wrap(err, "load configuration")
	}
	if settings.token == "" {
		creds, err := credentials.MachineCredentials()
		if err != nil {
			if r.Profile != "" {
				return errors.Errorf("No token for profile %q. Run replicated profile list to check your profiles", r.Profile)
			}
			return errors.New("Please provide your API token or log in with `replicated login`")
		}
		settings.token = creds.APIToken
		if creds.APIOrigin != "" && os.Getenv("REPLICATED_API_ORIGIN") == "" {
			settings.origin = strings.TrimRight(creds.APIOrigin, "/")
		}
	}
	r.Token, r.PlatformOrigin, r.RegistryOrigin, r.LinterOrigin = settings.token, settings.origin, settings.registry, settings.linter
	if r.Debug {
		fmt.Fprintf(r.Stderr, "[DEBUG] Vendor API origin: %s\n", safeOrigin(settings.origin))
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
