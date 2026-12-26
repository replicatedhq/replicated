package cmd

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitInstallerList(parent *cobra.Command) {
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List an app's Kubernetes Installers",
		Long:    "List an app's https://kurl.sh Kubernetes Installers",
	}

	parent.AddCommand(cmd)
	addListOptions(cmd, "sequence, id")

	cmd.RunE = r.installerList
}

func (r *runners) installerList(cmd *cobra.Command, _ []string) error {
	if !r.hasApp() {
		return errors.New("no app specified")
	}

	installers, err := r.api.ListInstallers(r.appID)
	if err != nil {
		return err
	}

	installers = listRows(readListOptions(cmd), installers, func(x types.InstallerSpec) listKey { return listKey{sequence: x.Sequence, id: x.KurlInstallerID} })
	return print.Installers(r.outputFormat, r.w, installers)
}
