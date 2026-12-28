package channel

import (
	"encoding/json"
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"
)

func (r *Commands) InitChannelUpdate(parent *cobra.Command) {
	var enabled bool
	cmd := &cobra.Command{
		Use:          "update CHANNEL",
		Short:        "Update channel settings",
		Example:      "replicated channel update Stable --semantic-versioning=false",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !r.HasApp() {
				return cmdutil.ErrNoApp
			}
			channel, err := r.API.GetChannelByName(cmd.Context(), r.AppID, args[0])
			if err != nil {
				return err
			}
			if err := r.API.UpdateSemanticVersioning(cmd.Context(), r.AppID, channel, enabled); err != nil {
				return err
			}
			if r.OutputFormat == "json" {
				return json.NewEncoder(r.Stdout).Encode(map[string]any{"id": channel.ID, "semanticVersioning": enabled})
			}
			_, err = fmt.Fprintf(r.Stdout, "Channel %s semantic versioning: %t\n", channel.Name, enabled)
			return err
		},
	}
	cmd.Flags().BoolVar(&enabled, "semantic-versioning", false, "Require semantic versions for this channel (true or false)")
	cmd.MarkFlagRequired("semantic-versioning")
	parent.AddCommand(cmd)
}
