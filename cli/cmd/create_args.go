package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"strings"
)

func namedCreateArgs(cmd *cobra.Command, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("use --name to specify the new resource name")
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
