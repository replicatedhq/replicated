package customer

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestCustomerSelector(t *testing.T) {
	for _, args := range [][]string{{"Acme Inc"}, {"--customer", "Acme Inc"}, {}, {"A", "B"}, {"--customer", "A", "B"}, {""}} {
		var got string
		cmd := &cobra.Command{Use: "test", SilenceUsage: true, SilenceErrors: true, Run: func(*cobra.Command, []string) {}}
		bindCustomerSelector(cmd, &got)
		cmd.SetArgs(args)
		err := cmd.Execute()
		if len(args) > 0 && args[len(args)-1] == "Acme Inc" {
			require.NoError(t, err)
			require.Equal(t, "Acme Inc", got)
		} else {
			require.Error(t, err)
		}
	}
}
