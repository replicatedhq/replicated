package installer

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitInstallerList(parent *cobra.Command) {
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List an app's Kubernetes Installers",
		Long:    "List an app's https://kurl.sh Kubernetes Installers",
	}

	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "sequence, id")

	cmd.RunE = r.installerList
}

func (r *Commands) installerList(cmd *cobra.Command, _ []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	installers, err := r.API.ListInstallers(cmd.Context(), r.AppID)
	if err != nil {
		return err
	}

	installers = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), installers, func(x types.InstallerSpec) cmdutil.ListKey {
		return cmdutil.ListKey{Sequence: x.Sequence, ID: x.KurlInstallerID}
	})
	return print.Installers(r.OutputFormat, r.Writer, installers)
}
