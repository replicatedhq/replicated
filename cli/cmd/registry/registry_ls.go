package registry

import (
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitRegistryList(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "ls [NAME]",
		Aliases:      []string{"list"},
		Short:        "list registries",
		Long:         `list registries, or a single registry by name`,
		RunE:         r.listRegistries,
		SilenceUsage: true,
	}
	cmd.Args = cobra.MaximumNArgs(1)
	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "slug, name")

	return cmd
}

func (r *Commands) listRegistries(cmd *cobra.Command, args []string) error {
	kotsRegistries, err := r.API.ListRegistries(cmd.Context())
	if err != nil {
		return errors.Wrap(err, "list registries")
	}

	if len(args) > 0 {
		registrySearch := args[0]
		var resultRegistries []types.Registry
		for _, registry := range kotsRegistries {
			if strings.Contains(registry.Endpoint, registrySearch) ||
				strings.Contains(registry.Slug, registrySearch) {
				resultRegistries = append(resultRegistries, registry)
			}
		}

		kotsRegistries = resultRegistries
	}
	kotsRegistries = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), kotsRegistries, func(x types.Registry) cmdutil.ListKey { return cmdutil.ListKey{Slug: x.Slug, Name: x.Endpoint} })
	return print.Registries(r.OutputFormat, r.Writer, kotsRegistries)
}
