package cmd

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestIndependentCommandTrees(t *testing.T) {
	first, err := NewRootCommand(nil, io.Discard, io.Discard)
	require.NoError(t, err)
	require.NoError(t, first.ParseFlags([]string{"--app", "one", "--token", "test-token", "--profile", "test", "--yes", "--non-interactive", "--output", "json"}))
	second, err := NewRootCommand(nil, io.Discard, io.Discard)
	require.NoError(t, err)
	for _, name := range []string{"app", "token", "profile", "yes", "non-interactive", "output"} {
		require.NotEqual(t, first.Flag(name).Value.String(), second.Flag(name).Value.String(), name)
		require.Equal(t, second.Flag(name).DefValue, second.Flag(name).Value.String(), name)
	}
}

func TestIndependentCommandFlags(t *testing.T) {
	root, err := NewRootCommand(nil, io.Discard, io.Discard)
	require.NoError(t, err)
	find := func(path ...string) *cobra.Command {
		c, left, err := root.Find(path)
		require.NoError(t, err)
		require.Empty(t, left)
		return c
	}
	for _, tc := range []struct {
		first, second *cobra.Command
		flag, value   string
	}{
		{find("registry", "add", "ghcr"), find("registry", "add", "dockerhub"), "username", "alice"},
		{find("cluster", "versions"), find("vm", "versions"), "distribution", "k3s"},
		{find("release", "create"), find("release", "lint"), "fail-on", "warn"},
		{find("instance", "get"), find("customer", "instance", "get"), "customer", "one"},
		{find("cluster", "create"), find("cluster", "addon", "create", "object-store"), "bucket-prefix", "test"},
	} {
		require.NoError(t, tc.first.Flags().Set(tc.flag, tc.value))
		other := tc.second.Flag(tc.flag)
		require.NotNil(t, other)
		require.Equal(t, other.DefValue, other.Value.String(), tc.second.CommandPath())
	}
}

func TestArgumentErrorsUseInjectedStderr(t *testing.T) {
	var stdout, stderr bytes.Buffer
	root, err := NewRootCommand(nil, &stdout, &stderr)
	require.NoError(t, err)
	root.SetArgs([]string{"release", "promote", "15"})
	require.Error(t, root.Execute())
	require.Contains(t, stderr.String(), "--channel is required")
	require.Empty(t, stdout.String())
}

func TestRootInput(t *testing.T) {
	root, err := NewRootCommand(nil, nil, nil)
	require.NoError(t, err)
	require.Same(t, os.Stdin, root.InOrStdin())
	in := bytes.NewBufferString("hello")
	root, err = NewRootCommand(in, nil, nil)
	require.NoError(t, err)
	require.Same(t, in, root.InOrStdin())
}
