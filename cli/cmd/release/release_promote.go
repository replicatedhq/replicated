package release

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/replicatedhq/replicated/cli/print"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type promoteOptions struct {
	*Commands
	Required             bool
	Notes                string
	Version              string
	WaitForAirgap        bool
	WaitForAirgapTimeout time.Duration
}

func (c *Commands) InitReleasePromote(parent *cobra.Command) {
	r := &promoteOptions{Commands: c}
	cmd := &cobra.Command{
		Use:           "promote SEQUENCE --channel CHANNEL",
		Short:         "Set the release for a channel",
		Long:          `Set the release for a channel`,
		Example:       `replicated release promote 15 --channel Stable`,
		SilenceErrors: true, // this command uses custom error printing
	}

	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Notes, "release-notes", "", "The **markdown** release notes")
	cmd.Flags().BoolVar(&r.Required, "required", false, "If set, this release can't be skipped")
	cmd.Flags().StringVar(&r.Version, "version", "", "A version label for the release in this channel")
	cmd.Flags().BoolVar(&r.WaitForAirgap, "wait-for-airgap", false, "Wait for airgap bundle builds to complete")
	cmd.Flags().DurationVar(&r.WaitForAirgapTimeout, "wait-for-airgap-timeout", 30*time.Minute, "Timeout for waiting on airgap bundle builds")
	cmd.Flags().Bool("notify-users", false, "Notify Enterprise Portal users of this release promotion")

	cmd.Flags().StringP("channel", "c", "", "Channel name, slug or ID")
	cmd.Args = func(cmd *cobra.Command, args []string) (err error) {
		defer func() { cmdutil.PrintIfError(cmd, err) }()
		if err := cobra.RangeArgs(1, 2)(cmd, args); err != nil {
			return err
		}
		_, err = promotionChannel(cmd, args)
		return err
	}
	cmd.RunE = r.releasePromote
}

var inFlightAirgapStates = map[string]bool{
	"pending":         true,
	"building":        true,
	"building_bundle": true,
	"metadata":        true,
	"unknown":         true,
}

// terminalFailureStates are the airgap-build outcomes that should fail the
// --wait-for-airgap waiter. "warn" is intentionally NOT in this map — the
// bundle still exists, just with soft warnings about unresolvable image
// references; the waiter surfaces those messages but exits 0. See the
// dedicated "warn" branch in waitForAirgapBuilds.
var terminalFailureStates = map[string]bool{
	"failed":               true,
	"failed_with_metadata": true,
	"cancelled":            true,
}

func (r *promoteOptions) releasePromote(cmd *cobra.Command, args []string) (err error) {
	defer func() {
		cmdutil.PrintIfError(cmd, err)
	}()
	// Flush the tabwriter on every return path. Without this, returning early
	// from waitForAirgapBuilds (e.g. on terminal failure) would discard the
	// "Channel successfully set" line and the per-channel failure messages
	// the waiter wrote, leaving the user with only the generic error output.
	defer r.Writer.Flush()

	if !r.HasApp() {
		return errors.New("no app specified")
	}

	channelName, err := promotionChannel(cmd, args)
	if err != nil {
		return err
	}
	seq, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("Failed to parse sequence argument %s", args[0])
	}

	// try to turn chanID into an actual id if it was a channel name
	opts := api.GetOrCreateChannelOptions{
		AppID:          r.AppID,
		NameOrID:       channelName,
		CreateIfAbsent: false,
	}
	channelID, err := r.API.GetOrCreateChannelByName(cmd.Context(), opts)
	if err != nil {
		return errors.Wrapf(err, "unable to get channel ID from name")
	}
	newID := channelID.ID

	var notifyUsers *bool
	if cmd.Flags().Changed("notify-users") {
		v, _ := cmd.Flags().GetBool("notify-users")
		notifyUsers = &v
	}
	promoteResp, err := r.API.PromoteRelease(cmd.Context(), r.AppID, types.PromoteReleaseOptions{
		Sequence:    seq,
		Label:       r.Version,
		Notes:       r.Notes,
		Required:    r.Required,
		ChannelIDs:  []string{newID},
		NotifyUsers: notifyUsers,
	})
	if err != nil {
		return errors.Wrapf(err, "failed to promote release")
	}

	if r.OutputFormat == "json" {
		log := r.Progress()
		log.Silence()

		out := struct {
			Channel         string   `json:"channel"`
			ReleaseSequence int64    `json:"release_sequence"`
			VersionLabel    string   `json:"version_label"`
			Warnings        []string `json:"warnings,omitempty"`
		}{
			Channel:         newID,
			ReleaseSequence: seq,
			VersionLabel:    r.Version,
		}

		if promoteResp != nil && len(promoteResp.Warnings) > 0 {
			out.Warnings = promoteResp.Warnings
		}

		if err := print.JSON(r.Writer, out); err != nil {
			return errors.Wrap(err, "encode json output")
		}
	} else {
		if len(promoteResp.Warnings) > 0 {
			for _, w := range promoteResp.Warnings {
				fmt.Fprintf(r.Writer, "Warning: %s\n", w)
			}
		} else {
			fmt.Fprintf(r.Writer, "Channel %s successfully set to release %d\n", channelName, seq)
		}
	}

	if r.WaitForAirgap {
		log := r.Progress()
		if r.OutputFormat == "json" {
			log.Silence()
		}
		if err := r.waitForAirgapBuilds(cmd.Context(), promoteResp, r.WaitForAirgapTimeout, log); err != nil {
			return err
		}
	}

	return nil
}

func (r *Commands) waitForAirgapBuilds(ctx context.Context, promoteResp *types.PromoteReleaseResponse, timeout time.Duration, log *logger.Logger) error {
	// Short-circuit before the range below if the response is nil or carries no
	// airgap builds — both would otherwise nil-pointer-deref or no-op the loop.
	if promoteResp == nil || len(promoteResp.AirgapBuilds) == 0 {
		log.ActionWithoutSpinner("No airgap builds reported for this promotion")
		return nil
	}

	log.ActionWithSpinner("Waiting for airgap builds")

	start := time.Now()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if time.Since(start) > timeout {
			log.FinishSpinnerWithError()
			return errors.New("timed out waiting for airgap builds")
		}

		allTerminal := true
		var failures []string
		var warnings []string
		for _, build := range promoteResp.AirgapBuilds {
			status, err := r.API.GetAirgapBuildStatus(ctx, r.AppID, build.ChannelID, build.ChannelSequence)
			if err != nil {
				// Log the error but continue polling other channels — one channel's
				// transient API failure shouldn't mask the status of the rest.
				log.ChildActionWithoutSpinner("Warning: could not check airgap status for channel %s: %v", build.ChannelName, err)
				allTerminal = false
				continue
			}

			if inFlightAirgapStates[status.AirgapBuildStatus] {
				allTerminal = false
			} else if terminalFailureStates[status.AirgapBuildStatus] {
				failures = append(failures, fmt.Sprintf("channel %s (%s): %s", status.ChannelName, status.AirgapBuildStatus, status.AirgapBuildError))
			} else if status.AirgapBuildStatus == "warn" {
				warnings = append(warnings, fmt.Sprintf("channel %s (warn): %s", status.ChannelName, status.AirgapBuildError))
			}
		}

		if allTerminal {
			if len(failures) > 0 {
				log.FinishSpinnerWithError()
				for _, f := range failures {
					log.ChildActionWithoutSpinner("%s", f)
				}
				return errors.New("one or more airgap builds failed")
			}
			log.FinishSpinner()
			if len(warnings) > 0 {
				for _, w := range warnings {
					log.ChildActionWithoutSpinner("%s", w)
				}
			}
			log.ChildActionWithoutSpinner("Airgap builds complete")
			return nil
		}

		select {
		case <-ctx.Done():
			log.FinishSpinnerWithError()
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func promotionChannel(cmd *cobra.Command, args []string) (string, error) {
	channel, err := cmd.Flags().GetString("channel")
	if err != nil {
		return "", err
	}
	if len(args) == 2 {
		if cmd.Flags().Changed("channel") {
			return "", errors.New("provide the channel only once, using --channel")
		}
		channel = args[1]
	}
	if channel == "" {
		return "", errors.New("--channel is required")
	}
	return channel, nil
}
