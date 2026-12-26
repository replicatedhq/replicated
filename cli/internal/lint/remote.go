package lint

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"helm.sh/helm/v3/pkg/chart/loader"
)

var (
	validFailOnValues = map[string]interface{}{
		"error": nil,
		"warn":  nil,
		"info":  nil,
		"none":  nil,
		"":      nil,
	}
)

type Options struct {
	Writer       *tabwriter.Writer
	OutputFormat string
	YAMLDir      string
	Chart        string
	FailOn       string
	Verbose      bool
}

type Remote interface {
	LintRelease(context.Context, []byte, bool, string) ([]types.LintMessage, error)
}

func (r *Options) RunRemote(ctx context.Context, client Remote) error {
	var isBuildersRelease bool
	var lintReleaseData []byte
	var contentType string
	if r.YAMLDir != "" {
		isHelmChartsOnly, err := isHelmChartsOnly(r.YAMLDir)
		if err != nil {
			return errors.Wrap(err, "failed to check if yaml dir is helm charts only")
		}
		data, err := tarYAMLDir(r.YAMLDir)
		if err != nil {
			return errors.Wrap(err, "failed to read yaml dir")
		}
		lintReleaseData = data
		isBuildersRelease = isHelmChartsOnly
		contentType = "application/tar"
	} else if r.Chart != "" {
		data, err := os.ReadFile(r.Chart)
		if err != nil {
			return errors.Wrap(err, "failed to read chart file")
		}
		lintReleaseData = data
		isBuildersRelease = true
		contentType = "application/gzip"
	} else {
		return errors.Errorf("a yaml directory or a chart file is required")
	}

	if _, ok := validFailOnValues[r.FailOn]; !ok {
		return errors.Errorf("fail-on value %q not supported, supported values are [info, warn, error, none]", r.FailOn)
	}

	lintResult, err := client.LintRelease(ctx, lintReleaseData, isBuildersRelease, contentType)
	if err != nil {
		return errors.Wrap(err, "failed to lint release")
	}

	if err := print.LintErrors(r.OutputFormat, r.Writer, lintResult); err != nil {
		return errors.Wrap(err, "failed to print lint errors")
	}

	if hasError := shouldFail(lintResult, r.FailOn); hasError {
		return errors.Errorf("One or more errors of severity %q or higher were found", r.FailOn)
	}

	return nil
}

func shouldFail(lintResult []types.LintMessage, failOn string) bool {
	switch failOn {
	case "", "none":
		return false
	case "error":
		for _, msg := range lintResult {
			if msg.Type == "error" {
				return true
			}
		}
		return false
	case "warn":
		for _, msg := range lintResult {
			if msg.Type == "error" || msg.Type == "warn" {
				return true
			}
		}
		return false
	default:
		// "info" or anything else, fall through and fail if there's any messages at all
	}
	return len(lintResult) > 0
}

func tarYAMLDir(yamlDir string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	defer tw.Close()

	topLevelDir := filepath.Base(yamlDir)

	err := filepath.Walk(yamlDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(yamlDir, path)
		if err != nil {
			return err
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.Join(topLevelDir, relPath)
		if info.IsDir() {
			header.Name += "/"
		}

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to archive")
	}

	if err := tw.Close(); err != nil {
		return nil, errors.Wrap(err, "failed to close tar writer")
	}

	return buf.Bytes(), nil
}

func isHelmChartsOnly(yamlDir string) (bool, error) {
	helmError := errors.New("helm error")
	err := filepath.Walk(yamlDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		_, err = loader.LoadFile(path)
		if err != nil {
			return helmError
		}

		return nil
	})

	if err == helmError {
		return false, nil
	}

	if err == nil {
		return true, nil
	}

	return false, errors.Wrap(err, "failed to walk yaml dir")
}
