package network

import (
	"reflect"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type lsOptions struct {
	*Commands
	ShowTerminated bool
	ShowReports    bool
	StartTime      string
	EndTime        string
	Watch          bool
}

func (c *Commands) InitNetworkList(parent *cobra.Command) *cobra.Command {
	r := &lsOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List test networks",
		Long:    ``,
		RunE:    r.listNetworks,
	}
	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "name, id")

	cmd.Flags().BoolVar(&r.ShowTerminated, "show-terminated", false, "when set, only show terminated networks")
	cmd.Flags().BoolVar(&r.ShowReports, "show-reports", false, "when set, only show networks that have reports")
	cmd.Flags().StringVar(&r.StartTime, "start-time", "", "start time for the query (Format: 2006-01-02T15:04:05Z)")
	cmd.Flags().StringVar(&r.EndTime, "end-time", "", "end time for the query (Format: 2006-01-02T15:04:05Z)")
	cmd.Flags().BoolVarP(&r.Watch, "watch", "w", false, "watch networks")

	return cmd
}

func (r *lsOptions) listNetworks(cmd *cobra.Command, args []string) error {
	const longForm = "2006-01-02T15:04:05Z"
	var startTime, endTime *time.Time
	if r.StartTime != "" {
		st, err := time.Parse(longForm, r.StartTime)
		if err != nil {
			return errors.Wrap(err, "parse start time")
		}
		startTime = &st
	}
	if r.EndTime != "" {
		et, err := time.Parse(longForm, r.EndTime)
		if err != nil {
			return errors.Wrap(err, "parse end time")
		}
		endTime = &et
	}

	networks, err := r.KotsAPI.ListNetworks(r.ShowTerminated, startTime, endTime)
	if errors.Cause(err) == platformclient.ErrForbidden {
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "list networks")
	}

	// Filter networks if --show-reports is set
	if r.ShowReports {
		filteredNetworks := make([]*types.Network, 0)
		for _, network := range networks {
			if network.HasReport {
				filteredNetworks = append(filteredNetworks, network)
			}
		}
		networks = filteredNetworks
	}

	networks = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), networks, func(x *types.Network) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID} })
	header := true
	if r.Watch {

		// Checks to see if the outputFormat is table
		if r.OutputFormat != "table" && r.OutputFormat != "wide" {
			return errors.New("watch is only supported for table output")
		}

		networksToPrint := make([]*types.Network, 0)

		// Prints the intial list of networks
		if len(networks) == 0 {
			print.NoNetworks(r.OutputFormat, r.Writer)
		} else {
			networksToPrint = append(networksToPrint, networks...)
		}

		// Runs until ctrl C is recognized
		for range time.Tick(2 * time.Second) {
			newNetworks, err := r.KotsAPI.ListNetworks(r.ShowTerminated, startTime, endTime)
			if err != nil {
				if err == promptui.ErrInterrupt {
					return errors.New("interrupted")
				}

				return errors.Wrap(err, "watch networks")
			}

			// Filter networks if --show-reports is set
			if r.ShowReports {
				filteredNetworks := make([]*types.Network, 0)
				for _, network := range newNetworks {
					if network.HasReport {
						filteredNetworks = append(filteredNetworks, network)
					}
				}
				newNetworks = filteredNetworks
			}

			// Create a map from the IDs of the new networks
			newNetworkMap := make(map[string]*types.Network)
			for _, newNetwork := range newNetworks {
				newNetworkMap[newNetwork.ID] = newNetwork
			}

			// Create a map from the IDs of the old networks
			oldNetworkMap := make(map[string]*types.Network)
			for _, network := range networks {
				oldNetworkMap[network.ID] = network
			}

			// Check for new networks and print them
			for id, newNetwork := range newNetworkMap {
				if oldNetwork, found := oldNetworkMap[id]; !found {
					networksToPrint = append(networksToPrint, newNetwork)
				} else {
					// Check if properties of existing networks have changed
					if !reflect.DeepEqual(newNetwork, oldNetwork) {
						networksToPrint = append(networksToPrint, newNetwork)
					}
				}
			}

			// Check for removed networks and print them, changing their status to be "deleted"
			for id, network := range oldNetworkMap {
				if _, found := newNetworkMap[id]; !found {
					network.Status = types.NetworkStatusDeleted
					networksToPrint = append(networksToPrint, network)
				}
			}

			// Prints the netwworks
			if len(networksToPrint) > 0 {
				print.Networks(r.OutputFormat, r.Writer, networksToPrint, header)
				header = false // only print the header once
			}

			networks = newNetworks
			networksToPrint = make([]*types.Network, 0)
		}
	}

	if len(networks) == 0 {
		return print.NoNetworks(r.OutputFormat, r.Writer)
	}

	return print.Networks(r.OutputFormat, r.Writer, networks, true)
}
