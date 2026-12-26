package model

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateLayerFile(t *testing.T) {
	base := t.TempDir()
	dest := filepath.Join(base, "model")
	require.NoError(t, os.Mkdir(dest, 0755))
	root, err := os.OpenRoot(dest)
	require.NoError(t, err)
	defer root.Close()
	f, err := createLayerFile(root, "nested/layer")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	require.FileExists(t, filepath.Join(dest, "nested", "layer"))

	outside := filepath.Join(base, "outside")
	for _, name := range []string{"../outside", outside, "nested/../../outside"} {
		_, err := createLayerFile(root, name)
		require.Error(t, err, name)
	}
	require.NoFileExists(t, outside)
	t.Run("symlink", func(t *testing.T) {
		if err := os.Symlink(base, filepath.Join(dest, "link")); err != nil {
			t.Skip(err)
		}
		_, err := createLayerFile(root, "link/outside")
		require.Error(t, err)
		require.NoFileExists(t, outside)
	})
}
