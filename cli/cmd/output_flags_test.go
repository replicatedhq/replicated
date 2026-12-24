package cmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadOutputFlags(t *testing.T) {
	root := &cobra.Command{Use: "root"}
	root.PersistentFlags().StringP("output", "o", "table", "format")
	r := &runners{}
	cmd := r.InitCustomersDownloadLicenseCommand(root)
	require.NoError(t, cmd.ParseFlags([]string{"Acme", "-o", "json", "--output-file", "license.yaml"}))
	require.Equal(t, "json", cmd.Flag("output").Value.String())
	require.Equal(t, "license.yaml", cmd.Flag("output-file").Value.String())
}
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
