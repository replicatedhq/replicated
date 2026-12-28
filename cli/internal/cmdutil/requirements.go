package cmdutil

import "github.com/spf13/cobra"

// Requirement declares the resources a command needs after flags are parsed.
type Requirement string

const (
	WithReleaseSource Requirement = "release-source"
	WithLint          Requirement = "lint"
	Local             Requirement = "local"
	WithCache         Requirement = "cache"
	WithAPI           Requirement = "api"
	WithApp           Requirement = "app"
	WithPolicyApp     Requirement = "policy-app"
	WithCachedAPI     Requirement = "cached-api"
)
const requirementKey = "replicated.io/requires"

func Require(cmd *cobra.Command, requirement Requirement) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[requirementKey] = string(requirement)
}

// BindSetup resolves group defaults once when constructing the tree. Local
// pre-run validation remains attached to the individual command.
func BindSetup(cmd *cobra.Command, inherited Requirement, prepare func(*cobra.Command, Requirement) error) {
	if value, ok := cmd.Annotations[requirementKey]; ok {
		inherited = Requirement(value)
	}
	if cmd.Runnable() && inherited != Local {
		previous := cmd.PreRunE
		cmd.PreRunE = func(c *cobra.Command, args []string) error {
			if err := prepare(c, inherited); err != nil {
				return err
			}
			if previous != nil {
				return previous(c, args)
			}
			if c.PreRun != nil {
				c.PreRun(c, args)
			}
			return nil
		}
	}
	for _, child := range cmd.Commands() {
		BindSetup(child, inherited, prepare)
	}
}
