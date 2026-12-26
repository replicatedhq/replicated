package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func (r *runners) readInput(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(r.stdin)
	}
	return os.ReadFile(path)
}

// Normalize old flag spellings so required and mutually exclusive checks see
// the same flag regardless of which spelling was used.
func inputAliases(cmd *cobra.Command) {
	cmd.Flags().SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "yaml-file":
			return "file"
		case "yaml-dir":
			return "dir"
		}
		return pflag.NormalizedName(name)
	})
}

func (r *runners) addBodyFile(cmd *cobra.Command, body *string) {
	path := cmd.Flags().StringP("file", "f", "", "Request body file or - for stdin")
	cmd.MarkFlagsMutuallyExclusive("body", "file")
	run := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("file") {
			data, err := r.readInput(*path)
			if err != nil {
				return fmt.Errorf("read request body: %w", err)
			}
			*body = string(data)
		}
		return run(cmd, args)
	}
}

// Stage just the requested manifest so sibling files cannot enter the upload.
// The caller removes the temporary directory after linting and packaging.
func (r *runners) stageManifest(path string) (string, error) {
	name := filepath.Base(path)
	if path == "-" {
		name = "manifest.yaml"
	}
	if ext := filepath.Ext(name); ext != ".yaml" && ext != ".yml" {
		return "", fmt.Errorf("expected a .yaml or .yml manifest or - for stdin")
	}
	data, err := r.readInput(path)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "replicated-manifest-*")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

func (r *runners) addManifestFile(cmd *cobra.Command, target *string, run func(*cobra.Command, []string) error) {
	file := cmd.Flags().StringP("file", "f", "", "Single YAML manifest or - for stdin")
	cmd.MarkFlagsMutuallyExclusive("file", "dir", "chart")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("file") {
			dir, err := r.stageManifest(*file)
			if err != nil {
				return fmt.Errorf("stage manifest: %w", err)
			}
			defer os.RemoveAll(dir)
			*target = dir
		}
		return run(cmd, args)
	}
}

func policyInputAlias(cmd *cobra.Command) {
	cmd.Flags().SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		if name == "definition" {
			return "file"
		}
		return pflag.NormalizedName(name)
	})
}
