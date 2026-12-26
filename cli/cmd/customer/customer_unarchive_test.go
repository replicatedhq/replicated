package customer

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestCustomerUnarchiveMissingArgs(t *testing.T) {
	r := New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{AppID: "app-id"})
	parent := r.InitCustomersCommand(&cobra.Command{Use: "replicated"})
	cmd := r.InitCustomersUnarchiveCommand(parent)
	require.EqualError(t, cmd.Args(cmd, nil), "requires at least 1 arg(s), only received 0")
}
