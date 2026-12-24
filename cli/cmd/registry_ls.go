package cmd

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitRegistryList(parent *cobra.Command) *cobra.Command {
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
	addListOptions(cmd, "slug, name")

	return cmd
}

func (r *runners) listRegistries(cmd *cobra.Command, args []string) error {
	kotsRegistries, err := r.kotsAPI.ListRegistries()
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
	kotsRegistries = listRows(readListOptions(cmd), kotsRegistries, func(x types.Registry) listKey { return listKey{slug: x.Slug, name: x.Endpoint} })
	return print.Registries(r.outputFormat, r.w, kotsRegistries)
}
