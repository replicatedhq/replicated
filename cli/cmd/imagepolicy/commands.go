package imagepolicy

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
)

// Commands constructs commands with shared services and invocation settings.
// Each constructor allocates its own flag values.
type Commands struct{ *cmdutil.Dependencies }

func New(deps *cmdutil.Dependencies) *Commands {
	return &Commands{Dependencies: deps}
}
