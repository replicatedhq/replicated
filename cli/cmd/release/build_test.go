package release

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestBuildArtifact(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("app.yaml", []byte("kind: Application"), 0600))
	run := func(args ...string) (string, error) {
		var buf bytes.Buffer
		root := &cobra.Command{Use: "release", SilenceErrors: true, SilenceUsage: true}
		New(&cmdutil.IOStreams{Stdout: &buf}, nil, nil).initBuild(root)
		root.SetOut(io.Discard)
		root.SetArgs(append([]string{"build"}, args...))
		err := root.Execute()
		return buf.String(), err
	}
	payload, err := run("--dir", ".")
	require.NoError(t, err)
	require.NoError(t, validateArtifact([]byte(payload)))
	_, err = run("--file", "app.yaml", "--output-file", "release.json")
	require.NoError(t, err)
	_, err = run("--file", "app.yaml", "--output-file", "release.json")
	require.ErrorIs(t, err, os.ErrExist)
	data, err := os.ReadFile("release.json")
	require.NoError(t, err)
	require.Equal(t, payload, string(data)+"\n")
	for _, invalid := range []string{"[]", "null", payload + "[]", `[{"path":"../bad","name":"bad"}]`} {
		require.Error(t, validateArtifact([]byte(invalid)))
	}
}
func TestBuildLocalChart(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("chart", 0700))
	require.NoError(t, os.WriteFile("chart/Chart.yaml", []byte("apiVersion: v2\nname: app\nversion: 1.0.0\n"), 0600))
	require.NoError(t, os.WriteFile(".replicated", []byte("charts:\n  - path: chart\n"), 0600))
	a, err := buildPayload("", "")
	require.NoError(t, err)
	require.Contains(t, a, "app-1.0.0.tgz")
	b, err := buildPayload("", "")
	require.NoError(t, err)
	require.Equal(t, a, b)
	files, err := os.ReadDir("chart")
	require.NoError(t, err)
	require.Len(t, files, 1)
}
