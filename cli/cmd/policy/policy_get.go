package policy

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

func (r *Commands) InitPolicyGet(parent *cobra.Command) *cobra.Command {
	var outputFile string

	cmd := &cobra.Command{
		Use:   "get NAME_OR_ID",
		Short: "Get an RBAC policy",
		Long:  "Display details for an RBAC policy. Use --output-file to save the policy definition to a JSON file.",
		Example: `  # Get a policy by name
  replicated policy get "My Policy"

  # Get a policy and save its definition to a file
  replicated policy get "My Policy" --output-file policy.json

  # Get a policy in JSON format
  replicated policy get "My Policy" --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.policyGet(cmd.Context(), args[0], outputFile)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&outputFile, "output-file", "", "If set, saves the policy definition to the specified file")

	return cmd
}

func (r *Commands) policyGet(ctx context.Context, nameOrID, outputFile string) error {
	policy, err := r.API.GetPolicyByNameOrID(ctx, nameOrID)
	if err != nil {
		return errors.Wrap(err, "get policy")
	}

	if outputFile != "" {
		b, err := json.MarshalIndent(json.RawMessage(policy.Definition), "", "  ")
		if err != nil {
			return errors.Wrap(err, "marshal policy definition")
		}
		if err := os.WriteFile(outputFile, append(b, '\n'), 0644); err != nil {
			return errors.Wrap(err, "write policy file")
		}
		fmt.Fprintf(r.Writer, "Policy definition saved to %s\n", outputFile)
		return r.Writer.Flush()
	}

	return print.Policy(r.OutputFormat, r.Writer, policy)
}
