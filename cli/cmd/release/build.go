package release

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	artifacts "github.com/replicatedhq/replicated/cli/internal/release"
	"github.com/replicatedhq/replicated/internal/project"
	kotstypes "github.com/replicatedhq/replicated/pkg/kots/release/types"
	"github.com/spf13/cobra"
)

func (r *Commands) initBuild(parent *cobra.Command) {
	var dir, chart, dest string
	cmd := &cobra.Command{Use: "build", Short: "Build a release artifact locally without uploading", Args: cobra.NoArgs,
		Long: "Build a JSON release from .replicated or an explicit source. Chart dependencies must already be present locally. The artifact includes all manifest contents and may contain secrets.",
		Example: `  replicated release build --output-file release.json
  replicated release create --artifact release.json
  replicated release build --dir manifests | replicated release create --artifact -`}
	cmdutil.Require(cmd, cmdutil.Local)
	cmd.Flags().StringVar(&dir, "dir", "", "Directory of release manifests")
	cmd.Flags().StringVar(&chart, "chart", "", "Packaged Helm chart (.tgz)")
	cmd.Flags().StringVar(&dest, "output-file", "-", "New artifact file or - for stdout")
	r.AddManifestFile(cmd, &dir, func(cmd *cobra.Command, _ []string) error {
		payload, err := buildPayload(dir, chart)
		if err != nil {
			return err
		}
		if err := validateArtifact([]byte(payload)); err != nil {
			return err
		}
		if dest == "-" {
			_, err = fmt.Fprintln(cmd.OutOrStdout(), payload)
			return err
		}
		return writeArtifact(dest, payload)
	})
	parent.AddCommand(cmd)
}

func buildPayload(dir, chart string) (string, error) {
	switch {
	case dir != "":
		return cmdutil.MakeReleaseFromDir(dir)
	case chart != "":
		return cmdutil.MakeReleaseFromChart(chart)
	}
	config, err := project.NewConfigParser().FindAndParseConfig(".")
	if err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp("", "replicated-build-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	for _, chart := range config.Charts {
		if err := artifacts.PackageLocalChart(chart.Path, stage); err != nil {
			return "", err
		}
	}
	paths, err := artifacts.CollectManifests(config.Manifests)
	if err != nil {
		return "", err
	}
	for _, src := range paths {
		dst := filepath.Join(stage, filepath.Base(src))
		if _, err := os.Lstat(dst); !os.IsNotExist(err) {
			return "", fmt.Errorf("duplicate release filename %q", filepath.Base(src))
		}
		if err := copyFile(src, dst); err != nil {
			return "", err
		}
	}
	return cmdutil.MakeReleaseFromDir(stage)
}

func validateArtifact(data []byte) error {
	var files []kotstypes.KotsSingleSpec
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&files); err != nil {
		return fmt.Errorf("invalid release artifact: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing data in release artifact")
	}
	if len(files) == 0 {
		return fmt.Errorf("empty release, specify --dir, --file, --chart or configure .replicated")
	}
	seen := map[string]bool{}
	for _, f := range files {
		if !filepath.IsLocal(f.Path) || filepath.Clean(f.Path) != f.Path || strings.ContainsAny(f.Path, "\\:\x00") || f.Path == "." || filepath.Base(f.Path) != f.Name || len(f.Children) != 0 || seen[f.Path] {
			return fmt.Errorf("invalid or duplicate release path %q", f.Path)
		}
		seen[f.Path] = true
	}
	return nil
}

// Publish only complete artifacts and never overwrite an existing file.
func writeArtifact(dest, payload string) error {
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".release-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(payload)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Link(tmp.Name(), dest)
}
