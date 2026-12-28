package network

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/internal/poll"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/replicatedhq/replicated/pkg/namesgenerator"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type createOptions struct {
	*Commands
	Name         string
	TTL          string
	Policy       string
	WaitDuration time.Duration
	DryRun       bool
}

func (c *Commands) InitNetworkCreate(parent *cobra.Command) *cobra.Command {
	r := &createOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "create",
		Args:         cobra.NoArgs,
		Short:        "Create networks for VMs and Clusters",
		Long:         ``,
		SilenceUsage: true,
		RunE:         r.createNetwork,
		Hidden:       true,
	}
	parent.AddCommand(cmd)
	cmdutil.AllowWide(cmd)
	r.AddQuiet(cmd)

	cmd.Flags().StringVar(&r.Name, "name", "", "Network name (defaults to random name)")
	cmd.Flags().StringVar(&r.TTL, "ttl", "", "Network TTL (duration, max 48h)")
	cmd.Flags().StringVarP(&r.Policy, "policy", "p", "", "Network policy setting")
	cmd.Flags().DurationVar(&r.WaitDuration, "wait", time.Second*0, "Wait duration for Network to be ready (leave empty to not wait)")

	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Dry run")
	cmd.MarkFlagsMutuallyExclusive("quiet", "dry-run")

	return cmd
}

func (r *createOptions) createNetwork(cmd *cobra.Command, args []string) error {
	if r.Name == "" {
		r.Name = namesgenerator.GetRandomName(0)
	}

	opts := api.CreateNetworkOpts{
		Name:   r.Name,
		TTL:    r.TTL,
		Policy: r.Policy,
		DryRun: r.DryRun,
	}

	network, err := r.createAndWaitForNetwork(cmd.Context(), opts)
	var waitTimeout error
	if err != nil {
		// waitForNetwork returns cmdutil.ErrWaitDurationExceeded (not the VM sentinel).
		if errors.Is(err, cmdutil.ErrWaitDurationExceeded) {
			// Still print the partially ready network below, then exit 124.
			waitTimeout = err
		} else {
			return err
		}
	}

	if r.Quiet {
		if err := r.Identifier(network.ID); err != nil {
			return err
		}
	} else if opts.DryRun && r.OutputFormat == "json" {
		if err := print.JSON(r.Stdout, map[string]any{"dryRun": true, "result": network}); err != nil {
			return err
		}
	} else if opts.DryRun {
		_, err = fmt.Fprintln(r.Writer, "Dry run succeeded.")
		if err != nil {
			return err
		}
	} else if err := print.Network(r.OutputFormat, r.Writer, network); err != nil {
		return err
	}

	if waitTimeout != nil {
		cmd.SilenceErrors = true
		return cmdutil.NewExitError(124, waitTimeout)
	}
	return nil
}

func (r *createOptions) createAndWaitForNetwork(ctx context.Context, opts api.CreateNetworkOpts) (*types.Network, error) {
	network, ve, err := r.API.CreateNetwork(ctx, opts)
	if errors.Is(err, api.ErrForbidden) {
		return nil, cmdutil.MatrixError(err)
	} else if err != nil {
		return nil, errors.Wrap(err, "create network")
	}

	if ve != nil && ve.Message != "" {
		return nil, errors.New(ve.Message)
	}

	if opts.DryRun {
		return network, nil
	}

	// if the wait flag was provided, we poll the api until the network is ready, or a timeout
	if r.WaitDuration > 0 {
		return waitForNetwork(ctx, r.API, network, r.WaitDuration)
	}

	return network, nil
}

func waitForNetwork(ctx context.Context, client *api.Client, network *types.Network, duration time.Duration) (*types.Network, error) {
	latest := network
	err := poll.Until(ctx, duration, 5*time.Second, func(ctx context.Context) (bool, error) {
		current, err := client.GetNetwork(ctx, network.ID)
		if err != nil {
			return false, errors.Wrap(err, "get network")
		}
		if current == nil {
			return false, errors.New("missing network in response")
		}
		latest = current
		if current.Status == types.NetworkStatusError {
			return false, errors.New("network failed to provision")
		}
		return current.Status == types.NetworkStatusRunning, nil
	})
	if errors.Is(err, poll.ErrTimeout) {
		return latest, cmdutil.ErrWaitDurationExceeded
	}
	if err != nil {
		return nil, err
	}
	return latest, nil
}
