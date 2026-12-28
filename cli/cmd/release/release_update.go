package release

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

type updateOptions struct {
	*Commands
	YAML     string
	YAMLDir  string
	YAMLFile string
	Chart    string
}

func (c *Commands) InitReleaseUpdate(parent *cobra.Command) {
	r := &updateOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "update SEQUENCE",
		Args:  cobra.ExactArgs(1),
		Short: "Update a release's YAML configuration",
		Long:  "Update a release's YAML configuration",
	}

	parent.AddCommand(cmd)
	cmdutil.InputAliases(cmd)

	cmd.Flags().StringVar(&r.YAML, "yaml", "", "The new YAML config for this release. Use '-' to read from stdin. Cannot be used with the --file flag.")
	cmd.Flags().StringVarP(&r.YAMLFile, "file", "f", "", "Input file or - for stdin")
	cmd.Flags().StringVar(&r.YAMLDir, "dir", "", "The directory containing multiple yamls for a Kots release. Cannot be used with the --yaml flag.")
	cmd.Flags().StringVar(&r.Chart, "chart", "", "Helm chart to create the release from. Cannot be used with the --yaml, --file, or --dir flags.")

	cmd.RunE = r.releaseUpdate
}

func (r *updateOptions) releaseUpdate(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	specSources := []string{
		r.YAML,
		r.YAMLFile,
		r.YAMLDir,
		r.Chart,
	}

	numSources := 0
	for _, specSource := range specSources {
		if specSource != "" {
			numSources++
		}
	}

	if numSources == 0 {
		return errors.New("one of --yaml, --file, --dir, or --chart is required")
	}

	if numSources > 1 {
		return errors.New("only one of --yaml, --file, --dir, or --chart may be specified")
	}

	if (strings.HasSuffix(r.YAML, ".yaml") || strings.HasSuffix(r.YAML, ".yml")) &&
		len(strings.Split(r.YAML, " ")) == 1 {
		return errors.New("use the --file flag when passing a yaml filename")
	}

	if r.YAML == "-" {
		bytes, err := ioutil.ReadAll(r.Stdin)
		if err != nil {
			return err
		}
		r.YAML = string(bytes)
	}

	if r.YAMLFile != "" {
		bytes, err := r.ReadInput(r.YAMLFile)
		if err != nil {
			return err
		}
		r.YAML = string(bytes)
	}

	if len(args) < 1 {
		return errors.New("release sequence is required")
	}
	seq, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return errors.Errorf("invalid release sequence: %s", args[0])
	}

	if r.YAMLDir != "" {
		r.YAML, err = cmdutil.MakeReleaseFromDir(r.YAMLDir)
		if err != nil {
			return errors.Wrap(err, "make release from dir")
		}
	} else if r.Chart != "" {
		r.YAML, err = cmdutil.MakeReleaseFromChart(r.Chart)
		if err != nil {
			return errors.Wrap(err, "make release from chart")
		}
	}

	if err := r.API.UpdateRelease(cmd.Context(), r.AppID, seq, r.YAML); err != nil {
		return errors.Wrap(err, "failure setting new yaml config for release")
	}

	// ignore the error since operation was successful
	fmt.Fprintf(r.Writer, "Release %d updated\n", seq)
	r.Writer.Flush()

	return nil
}
