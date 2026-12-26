package instance

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type lsOptions struct {
	*Commands
	Customer string
	Tags     []string
}

func (c *Commands) InitInstanceLSCommand(parent *cobra.Command) *cobra.Command {
	r := &lsOptions{Commands: c}
	cmd := &cobra.Command{
		Use:           "ls",
		Args:          cmdutil.NoPositionalArgs,
		Aliases:       []string{"list"},
		Short:         "list customer instances",
		Long:          `list customer instances`,
		RunE:          r.listInstances,
		SilenceUsage:  false,
		SilenceErrors: true, // this command uses custom error printing
	}

	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "id, version")
	cmd.Flags().StringVar(&r.Customer, "customer", "", "Customer Name or ID")
	cmd.Flags().StringArrayVar(&r.Tags, "tag", []string{}, "Tags to use to filter instances (key=value format, can be specified multiple times). Only one tag needs to match (an OR operation)")

	return cmd
}

func (r *lsOptions) listInstances(cmd *cobra.Command, _ []string) (err error) {
	defer func() {
		cmdutil.PrintIfError(cmd, err)
	}()

	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if r.Customer == "" {
		return errors.Errorf("missing or invalid parameters: customer")
	}

	customer, err := r.API.GetCustomerByNameOrId(cmd.Context(), r.AppID, r.Customer)
	if err != nil {
		return errors.Wrapf(err, "get customer %q", r.Customer)
	}

	instances := customer.Instances
	if len(r.Tags) > 0 {
		tags, err := cmdutil.ParseTags(r.Tags)
		if err != nil {
			return errors.Wrap(err, "parse tags")
		}
		instances = findInstancesByTags(tags, customer.Instances)
	}

	instances = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), instances, func(x types.Instance) cmdutil.ListKey {
		return cmdutil.ListKey{ID: x.InstanceID, Version: x.LatestVersion()}
	})
	if err := print.Instances(r.OutputFormat, r.Writer, instances); err != nil {
		return errors.Wrap(err, "print instances")
	}

	return nil
}
