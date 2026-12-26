package policy

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

func (r *Commands) InitPolicyUpdate(parent *cobra.Command) *cobra.Command {
	var (
		newName        string
		description    string
		definitionFile string
	)

	cmd := &cobra.Command{
		Use:   "update NAME_OR_ID",
		Short: "Update an RBAC policy",
		Long: `Update an existing RBAC policy.

At least one of --name, --description, or --file must be provided.
The Admin, Read Only, Sales, and Support policies cannot be updated.
Vendors not on an enterprise plan cannot update policies.`,
		Example: `  # Update a policy's definition from a file
  replicated policy update "My Policy" --file updated-policy.json

  # Rename a policy
  replicated policy update "My Policy" --name "New Policy Name"

  # Update a policy's description and definition
  replicated policy update "My Policy" --description "Updated description" --file policy.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.policyUpdate(cmd, args[0], newName, description, definitionFile)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.PolicyInputAlias(cmd)
	cmd.Flags().StringVar(&newName, "name", "", "New name for the policy")
	cmd.Flags().StringVar(&description, "description", "", "New description for the policy")
	cmd.Flags().StringVarP(&definitionFile, "file", "f", "", "Input file or - for stdin")

	return cmd
}

func (r *Commands) policyUpdate(cmd *cobra.Command, nameOrID, newName, description, definitionFile string) error {
	if !cmd.Flags().Changed("name") && !cmd.Flags().Changed("description") && !cmd.Flags().Changed("file") {
		return errors.New("at least one of --name, --description, or --file must be specified")
	}

	existing, err := r.KotsAPI.GetPolicyByNameOrID(nameOrID)
	if err != nil {
		return errors.Wrap(err, "get policy")
	}

	if existing.ReadOnly {
		return fmt.Errorf("policy %q is read-only and cannot be updated", existing.Name)
	}

	name := existing.Name
	if cmd.Flags().Changed("name") {
		name = newName
	}

	desc := existing.Description
	if cmd.Flags().Changed("description") {
		desc = description
	}

	definition := existing.Definition
	if cmd.Flags().Changed("file") {
		definition, err = r.readPolicyDefinition(definitionFile)
		if err != nil {
			return errors.Wrap(err, "read policy definition")
		}
	}

	policy, err := r.KotsAPI.UpdatePolicy(existing.ID, name, desc, definition)
	if err != nil {
		if errors.Cause(err) == platformclient.ErrForbidden {
			return errors.New("updating policies requires an enterprise plan")
		}
		return errors.Wrap(err, "update policy")
	}

	return print.Policy(r.OutputFormat, r.Writer, policy)
}
