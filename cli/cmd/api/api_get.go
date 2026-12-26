package api

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func (r *Commands) InitAPIGet(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get PATH",
		Short: "Make ad-hoc GET API calls to the Replicated API",
		Long: `This is essentially like curl for the Replicated API, but
uses your local credentials and prints the response unmodified.

We recommend piping the output to jq for easier reading.

Pass the PATH of the request as the final argument (including the API version
prefix). Supported versions are /v1, /v2, and /v3. Do not include the host.`,
		Example: `replicated api get /v3/apps
replicated api get /v3/app/APP_ID/channels`,
		RunE:         r.apiGet,
		SilenceUsage: true,
		Args:         cobra.ExactArgs(1),
	}
	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) apiGet(cmd *cobra.Command, args []string) error {
	return cmdutil.DoAPIRequest(cmd.Context(), r.API, r.Stdout, "GET", args[0], "")
}
