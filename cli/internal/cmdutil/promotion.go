package cmdutil

import (
	"context"
	"fmt"
	"os"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func GitSHABranch() (sha string, branch string, dirty bool, err error) {
	path := "."
	rev := "HEAD"
	repository, err := git.PlainOpenWithOptions(path, &git.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return "", "", false, fmt.Errorf("git open '%q' failed: %w", path, err)
	}
	h, err := repository.ResolveRevision(plumbing.Revision(rev))
	if err != nil {
		return "", "", false, fmt.Errorf("git resolve revision '%q' failed: %w", rev, err)
	}
	head, err := repository.Head()
	if err != nil {
		return "", "", false, fmt.Errorf("git resolve HEAD failed: %w", err)
	}

	worktree, err := repository.Worktree()
	if err != nil {
		return "", "", false, fmt.Errorf("git get worktree failed: %w", err)
	}
	status, err := worktree.Status()
	if err != nil {
		return "", "", false, fmt.Errorf("git get status failed: %w", err)
	}

	branchName := head.Name().Short()

	// for GH Actions, prefer env branch
	envBranch := os.Getenv("GITHUB_BRANCH_NAME")
	if envBranch != "" {
		branchName = envBranch
	}

	return h.String()[0:7], branchName, !status.IsClean(), nil
}

func (r *Application) GetOrCreateChannelForPromotion(ctx context.Context, client *api.Client, channelName string, createIfAbsent bool) (string, error) {
	description := "" // todo: do we want a flag for the desired channel description

	opts := api.GetOrCreateChannelOptions{
		AppID:          r.AppID,
		NameOrID:       channelName,
		Description:    description,
		CreateIfAbsent: createIfAbsent,
	}
	channel, err := client.GetOrCreateChannelByName(ctx, opts)
	if err != nil {
		return "", errors.Wrapf(err, "get-or-create channel %q", channelName)
	}

	return channel.ID, nil
}

func BindPromoteTo(cmd *cobra.Command, target *string) {
	cmd.Flags().StringVar(target, "promote-to", "", "Promote to this channel name, slug or ID after creation")
	cmd.Flags().MarkHidden("promote")
	cmd.MarkFlagsMutuallyExclusive("promote", "promote-to")
}

// Accept the original second positional argument for scripts, but never
// silently prefer one destination over another.
