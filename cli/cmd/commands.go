package cmd

import "github.com/replicatedhq/replicated/cli/internal/cmdutil"

// Commands owns one invocation. Resource constructors receive only the
// services they use, with credentials resolved after flag parsing.
type Commands struct {
	cmdutil.IOStreams
	cmdutil.Application
	cmdutil.Auth
	cmdutil.Remote
	Debug        bool
	LinterOrigin string
}
