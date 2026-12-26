package release

import (
	"archive/tar"
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
	"helm.sh/helm/v3/pkg/chart/loader"
)

var (
	validFailOnValues = map[string]interface{}{
		"error": nil,
		"warn":  nil,
		"info":  nil,
		"none":  nil,
		"":      nil,
	}
)

type lintOptions struct {
	*Commands
	YAMLDir string
	Chart   string
	FailOn  string
	Verbose bool
}

func (c *Commands) InitReleaseLint(parent *cobra.Command) {
	r := &lintOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "lint",
		Short:        "Lint a directory of KOTS manifests or local resources",
		Long:         "Lint a directory of KOTS manifests or local resources. Behavior depends on the release-validation-v2 feature flag.",
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.InputAliases(cmd)

	// Old flags (for remote API lint - when flag=0 or --dir/--chart provided)
	cmd.Flags().StringVar(&r.YAMLDir, "dir", "", "Directory containing release manifests.")
	cmd.Flags().StringVar(&r.Chart, "chart", "", "Helm chart to lint from. Cannot be used with --dir.")
	cmd.Flags().StringVar(&r.FailOn, "fail-on", "error", "The minimum severity to cause the command to exit with a non-zero exit code. Supported values are [info, warn, error, none].")

	// New flags (for local lint - when flag=1)
	cmd.Flags().BoolVarP(&r.Verbose, "verbose", "v", false, "Show detailed output including extracted container images (local lint only)")

	r.AddManifestFile(cmd, &r.YAMLDir, r.releaseLint)
}

// releaseLint uses the replicatedhq/kots-lint service. This currently uses
// the hosted version (lint.replicated.com). There are not changes and no auth required or sent.
// This could be vendored in and run locally (respecting the size of the polcy files)
func (r *lintOptions) releaseLint(cmd *cobra.Command, args []string) error {
	// If user provided old-style flags (--dir or --chart), use old remote API behavior
	if r.YAMLDir != "" || r.Chart != "" {
		return r.releaseLintV1(cmd, args)
	}

	// Check for environment variable override for testing
	if envOverride := os.Getenv("REPLICATED_RELEASE_VALIDATION_V2"); envOverride != "" {
		if envOverride == "1" {
			return r.runLint(cmd, args)
		}
		return r.releaseLintV1(cmd, args)
	}

	// Fetch feature flags from vendor-api
	features, err := r.PlatformAPI.GetFeatures(cmd.Context())
	if err != nil {
		// If feature flag fetch fails, default to old release lint behavior (flag=0)
		// This maintains backward compatibility when API is unavailable
		return r.releaseLintV1(cmd, args)
	}

	// Check the release-validation-v2 feature flag
	releaseValidationV2 := features.GetFeatureValue("release-validation-v2")
	if releaseValidationV2 == "1" {
		// New behavior: use local lint functionality
		return r.runLint(cmd, args)
	}

	// Default behavior (flag=0 or not found): use old remote API lint functionality
	return r.releaseLintV1(cmd, args)
}

// releaseLintV1 is the original release lint implementation (used when flag=0)
func (r *lintOptions) releaseLintV1(_ *cobra.Command, _ []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	var isBuildersRelease bool
	var lintReleaseData []byte
	var contentType string
	if r.YAMLDir != "" {
		isHelmChartsOnly, err := isHelmChartsOnly(r.YAMLDir)
		if err != nil {
			return errors.Wrap(err, "failed to check if yaml dir is helm charts only")
		}
		data, err := tarYAMLDir(r.YAMLDir)
		if err != nil {
			return errors.Wrap(err, "failed to read yaml dir")
		}
		lintReleaseData = data
		isBuildersRelease = isHelmChartsOnly
		contentType = "application/tar"
	} else if r.Chart != "" {
		data, err := os.ReadFile(r.Chart)
		if err != nil {
			return errors.Wrap(err, "failed to read chart file")
		}
		lintReleaseData = data
		isBuildersRelease = true
		contentType = "application/gzip"
	} else {
		return errors.Errorf("a yaml directory or a chart file is required")
	}

	if _, ok := validFailOnValues[r.FailOn]; !ok {
		return errors.Errorf("fail-on value %q not supported, supported values are [info, warn, error, none]", r.FailOn)
	}

	lintResult, err := r.API.LintRelease(lintReleaseData, isBuildersRelease, contentType)
	if err != nil {
		return errors.Wrap(err, "failed to lint release")
	}

	if err := print.LintErrors(r.OutputFormat, r.Writer, lintResult); err != nil {
		return errors.Wrap(err, "failed to print lint errors")
	}

	if hasError := shouldFail(lintResult, r.FailOn); hasError {
		return errors.Errorf("One or more errors of severity %q or higher were found", r.FailOn)
	}

	return nil
}

func shouldFail(lintResult []types.LintMessage, failOn string) bool {
	switch failOn {
	case "", "none":
		return false
	case "error":
		for _, msg := range lintResult {
			if msg.Type == "error" {
				return true
			}
		}
		return false
	case "warn":
		for _, msg := range lintResult {
			if msg.Type == "error" || msg.Type == "warn" {
				return true
			}
		}
		return false
	default:
		// "info" or anything else, fall through and fail if there's any messages at all
	}
	return len(lintResult) > 0
}

func tarYAMLDir(yamlDir string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	defer tw.Close()

	topLevelDir := filepath.Base(yamlDir)

	err := filepath.Walk(yamlDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(yamlDir, path)
		if err != nil {
			return err
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.Join(topLevelDir, relPath)
		if info.IsDir() {
			header.Name += "/"
		}

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to archive")
	}

	if err := tw.Close(); err != nil {
		return nil, errors.Wrap(err, "failed to close tar writer")
	}

	return buf.Bytes(), nil
}

func isHelmChartsOnly(yamlDir string) (bool, error) {
	helmError := errors.New("helm error")
	err := filepath.Walk(yamlDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		_, err = loader.LoadFile(path)
		if err != nil {
			return helmError
		}

		return nil
	})

	if err == helmError {
		return false, nil
	}

	if err == nil {
		return true, nil
	}

	return false, errors.Wrap(err, "failed to walk yaml dir")
}
