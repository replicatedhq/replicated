package cmd

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type helpGroup struct {
	Title    string
	Commands []*cobra.Command
}

// Generate help from the registered commands so hidden and newly added
// commands follow the same visibility rules as Cobra.
func helpGroups(root *cobra.Command) []helpGroup {
	groups := []helpGroup{{Title: "Releases"}, {Title: "Customers"}, {Title: "Testing"}, {Title: "Account and configuration"}, {Title: "Other commands"}}
	for _, c := range root.Commands() {
		if !c.IsAvailableCommand() {
			continue
		}
		i := 4
		switch c.Name() {
		case "app", "channel", "release", "installer":
			i = 0
		case "customer", "instance", "notification", "enterprise-portal":
			i = 1
		case "cluster", "network", "vm":
			i = 2
		case "config", "default", "login", "logout", "profile", "registry", "policy":
			i = 3
		}
		groups[i].Commands = append(groups[i].Commands, c)
	}
	return groups
}

func requiredFlags(cmd *cobra.Command) string {
	var flags []string
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if len(f.Annotations[cobra.BashCompOneRequiredFlag]) > 0 && !f.Hidden && f.Deprecated == "" {
			flags = append(flags, "--"+f.Name)
		}
	})
	return strings.Join(flags, ", ")
}
