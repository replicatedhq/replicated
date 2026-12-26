package customer

import (
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (r *Commands) InitCustomersCommand(parent *cobra.Command) *cobra.Command {
	customersCmd := &cobra.Command{
		Use:   "customer",
		Short: "Manage customers",
		Long:  `The customers command allows vendors to create, display, modify end customer records.`,
	}
	parent.AddCommand(customersCmd)

	return customersCmd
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
