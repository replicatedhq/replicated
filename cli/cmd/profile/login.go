package profile

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/credentials"
	"github.com/spf13/cobra"
)

type loginOptions struct {
	*Commands
	Endpoint string
}

func (c *Commands) InitLoginCommand(parent *cobra.Command) *cobra.Command {
	r := &loginOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "login",
		Short:        "Log in to Replicated",
		Long:         `This command will open your browser to ask you authentication details and create / retrieve an API token for the CLI to use.`,
		SilenceUsage: true,
		RunE:         r.login,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Endpoint, "endpoint", "https://vendor.replicated.com", "The endpoint to use for the login process. Defaults to https://vendor.replicated.com")
	cmd.Flags().MarkHidden("endpoint")

	return cmd
}

func (r *loginOptions) login(cmd *cobra.Command, _ []string) error {
	if r.NonInteractive {
		return errors.New("login requires a browser, use REPLICATED_API_TOKEN with --non-interactive")
	}
	endpoint := r.Endpoint

	// if we are already logged in, just return
	currentCredentials, err := credentials.GetCurrentCredentials()
	if err == nil {
		if currentCredentials.IsEnv {
			return errors.New("REPLICATED_API_TOKEN is set. Please unset it to login with a different account.")
		}
		return errors.New("There are already credentials on this machine. Please run `replicated logout` to remove them.")
	}
	if err != credentials.ErrCredentialsNotFound {
		return err
	}

	// open a browser to the login page
	if err := credentials.Fetch(cmd.Context(), endpoint); err != nil {
		if err == credentials.ErrNoBrowser {
			return fmt.Errorf("No browser could be found. Please visit %s to login and create an API token.", endpoint)
		}
		return err
	}

	return nil
}
