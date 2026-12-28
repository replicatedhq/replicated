package cmdutil

import (
	"errors"
	"io"
	"os"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/pkg/api"
	replicatedcache "github.com/replicatedhq/replicated/pkg/cache"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/spf13/cobra"
)

// IOStreams holds the command's input, output and interaction settings.
type IOStreams struct {
	Stdin                     io.Reader
	Stdout, Stderr            io.Writer
	Writer                    *tabwriter.Writer
	OutputFormat              string
	Quiet                     bool
	NonInteractive, AssumeYes bool
}

// Application is shared only by commands that use the selected app or local defaults.
type Application struct {
	AppID, AppSlug, AppSelector string
	Cache                       *replicatedcache.Cache
}

// Remote is populated after parsing the selected command's flags.
type Remote struct {
	API            *api.Client
	RegistryOrigin string
	SetupAPI       func() error
}

// Auth is used by the root and portal preview to resolve credentials.
type Auth struct {
	Token, Profile, PlatformOrigin string
}

func (r *Application) HasApp() bool {
	return r.AppID != "" || r.AppSlug != ""
}

func (r *IOStreams) ResolveOutputFormat(cmd *cobra.Command) {
	if cmd.Flags().Changed("output") {
		return // explicit flag wins
	}
	if env := os.Getenv("REPLICATED_OUTPUT"); env != "" {
		r.OutputFormat = env
	}
}

// Progress keeps diagnostics and spinners off the result stream.
func (r *IOStreams) Progress() *logger.Logger {
	out := r.Stderr
	if out == nil {
		out = io.Discard
	}
	log := logger.NewLogger(out)
	if r.OutputFormat == "json" || r.Quiet {
		log.Silence()
	}
	if os.Getenv("CI") != "" || r.NonInteractive {
		log.SetIsTerminal(false)
	}
	return log
}

// InitCompletionClient also supports standalone resource commands with an
// injected client. Shell completion runs outside Cobra's pre-run hooks.
func (r *Remote) InitCompletionClient() error {
	if r.API != nil {
		return nil
	}
	if r.SetupAPI != nil {
		if err := r.SetupAPI(); err != nil {
			return err
		}
	}
	if r.API == nil {
		return errors.New("API client is not configured")
	}
	return nil
}
