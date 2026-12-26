package cmd

import (
	"context"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type deleteAppOpts struct {
	force bool
}

func (r *runners) InitAppRm(parent *cobra.Command) *cobra.Command {
	opts := deleteAppOpts{}
	cmd := &cobra.Command{
		Use:     "rm APP",
		Aliases: []string{"delete"},
		Short:   "Delete an application",
		Long: `Delete an application from your Replicated account.

This command allows you to permanently remove an application from your account.
Once deleted, the application and all associated data will be irretrievably lost.

Use this command with caution as there is no way to undo this operation.`,
		Example: `# Delete a app named "My App"
replicated app delete "My App"

# Delete an app and skip the confirmation prompt
replicated app delete "Another App" --yes

# Delete an app and output the result in JSON format
replicated app delete "Custom App" --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("provide one app name, slug or ID")
			}
			return r.deleteApp(cmd.Context(), cmd, args[0], opts)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	addDryRun(cmd)
	cmd.Flags().BoolVar(&opts.force, "force", false, "Skip confirmation prompt. There is no undo for this action.")

	return cmd
}

func (r *runners) deleteApp(ctx context.Context, cmd *cobra.Command, appName string, opts deleteAppOpts) error {
	log := logger.NewLogger(r.w).SetIsTerminal(r.stdoutIsTTY)
	showSpinners := r.outputFormat == "table"

	if showSpinners {
		log.ActionWithSpinner("Fetching App")
	}
	app, err := r.kotsAPI.GetApp(ctx, appName, true)
	if err != nil {
		if showSpinners {
			log.FinishSpinnerWithError()
		}
		return errors.Wrap(err, "list apps")
	}
	if showSpinners {
		log.FinishSpinner()
	}

	if isDryRun(cmd) {
		return r.previewChange("delete app", app.ID)
	}

	apps := []types.AppAndChannels{
		{
			App: app,
		},
	}

	err = print.Apps(r.outputFormat, r.w, apps)
	if err != nil {
		return errors.Wrap(err, "print app")
	}

	if !opts.force && !assumeYes {
		answer, err := promptConfirmDelete()
		if err != nil {
			return errors.Wrap(err, "confirm deletion")
		}

		if answer != "yes" {
			return errors.New("prompt declined")
		}
	}

	if showSpinners {
		log.ActionWithSpinner("Deleting App")
	}
	err = r.kotsAPI.DeleteKOTSApp(ctx, app.ID)
	if err != nil {
		if showSpinners {
			log.FinishSpinnerWithError()
		}
		return errors.Wrap(err, "delete app")
	}
	if showSpinners {
		log.FinishSpinner()
	}

	return nil
}

var templates = &promptui.PromptTemplates{
	Prompt:  "{{ . | bold }} ",
	Valid:   "{{ . | green }} ",
	Invalid: "{{ . | red }} ",
	Success: "{{ . | bold }} ",
}

func promptConfirmDelete() (string, error) {
	if err := ensureInteractive(); err != nil {
		return "", errors.Wrap(err, "use --yes to skip the confirmation prompt")
	}

	prompt := promptui.Prompt{
		Label:     "Delete the above listed application? There is no undo:",
		Templates: templates,
		Default:   "",
		Validate: func(input string) error {
			// "no" will exit with a "prompt declined" error, just in case they don't think to ctrl+c
			if input == "no" || input == "yes" {
				return nil
			}
			return errors.New(`only "yes" will be accepted`)
		},
	}

	for {
		result, err := prompt.Run()
		if err != nil {
			if err == promptui.ErrInterrupt {
				return "", errors.New("interrupted")
			}
			continue
		}

		return result, nil
	}
}
