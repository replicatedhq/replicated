package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
)

func addDryRun(cmd *cobra.Command) {
	cmd.Flags().Bool("dry-run", false, "Show the target without applying the change")
}
func isDryRun(cmd *cobra.Command) bool {
	dry, _ := cmd.Flags().GetBool("dry-run")
	return dry
}
func (r *runners) previewChange(action, target string) error {
	if r.outputFormat == "json" {
		return json.NewEncoder(r.stdout).Encode(map[string]string{"action": action, "target": target})
	}
	_, err := fmt.Fprintf(r.stdout, "Would %s %q\n", action, target)
	return err
}
