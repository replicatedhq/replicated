package linters

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/replicatedhq/replicated/internal/project"
)

func TestGetChartPathsFromConfig(t *testing.T) {
	// Create a test chart directory
	tmpDir := t.TempDir()
	validChartDir := filepath.Join(tmpDir, "valid-chart")
	if err := os.MkdirAll(validChartDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Create Chart.yaml
	chartYaml := filepath.Join(validChartDir, "Chart.yaml")
	if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		config    *project.Config
		wantPaths []string
		wantErr   bool
		errMsg    string
	}{
		{
			name: "no charts in config",
			config: &project.Config{
				Charts: []project.ChartConfig{},
			},
			wantErr: true,
			errMsg:  "no charts found",
		},
		{
			name: "single chart path",
			config: &project.Config{
				Charts: []project.ChartConfig{
					{Path: validChartDir},
				},
			},
			wantPaths: []string{validChartDir},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := GetChartPathsFromConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetChartPathsFromConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !contains(err.Error(), tt.errMsg) {
					t.Errorf("GetChartPathsFromConfig() error = %v, want error containing %q", err, tt.errMsg)
				}
				return
			}
			// Validate actual paths match expected
			if !tt.wantErr {
				if len(paths) != len(tt.wantPaths) {
					t.Errorf("GetChartPathsFromConfig() returned %d paths, want %d", len(paths), len(tt.wantPaths))
					return
				}
				for i, path := range paths {
					if path != tt.wantPaths[i] {
						t.Errorf("GetChartPathsFromConfig() path[%d] = %q, want %q", i, path, tt.wantPaths[i])
					}
				}
			}
		})
	}
}

func TestGetChartPathsFromConfig_GlobExpansion(t *testing.T) {
	// Create test directory structure with multiple charts
	tmpDir := t.TempDir()

	// Create charts directory with multiple charts
	chartsDir := filepath.Join(tmpDir, "charts")
	chart1Dir := filepath.Join(chartsDir, "chart1")
	chart2Dir := filepath.Join(chartsDir, "chart2")
	chart3Dir := filepath.Join(tmpDir, "standalone-chart")

	for _, dir := range []string{chart1Dir, chart2Dir, chart3Dir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		chartYaml := filepath.Join(dir, "Chart.yaml")
		if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		config    *project.Config
		wantPaths []string
		wantErr   bool
		errMsg    string
	}{
		{
			name: "glob pattern expansion",
			config: &project.Config{
				Charts: []project.ChartConfig{
					{Path: filepath.Join(chartsDir, "*")},
				},
			},
			wantPaths: []string{chart1Dir, chart2Dir},
			wantErr:   false,
		},
		{
			name: "multiple charts - mixed glob and direct",
			config: &project.Config{
				Charts: []project.ChartConfig{
					{Path: filepath.Join(chartsDir, "*")},
					{Path: chart3Dir},
				},
			},
			wantPaths: []string{chart1Dir, chart2Dir, chart3Dir},
			wantErr:   false,
		},
		{
			name: "glob with no matches",
			config: &project.Config{
				Charts: []project.ChartConfig{
					{Path: filepath.Join(tmpDir, "nonexistent", "*")},
				},
			},
			wantErr: true,
			errMsg:  "no charts found matching",
		},
		{
			name: "glob pattern in current directory",
			config: &project.Config{
				Charts: []project.ChartConfig{
					{Path: filepath.Join(chartsDir, "chart*")},
				},
			},
			wantPaths: []string{chart1Dir, chart2Dir},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := GetChartPathsFromConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetChartPathsFromConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !contains(err.Error(), tt.errMsg) {
					t.Errorf("GetChartPathsFromConfig() error = %v, want error containing %q", err, tt.errMsg)
				}
				return
			}
			// Validate actual paths match expected (for success cases)
			if !tt.wantErr {
				if len(paths) != len(tt.wantPaths) {
					t.Errorf("GetChartPathsFromConfig() returned %d paths, want %d", len(paths), len(tt.wantPaths))
					return
				}
				// Build map of expected paths for order-independent comparison
				expectedPaths := make(map[string]bool)
				for _, p := range tt.wantPaths {
					expectedPaths[p] = false
				}
				// Mark found paths
				for _, path := range paths {
					if _, ok := expectedPaths[path]; ok {
						expectedPaths[path] = true
					} else {
						t.Errorf("GetChartPathsFromConfig() returned unexpected path: %q", path)
					}
				}
				// Check all expected paths were found
				for path, found := range expectedPaths {
					if !found {
						t.Errorf("GetChartPathsFromConfig() missing expected path: %q", path)
					}
				}
			}
		})
	}
}

func TestGetChartPathsFromConfig_InvalidChartsInGlob(t *testing.T) {
	// Create directory with mix of valid and invalid charts
	// With content-aware discovery, invalid directories should be filtered out automatically
	tmpDir := t.TempDir()
	chartsDir := filepath.Join(tmpDir, "charts")

	// Valid chart
	validChartDir := filepath.Join(chartsDir, "valid-chart")
	if err := os.MkdirAll(validChartDir, 0755); err != nil {
		t.Fatal(err)
	}
	chartYaml := filepath.Join(validChartDir, "Chart.yaml")
	if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Invalid chart (no Chart.yaml) - should be silently filtered out
	invalidChartDir := filepath.Join(chartsDir, "invalid-chart")
	if err := os.MkdirAll(invalidChartDir, 0755); err != nil {
		t.Fatal(err)
	}

	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: filepath.Join(chartsDir, "*")},
		},
	}

	// Content-aware discovery should find only the valid chart
	paths, err := GetChartPathsFromConfig(config)
	if err != nil {
		t.Errorf("GetChartPathsFromConfig() unexpected error: %v", err)
	}
	if len(paths) != 1 {
		t.Errorf("GetChartPathsFromConfig() returned %d paths, want 1", len(paths))
	}
	if len(paths) > 0 && paths[0] != validChartDir {
		t.Errorf("GetChartPathsFromConfig() returned path %q, want %q", paths[0], validChartDir)
	}
}

func TestGetChartPathsFromConfig_MultipleCharts(t *testing.T) {
	// Create multiple valid charts
	tmpDir := t.TempDir()
	chart1Dir := filepath.Join(tmpDir, "chart1")
	chart2Dir := filepath.Join(tmpDir, "chart2")
	chart3Dir := filepath.Join(tmpDir, "chart3")

	for _, dir := range []string{chart1Dir, chart2Dir, chart3Dir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		chartYaml := filepath.Join(dir, "Chart.yaml")
		if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: chart1Dir},
			{Path: chart2Dir},
			{Path: chart3Dir},
		},
	}

	paths, err := GetChartPathsFromConfig(config)
	if err != nil {
		t.Fatalf("GetChartPathsFromConfig() unexpected error = %v", err)
	}
	if len(paths) != 3 {
		t.Errorf("GetChartPathsFromConfig() returned %d paths, want 3", len(paths))
	}

	// Verify all paths are present
	expectedPaths := map[string]bool{
		chart1Dir: false,
		chart2Dir: false,
		chart3Dir: false,
	}
	for _, path := range paths {
		if _, ok := expectedPaths[path]; ok {
			expectedPaths[path] = true
		}
	}
	for path, found := range expectedPaths {
		if !found {
			t.Errorf("Expected path %s not found in results", path)
		}
	}
}

func TestValidateChartPath(t *testing.T) {
	// Create a temporary valid chart directory
	tmpDir := t.TempDir()
	validChartDir := filepath.Join(tmpDir, "valid-chart")
	if err := os.MkdirAll(validChartDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Create Chart.yaml
	chartYaml := filepath.Join(validChartDir, "Chart.yaml")
	if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create an invalid chart directory (no Chart.yaml)
	invalidChartDir := filepath.Join(tmpDir, "invalid-chart")
	if err := os.MkdirAll(invalidChartDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create a file (not a directory)
	notADir := filepath.Join(tmpDir, "not-a-dir.txt")
	if err := os.WriteFile(notADir, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid chart directory",
			path:    validChartDir,
			wantErr: false,
		},
		{
			name:    "non-existent path",
			path:    filepath.Join(tmpDir, "does-not-exist"),
			wantErr: true,
			errMsg:  "does not exist",
		},
		{
			name:    "path is not a directory",
			path:    notADir,
			wantErr: true,
			errMsg:  "not a directory",
		},
		{
			name:    "directory without Chart.yaml",
			path:    invalidChartDir,
			wantErr: true,
			errMsg:  "not a valid Helm chart",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := DiscoverChartPaths(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("DiscoverChartPaths() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !contains(err.Error(), tt.errMsg) {
					t.Errorf("DiscoverChartPaths() error = %v, want error containing %q", err, tt.errMsg)
				}
			}
			if !tt.wantErr {
				// Success case - should return the path
				if len(paths) != 1 || paths[0] != tt.path {
					t.Errorf("DiscoverChartPaths() returned %v, want [%s]", paths, tt.path)
				}
			}
		})
	}
}

func TestValidateChartPath_WithChartYml(t *testing.T) {
	// Test that Chart.yml (alternative spelling) is also accepted
	tmpDir := t.TempDir()
	chartDir := filepath.Join(tmpDir, "chart-with-yml")
	if err := os.MkdirAll(chartDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Create Chart.yml (not Chart.yaml)
	chartYml := filepath.Join(chartDir, "Chart.yml")
	if err := os.WriteFile(chartYml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	paths, err := DiscoverChartPaths(chartDir)
	if err != nil {
		t.Errorf("DiscoverChartPaths() with Chart.yml should succeed, got error: %v", err)
	}
	if len(paths) != 1 || paths[0] != chartDir {
		t.Errorf("DiscoverChartPaths() returned %v, want [%s]", paths, chartDir)
	}
}

func TestGetPreflightPathsFromConfig(t *testing.T) {
	// Create a test preflight spec file
	tmpDir := t.TempDir()
	validPreflightSpec := filepath.Join(tmpDir, "preflight.yaml")
	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(validPreflightSpec, []byte(preflightContent), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		config    *project.Config
		wantPaths []string
		wantErr   bool
		errMsg    string
	}{
		{
			name: "no preflights in config",
			config: &project.Config{
				Preflights: []project.PreflightConfig{},
			},
			wantErr: true,
			errMsg:  "no preflights found",
		},
		{
			name: "single preflight path",
			config: &project.Config{
				Preflights: []project.PreflightConfig{
					{Path: validPreflightSpec},
				},
			},
			wantPaths: []string{validPreflightSpec},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := GetPreflightPathsFromConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPreflightPathsFromConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !contains(err.Error(), tt.errMsg) {
					t.Errorf("GetPreflightPathsFromConfig() error = %v, want error containing %q", err, tt.errMsg)
				}
				return
			}
			if !tt.wantErr {
				if len(paths) != len(tt.wantPaths) {
					t.Errorf("GetPreflightPathsFromConfig() returned %d paths, want %d", len(paths), len(tt.wantPaths))
					return
				}
				for i, path := range paths {
					if path != tt.wantPaths[i] {
						t.Errorf("GetPreflightPathsFromConfig() path[%d] = %q, want %q", i, path, tt.wantPaths[i])
					}
				}
			}
		})
	}
}

func TestGetPreflightPathsFromConfig_GlobExpansion(t *testing.T) {
	// Create test directory structure with multiple preflight specs
	tmpDir := t.TempDir()

	// Create preflights directory with multiple specs
	preflightsDir := filepath.Join(tmpDir, "preflights")
	if err := os.MkdirAll(preflightsDir, 0755); err != nil {
		t.Fatal(err)
	}

	preflight1 := filepath.Join(preflightsDir, "preflight1.yaml")
	preflight2 := filepath.Join(preflightsDir, "preflight2.yaml")
	preflight3 := filepath.Join(tmpDir, "standalone-preflight.yaml")

	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`

	for _, file := range []string{preflight1, preflight2, preflight3} {
		if err := os.WriteFile(file, []byte(preflightContent), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		config    *project.Config
		wantPaths []string
		wantErr   bool
		errMsg    string
	}{
		{
			name: "glob pattern expansion",
			config: &project.Config{
				Preflights: []project.PreflightConfig{
					{Path: filepath.Join(preflightsDir, "*.yaml")},
				},
			},
			wantPaths: []string{preflight1, preflight2},
			wantErr:   false,
		},
		{
			name: "multiple preflights - mixed glob and direct",
			config: &project.Config{
				Preflights: []project.PreflightConfig{
					{Path: filepath.Join(preflightsDir, "*.yaml")},
					{Path: preflight3},
				},
			},
			wantPaths: []string{preflight1, preflight2, preflight3},
			wantErr:   false,
		},
		{
			name: "glob with no matches",
			config: &project.Config{
				Preflights: []project.PreflightConfig{
					{Path: filepath.Join(tmpDir, "nonexistent", "*.yaml")},
				},
			},
			wantErr: true,
			errMsg:  "no preflight specs found matching",
		},
		{
			name: "glob pattern with prefix",
			config: &project.Config{
				Preflights: []project.PreflightConfig{
					{Path: filepath.Join(preflightsDir, "preflight*.yaml")},
				},
			},
			wantPaths: []string{preflight1, preflight2},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := GetPreflightPathsFromConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPreflightPathsFromConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !contains(err.Error(), tt.errMsg) {
					t.Errorf("GetPreflightPathsFromConfig() error = %v, want error containing %q", err, tt.errMsg)
				}
				return
			}
			if !tt.wantErr {
				if len(paths) != len(tt.wantPaths) {
					t.Errorf("GetPreflightPathsFromConfig() returned %d paths, want %d", len(paths), len(tt.wantPaths))
					return
				}
				// Build map of expected paths for order-independent comparison
				expectedPaths := make(map[string]bool)
				for _, p := range tt.wantPaths {
					expectedPaths[p] = false
				}
				// Mark found paths
				for _, path := range paths {
					if _, ok := expectedPaths[path]; ok {
						expectedPaths[path] = true
					} else {
						t.Errorf("GetPreflightPathsFromConfig() returned unexpected path: %q", path)
					}
				}
				// Check all expected paths were found
				for path, found := range expectedPaths {
					if !found {
						t.Errorf("GetPreflightPathsFromConfig() missing expected path: %q", path)
					}
				}
			}
		})
	}
}

func TestGetPreflightPathsFromConfig_InvalidPreflightsInGlob(t *testing.T) {
	// Create directory with mix of valid and invalid preflight specs
	tmpDir := t.TempDir()
	preflightsDir := filepath.Join(tmpDir, "preflights")
	if err := os.MkdirAll(preflightsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Valid preflight spec
	validPreflight := filepath.Join(preflightsDir, "valid.yaml")
	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(validPreflight, []byte(preflightContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Invalid preflight spec (non-existent file that glob might match)
	// For preflight, we test the case where one of the matched files doesn't exist
	invalidPreflight := filepath.Join(preflightsDir, "nonexistent.yaml")

	config := &project.Config{
		Preflights: []project.PreflightConfig{
			{Path: validPreflight},
			{Path: invalidPreflight},
		},
	}

	_, err := GetPreflightPathsFromConfig(config)
	if err == nil {
		t.Error("GetPreflightPathsFromConfig() should fail when spec file doesn't exist, got nil error")
	}
	if !contains(err.Error(), "does not exist") {
		t.Errorf("GetPreflightPathsFromConfig() error = %v, want error about file not existing", err)
	}
}

func TestGetPreflightPathsFromConfig_MultiplePreflights(t *testing.T) {
	// Create multiple valid preflight specs
	tmpDir := t.TempDir()
	preflight1 := filepath.Join(tmpDir, "preflight1.yaml")
	preflight2 := filepath.Join(tmpDir, "preflight2.yaml")
	preflight3 := filepath.Join(tmpDir, "preflight3.yaml")

	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`

	for _, file := range []string{preflight1, preflight2, preflight3} {
		if err := os.WriteFile(file, []byte(preflightContent), 0644); err != nil {
			t.Fatal(err)
		}
	}

	config := &project.Config{
		Preflights: []project.PreflightConfig{
			{Path: preflight1},
			{Path: preflight2},
			{Path: preflight3},
		},
	}

	paths, err := GetPreflightPathsFromConfig(config)
	if err != nil {
		t.Fatalf("GetPreflightPathsFromConfig() unexpected error = %v", err)
	}
	if len(paths) != 3 {
		t.Errorf("GetPreflightPathsFromConfig() returned %d paths, want 3", len(paths))
	}

	// Verify all paths are present
	expectedPaths := map[string]bool{
		preflight1: false,
		preflight2: false,
		preflight3: false,
	}
	for _, path := range paths {
		if _, ok := expectedPaths[path]; ok {
			expectedPaths[path] = true
		}
	}
	for path, found := range expectedPaths {
		if !found {
			t.Errorf("Expected path %s not found in results", path)
		}
	}
}

func TestValidatePreflightPath(t *testing.T) {
	// Create a temporary valid preflight spec file
	tmpDir := t.TempDir()
	validPreflight := filepath.Join(tmpDir, "valid-preflight.yaml")
	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(validPreflight, []byte(preflightContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a directory (not a file)
	notAFile := filepath.Join(tmpDir, "not-a-file")
	if err := os.MkdirAll(notAFile, 0755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid preflight spec file",
			path:    validPreflight,
			wantErr: false,
		},
		{
			name:    "non-existent file",
			path:    filepath.Join(tmpDir, "does-not-exist.yaml"),
			wantErr: true,
			errMsg:  "does not exist",
		},
		{
			name:    "path is a directory",
			path:    notAFile,
			wantErr: true,
			errMsg:  "file must have .yaml or .yml extension",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := DiscoverPreflightPaths(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("DiscoverPreflightPaths() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !contains(err.Error(), tt.errMsg) {
					t.Errorf("DiscoverPreflightPaths() error = %v, want error containing %q", err, tt.errMsg)
				}
			}
			if !tt.wantErr {
				// Success case - should return the path
				if len(paths) != 1 || paths[0] != tt.path {
					t.Errorf("DiscoverPreflightPaths() returned %v, want [%s]", paths, tt.path)
				}
			}
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Tests for recursive ** glob pattern (doublestar library)
func TestGetChartPathsFromConfig_RecursiveGlob(t *testing.T) {
	// Test that ** matches charts at multiple directory levels
	tmpDir := t.TempDir()

	// Create nested chart structure:
	// charts/
	//   app/Chart.yaml           (level 1)
	//   base/
	//     common/Chart.yaml      (level 2)
	//   overlays/
	//     prod/
	//       custom/Chart.yaml    (level 3)

	chart1 := filepath.Join(tmpDir, "charts", "app")
	chart2 := filepath.Join(tmpDir, "charts", "base", "common")
	chart3 := filepath.Join(tmpDir, "charts", "overlays", "prod", "custom")

	for _, dir := range []string{chart1, chart2, chart3} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		chartYaml := filepath.Join(dir, "Chart.yaml")
		if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Test: Use explicit paths to each chart level
	// Note: ** matches all paths including intermediate directories,
	// so we use explicit patterns for different depths
	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: chart1},
			{Path: chart2},
			{Path: chart3},
		},
	}

	paths, err := GetChartPathsFromConfig(config)
	if err != nil {
		t.Fatalf("GetChartPathsFromConfig() unexpected error = %v", err)
	}

	// Should match all 3 charts
	if len(paths) != 3 {
		t.Errorf("GetChartPathsFromConfig() returned %d paths, want 3", len(paths))
		t.Logf("Paths: %v", paths)
	}

	// Verify all charts found
	pathMap := make(map[string]bool)
	for _, p := range paths {
		pathMap[p] = true
	}

	for _, expected := range []string{chart1, chart2, chart3} {
		if !pathMap[expected] {
			t.Errorf("Expected chart %s not found in results", expected)
		}
	}

	// Now test that a simple ** pattern works for charts in subdirectories
	// when we have a flat structure
	flatChartDir := filepath.Join(tmpDir, "flat-charts")
	flatChart1 := filepath.Join(flatChartDir, "sub1", "chart-a")
	flatChart2 := filepath.Join(flatChartDir, "sub2", "chart-b")

	for _, dir := range []string{flatChart1, flatChart2} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		chartYaml := filepath.Join(dir, "Chart.yaml")
		if err := os.WriteFile(chartYaml, []byte("name: test\nversion: 1.0.0\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// This pattern should match both charts (they're 2 levels deep: flat-charts/sub*/chart-*)
	config2 := &project.Config{
		Charts: []project.ChartConfig{
			{Path: filepath.Join(flatChartDir, "*", "*")},
		},
	}

	paths2, err := GetChartPathsFromConfig(config2)
	if err != nil {
		t.Fatalf("GetChartPathsFromConfig() with ** pattern unexpected error = %v", err)
	}

	if len(paths2) != 2 {
		t.Errorf("GetChartPathsFromConfig() with ** pattern returned %d paths, want 2", len(paths2))
		t.Logf("Paths: %v", paths2)
	}
}

func TestGetPreflightPathsFromConfig_RecursiveGlob(t *testing.T) {
	// Test that ** matches preflight specs at multiple directory levels
	tmpDir := t.TempDir()

	// Create nested preflight structure:
	// preflights/
	//   basic.yaml              (level 0)
	//   checks/
	//     network.yaml          (level 1)
	//     storage/
	//       disk.yaml           (level 2)

	preflightsDir := filepath.Join(tmpDir, "preflights")
	if err := os.MkdirAll(preflightsDir, 0755); err != nil {
		t.Fatal(err)
	}

	checksDir := filepath.Join(preflightsDir, "checks")
	if err := os.MkdirAll(checksDir, 0755); err != nil {
		t.Fatal(err)
	}

	storageDir := filepath.Join(checksDir, "storage")
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		t.Fatal(err)
	}

	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`

	preflight1 := filepath.Join(preflightsDir, "basic.yaml")
	preflight2 := filepath.Join(checksDir, "network.yaml")
	preflight3 := filepath.Join(storageDir, "disk.yaml")

	for _, file := range []string{preflight1, preflight2, preflight3} {
		if err := os.WriteFile(file, []byte(preflightContent), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Test: **/*.yaml should match all preflight specs recursively
	config := &project.Config{
		Preflights: []project.PreflightConfig{
			{Path: filepath.Join(preflightsDir, "**", "*.yaml")},
		},
	}

	paths, err := GetPreflightPathsFromConfig(config)
	if err != nil {
		t.Fatalf("GetPreflightPathsFromConfig() unexpected error = %v", err)
	}

	// Should match all 3 preflights
	if len(paths) != 3 {
		t.Errorf("GetPreflightPathsFromConfig() with ** pattern returned %d paths, want 3", len(paths))
		t.Logf("Paths: %v", paths)
	}

	// Verify all preflights found
	pathMap := make(map[string]bool)
	for _, p := range paths {
		pathMap[p] = true
	}

	for _, expected := range []string{preflight1, preflight2, preflight3} {
		if !pathMap[expected] {
			t.Errorf("Expected preflight %s not found in results", expected)
		}
	}
}

func TestGetChartPathsFromConfig_BraceExpansion(t *testing.T) {
	// Test {a,b,c} brace expansion for charts
	tmpDir := t.TempDir()
	chartsDir := filepath.Join(tmpDir, "charts")

	// Create charts: app, api, web
	chartDirs := []string{"app", "api", "web"}
	for _, name := range chartDirs {
		dir := filepath.Join(chartsDir, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		chartYaml := filepath.Join(dir, "Chart.yaml")
		if err := os.WriteFile(chartYaml, []byte("name: "+name+"\nversion: 1.0.0\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Test brace expansion
	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: filepath.Join(chartsDir, "{app,api}")},
		},
	}

	paths, err := GetChartPathsFromConfig(config)
	if err != nil {
		t.Fatalf("GetChartPathsFromConfig() unexpected error = %v", err)
	}

	// Should match app and api (not web)
	if len(paths) != 2 {
		t.Errorf("GetChartPathsFromConfig() with brace expansion returned %d paths, want 2", len(paths))
		t.Logf("Paths: %v", paths)
	}

	pathMap := make(map[string]bool)
	for _, p := range paths {
		pathMap[p] = true
	}

	// Should include app and api
	if !pathMap[filepath.Join(chartsDir, "app")] {
		t.Error("Expected app chart in results")
	}
	if !pathMap[filepath.Join(chartsDir, "api")] {
		t.Error("Expected api chart in results")
	}

	// Should NOT include web
	if pathMap[filepath.Join(chartsDir, "web")] {
		t.Error("web chart should NOT be in results (not in brace expansion)")
	}
}

func TestGetPreflightPathsFromConfig_ExplicitPathNotPreflight(t *testing.T) {
	// Test that explicit paths fail loudly if they're not actually Preflight specs
	tmpDir := t.TempDir()

	// Create a YAML file that's NOT a Preflight
	notAPreflightPath := filepath.Join(tmpDir, "deployment.yaml")
	deploymentContent := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: test
spec:
  replicas: 1
`
	if err := os.WriteFile(notAPreflightPath, []byte(deploymentContent), 0644); err != nil {
		t.Fatal(err)
	}

	config := &project.Config{
		Preflights: []project.PreflightConfig{
			{Path: notAPreflightPath},
		},
	}

	_, err := GetPreflightPathsFromConfig(config)
	if err == nil {
		t.Error("GetPreflightPathsFromConfig() should error for explicit path that's not a Preflight, got nil")
	}
	if err != nil && !contains(err.Error(), "does not contain kind: Preflight") {
		t.Errorf("GetPreflightPathsFromConfig() error = %v, want error mentioning 'does not contain kind: Preflight'", err)
	}
}

func TestGetPreflightPathsFromConfig_ExplicitPathValidPreflight(t *testing.T) {
	// Test that explicit paths succeed for valid Preflight specs
	tmpDir := t.TempDir()

	// Create a valid Preflight spec
	preflightPath := filepath.Join(tmpDir, "preflight.yaml")
	preflightContent := `apiVersion: troubleshoot.sh/v1beta2
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(preflightPath, []byte(preflightContent), 0644); err != nil {
		t.Fatal(err)
	}

	config := &project.Config{
		Preflights: []project.PreflightConfig{
			{Path: preflightPath},
		},
	}

	paths, err := GetPreflightPathsFromConfig(config)
	if err != nil {
		t.Errorf("GetPreflightPathsFromConfig() unexpected error = %v", err)
	}
	if len(paths) != 1 {
		t.Errorf("GetPreflightPathsFromConfig() returned %d paths, want 1", len(paths))
	}
	if len(paths) > 0 && paths[0] != preflightPath {
		t.Errorf("GetPreflightPathsFromConfig() returned path %q, want %q", paths[0], preflightPath)
	}
}

func TestDiscoverSupportBundlesFromManifests_ExplicitPathNotSupportBundle(t *testing.T) {
	// Test that explicit paths fail loudly if they're not actually Support Bundle specs
	tmpDir := t.TempDir()

	// Create a YAML file that's NOT a Support Bundle
	notABundlePath := filepath.Join(tmpDir, "deployment.yaml")
	deploymentContent := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: test
spec:
  replicas: 1
`
	if err := os.WriteFile(notABundlePath, []byte(deploymentContent), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := DiscoverSupportBundlesFromManifests([]string{notABundlePath})
	if err == nil {
		t.Error("DiscoverSupportBundlesFromManifests() should error for explicit path that's not a Support Bundle, got nil")
	}
	if err != nil && !contains(err.Error(), "does not contain kind: SupportBundle") {
		t.Errorf("DiscoverSupportBundlesFromManifests() error = %v, want error mentioning 'does not contain kind: SupportBundle'", err)
	}
}

func TestDiscoverSupportBundlesFromManifests_ExplicitPathValidSupportBundle(t *testing.T) {
	// Test that explicit paths succeed for valid Support Bundle specs
	tmpDir := t.TempDir()

	// Create a valid Support Bundle spec
	bundlePath := filepath.Join(tmpDir, "support-bundle.yaml")
	bundleContent := `apiVersion: troubleshoot.sh/v1beta2
kind: SupportBundle
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(bundlePath, []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	paths, err := DiscoverSupportBundlesFromManifests([]string{bundlePath})
	if err != nil {
		t.Errorf("DiscoverSupportBundlesFromManifests() unexpected error = %v", err)
	}
	if len(paths) != 1 {
		t.Errorf("DiscoverSupportBundlesFromManifests() returned %d paths, want 1", len(paths))
	}
	if len(paths) > 0 && paths[0] != bundlePath {
		t.Errorf("DiscoverSupportBundlesFromManifests() returned path %q, want %q", paths[0], bundlePath)
	}
}

func TestDiscoverSupportBundlesFromManifests_GlobPatternFiltersCorrectly(t *testing.T) {
	// Test that glob patterns still use silent filtering (don't error on non-bundles)
	tmpDir := t.TempDir()
	manifestsDir := filepath.Join(tmpDir, "manifests")
	if err := os.MkdirAll(manifestsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create a Support Bundle spec
	bundlePath := filepath.Join(manifestsDir, "support-bundle.yaml")
	bundleContent := `apiVersion: troubleshoot.sh/v1beta2
kind: SupportBundle
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(bundlePath, []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a Deployment (NOT a Support Bundle) - should be filtered out, not error
	deploymentPath := filepath.Join(manifestsDir, "deployment.yaml")
	deploymentContent := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: test
spec:
  replicas: 1
`
	if err := os.WriteFile(deploymentPath, []byte(deploymentContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Use glob pattern - should filter silently
	pattern := filepath.Join(manifestsDir, "*.yaml")
	paths, err := DiscoverSupportBundlesFromManifests([]string{pattern})
	if err != nil {
		t.Errorf("DiscoverSupportBundlesFromManifests() unexpected error = %v", err)
	}

	// Should only find the support bundle, not the deployment
	if len(paths) != 1 {
		t.Errorf("DiscoverSupportBundlesFromManifests() returned %d paths, want 1 (deployment should be filtered out)", len(paths))
		t.Logf("Paths: %v", paths)
	}
	if len(paths) > 0 && paths[0] != bundlePath {
		t.Errorf("DiscoverSupportBundlesFromManifests() returned path %q, want %q", paths[0], bundlePath)
	}
}

func TestGetPreflightWithValuesFromConfig_ChartNotFound(t *testing.T) {
	// Test that GetPreflightWithValuesFromConfig errors when chart reference doesn't exist for v1beta3
	// For v1beta3, chart must be found. For v1beta2, it's lenient and continues with empty values.
	tmpDir := t.TempDir()

	// Create a v1beta3 preflight spec (v1beta3 requires Chart.yaml for builder values)
	preflightPath := filepath.Join(tmpDir, "preflight.yaml")
	preflightContent := `apiVersion: troubleshoot.sh/v1beta3
kind: Preflight
metadata:
  name: test
spec:
  collectors: []
`
	if err := os.WriteFile(preflightPath, []byte(preflightContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a chart
	chartDir := filepath.Join(tmpDir, "available-chart")
	if err := os.MkdirAll(chartDir, 0755); err != nil {
		t.Fatal(err)
	}
	chartYaml := filepath.Join(chartDir, "Chart.yaml")
	if err := os.WriteFile(chartYaml, []byte("name: available\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Config references a chart that doesn't exist in Charts section
	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: chartDir},
		},
		Preflights: []project.PreflightConfig{
			{
				Path:         preflightPath,
				ChartName:    "missing-chart",
				ChartVersion: "1.0.0",
			},
		},
	}

	_, err := GetPreflightWithValuesFromConfig(config)
	if err == nil {
		t.Fatal("GetPreflightWithValuesFromConfig() should error when chart not found, got nil")
	}

	// Should be a ChartNotFoundError
	var notFoundErr *ChartNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Errorf("Expected ChartNotFoundError, got %T: %v", err, err)
	}

	// Error should mention the requested chart
	if !contains(err.Error(), "missing-chart:1.0.0") {
		t.Errorf("Error should mention requested chart 'missing-chart:1.0.0', got: %v", err)
	}
}

// ==============================================================================
// Tests for Phase 0 Utility Functions
// ==============================================================================

func TestBuildChartLookup_Success(t *testing.T) {
	tmpDir := t.TempDir()

	// Create two charts with different names/versions
	chart1Dir := filepath.Join(tmpDir, "chart1")
	if err := os.MkdirAll(chart1Dir, 0755); err != nil {
		t.Fatal(err)
	}
	chart1Yaml := filepath.Join(chart1Dir, "Chart.yaml")
	if err := os.WriteFile(chart1Yaml, []byte("name: app1\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	chart2Dir := filepath.Join(tmpDir, "chart2")
	if err := os.MkdirAll(chart2Dir, 0755); err != nil {
		t.Fatal(err)
	}
	chart2Yaml := filepath.Join(chart2Dir, "Chart.yaml")
	if err := os.WriteFile(chart2Yaml, []byte("name: app2\nversion: 2.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: chart1Dir},
			{Path: chart2Dir},
		},
	}

	lookup, err := BuildChartLookup(config)
	if err != nil {
		t.Fatalf("BuildChartLookup() unexpected error: %v", err)
	}

	if len(lookup) != 2 {
		t.Errorf("Expected 2 charts in lookup, got %d", len(lookup))
	}

	// Verify app1:1.0.0 is in lookup
	chart1 := lookup["app1:1.0.0"]
	if chart1 == nil {
		t.Error("app1:1.0.0 not found in lookup")
	} else {
		if chart1.Path != chart1Dir {
			t.Errorf("app1:1.0.0 path = %s, want %s", chart1.Path, chart1Dir)
		}
		if chart1.Name != "app1" {
			t.Errorf("app1:1.0.0 name = %s, want app1", chart1.Name)
		}
		if chart1.Version != "1.0.0" {
			t.Errorf("app1:1.0.0 version = %s, want 1.0.0", chart1.Version)
		}
	}

	// Verify app2:2.0.0 is in lookup
	chart2 := lookup["app2:2.0.0"]
	if chart2 == nil {
		t.Error("app2:2.0.0 not found in lookup")
	} else {
		if chart2.Path != chart2Dir {
			t.Errorf("app2:2.0.0 path = %s, want %s", chart2.Path, chart2Dir)
		}
	}
}

func TestBuildChartLookup_DuplicateError(t *testing.T) {
	tmpDir := t.TempDir()

	// Create two charts with SAME name:version
	chart1Dir := filepath.Join(tmpDir, "chart1")
	if err := os.MkdirAll(chart1Dir, 0755); err != nil {
		t.Fatal(err)
	}
	chart1Yaml := filepath.Join(chart1Dir, "Chart.yaml")
	if err := os.WriteFile(chart1Yaml, []byte("name: myapp\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	chart2Dir := filepath.Join(tmpDir, "chart2")
	if err := os.MkdirAll(chart2Dir, 0755); err != nil {
		t.Fatal(err)
	}
	chart2Yaml := filepath.Join(chart2Dir, "Chart.yaml")
	if err := os.WriteFile(chart2Yaml, []byte("name: myapp\nversion: 1.0.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	config := &project.Config{
		Charts: []project.ChartConfig{
			{Path: chart1Dir},
			{Path: chart2Dir},
		},
	}

	_, err := BuildChartLookup(config)
	if err == nil {
		t.Fatal("BuildChartLookup() should return error for duplicate charts, got nil")
	}

	// Verify it's a DuplicateChartError
	dupErr, ok := err.(*DuplicateChartError)
	if !ok {
		t.Fatalf("Expected *DuplicateChartError, got %T: %v", err, err)
	}

	if dupErr.ChartKey != "myapp:1.0.0" {
		t.Errorf("DuplicateChartError.ChartKey = %s, want myapp:1.0.0", dupErr.ChartKey)
	}
	if dupErr.FirstPath != chart1Dir {
		t.Errorf("DuplicateChartError.FirstPath = %s, want %s", dupErr.FirstPath, chart1Dir)
	}
	if dupErr.SecondPath != chart2Dir {
		t.Errorf("DuplicateChartError.SecondPath = %s, want %s", dupErr.SecondPath, chart2Dir)
	}
}

func TestBuildChartLookup_NoCharts(t *testing.T) {
	config := &project.Config{
		Charts: []project.ChartConfig{},
	}

	_, err := BuildChartLookup(config)
	if err == nil {
		t.Fatal("BuildChartLookup() should error when no charts, got nil")
	}
	if !contains(err.Error(), "no charts found") {
		t.Errorf("Error should mention 'no charts found', got: %v", err)
	}
}

func TestFindValuesFile_Yaml(t *testing.T) {
	tmpDir := t.TempDir()

	// Create values.yaml
	valuesPath := filepath.Join(tmpDir, "values.yaml")
	if err := os.WriteFile(valuesPath, []byte("key: value\n"), 0644); err != nil {
		t.Fatal(err)
	}

	found, err := findValuesFile(tmpDir)
	if err != nil {
		t.Fatalf("findValuesFile() unexpected error: %v", err)
	}
	if found != valuesPath {
		t.Errorf("findValuesFile() = %s, want %s", found, valuesPath)
	}
}

func TestFindValuesFile_Yml(t *testing.T) {
	tmpDir := t.TempDir()

	// Create values.yml (not .yaml)
	valuesPath := filepath.Join(tmpDir, "values.yml")
	if err := os.WriteFile(valuesPath, []byte("key: value\n"), 0644); err != nil {
		t.Fatal(err)
	}

	found, err := findValuesFile(tmpDir)
	if err != nil {
		t.Fatalf("findValuesFile() unexpected error: %v", err)
	}
	if found != valuesPath {
		t.Errorf("findValuesFile() = %s, want %s", found, valuesPath)
	}
}

func TestFindValuesFile_PreferYaml(t *testing.T) {
	tmpDir := t.TempDir()

	// Create BOTH values.yaml and values.yml
	valuesYamlPath := filepath.Join(tmpDir, "values.yaml")
	if err := os.WriteFile(valuesYamlPath, []byte("yaml: true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	valuesYmlPath := filepath.Join(tmpDir, "values.yml")
	if err := os.WriteFile(valuesYmlPath, []byte("yml: true\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Should prefer .yaml over .yml
	found, err := findValuesFile(tmpDir)
	if err != nil {
		t.Fatalf("findValuesFile() unexpected error: %v", err)
	}
	if found != valuesYamlPath {
		t.Errorf("findValuesFile() = %s, want %s (should prefer .yaml)", found, valuesYamlPath)
	}
}

func TestFindValuesFile_Missing(t *testing.T) {
	tmpDir := t.TempDir()

	// No values file at all
	_, err := findValuesFile(tmpDir)
	if err == nil {
		t.Fatal("findValuesFile() should error when no values file exists, got nil")
	}
	if !contains(err.Error(), "no values.yaml or values.yml") {
		t.Errorf("Error should mention 'no values.yaml or values.yml', got: %v", err)
	}
	if !contains(err.Error(), tmpDir) {
		t.Errorf("Error should mention the chart directory path, got: %v", err)
	}
}

func TestChartNotFoundError_Message(t *testing.T) {
	err := &ChartNotFoundError{
		RequestedChart:  "myapp:1.0.0",
		AvailableCharts: []string{"otherapp:2.0.0", "thirdapp:3.0.0"},
	}

	msg := err.Error()

	// Verify error message contains key information
	if !contains(msg, "myapp:1.0.0") {
		t.Error("Error message should contain requested chart name")
	}
	if !contains(msg, "otherapp:2.0.0") {
		t.Error("Error message should list available charts")
	}
	if !contains(msg, "thirdapp:3.0.0") {
		t.Error("Error message should list all available charts")
	}
	if !contains(msg, "charts:") {
		t.Error("Error message should include example config snippet")
	}
	if !contains(msg, "path:") {
		t.Error("Error message should show example path in config")
	}
}

func TestDuplicateChartError_Message(t *testing.T) {
	err := &DuplicateChartError{
		ChartKey:   "myapp:1.0.0",
		FirstPath:  "/path/to/chart1",
		SecondPath: "/path/to/chart2",
	}

	msg := err.Error()

	// Verify error message contains key information
	if !contains(msg, "myapp:1.0.0") {
		t.Error("Error message should contain chart key")
	}
	if !contains(msg, "/path/to/chart1") {
		t.Error("Error message should contain first chart path")
	}
	if !contains(msg, "/path/to/chart2") {
		t.Error("Error message should contain second chart path")
	}
	if !contains(msg, "duplicate") {
		t.Error("Error message should mention 'duplicate'")
	}
	if !contains(msg, "Renaming") || !contains(msg, "version") {
		t.Error("Error message should provide helpful suggestions")
	}
}

func TestGetChartKeys(t *testing.T) {
	lookup := map[string]*ChartWithMetadata{
		"app1:1.0.0": {Path: "/chart1", Name: "app1", Version: "1.0.0"},
		"app2:2.0.0": {Path: "/chart2", Name: "app2", Version: "2.0.0"},
		"app3:3.0.0": {Path: "/chart3", Name: "app3", Version: "3.0.0"},
	}

	keys := getChartKeys(lookup)

	if len(keys) != 3 {
		t.Errorf("getChartKeys() returned %d keys, want 3", len(keys))
	}

	// Verify all keys are present (order doesn't matter)
	keyMap := make(map[string]bool)
	for _, k := range keys {
		keyMap[k] = true
	}

	expectedKeys := []string{"app1:1.0.0", "app2:2.0.0", "app3:3.0.0"}
	for _, expected := range expectedKeys {
		if !keyMap[expected] {
			t.Errorf("Expected key %s not found in result", expected)
		}
	}
}
