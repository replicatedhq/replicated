package customer

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestDownloadOutputFlags(t *testing.T) {
	root := &cobra.Command{Use: "root"}
	root.PersistentFlags().StringP("output", "o", "table", "format")
	r := New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{})
	cmd := r.InitCustomersDownloadLicenseCommand(root)
	require.NoError(t, cmd.ParseFlags([]string{"Acme", "-o", "json", "--output-file", "license.yaml"}))
	require.Equal(t, "json", cmd.Flag("output").Value.String())
	require.Equal(t, "license.yaml", cmd.Flag("output-file").Value.String())
}
