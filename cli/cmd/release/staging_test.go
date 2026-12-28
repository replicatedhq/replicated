package release

import (
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestStagePreservesDestination(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "output")
	require.NoError(t, os.Mkdir(dest, 0750))
	before, err := os.Stat(dest)
	require.NoError(t, err)
	require.Error(t, publishStage(filepath.Join(dest, "missing"), dest))
	stage, err := newStage(dest)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(stage, "app.yaml"), nil, 0600))
	require.NoError(t, publishStage(stage, dest))
	after, err := os.Stat(dest)
	require.NoError(t, err)
	require.True(t, os.SameFile(before, after))
	require.Equal(t, before.Mode(), after.Mode())
	require.FileExists(t, filepath.Join(dest, "app.yaml"))
}
