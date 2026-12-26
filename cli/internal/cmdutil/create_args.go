package cmdutil

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func NamedCreateArgs(cmd *cobra.Command, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("unexpected arguments %q. Use --name to specify the new resource name", args)
	}
	name, err := cmd.Flags().GetString("name")
	if err != nil {
		return err
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("--name is required")
	}
	return nil
}

// Cobra validates arguments before the custom error printer in RunE runs.
func NoPositionalArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	err := fmt.Errorf("%s takes no positional arguments, got %q", cmd.CommandPath(), args)
	if cmd.SilenceErrors {
		PrintIfError(cmd, err)
	}
	return err
}
