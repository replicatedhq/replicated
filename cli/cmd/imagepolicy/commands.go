package imagepolicy

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
	*cmdutil.Application
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote, application *cmdutil.Application) *Commands {
	return &Commands{IOStreams: streams, Remote: remote, Application: application}
}
