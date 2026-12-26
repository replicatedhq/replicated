package policy

import (
	"context"
	"encoding/json"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func (r *Commands) InitPolicyCreate(parent *cobra.Command) *cobra.Command {
	var (
		name           string
		description    string
		definitionFile string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Args:  cobra.NoArgs,
		Short: "Create an RBAC policy",
		Long: `Create a new RBAC policy from a JSON definition file.

The definition file must be valid JSON in the following format:
  ` + "```json" + `
  {
    "v1": {
      "name": "My Policy",
      "resources": {
        "allowed": ["**/*"],
        "denied": []
      }
    }
  }
  ` + "```" + `

Vendors not on an enterprise plan cannot create policies.`,
		Example: `  # Create a policy from a definition file
  replicated policy create --name "My Policy" --file policy.json

  # Create a policy with a description
  replicated policy create --name "My Policy" --description "Custom access policy" --file policy.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.policyCreate(cmd.Context(), name, description, definitionFile)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.PolicyInputAlias(cmd)
	cmd.Flags().StringVar(&name, "name", "", "Name of the policy")
	cmd.Flags().StringVar(&description, "description", "", "Description of the policy")
	cmd.Flags().StringVarP(&definitionFile, "file", "f", "", "Input file or - for stdin")
	cmd.MarkFlagRequired("name")
	cmd.MarkFlagRequired("file")

	return cmd
}

func (r *Commands) policyCreate(ctx context.Context, name, description, definitionFile string) error {
	definition, err := r.readPolicyDefinition(definitionFile)
	if err != nil {
		return errors.Wrap(err, "read policy definition")
	}

	policy, err := r.API.CreatePolicy(ctx, name, description, definition)
	if err != nil {
		if errors.Is(err, api.ErrForbidden) {
			return errors.New("creating policies requires an enterprise plan")
		}
		return errors.Wrap(err, "create policy")
	}

	return print.Policy(r.OutputFormat, r.Writer, policy)
}

func (r *Commands) readPolicyDefinition(path string) (string, error) {
	data, err := r.ReadInput(path)
	if err != nil {
		return "", errors.Wrap(err, "read file")
	}

	if !json.Valid(data) {
		return "", errors.New("policy definition file is not valid JSON")
	}

	return string(data), nil
}
