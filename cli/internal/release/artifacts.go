package release

import (
	"io"
	"os"
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/pkg/errors"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/downloader"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/registry"
)

// PackageChart updates dependencies and saves the archive beside Chart.yaml.
func PackageChart(chartPath string) (string, error) {
	dir, err := filepath.Abs(chartPath)
	if err != nil {
		return "", errors.Wrapf(err, "resolve absolute path for chart %s", chartPath)
	}

	settings := cli.New()
	// Keep dependency progress out of the release output, including JSON.
	registryClient, err := registry.NewClient(
		registry.ClientOptDebug(settings.Debug),
		registry.ClientOptEnableCache(true),
		registry.ClientOptWriter(io.Discard),
		registry.ClientOptCredentialsFile(settings.RegistryConfig),
	)
	if err != nil {
		return "", errors.Wrap(err, "initialize Helm registry client")
	}
	manager := downloader.Manager{
		Out:              io.Discard,
		ChartPath:        dir,
		Getters:          getter.All(settings),
		RegistryClient:   registryClient,
		RepositoryConfig: settings.RepositoryConfig,
		RepositoryCache:  settings.RepositoryCache,
		Debug:            settings.Debug,
	}
	if err := manager.Update(); err != nil {
		return "", errors.Wrapf(err, "update chart dependencies in %s", chartPath)
	}

	packager := action.NewPackage()
	packager.Destination = dir
	return packager.Run(dir, nil)
}

// CollectManifests resolves glob patterns and returns a list of manifest file paths
func CollectManifests(patterns []string) ([]string, error) {
	var manifestPaths []string
	seenPaths := make(map[string]bool)

	for _, pattern := range patterns {
		// Resolve glob pattern
		matches, err := doublestar.FilepathGlob(pattern)
		if err != nil {
			return nil, errors.Wrapf(err, "invalid glob pattern %s", pattern)
		}

		for _, match := range matches {
			// Skip directories, only include files
			info, err := os.Stat(match)
			if err != nil {
				continue
			}
			if info.IsDir() {
				continue
			}

			// Deduplicate
			absPath, err := filepath.Abs(match)
			if err != nil {
				continue
			}
			if !seenPaths[absPath] {
				seenPaths[absPath] = true
				manifestPaths = append(manifestPaths, absPath)
			}
		}
	}

	return manifestPaths, nil
}
