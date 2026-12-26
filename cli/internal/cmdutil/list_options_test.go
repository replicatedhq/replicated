package cmdutil

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestListOptions(t *testing.T) {
	rows := []ListKey{{Name: "Beta", Sequence: 2}, {Name: "Alpha", Sequence: 10}, {Name: "Delta", Sequence: 4}}
	got := ListRows(ListOptions{Filter: "a", Field: "sequence", Desc: true, Size: 1, Page: 1}, rows, func(k ListKey) ListKey { return k })
	require.Equal(t, []ListKey{rows[2]}, got)
	require.Empty(t, ListRows(ListOptions{Size: 2, Page: int(^uint(0) >> 1)}, rows, func(k ListKey) ListKey { return k }))
	for _, args := range [][]string{{"--page", "0"}, {"--limit", "-1"}, {"--page-size", "0"}, {"--sort", "secret"}, {"--page-size", "2", "--page", "1", "--limit", "1"}} {
		cmd := &cobra.Command{}
		AddListOptions(cmd, "name, id")
		require.NoError(t, cmd.ParseFlags(args))
		require.Error(t, cmd.PreRunE(cmd, nil))
	}
}

func TestVersionOrderWithLabels(t *testing.T) {
	rows := []string{"stable", "1.10.0", "1.10.0-rc.1", "beta", "1.9.0"}
	got := ListRows(ListOptions{Field: "version"}, rows, func(v string) ListKey { return ListKey{Version: v} })
	require.Equal(t, []string{"1.9.0", "1.10.0-rc.1", "1.10.0", "beta", "stable"}, got)
}
