package release

import (
	"fmt"
	"strconv"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (r *Commands) InitReleaseTest(parent *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "test SEQUENCE",
		Args:  cobra.ExactArgs(1),
		Short: "Test the application release",
		Long:  "Test the application release",
	}
	parent.AddCommand(cmd)
	cmd.RunE = r.releaseTest
}

func (r *Commands) releaseTest(command *cobra.Command, args []string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	if len(args) != 1 {
		return errors.New("release sequence is required")
	}
	seq, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("Failed to parse sequence argument %q", args[0])
	}

	result, err := r.API.TestRelease(command.Context(), r.AppID, seq)
	if err != nil {
		return errors.Wrap(err, "test release")
	}

	fmt.Fprintf(r.Stdout, "Test results for release %#v", result)

	return nil

}
