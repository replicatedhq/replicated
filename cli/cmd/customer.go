package cmd

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitCustomersCommand(parent *cobra.Command) *cobra.Command {
	customersCmd := &cobra.Command{
		Use:   "customer",
		Short: "Manage customers",
		Long:  `The customers command allows vendors to create, display, modify end customer records.`,
	}
	parent.AddCommand(customersCmd)

	return customersCmd
}

// resolveCustomer looks up a customer by ID first, then by name in the current app.
// archived controls whether the name lookup matches archived or active customers.
func (r *runners) resolveCustomer(nameOrID string, archived bool) (*types.Customer, error) {
	c, err := r.api.GetCustomerByID(nameOrID)
	if err == nil {
		return c, nil
	}
	if errors.Cause(err) != platformclient.ErrNotFound {
		return nil, errors.Wrapf(err, "find customer %q", nameOrID)
	}

	if !r.hasApp() {
		return nil, errors.New("no app specified: app is required when looking up customers by name")
	}

	if archived {
		c, err = r.api.GetArchivedCustomerByName(r.appID, nameOrID)
	} else {
		c, err = r.api.GetCustomerByName(r.appID, nameOrID)
	}
	if err != nil {
		// ErrCustomerNotFound already names the customer.
		var notFound kotsclient.ErrCustomerNotFound
		if errors.As(err, &notFound) {
			return nil, err
		}
		return nil, errors.Wrapf(err, "find customer %q", nameOrID)
	}

	return c, nil
}

// bindCustomerSelector keeps --customer available to existing scripts while
// making a single positional customer the documented interface.
func bindCustomerSelector(cmd *cobra.Command, target *string) {
	cmd.Flags().StringVar(target, "customer", "", "Customer name or ID")
	_ = cmd.Flags().MarkHidden("customer")
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("customer") {
			if len(args) > 0 {
				return errors.New("specify the customer either positionally or with --customer")
			}
		} else {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}
			*target = args[0]
		}
		if *target == "" {
			return errors.New("customer is required")
		}
		return nil
	}
}
