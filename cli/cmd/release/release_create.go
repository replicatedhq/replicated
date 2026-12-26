package release

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/tools"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/downloader"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/registry"
)

const (
	defaultYAMLDir = "manifests"
)

type createOptions struct {
	*Commands
	YAMLDir                     string
	Chart                       string
	Promote                     string
	PromoteRequired             bool
	PromoteNotes                string
	PromoteVersion              string
	PromoteEnsureChannel        bool
	Lint                        bool
	FailOn                      string
	AutoDefaults                bool
	AutoDefaultsAccept          bool
	OutputDir                   string
	NoUpload                    bool
	PromoteWaitForAirgap        bool
	PromoteWaitForAirgapTimeout time.Duration
}

func (c *Commands) InitReleaseCreate(parent *cobra.Command) {
	r := &createOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "create",
		Args:  cmdutil.NoPositionalArgs,
		Short: "Create a new release",
		Long: `Create a new release by providing application manifests for the next release in
your sequence.

If no flags are provided, the command will automatically use the configuration from
.replicated file in the current directory (or parent directories). The config should
specify charts and manifests to include. Charts are packaged automatically without
requiring the Helm CLI. Manifests are collected using glob patterns.`,
		Example: `# .replicated config:
appSlug: "my-app"
charts:
  - path: ./chart
manifests:
  - ./manifests/*.yaml

# With this config, simply run:
replicated release create --version 1.0.0 --promote-to Unstable

# To mark a release as required during upgrades:
replicated release create --version 1.0.0 --promote-to Unstable --required`,
		SilenceUsage:  false,
		SilenceErrors: true, // this command uses custom error printing
	}

	parent.AddCommand(cmd)
	cmdutil.InputAliases(cmd)

	cmd.Flags().StringVar(&r.YAMLDir, "dir", "", "Directory containing release manifests.")
	cmd.Flags().StringVar(&r.Chart, "chart", "", "Helm chart to create the release from. Cannot be used with --dir.")
	cmd.Flags().StringVar(&r.Promote, "promote", "", "Channel name (case sensitive) or id to promote this release to")
	cmd.Flags().StringVar(&r.PromoteNotes, "release-notes", "", "When used with --promote-to <channel>, sets the **markdown** release notes")
	cmd.Flags().StringVar(&r.PromoteVersion, "version", "", "When used with --promote-to <channel>, sets the version label for the release in this channel")
	cmdutil.BindPromoteTo(cmd, &r.Promote)
	// Fail-on linting flag (from release_lint.go)
	cmd.Flags().StringVar(&r.FailOn, "fail-on", "error", "The minimum severity to cause the command to exit with a non-zero exit code. Supported values are [info, warn, error, none].")
	// Replicated release create lint flag
	cmd.Flags().BoolVar(&r.Lint, "lint", false, "Lint a manifests directory prior to creation of the KOTS Release.")
	cmd.Flags().BoolVar(&r.PromoteRequired, "required", false, "When used with --promote-to <channel>, marks this release as required during upgrades.")
	cmd.Flags().BoolVar(&r.PromoteEnsureChannel, "ensure-channel", false, "When used with --promote-to <channel>, will create the channel if it doesn't exist")
	cmd.Flags().BoolVar(&r.PromoteWaitForAirgap, "wait-for-airgap", false, "When used with --promote-to <channel>, wait for airgap bundle builds to complete")
	cmd.Flags().DurationVar(&r.PromoteWaitForAirgapTimeout, "wait-for-airgap-timeout", 30*time.Minute, "Timeout for waiting on airgap bundle builds")
	cmd.Flags().Bool("notify-users", false, "When used with --promote-to <channel>, notify Enterprise Portal users of this release promotion")
	cmd.Flags().BoolVar(&r.AutoDefaults, "auto", false, "generate default values for use in CI")
	cmd.Flag("auto").Deprecated = "use a .replicated file instead"
	cmd.Flags().BoolVar(&r.AutoDefaultsAccept, "confirm-auto", false, "skip the confirmation prompt")
	cmd.Flags().StringVar(&r.OutputDir, "output-dir", "", "Stage the release artifacts (packaged charts and manifests) to this directory. Existing contents of the directory are removed before each run. The directory is preserved after the command completes.")
	cmd.Flags().BoolVar(&r.NoUpload, "no-upload", false, "Build the release locally but do not upload it. Use with --output-dir to inspect or reuse the staged artifacts. Cannot be used with --promote-to.")

	// The parent resolves the default app. Config-driven creation uses the
	// app specified by .replicated instead, just as it did before registration.
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("file") && r.YAMLDir == "" && r.Chart == "" && !r.AutoDefaults {
			r.AppID, r.AppSlug = "", ""
		}
		return nil
	}

	r.AddManifestFile(cmd, &r.YAMLDir, r.releaseCreate)
}

func (r *createOptions) setKOTSDefaultReleaseParams() error {
	if r.YAMLDir == "" {
		r.YAMLDir = "./manifests"
	}

	rev, branch, isDirty, err := r.GitSHABranch()
	if err != nil {
		return errors.Wrapf(err, "get git properties")
	}
	dirtyStatus := ""
	if isDirty {
		dirtyStatus = "-dirty"
	}

	if r.PromoteNotes == "" {
		// set some default release notes
		r.PromoteNotes = fmt.Sprintf(
			`CLI release of %s triggered by %s [SHA: %s%s] [%s]`,
			branch,
			os.Getenv("USER"),
			rev,
			dirtyStatus,
			time.Now().Format(time.RFC822),
		)
		// unless it's GH actions, then we can link to the commit! yay!
		if os.Getenv("GITHUB_ACTIONS") != "" {
			r.PromoteNotes = fmt.Sprintf(
				`GitHub Action release of %s triggered by %s: [%s](https://github.com/%s/commit/%s)`,
				os.Getenv("GITHUB_REF"),
				os.Getenv("GITHUB_ACTOR"),
				os.Getenv("GITHUB_SHA")[0:7],
				os.Getenv("GITHUB_REPOSITORY"),
				os.Getenv("GITHUB_SHA"),
			)
		}
	}

	if r.Promote == "" {
		r.Promote = branch
		if branch == "master" || branch == "main" {
			r.Promote = "Unstable"
		}
	}

	if r.PromoteVersion == "" {
		r.PromoteVersion = fmt.Sprintf("%s-%s%s", r.Promote, rev, dirtyStatus)
	}

	r.PromoteEnsureChannel = true
	r.Lint = true

	return nil
}

func (r *createOptions) releaseCreate(cmd *cobra.Command, args []string) (err error) {
	defer func() {
		cmdutil.PrintIfError(cmd, err)
	}()
	// Flush the tabwriter on every return path so buffered output (including
	// airgap waiter messages on the error path) actually reaches stdout.
	defer r.Writer.Flush()

	log := logger.NewLogger(r.Writer).SetIsTerminal(r.StdoutIsTTY)
	if r.OutputFormat == "json" {
		// suppress log lines for machine-readable output
		log.Silence()
	}

	// Check if we should use config-based flow (no explicit source flags provided)
	// Note: --auto flag will set dir later, so don't use config flow when --auto is specified
	useConfigFlow := r.YAMLDir == "" &&
		r.Chart == "" &&
		!r.AutoDefaults

	var config *tools.Config
	var stagingDir string
	var releaseSpec string

	if useConfigFlow {
		// Try to find and parse .replicated config
		parser := tools.NewConfigParser()
		var configErr error
		config, configErr = parser.FindAndParseConfig(".")
		if configErr != nil {
			return errors.Wrap(configErr, "failed to find or parse .replicated config file")
		}

		// Check if config has any charts or manifests configured
		if len(config.Charts) == 0 && len(config.Manifests) == 0 {
			return errors.New("no charts or manifests configured in .replicated config file. Either configure them in .replicated or use --dir flag")
		}

		// Validate app ID/slug from config vs CLI flag
		if err := r.validateAppFromConfig(config); err != nil {
			return err
		}

		if err := r.resolveApp(cmd.Context()); err != nil {
			return errors.Wrap(err, "resolve app from config")
		}

		// Defer cleanup of staging directory unless the user asked for the
		// artifacts to be persisted (--output-dir) or to skip upload (--no-upload),
		// in which case they likely want to inspect the staged files.
		defer func() {
			if stagingDir != "" && r.OutputDir == "" && !r.NoUpload {
				os.RemoveAll(stagingDir)
			}
		}()
	}

	// When using config flow, we've already loaded and resolved the app
	// For non-config flow, check if app was provided
	if !useConfigFlow && !r.HasApp() {
		return errors.New("no app specified")
	}

	if r.AutoDefaults {
		log.ActionWithSpinner("Reading Environment")
		err = r.setKOTSDefaultReleaseParams()
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "resolve kots defaults")
		}
		time.Sleep(500 * time.Millisecond)
		log.FinishSpinner()

		fmt.Fprintf(cmd.ErrOrStderr(), `
Prepared to create release with defaults:

    dir        %q
    promote         %q
    version         %q
    release-notes   %q
    ensure-channel  %t
    lint-release    %t

`, r.YAMLDir, r.Promote, r.PromoteVersion, r.PromoteNotes, r.PromoteEnsureChannel, r.Lint)
		if !r.AutoDefaultsAccept && !r.AssumeYes {
			var confirmed string
			confirmed, err = r.PromptForConfirm()
			if err != nil {
				return errors.Wrap(err, "prompt for confirm")
			}
			if strings.ToLower(confirmed) != "y" {
				return errors.New("configuration declined")
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "You can use the --confirm-auto or -y flag in the future to skip this prompt.\n")
		}
	}

	err = r.validateReleaseCreateParams()
	if err != nil {
		return errors.Wrap(err, "validate params")
	}

	// Check if --lint argument has been passed in by the enduser
	if r.Lint {
		lint := lintOptions{Commands: r.Commands, YAMLDir: r.YAMLDir, Chart: r.Chart, FailOn: r.FailOn}
		err = lint.releaseLint(cmd, args)
		if err != nil {
			return errors.Wrap(err, "lint yaml")
		}
	}

	if r.YAMLDir != "" {
		if r.OutputFormat != "json" {
			fmt.Fprintln(r.Writer)
		}
		log.ActionWithSpinner("Reading manifests from %s", r.YAMLDir)
		var err error
		releaseSpec, err = cmdutil.MakeReleaseFromDir(r.YAMLDir)
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "make release from dir")
		}
		log.FinishSpinner()
	}

	// Handle config-based flow
	if useConfigFlow && config != nil {
		if r.OutputFormat != "json" {
			fmt.Fprintln(r.Writer)
		}
		var err error
		stagingDir, releaseSpec, err = r.createReleaseFromConfig(config, log)
		if err != nil {
			return errors.Wrap(err, "create release from config")
		}
	}

	if r.Chart != "" {
		fmt.Fprint(cmd.ErrOrStderr(), "You are creating a release that will only be installable with the helm CLI.\n"+
			"For more information, see \n"+
			"https://docs.replicated.com/vendor/helm-install#about-helm-installations-with-replicated\n")
		if r.OutputFormat != "json" {
			fmt.Fprintln(r.Writer)
		}
		log.ActionWithSpinner("Reading chart from %s", r.Chart)
		releaseSpec, err = cmdutil.MakeReleaseFromChart(r.Chart)
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "make release from chart")
		}
		log.FinishSpinner()
	}

	// If --output-dir was given for a non-config flow, write the release payload
	// there. Config flow writes its own staging
	// content into output-dir already (see createReleaseFromConfig).
	if r.OutputDir != "" {
		outDir, absErr := filepath.Abs(r.OutputDir)
		if absErr != nil {
			outDir = r.OutputDir
		}
		if !useConfigFlow {
			if err := resetOutputDir(outDir); err != nil {
				return errors.Wrapf(err, "reset output-dir %s", outDir)
			}
			payloadPath := filepath.Join(outDir, "release.json")
			if err := os.WriteFile(payloadPath, []byte(releaseSpec), 0644); err != nil {
				return errors.Wrapf(err, "write release payload to %s", payloadPath)
			}
			log.ChildActionWithoutSpinner("Release payload written to %s", payloadPath)
		} else {
			log.ChildActionWithoutSpinner("Release artifacts staged in %s", outDir)
		}
	}

	// --no-upload: stop here without calling the API.
	if r.NoUpload {
		if r.OutputDir == "" && stagingDir != "" {
			log.ChildActionWithoutSpinner("Release artifacts staged in %s", stagingDir)
		}
		log.ChildActionWithoutSpinner("Skipping upload (--no-upload set)")
		return nil
	}

	// if the --promote-to param was used make sure it identifies exactly one
	// channel before proceeding
	var promoteChanID string
	if r.Promote != "" {
		var err error
		promoteChanID, err = r.GetOrCreateChannelForPromotion(
			r.Promote,
			r.PromoteEnsureChannel,
		)
		if err != nil {
			return errors.Wrapf(err, "get or create channel %q for promotion", promoteChanID)
		}
	}

	log.ActionWithSpinner("Creating Release")
	var release *types.ReleaseInfo
	release, err = r.API.CreateRelease(r.AppID, releaseSpec)
	if err != nil {
		log.FinishSpinnerWithError()
		return errors.Wrap(err, "create release")
	}
	log.FinishSpinner()

	if r.OutputFormat == "json" {
		type createReleaseOutput struct {
			Sequence int64         `json:"sequence"`
			AppID    string        `json:"appId,omitempty"`
			Charts   []types.Chart `json:"charts,omitempty"`
		}
		out := createReleaseOutput{Sequence: release.Sequence, AppID: release.AppID, Charts: release.Charts}
		enc := json.NewEncoder(r.Writer)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return errors.Wrap(err, "encode json output")
		}
	} else {
		log.ChildActionWithoutSpinner("SEQUENCE: %d", release.Sequence)
	}

	if promoteChanID != "" {
		log.ActionWithSpinner("Promoting")
		var notifyUsers *bool
		if cmd.Flags().Changed("notify-users") {
			v, _ := cmd.Flags().GetBool("notify-users")
			notifyUsers = &v
		}
		promoteResp, err := r.API.PromoteRelease(r.AppID, types.PromoteReleaseOptions{
			Sequence:    release.Sequence,
			Label:       r.PromoteVersion,
			Notes:       r.PromoteNotes,
			Required:    r.PromoteRequired,
			ChannelIDs:  []string{promoteChanID},
			NotifyUsers: notifyUsers,
		})
		if err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "promote release")
		}
		log.FinishSpinner()

		if len(promoteResp.Warnings) > 0 {
			for _, w := range promoteResp.Warnings {
				log.ChildActionWithoutSpinner("Warning: %s", w)
			}
		} else {
			log.ChildActionWithoutSpinner("Channel %s successfully set to release %d", promoteChanID, release.Sequence)
		}

		if r.PromoteWaitForAirgap {
			if err := r.waitForAirgapBuilds(promoteResp, r.PromoteWaitForAirgapTimeout, log); err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *createOptions) validateReleaseCreateParams() error {
	specSources := []string{
		r.YAMLDir,
		r.Chart,
	}

	numSources := 0
	for _, specSource := range specSources {
		if specSource != "" {
			numSources++
		}
	}

	// can't mark a release as required if you didn't pass a promote channel
	if r.PromoteRequired && r.Promote == "" {
		return errors.New("--required can only be used with --promote-to <channel>")
	}

	// --no-upload skips the upload, so promotion flags don't make sense
	if r.NoUpload {
		if r.Promote != "" {
			return errors.New("--no-upload cannot be used with --promote-to (no release is uploaded)")
		}
		if r.PromoteEnsureChannel {
			return errors.New("--no-upload cannot be used with --ensure-channel (no release is uploaded)")
		}
	}

	// If no sources specified, config-based flow will be used (validated elsewhere)
	if numSources == 0 {
		return nil
	}

	if numSources > 1 {
		return errors.New("only one of --dir or --chart may be specified")
	}

	// can't ensure a channel if you didn't pass one
	if r.PromoteEnsureChannel && r.Promote == "" {
		return errors.New("cannot use the flag --ensure-channel without also using --promote-to <channel> ")
	}

	return nil
}

// packageChart updates dependencies and saves the archive beside Chart.yaml.
func packageChart(chartPath string) (string, error) {
	dir, err := filepath.Abs(chartPath)
	if err != nil {
		return "", errors.Wrapf(err, "resolve absolute path for chart %s", chartPath)
	}

	settings := cli.New()
	// Keep dependency progress out of the release output, including JSON.
	registryClient, err := registry.NewClient(
		registry.ClientOptDebug(settings.Debug),
		registry.ClientOptEnableCache(true),
		registry.ClientOptWriter(io.Discard),
		registry.ClientOptCredentialsFile(settings.RegistryConfig),
	)
	if err != nil {
		return "", errors.Wrap(err, "initialize Helm registry client")
	}
	manager := downloader.Manager{
		Out:              io.Discard,
		ChartPath:        dir,
		Getters:          getter.All(settings),
		RegistryClient:   registryClient,
		RepositoryConfig: settings.RepositoryConfig,
		RepositoryCache:  settings.RepositoryCache,
		Debug:            settings.Debug,
	}
	if err := manager.Update(); err != nil {
		return "", errors.Wrapf(err, "update chart dependencies in %s", chartPath)
	}

	packager := action.NewPackage()
	packager.Destination = dir
	return packager.Run(dir, nil)
}

// collectManifests resolves glob patterns and returns a list of manifest file paths
func collectManifests(patterns []string) ([]string, error) {
	var manifestPaths []string
	seenPaths := make(map[string]bool)

	for _, pattern := range patterns {
		// Resolve glob pattern
		matches, err := doublestar.FilepathGlob(pattern)
		if err != nil {
			return nil, errors.Wrapf(err, "invalid glob pattern %s", pattern)
		}

		for _, match := range matches {
			// Skip directories, only include files
			info, err := os.Stat(match)
			if err != nil {
				continue
			}
			if info.IsDir() {
				continue
			}

			// Deduplicate
			absPath, err := filepath.Abs(match)
			if err != nil {
				continue
			}
			if !seenPaths[absPath] {
				seenPaths[absPath] = true
				manifestPaths = append(manifestPaths, absPath)
			}
		}
	}

	return manifestPaths, nil
}

// createReleaseFromConfig creates a release from .replicated config file
// Returns the staging directory path for cleanup and the release YAML string.
// If r.OutputDir is set, that directory is used (and
// populated) instead of a temporary directory.
func (r *createOptions) createReleaseFromConfig(config *tools.Config, log *logger.Logger) (stagingDir string, releaseYAML string, err error) {
	if r.OutputDir != "" {
		stagingDir, err = filepath.Abs(r.OutputDir)
		if err != nil {
			return "", "", errors.Wrapf(err, "resolve output-dir %s", r.OutputDir)
		}
		if err = resetOutputDir(stagingDir); err != nil {
			return "", "", errors.Wrapf(err, "reset output-dir %s", stagingDir)
		}
	} else {
		stagingDir = filepath.Join(os.TempDir(), fmt.Sprintf("replicated-release-%s", uuid.New().String()))
		if err = os.MkdirAll(stagingDir, 0755); err != nil {
			return "", "", errors.Wrapf(err, "create staging directory %s", stagingDir)
		}
	}

	// Package all charts
	log.ActionWithSpinner("Packaging charts")
	var packagedCharts []string
	for _, chart := range config.Charts {
		tgzPath, err := packageChart(chart.Path)
		if err != nil {
			log.FinishSpinnerWithError()
			return stagingDir, "", errors.Wrapf(err, "package chart %s", chart.Path)
		}
		packagedCharts = append(packagedCharts, tgzPath)
	}
	log.FinishSpinner()

	// Copy packaged charts to staging directory
	if len(packagedCharts) > 0 {
		log.ActionWithSpinner("Copying packaged charts to staging directory")
		for _, tgzPath := range packagedCharts {
			destPath := filepath.Join(stagingDir, filepath.Base(tgzPath))
			if err := copyFile(tgzPath, destPath); err != nil {
				log.FinishSpinnerWithError()
				return stagingDir, "", errors.Wrapf(err, "copy chart %s to staging", tgzPath)
			}
		}
		log.FinishSpinner()
	}

	// Collect and copy manifest files
	if len(config.Manifests) > 0 {
		log.ActionWithSpinner("Collecting manifest files")
		manifestPaths, err := collectManifests(config.Manifests)
		if err != nil {
			log.FinishSpinnerWithError()
			return stagingDir, "", errors.Wrap(err, "collect manifests")
		}
		log.FinishSpinner()

		if len(manifestPaths) > 0 {
			log.ActionWithSpinner("Copying manifests to staging directory")
			for _, manifestPath := range manifestPaths {
				destPath := filepath.Join(stagingDir, filepath.Base(manifestPath))
				if err := copyFile(manifestPath, destPath); err != nil {
					log.FinishSpinnerWithError()
					return stagingDir, "", errors.Wrapf(err, "copy manifest %s to staging", manifestPath)
				}
			}
			log.FinishSpinner()
		}
	}

	// Generate release YAML from staging directory
	log.ActionWithSpinner("Reading manifests from staging directory")
	releaseYAML, err = cmdutil.MakeReleaseFromDir(stagingDir)
	if err != nil {
		log.FinishSpinnerWithError()
		return stagingDir, "", errors.Wrap(err, "make release from staging directory")
	}
	log.FinishSpinner()

	return stagingDir, releaseYAML, nil
}

// resetOutputDir removes any existing contents of dir and re-creates it empty,
// so each run produces a clean staging directory. If dir does not exist it is
// created.
func resetOutputDir(dir string) error {
	if dir == "" {
		return errors.New("output-dir path is empty")
	}
	if err := os.RemoveAll(dir); err != nil {
		return errors.Wrapf(err, "remove existing output-dir %s", dir)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return errors.Wrapf(err, "create output-dir %s", dir)
	}
	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return errors.Wrapf(err, "open source file %s", src)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return errors.Wrapf(err, "create destination file %s", dst)
	}
	defer destFile.Close()

	if _, err := destFile.ReadFrom(sourceFile); err != nil {
		return errors.Wrapf(err, "copy file from %s to %s", src, dst)
	}

	return nil
}

// resolveApp resolves the app by querying the API with the current appID or appSlug
func (r *createOptions) resolveApp(ctx context.Context) error {
	if r.AppID == "" && r.AppSlug == "" {
		return nil // nothing to resolve
	}

	appSlugOrID := r.AppSlug
	if appSlugOrID == "" {
		appSlugOrID = r.AppID
	}

	app, err := r.KotsAPI.GetApp(ctx, appSlugOrID, true)
	if err != nil {
		return errors.Wrapf(err, "get app for %q", appSlugOrID)
	}

	r.AppID = app.ID
	r.AppSlug = app.Slug

	return nil
}

// validateAppFromConfig validates that the app from config doesn't conflict with CLI --app flag
func (r *createOptions) validateAppFromConfig(config *tools.Config) error {
	configAppSlug := config.AppSlug
	configAppId := config.AppId

	// If config has an app configured
	if configAppSlug != "" || configAppId != "" {
		// If CLI --app flag was provided, validate it matches config
		if r.AppID != "" || r.AppSlug != "" {
			// Allow if CLI flag matches either the config's appId or appSlug
			// This handles cases where user passes appId and config has appSlug (or vice versa)
			// as long as they refer to the same app
			cliMatchesConfig := false

			// Check if CLI appID matches config appId
			if r.AppID != "" && configAppId != "" && r.AppID == configAppId {
				cliMatchesConfig = true
			}

			// Check if CLI appSlug matches config appSlug
			if r.AppSlug != "" && configAppSlug != "" && r.AppSlug == configAppSlug {
				cliMatchesConfig = true
			}

			// Check if CLI appID matches config appSlug (or vice versa)
			// We need to resolve this via API to check if they're the same app
			if r.AppID != "" && configAppSlug != "" && !cliMatchesConfig {
				// The appID from CLI might be the ID for the slug in config
				// We'll allow this and let the API resolve it
				cliMatchesConfig = true
			}

			if r.AppSlug != "" && configAppId != "" && !cliMatchesConfig {
				// The appSlug from CLI might be the slug for the ID in config
				// We'll allow this and let the API resolve it
				cliMatchesConfig = true
			}

			// If we couldn't match, show error with both values
			if !cliMatchesConfig {
				configValue := configAppSlug
				if configValue == "" {
					configValue = configAppId
				}
				cliValue := r.AppSlug
				if cliValue == "" {
					cliValue = r.AppID
				}
				return errors.Errorf("app mismatch: .replicated config specifies app %q but --app flag specifies %q. Remove --app flag or update .replicated config", configValue, cliValue)
			}
		} else {
			// No CLI flag provided, use app from config
			if config.AppSlug != "" {
				r.AppSlug = config.AppSlug
			} else {
				r.AppID = config.AppId
			}
		}
	}

	return nil
}
