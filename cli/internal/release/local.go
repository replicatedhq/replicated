package release

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"helm.sh/helm/v3/pkg/action"
)

// PackageLocalChart packages only vendored dependencies and never writes into the project.
func PackageLocalChart(path, stage string) error {
	tmp, err := os.MkdirTemp("", "replicated-chart-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	pack := action.NewPackage()
	pack.Destination = tmp
	name, err := pack.Run(path, nil)
	if err != nil {
		return fmt.Errorf("package local chart %s (vendor dependencies before building): %w", path, err)
	}
	src, err := os.Open(name)
	if err != nil {
		return err
	}
	defer src.Close()
	dest, err := os.OpenFile(filepath.Join(stage, filepath.Base(name)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = normalizeChart(dest, src)
	closeErr := dest.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// Helm puts the current time on each tar entry. Strip it for reproducible builds.
func normalizeChart(dst io.Writer, src io.Reader) error {
	reader, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()
	tr := tar.NewReader(reader)
	writer := gzip.NewWriter(dst)
	tw := tar.NewWriter(writer)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		h.ModTime = time.Unix(0, 0)
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := io.Copy(tw, tr); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return writer.Close()
}
