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

func TestClusterWatchRejectsFilter(t *testing.T) {
	cmd := (&runners{}).InitClusterList(&cobra.Command{})
	require.NoError(t, cmd.ParseFlags([]string{"--watch", "--filter", "foo"}))
	require.ErrorContains(t, cmd.PreRunE(cmd, nil), "--watch cannot be combined")
}

func TestVersionOrderWithLabels(t *testing.T) {
	rows := []string{"stable", "1.10.0", "1.10.0-rc.1", "beta", "1.9.0"}
	got := listRows(listOptions{field: "version"}, rows, func(v string) listKey { return listKey{version: v} })
	require.Equal(t, []string{"1.9.0", "1.10.0-rc.1", "1.10.0", "beta", "stable"}, got)
}
