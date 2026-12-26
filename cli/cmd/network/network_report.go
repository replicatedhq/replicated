package network

import (
	"context"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/replicatedhq/replicated/pkg/util"
	"github.com/spf13/cobra"
)

type reportOptions struct {
	*Commands
	ID      string
	Watch   bool
	Summary bool
}

func (c *Commands) InitNetworkReport(parent *cobra.Command) *cobra.Command {
	r := &reportOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "report [NETWORK_ID]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Get network report",
		Long: `Get a network report showing detailed network activity for a specified network.

The report shows individual network events including source/destination IPs, ports, protocols,
pods, processes, and DNS queries. Reports must be enabled with 'replicated network update NETWORK_ID --collect-report'.

Output formats:
  - Default: Full event details in JSON format
  - --summary: Aggregated statistics with top domains and destinations
  - --watch: Continuous stream of new events in JSON Lines format`,
		Example: `# Get full network traffic report (external traffic only)
replicated network report NETWORK_ID

# Get aggregated summary with statistics. Only available for networks that have been terminated.
replicated network report NETWORK_ID --summary

# Watch for new network events in real-time
replicated network report NETWORK_ID --watch`,
		RunE:              r.getNetworkReport,
		ValidArgsFunction: r.completeNetworkIDs,
		Hidden:            false,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.ID, "id", "", "Network ID to get report for")
	cmd.RegisterFlagCompletionFunc("id", r.completeNetworkIDs)

	cmd.Flags().BoolVarP(&r.Watch, "watch", "w", false, "Watch for new network events in real-time (polls every 2 seconds)")
	cmd.Flags().BoolVar(&r.Summary, "summary", false, "Get aggregated report summary with statistics instead of individual events")

	return cmd
}

func (r *reportOptions) getNetworkReport(cmd *cobra.Command, args []string) error {
	// Use positional argument if --id flag wasn't provided
	if r.ID == "" {
		if len(args) == 0 {
			return errors.New("network ID is required (provide as first argument or use --id flag)")
		}
		r.ID = args[0]
	}

	// Don't call getNetworkIDFromArg here. Reporting API supports short IDs and will also work for networks that have been deleted.

	// Get the initial network report or summary depending on args provided
	if r.Summary {
		return r.getNetworkReportSummary(cmd.Context())
	} else {
		return r.getNetworkReportEvents()
	}
}

func (r *reportOptions) getNetworkReportEvents() error {
	report, err := r.KotsAPI.GetNetworkReport(r.ID)
	if errors.Cause(err) == platformclient.ErrForbidden {
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "get network report")
	}

	// Handle watch mode
	if r.Watch {
		w := tabwriter.NewWriter(r.Stdout, 0, 0, 2, ' ', 0)

		// Print initial events
		if len(report.Events) > 0 {
			if err := print.NetworkEvents(w, report.Events); err != nil {
				return errors.Wrap(err, "print initial network events")
			}
		} else {
			// Print empty report
			print.NetworkReport(w, report)
		}

		// Track the last seen event time
		var lastEventTime *time.Time
		if len(report.Events) > 0 {
			// Extract timestamp from the last event
			if parsedTime, err := util.ParseTime(report.Events[len(report.Events)-1].Timestamp); err == nil {
				lastEventTime = &parsedTime
			}
		}

		// Poll for new events
		for range time.Tick(2 * time.Second) {
			var newReport *types.NetworkReport
			if lastEventTime != nil {
				newReport, err = r.KotsAPI.GetNetworkReportAfter(r.ID, lastEventTime)
			} else {
				newReport, err = r.KotsAPI.GetNetworkReport(r.ID)
			}

			if err != nil {
				return errors.Wrap(err, "get network report")
			}

			// Print new events
			if len(newReport.Events) > 0 {
				if err := print.NetworkEvents(w, newReport.Events); err != nil {
					return errors.Wrap(err, "print new network events")
				}
				// Update last seen time
				if parsedTime, err := util.ParseTime(newReport.Events[len(newReport.Events)-1].Timestamp); err == nil {
					lastEventTime = &parsedTime
				}
			}
		}
		return nil
	}

	// Output the report (non-watch mode)
	w := tabwriter.NewWriter(r.Stdout, 0, 0, 2, ' ', 0)
	return print.NetworkReport(w, report)
}

func (r *reportOptions) getNetworkReportSummary(ctx context.Context) error {
	if r.Watch {
		return fmt.Errorf("cannot use watch and summary flags together")
	}

	summary, err := r.KotsAPI.GetNetworkReportSummary(ctx, r.ID)
	if errors.Cause(err) == platformclient.ErrForbidden {
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if errors.Cause(err) == platformclient.ErrNotFound {
		return fmt.Errorf("network report summary not found for network %s, network must be terminated and events must have been processed", r.ID)
	} else if err != nil {
		return errors.Wrap(err, "get network report summary")
	}

	w := tabwriter.NewWriter(r.Stdout, 0, 0, 2, ' ', 0)
	return print.NetworkReportSummary(w, summary)
}
