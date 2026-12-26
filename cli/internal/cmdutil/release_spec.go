package cmdutil

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
	kotstypes "github.com/replicatedhq/replicated/pkg/kots/release/types"
	"helm.sh/helm/v3/pkg/chart/loader"
)

func encodeKotsFile(prefix, path string, info os.FileInfo, err error) (*kotstypes.KotsSingleSpec, error) {
	if err != nil {
		return nil, err
	}

	singlefile := strings.TrimPrefix(filepath.Clean(path), filepath.Clean(prefix)+"/")

	if info.IsDir() {
		return nil, nil
	}
	if strings.HasPrefix(info.Name(), ".") {
		return nil, nil
	}
	ext := filepath.Ext(info.Name())
	if !isSupportedExt(ext) {
		return nil, nil
	}

	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "read file %s", path)
	}

	var str string
	switch ext {
	case ".tgz", ".gz", ".woff", ".woff2", ".ttf", ".otf", ".eot", ".svg":
		str = base64.StdEncoding.EncodeToString(bytes)
	default:
		str = string(bytes)
	}

	return &kotstypes.KotsSingleSpec{
		Name:     info.Name(),
		Path:     singlefile,
		Content:  str,
		Children: []kotstypes.KotsSingleSpec{},
	}, nil
}

func MakeReleaseFromDir(fileDir string) (string, error) {
	fileInfo, err := os.Stat(fileDir)
	if err != nil {
		return "", errors.Wrapf(err, "stat %s", fileDir)
	}

	if !fileInfo.IsDir() {
		return "", errors.Errorf("path %s is not a directory", fileDir)
	}

	var allKotsReleaseSpecs []kotstypes.KotsSingleSpec
	err = filepath.Walk(fileDir, func(path string, info os.FileInfo, err error) error {
		spec, err := encodeKotsFile(fileDir, path, info, err)
		if err != nil {
			return err
		} else if spec == nil {
			return nil
		}
		allKotsReleaseSpecs = append(allKotsReleaseSpecs, *spec)
		return nil
	})
	if err != nil {
		return "", errors.Wrapf(err, "walk %s", fileDir)
	}

	jsonAllFiles, err := json.Marshal(allKotsReleaseSpecs)
	if err != nil {
		return "", errors.Wrap(err, "marshal spec")
	}
	return string(jsonAllFiles), nil
}

func MakeReleaseFromChart(chartFile string) (string, error) {
	file, err := os.Open(chartFile)
	if err != nil {
		return "", errors.Wrapf(err, "open file")
	}
	defer file.Close()

	// Validate chart by loading it
	if _, err := loader.LoadArchive(file); err != nil {
		return "", errors.Wrapf(err, "load file")
	}

	fileInfo, err := file.Stat()
	if err != nil {
		return "", errors.Wrapf(err, "stat file")
	}

	dirName, _ := filepath.Split(chartFile)
	spec, err := encodeKotsFile(dirName, chartFile, fileInfo, nil)
	if err != nil {
		return "", errors.Wrap(err, "encode chart file")
	}

	if spec == nil {
		return "", errors.Errorf("chart file %s is not supported", chartFile)
	}

	allKotsReleaseSpecs := []kotstypes.KotsSingleSpec{
		*spec,
	}

	jsonAllFiles, err := json.Marshal(allKotsReleaseSpecs)
	if err != nil {
		return "", errors.Wrap(err, "marshal spec")
	}

	return string(jsonAllFiles), nil
}

func isSupportedExt(ext string) bool {
	switch ext {
	case ".tgz", ".gz", ".yaml", ".yml", ".css", ".woff", ".woff2", ".ttf", ".otf", ".eot", ".svg":
		return true
	default:
		return false
	}
}
