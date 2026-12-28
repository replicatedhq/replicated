package linters

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

// Inventory classifies each visible file once during automatic discovery.
// Explicit configuration continues to use strict, pattern-specific validation.
type Inventory struct {
	Charts                    []ChartWithMetadata
	Preflights, Bundles, YAML []string
	Manifests                 map[string]*HelmChartManifest
}

var malformedKind = regexp.MustCompile(`(?m)^kind:[ \t]+(Preflight|SupportBundle)[ \t]*\r?$`)

func Scan(ctx context.Context) (*Inventory, error) {
	checker, _ := NewGitignoreChecker(".")
	paths, err := GlobFiles("**", WithGitignoreChecker(checker))
	if err != nil {
		return nil, err
	}
	result := &Inventory{Manifests: make(map[string]*HelmChartManifest)}
	seen := make(map[string]bool)
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ext := filepath.Ext(path)
		if (ext != ".yaml" && ext != ".yml") || isHiddenPath(path) {
			continue
		}
		result.YAML = append(result.YAML, path)
		if base := filepath.Base(path); base == "Chart.yaml" || base == "Chart.yml" {
			dir := filepath.Dir(path)
			if seen[dir] {
				continue
			}
			seen[dir] = true
			metadata, err := GetChartMetadata(dir)
			if err != nil {
				return nil, err
			}
			result.Charts = append(result.Charts, ChartWithMetadata{Path: dir, Name: metadata.Name, Version: metadata.Version})
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if err := result.classify(path, data); err != nil {
			return nil, err
		}
	}
	return result, nil
}

type chartRef struct {
	Name    string `yaml:"name"`
	Version string `yaml:"chartVersion"`
}

func (inv *Inventory) add(path string, c chartRef, values map[string]any) error {
	if c.Name == "" || c.Version == "" {
		return nil
	}
	key := c.Name + ":" + c.Version
	if prev := inv.Manifests[key]; prev != nil {
		return &DuplicateHelmChartError{ChartKey: key, FirstFile: prev.FilePath, SecondFile: path}
	}
	inv.Manifests[key] = &HelmChartManifest{Name: c.Name, ChartVersion: c.Version, BuilderValues: values, FilePath: path}
	return nil
}
func (inv *Inventory) classify(path string, data []byte) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	kinds := map[string]bool{}
	for {
		var node yaml.Node
		if err := decoder.Decode(&node); err != nil {
			if err != io.EOF {
				// Retain malformed specs so the actual linter can diagnose them.
				for _, m := range malformedKind.FindAllSubmatch(data, -1) {
					kinds[string(m[1])] = true
				}
			}
			break
		}
		var header struct {
			Kind       string
			APIVersion string `yaml:"apiVersion"`
		}
		if node.Decode(&header) != nil {
			continue
		}
		kinds[header.Kind] = true
		switch header.Kind {
		case "HelmChart":
			var doc struct {
				Spec struct {
					Chart   chartRef
					Builder map[string]any
				}
			}
			if node.Decode(&doc) == nil {
				if err := inv.add(path, doc.Spec.Chart, doc.Spec.Builder); err != nil {
					return err
				}
			}
		case "Config":
			if header.APIVersion != ecConfigAPIVersion {
				continue
			}
			var doc struct {
				Spec struct {
					Extensions struct {
						Charts []struct{ Chart chartRef } `yaml:"helmCharts"`
					}
				}
			}
			if node.Decode(&doc) == nil {
				for _, entry := range doc.Spec.Extensions.Charts {
					if err := inv.add(path, entry.Chart, nil); err != nil {
						return err
					}
				}
			}
		}
	}
	if kinds["Preflight"] {
		inv.Preflights = append(inv.Preflights, path)
	}
	if kinds["SupportBundle"] {
		inv.Bundles = append(inv.Bundles, path)
	}
	return nil
}
