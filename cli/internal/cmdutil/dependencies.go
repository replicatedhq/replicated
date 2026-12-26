package cmdutil

import (
	"io"
	"os"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/pkg/logger"

	"github.com/replicatedhq/replicated/pkg/credentials"

	replicatedcache "github.com/replicatedhq/replicated/pkg/cache"

	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

// Dependencies is shared by commands in one invocation. Command flags stay
// with their constructors. API clients and the app are resolved after parsing.
type Dependencies struct {
	AppID        string
	AppSlug      string
	API          *api.Client
	Stdin        io.Reader
	Stdout       io.Writer
	OutputFormat string
	Writer       *tabwriter.Writer

	RootOptions
	Cache  *replicatedcache.Cache
	Stderr io.Writer
}

func (r *Dependencies) HasApp() bool {
	return r.AppID != "" || r.AppSlug != ""
}

func (r *Dependencies) ResolveOutputFormat(cmd *cobra.Command) {
	if cmd.Flags().Changed("output") {
		return // explicit flag wins
	}
	if env := os.Getenv("REPLICATED_OUTPUT"); env != "" {
		r.OutputFormat = env
	}
}

// RootOptions contains only settings common to the command tree.
type RootOptions struct {
	AppSelector    string
	Token          string
	Profile        string
	PlatformOrigin string
	RegistryOrigin string
	LinterOrigin   string
	Debug          bool
	NonInteractive bool
	AssumeYes      bool
}

// InitCompletionClient sets up API access for shell completion, which runs
// outside Cobra's standard pre-run hooks.
func (r *Dependencies) InitCompletionClient() error {
	if r.API != nil {
		return nil
	}
	token := r.Token
	if token == "" {
		creds, err := credentials.GetCurrentCredentials()
		if err != nil {
			return err
		}
		token = creds.APIToken
	}
	r.API = api.New(r.PlatformOrigin, token)
	return nil
}

// Progress keeps diagnostics and spinners off the result stream.
func (r *Dependencies) Progress() *logger.Logger {
	out := r.Stderr
	if out == nil {
		out = io.Discard
	}
	return logger.NewLogger(out)
}
