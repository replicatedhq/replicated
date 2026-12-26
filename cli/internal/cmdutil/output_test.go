package cmdutil

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestResolveOutputFormat_ExplicitFlagWins(t *testing.T) {
	// Set env var
	t.Setenv("REPLICATED_OUTPUT", "json")

	r := &Dependencies{OutputFormat: "table"}
	cmd := &cobra.Command{}
	cmd.Flags().StringVarP(&r.OutputFormat, "output", "o", "table", "")
	cmd.Flags().Set("output", "wide")

	r.ResolveOutputFormat(cmd)
	require.Equal(t, "wide", r.OutputFormat)
}

func TestResolveOutputFormat_EnvVarWinsOverDefault(t *testing.T) {
	t.Setenv("REPLICATED_OUTPUT", "json")

	r := &Dependencies{OutputFormat: "table"}
	cmd := &cobra.Command{}
	cmd.Flags().StringVarP(&r.OutputFormat, "output", "o", "table", "")

	r.ResolveOutputFormat(cmd)
	require.Equal(t, "json", r.OutputFormat)
}

func TestResolveOutputFormat_DefaultTable(t *testing.T) {
	r := &Dependencies{OutputFormat: "table"}
	cmd := &cobra.Command{}
	cmd.Flags().StringVarP(&r.OutputFormat, "output", "o", "table", "")

	r.ResolveOutputFormat(cmd)
	require.Equal(t, "table", r.OutputFormat)
}
