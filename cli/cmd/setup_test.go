package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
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
	t.Setenv("REPLICATED_APP", "uncached-app")
	dir := filepath.Join(home, ".replicated", "cache")
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "replicated.cache"), []byte("{"), 0600))
	root, err := NewRootCommand(nil, io.Discard, io.Discard)
	require.NoError(t, err)
	root.SetArgs([]string{"release", "lint", "--help"})
	require.NoError(t, root.Execute())

	deps := &Commands{}
	cmd, _, err := deps.Root().Find([]string{"release", "lint"})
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

func TestResourceRequirements(t *testing.T) {
	root, err := NewRootCommand(nil, io.Discard, io.Discard)
	require.NoError(t, err)
	for need, paths := range map[cmdutil.Requirement][]string{
		cmdutil.WithAPI:       {"api", "app", "cluster", "config", "model", "network", "notification", "policy", "registry", "vm"},
		cmdutil.WithApp:       {"channel", "cluster prepare", "customer", "enterprise-portal", "installer", "instance", "release"},
		cmdutil.WithCachedAPI: {"default", "app hostname"},
		cmdutil.WithCache:     {"enterprise-portal preview"},
		cmdutil.WithLint:      {"release lint"},
	} {
		for _, path := range paths {
			t.Run(path, func(t *testing.T) {
				c, rest, err := root.Find(strings.Fields(path))
				require.NoError(t, err)
				require.Empty(t, rest)
				require.Equal(t, string(need), c.Annotations["replicated.io/requires"])
			})
		}
	}
}

func TestClusterAndPreviewSetup(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("REPLICATED_OUTPUT", "table")
	deps := &Commands{IOStreams: cmdutil.IOStreams{Stderr: io.Discard}}
	root := deps.Root()
	deps.Token = "test"
	preview, _, err := root.Find([]string{"enterprise-portal", "preview"})
	require.NoError(t, err)
	require.NoError(t, preview.PreRunE(preview, nil))
	require.NotNil(t, deps.Cache)
	require.Nil(t, deps.API)
	list, _, err := root.Find([]string{"cluster", "ls"})
	require.NoError(t, err)
	require.NotNil(t, list.PreRunE)
	require.NoError(t, list.PreRunE(list, nil))
	require.NotNil(t, deps.API)
}

func TestCompletionReusesCommandClient(t *testing.T) {
	deps := &Commands{}
	deps.PlatformOrigin = "https://api.example.test"
	deps.Root()
	deps.Token = "token"
	require.NoError(t, deps.InitCompletionClient())
	client := deps.API
	require.NotNil(t, client)
	require.Equal(t, deps.PlatformOrigin, client.GetOrigin())
	require.NoError(t, deps.setupAPI())
	require.Same(t, client, deps.API)
	require.Nil(t, deps.Cache)
	require.Error(t, (&cmdutil.Remote{}).InitCompletionClient())
}
