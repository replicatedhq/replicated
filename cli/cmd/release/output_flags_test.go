package release

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseArchiveStream(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte("test"), 0600))
	var buf bytes.Buffer
	require.NoError(t, writeArchive(dir, &buf))
	gz, err := gzip.NewReader(&buf)
	require.NoError(t, err)
	defer gz.Close()
	h, err := tar.NewReader(gz).Next()
	require.NoError(t, err)
	require.Equal(t, "manifest.yaml", h.Name)
}
