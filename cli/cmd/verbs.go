package cmd

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// Apply the same public vocabulary to every resource group. Keep previous
// spellings as aliases so existing scripts and examples continue to work.
func canonicalizeVerbs(parent *cobra.Command) {
	for _, cmd := range parent.Commands() {
		old := cmd.Name()
		var verb string
		switch old {
		case "ls":
			verb = "list"
		case "rm":
			verb = "delete"
		case "show", "inspect":
			verb = "get"
		case "enable-semantic-versioning", "disable-semantic-versioning":
			cmd.Hidden = true
		}
		if verb != "" {
			cmd.Use = verb + strings.TrimPrefix(cmd.Use, old)
			cmd.Aliases = slices.DeleteFunc(cmd.Aliases, func(s string) bool { return s == verb || s == old })
			cmd.Aliases = append(cmd.Aliases, old)
		}
		canonicalizeVerbs(cmd)
	}
}
