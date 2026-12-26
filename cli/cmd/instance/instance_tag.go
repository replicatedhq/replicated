package instance

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type tagOptions struct {
	*Commands
	Customer string
	Instance string
	Tags     []string
}

func (c *Commands) InitInstanceTagCommand(parent *cobra.Command) *cobra.Command {
	r := &tagOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "tag",
		Short:        "tag an instance",
		Long:         `remove or add instance tags`,
		RunE:         r.tagInstance,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&r.Customer, "customer", "", "Customer Name or ID")
	cmd.Flags().StringVar(&r.Instance, "instance", "", "Instance Name or ID")
	cmd.Flags().StringArrayVar(&r.Tags, "tag", []string{}, "Tags to apply to instance. Leave value empty to remove tag. Tags not specified will not be removed.")

	return cmd
}

func (r *tagOptions) tagInstance(cmd *cobra.Command, _ []string) (err error) {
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

	if len(r.Tags) == 0 {
		return errors.Errorf("missing or invalid parameters: tag")
	}

	tags, err := cmdutil.ParseTags(r.Tags)
	if err != nil {
		return errors.Wrap(err, "parse tags")
	}

	customer, err := r.API.GetCustomerByNameOrId(cmd.Context(), r.AppID, r.Customer)
	if err != nil {
		return errors.Wrapf(err, "find customer %q", r.Customer)
	}

	instance, err := findInstanceByNameOrID(r.Instance, customer.Instances)
	if err != nil {
		return errors.Wrap(err, "find instance")
	}

	updatedInstance, err := r.API.SetInstanceTags(cmd.Context(), r.AppID, customer.ID, instance.InstanceID, tags)
	if err != nil {
		return errors.Wrap(err, "set instance tags")
	}

	// Using `ls` output here instead of `inspect` because tags API does not return version history
	if err := print.Instances(r.OutputFormat, r.Writer, []types.Instance{*updatedInstance}); err != nil {
		return errors.Wrap(err, "print instance")
	}

	return nil
}
