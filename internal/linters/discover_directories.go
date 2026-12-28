package linters

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// validateExplicitChartDir validates an explicit directory path for chart discovery.
// Returns the path in a slice for consistency with discovery functions.
func validateExplicitChartDir(path string) ([]string, error) {
	// Check exists and is directory
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("path does not exist")
		}
		return nil, fmt.Errorf("failed to stat path: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("path is not a directory")
	}

	// Check has Chart.yaml or Chart.yml
	isChart, err := isChartDirectory(path)
	if err != nil {
		return nil, fmt.Errorf("checking if %s is chart directory: %w", path, err)
	}
	if !isChart {
		return nil, fmt.Errorf("directory %s is not a valid Helm chart (no Chart.yaml or Chart.yml found)", path)
	}

	return []string{path}, nil
}

// filterDirsByMarkerFile expands glob patterns to find marker files and returns their parent directories.
// Silently skips hidden paths and deduplicates results.
// Optionally filters by gitignore if checker is provided.
// Optionally skips hidden paths unless skipHidden is false (explicit bypass).
func filterDirsByMarkerFile(patterns []string, originalPattern string, gitignoreChecker *GitignoreChecker, skipHidden bool) ([]string, error) {
	var chartDirs []string
	seenDirs := make(map[string]bool)

	for _, p := range patterns {
		// Use gitignore filtering if checker provided
		var matches []string
		var err error
		if gitignoreChecker != nil {
			matches, err = GlobFiles(p, WithGitignoreChecker(gitignoreChecker))
		} else {
			matches, err = GlobFiles(p)
		}
		if err != nil {
			return nil, fmt.Errorf("expanding pattern %s: %w (from user pattern: %s)", p, err, originalPattern)
		}

		for _, markerPath := range matches {
			// Skip hidden paths (.git, .github, .vscode, etc.) by default
			// But allow bypass if user explicitly specified a hidden path pattern
			if skipHidden && isHiddenPath(markerPath) {
				continue
			}

			chartDir := filepath.Dir(markerPath)

			if seenDirs[chartDir] {
				continue
			}
			seenDirs[chartDir] = true

			chartDirs = append(chartDirs, chartDir)
		}
	}

	return chartDirs, nil
}

// discoverDirsByMarkerFile discovers directories containing specific marker files.
// Handles both explicit directory paths (strict validation) and glob patterns (lenient filtering).
// Respects gitignore unless the pattern explicitly references a gitignored path.
//
// For explicit paths:
//   - Validates path exists and is a directory
//   - Checks if directory contains any of the marker files
//   - Returns error if validation fails
//
// For glob patterns:
//   - Expands pattern to find marker files
//   - Returns parent directories of found markers
//   - Silently skips paths that don't match
//   - Respects gitignore unless pattern explicitly includes gitignored path
func discoverDirsByMarkerFile(pattern string, markerFiles []string, resourceName string) ([]string, error) {
	if pattern == "" {
		return nil, fmt.Errorf("pattern cannot be empty")
	}

	originalPattern := pattern
	pattern = filepath.Clean(pattern)

	// Check if explicit path vs glob
	isExplicitPath := !ContainsGlob(pattern)

	if isExplicitPath {
		// Strict validation
		return validateExplicitChartDir(pattern)
	}

	// Create gitignore checker (returns nil if not in git repo or no gitignore)
	gitignoreChecker, _ := NewGitignoreChecker(".")

	// Check if pattern explicitly bypasses gitignore
	var checkerToUse *GitignoreChecker
	if gitignoreChecker != nil && gitignoreChecker.PathMatchesIgnoredPattern(pattern) {
		// Pattern explicitly references gitignored path - bypass gitignore
		checkerToUse = nil
	} else {
		// Use gitignore filtering
		checkerToUse = gitignoreChecker
	}

	// Check if pattern explicitly targets hidden paths
	// If yes, allow bypass of hidden path filtering (like gitignore bypass)
	skipHidden := !patternTargetsHiddenPath(pattern)

	// Build patterns for marker files
	var patterns []string
	if strings.HasSuffix(pattern, markerFiles[0]) || (len(markerFiles) > 1 && strings.HasSuffix(pattern, markerFiles[1])) {
		patterns = []string{pattern}
	} else if strings.HasSuffix(pattern, "*") || strings.HasSuffix(pattern, "**") || strings.Contains(pattern, "{") {
		for _, marker := range markerFiles {
			patterns = append(patterns, filepath.Join(pattern, marker))
		}
	} else {
		// Literal directory - handled by explicit path check above
		return nil, fmt.Errorf("internal error: literal directory not caught")
	}

	// Filter to directories containing marker files
	return filterDirsByMarkerFile(patterns, originalPattern, checkerToUse, skipHidden)
}
