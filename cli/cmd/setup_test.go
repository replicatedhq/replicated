package cmd

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestLocalSetupAvoidsCacheAndCredentials(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("REPLICATED_RELEASE_VALIDATION_V2", "1")
	t.Setenv("REPLICATED_OUTPUT", "json")
	dir := filepath.Join(home, ".replicated", "cache")
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "replicated.cache"), []byte("{"), 0600))
	root, err := NewRootCommand(nil, io.Discard, io.Discard)
	require.NoError(t, err)
	root.SetArgs([]string{"release", "lint", "--help"})
	require.NoError(t, root.Execute())

	deps := &cmdutil.Dependencies{}
	cmd, _, err := New(deps).Root().Find([]string{"release", "lint"})
	require.NoError(t, err)
	require.NoError(t, cmd.PreRunE(cmd, nil))
	require.Nil(t, deps.Cache)
	require.Empty(t, deps.Token)
	require.Equal(t, "json", deps.OutputFormat)
	require.NoError(t, cmd.Flags().Set("dir", "manifests"))
	require.ErrorContains(t, cmd.PreRunE(cmd, nil), "initialize cache")
}
func TestSetupRunsOnceAndPreservesValidation(t *testing.T) {
	parent := &cobra.Command{Use: "parent"}
	cmdutil.Require(parent, cmdutil.WithAPI)
	var calls []string
	leaf := &cobra.Command{Use: "leaf", Run: func(*cobra.Command, []string) {}, PreRunE: func(*cobra.Command, []string) error {
		calls = append(calls, "validate")
		return nil
	}}
	parent.AddCommand(leaf)
	cmdutil.BindSetup(parent, cmdutil.Local, func(_ *cobra.Command, need cmdutil.Requirement) error {
		require.Equal(t, cmdutil.WithAPI, need)
		calls = append(calls, "prepare")
		return nil
	})
	parent.SetArgs([]string{"leaf"})
	require.NoError(t, parent.Execute())
	require.Equal(t, []string{"prepare", "validate"}, calls)
}
