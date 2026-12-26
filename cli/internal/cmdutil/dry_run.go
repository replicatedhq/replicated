package cmdutil

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func AddDryRun(cmd *cobra.Command) {
	cmd.Flags().Bool("dry-run", false, "Show the target without applying the change")
}
func IsDryRun(cmd *cobra.Command) bool {
	dry, _ := cmd.Flags().GetBool("dry-run")
	return dry
}
func (r *Dependencies) PreviewChange(action, target string) error {
	if r.OutputFormat == "json" {
		return json.NewEncoder(r.Stdout).Encode(map[string]string{"action": action, "target": target})
	}
	_, err := fmt.Fprintf(r.Stdout, "Would %s %q\n", action, target)
	return err
}
