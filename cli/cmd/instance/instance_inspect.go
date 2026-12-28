package instance

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"

	"github.com/replicatedhq/replicated/cli/print"
)

type inspectOptions struct {
	*Commands
	Customer string
	Instance string
}

func (c *Commands) InitInstanceInspectCommand(parent *cobra.Command) *cobra.Command {
	r := &inspectOptions{Commands: c}
	cmd := &cobra.Command{
		Use:           "get",
		Aliases:       []string{"inspect"},
		Short:         "Show full details for a customer instance",
		Long:          `Show full details for a customer instance`,
		RunE:          r.inspectInstance,
		SilenceUsage:  false,
		SilenceErrors: true, // this command uses custom error printing
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&r.Customer, "customer", "", "Customer Name or ID")
	cmd.Flags().StringVar(&r.Instance, "instance", "", "Instance Name or ID")

	return cmd
}

func (r *inspectOptions) inspectInstance(cmd *cobra.Command, _ []string) (err error) {
	defer func() {
		cmdutil.PrintIfError(cmd, err)
	}()

	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if r.Customer == "" {
		return errors.Errorf("missing or invalid parameters: customer")
	}

	if r.Instance == "" {
		return errors.Errorf("missing or invalid parameters: instance")
	}

	customer, err := r.API.GetCustomerByNameOrId(cmd.Context(), r.AppID, r.Customer)
	if err != nil {
		return errors.Wrapf(err, "get customer %q", r.Customer)
	}

	instance, err := findInstanceByNameOrID(r.Instance, customer.Instances)
	if err != nil {
		return errors.Wrap(err, "find instance")
	}

	if err = print.Instance(r.OutputFormat, r.Writer, instance); err != nil {
		return errors.Wrap(err, "print instance")
	}

	return nil
}
