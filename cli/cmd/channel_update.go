package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func (r *runners) initChannelUpdate(parent *cobra.Command) {
	var enabled bool
	cmd := &cobra.Command{
		Use:          "update CHANNEL",
		Short:        "Update channel settings",
		Example:      "replicated channel update Stable --semantic-versioning=false",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !r.hasApp() {
				return fmt.Errorf("no app specified")
			}
			channel, err := r.api.GetChannelByName(r.appID, args[0])
			if err != nil {
				return err
			}
			if err := r.api.KotsClient.UpdateSemanticVersioning(r.appID, channel, enabled); err != nil {
				return err
			}
			if r.outputFormat == "json" {
				return json.NewEncoder(r.stdout).Encode(map[string]any{"id": channel.ID, "semanticVersioning": enabled})
			}
			_, err = fmt.Fprintf(r.stdout, "Channel %s semantic versioning: %t\n", channel.Name, enabled)
			return err
		},
	}
	cmd.Flags().BoolVar(&enabled, "semantic-versioning", false, "Require semantic versions for this channel (true or false)")
	cmd.MarkFlagRequired("semantic-versioning")
	parent.AddCommand(cmd)
}
