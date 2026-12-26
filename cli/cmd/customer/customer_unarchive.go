package customer

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func (r *Commands) InitCustomersUnarchiveCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unarchive CUSTOMER [CUSTOMER...]",
		Short: "Unarchive a customer",
		Long: `Unarchive a customer for the current application.

This command restores a previously archived customer, making them
visible in active customer lists again.

The customer can be specified by either their name or ID. A name only
matches archived customers. If more than one archived customer has that
name, use the customer ID.`,
		Example: `# Unarchive a customer by name
replicated customer unarchive "Acme Inc"

# Unarchive a customer by ID
replicated customer unarchive cus_abcdef123456

# Unarchive multiple customers by ID
replicated customer unarchive cus_abcdef123456 cus_xyz9876543210

# Unarchive a customer in a specific app (if you have multiple apps)
replicated customer unarchive --app myapp "Acme Inc"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.unarchiveCustomer(cmd, args)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.AddDryRun(cmd)

	return cmd
}

func (r *Commands) unarchiveCustomer(cmd *cobra.Command, customers []string) error {
	if len(customers) == 0 {
		return errors.Errorf("missing or invalid parameters: customer")
	}

	for _, customer := range customers {
		c, err := r.ResolveCustomer(cmd.Context(), r.API, customer, true)
		if err != nil {
			return err
		}

		// A lookup by ID also returns active customers, and the API accepts unarchiving them.
		if !c.IsArchived {
			return errors.Errorf("customer %q is not archived", c.Name)
		}

		if cmdutil.IsDryRun(cmd) {
			if err := r.PreviewChange("unarchive customer", c.ID); err != nil {
				return err
			}
			continue
		}
		if err := r.API.UnarchiveCustomer(cmd.Context(), c.ID); err != nil {
			return errors.Wrapf(err, "unarchive customer %q", c.Name)
		}
	}

	return nil
}
