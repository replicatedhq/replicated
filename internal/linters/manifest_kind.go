package linters

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

// hasKind checks if a YAML file contains a specific kind.
// Handles multi-document YAML files properly using yaml.NewDecoder, which correctly
// handles document separators (---) even when they appear inside strings or block scalars.
// For files with syntax errors, falls back to simple regex matching to detect the kind.
//
// Pass the kind name (e.g., "Preflight", "SupportBundle", "HelmChart") to check for.
func hasKind(path string, kind string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	// Use yaml.Decoder for proper multi-document YAML parsing
	// This correctly handles --- separators according to the YAML spec
	decoder := yaml.NewDecoder(bytes.NewReader(data))

	// Iterate through all documents in the file
	for {
		// Parse just the kind field (lightweight)
		var kindDoc struct {
			Kind string `yaml:"kind"`
		}

		err := decoder.Decode(&kindDoc)
		// A sequence or scalar is valid YAML. The next document may be a manifest.
		var typeErr *yaml.TypeError
		if errors.As(err, &typeErr) {
			continue
		}
		if err != nil {
			if err == io.EOF {
				// Reached end of file - no more documents
				break
			}
			// Parse error - file is malformed
			// Fall back to regex matching to detect if this looks like the target kind
			// This allows invalid YAML files to still be discovered and linted
			// Use regex to match "kind: <kind>" as a complete line (not in comments/strings)
			pattern := fmt.Sprintf(`(?m)^kind:\s+%s\s*$`, regexp.QuoteMeta(kind))
			matched, _ := regexp.Match(pattern, data)
			return matched, nil
		}

		// Check if this document matches the target kind
		if kindDoc.Kind == kind {
			return true, nil
		}
	}

	return false, nil
}

// hasAPIVersionKind checks if a YAML file contains a specific apiVersion and kind.
// Handles multi-document YAML files properly using yaml.NewDecoder.
// For files with syntax errors, falls back to simple regex matching to detect both apiVersion and kind.
func hasAPIVersionKind(path string, apiVersion string, kind string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))

	for {
		var doc struct {
			Kind       string `yaml:"kind"`
			APIVersion string `yaml:"apiVersion"`
		}

		err := decoder.Decode(&doc)
		// A sequence or scalar is valid YAML. The next document may be a manifest.
		var typeErr *yaml.TypeError
		if errors.As(err, &typeErr) {
			continue
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			// Parse error - fall back to regex matching
			kindPattern := fmt.Sprintf(`(?m)^kind:\s+%s\s*$`, regexp.QuoteMeta(kind))
			apiPattern := fmt.Sprintf(`(?m)^apiVersion:\s+%s\s*$`, regexp.QuoteMeta(apiVersion))
			kindMatched, _ := regexp.Match(kindPattern, data)
			apiMatched, _ := regexp.Match(apiPattern, data)
			return kindMatched && apiMatched, nil
		}

		if doc.Kind == kind && doc.APIVersion == apiVersion {
			return true, nil
		}
	}

	return false, nil
}
