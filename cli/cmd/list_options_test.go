package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestListOptions(t *testing.T) {
	rows := []listKey{{name: "Beta", sequence: 2}, {name: "Alpha", sequence: 10}, {name: "Delta", sequence: 4}}
	got := listRows(listOptions{filter: "a", field: "sequence", desc: true, size: 1, page: 1}, rows, func(k listKey) listKey { return k })
	require.Equal(t, []listKey{rows[2]}, got)
	require.Empty(t, listRows(listOptions{size: 2, page: int(^uint(0) >> 1)}, rows, func(k listKey) listKey { return k }))
	for _, args := range [][]string{{"--page", "0"}, {"--limit", "-1"}, {"--page-size", "0"}, {"--sort", "secret"}, {"--page-size", "2", "--page", "1", "--limit", "1"}} {
		cmd := &cobra.Command{}
		addListOptions(cmd, "name, id")
		require.NoError(t, cmd.ParseFlags(args))
		require.Error(t, cmd.PreRunE(cmd, nil))
	}
}
