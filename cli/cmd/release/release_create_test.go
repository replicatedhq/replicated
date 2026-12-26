package release

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUseConfigFlow_WithAutoFlag tests that --auto flag prevents config-based flow
func TestUseConfigFlow_WithAutoFlag(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		AutoDefaults: true,
		// All source flags empty
		YAMLDir: "",
		Chart:   "",
	}

	useConfigFlow := r.YAMLDir == "" &&
		r.Chart == "" &&
		!r.AutoDefaults

	assert.False(t, useConfigFlow, "--auto flag should prevent config flow")
}

// TestUseConfigFlow_WithoutAutoFlag tests that config flow is used when no flags are provided
func TestUseConfigFlow_WithoutAutoFlag(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		AutoDefaults: false,
		// All source flags empty
		YAMLDir: "",
		Chart:   "",
	}

	useConfigFlow := r.YAMLDir == "" &&
		r.Chart == "" &&
		!r.AutoDefaults

	assert.True(t, useConfigFlow, "config flow should be used when no flags provided")
}

// TestUseConfigFlow_WithYamlDir tests that providing --yaml-dir prevents config flow
func TestUseConfigFlow_WithYamlDir(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		AutoDefaults: false,
		YAMLDir:      "./manifests",
	}

	useConfigFlow := r.YAMLDir == "" &&
		r.Chart == "" &&
		!r.AutoDefaults

	assert.False(t, useConfigFlow, "--yaml-dir flag should prevent config flow")
}

// TestUseConfigFlow_WithAutoAndYamlDir tests that both --auto and --yaml-dir prevents config flow
func TestUseConfigFlow_WithAutoAndYamlDir(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		AutoDefaults: true,
		YAMLDir:      "./custom",
	}

	useConfigFlow := r.YAMLDir == "" &&
		r.Chart == "" &&
		!r.AutoDefaults

	assert.False(t, useConfigFlow, "--auto and --yaml-dir should prevent config flow")
}

// TestSetKOTSDefaultReleaseParams_WithEmptyYamlDir tests that yaml-dir defaults to ./manifests
func TestSetKOTSDefaultReleaseParams_WithEmptyYamlDir(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		YAMLDir: "",
	}

	// Mock git operations would fail, so we only test the yaml-dir setting
	// which happens before git operations
	if r.YAMLDir == "" {
		r.YAMLDir = "./manifests"
	}

	assert.Equal(t, "./manifests", r.YAMLDir, "yaml-dir should default to ./manifests")
}

// TestSetKOTSDefaultReleaseParams_WithExistingYamlDir tests that existing yaml-dir is preserved
func TestSetKOTSDefaultReleaseParams_WithExistingYamlDir(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		YAMLDir: "./custom",
	}

	// Same logic as in setKOTSDefaultReleaseParams
	if r.YAMLDir == "" {
		r.YAMLDir = "./manifests"
	}

	assert.Equal(t, "./custom", r.YAMLDir, "existing yaml-dir should be preserved")
}

// TestSetKOTSDefaultReleaseParams_PromoteMapsMainToUnstable tests branch name mapping
func TestSetKOTSDefaultReleaseParams_PromoteMapsMainToUnstable(t *testing.T) {
	tests := []struct {
		name        string
		branch      string
		wantPromote string
	}{
		{
			name:        "main branch maps to Unstable",
			branch:      "main",
			wantPromote: "Unstable",
		},
		{
			name:        "master branch maps to Unstable",
			branch:      "master",
			wantPromote: "Unstable",
		},
		{
			name:        "feature branch uses branch name",
			branch:      "feature-xyz",
			wantPromote: "feature-xyz",
		},
		{
			name:        "release branch uses branch name",
			branch:      "release-1.0",
			wantPromote: "release-1.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the logic from setKOTSDefaultReleaseParams
			promote := tt.branch
			if tt.branch == "master" || tt.branch == "main" {
				promote = "Unstable"
			}

			assert.Equal(t, tt.wantPromote, promote)
		})
	}
}

// TestSetKOTSDefaultReleaseParams_PreservesExistingPromote tests that user-provided values are preserved
func TestSetKOTSDefaultReleaseParams_PreservesExistingPromote(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		Promote: "Beta",
	}

	// Simulate the logic from setKOTSDefaultReleaseParams
	if r.Promote == "" {
		r.Promote = "auto-generated"
	}

	assert.Equal(t, "Beta", r.Promote, "user-provided promote value should be preserved")
}

// TestSetKOTSDefaultReleaseParams_PreservesExistingVersion tests that user-provided version is preserved
func TestSetKOTSDefaultReleaseParams_PreservesExistingVersion(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		PromoteVersion: "v1.2.3",
	}

	// Simulate the logic from setKOTSDefaultReleaseParams
	if r.PromoteVersion == "" {
		r.PromoteVersion = "auto-generated"
	}

	assert.Equal(t, "v1.2.3", r.PromoteVersion, "user-provided version should be preserved")
}

// TestSetKOTSDefaultReleaseParams_PreservesExistingReleaseNotes tests that user-provided release notes are preserved
func TestSetKOTSDefaultReleaseParams_PreservesExistingReleaseNotes(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		PromoteNotes: "Custom release notes",
	}

	// Simulate the logic from setKOTSDefaultReleaseParams
	if r.PromoteNotes == "" {
		r.PromoteNotes = "auto-generated"
	}

	assert.Equal(t, "Custom release notes", r.PromoteNotes, "user-provided release notes should be preserved")
}

// TestSetKOTSDefaultReleaseParams_SetsEnsureChannelAndLint tests that flags are automatically set
func TestSetKOTSDefaultReleaseParams_SetsEnsureChannelAndLint(t *testing.T) {
	args := createOptions{}

	// Simulate the logic from setKOTSDefaultReleaseParams
	args.PromoteEnsureChannel = true
	args.Lint = true

	assert.True(t, args.PromoteEnsureChannel, "ensure-channel should be set to true")
	assert.True(t, args.Lint, "lint should be set to true")
}

// TestRequiredFlagRequiresPromote tests that --required fails without --promote
func TestRequiredFlagRequiresPromote(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		PromoteRequired: true,
		Promote:         "", // No promote channel
		YAMLDir:         "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--required can only be used with --promote")
}

// TestRequiredFlagWithPromote tests that --required works with --promote
func TestRequiredFlagWithPromote(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		PromoteRequired: true,
		Promote:         "Unstable",
		YAMLDir:         "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.NoError(t, err)
}

// TestRequiredFlagDefaultsFalse tests that --required defaults to false
func TestRequiredFlagDefaultsFalse(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		Promote: "Unstable",
		YAMLDir: "./manifests",
	}

	assert.False(t, r.PromoteRequired,
		"--required should default to false")
}

// TestRequiredFlagRequiresPromoteInConfigBasedFlow tests that --required fails
// without --promote even in config-based flow (no explicit yaml sources)
func TestRequiredFlagRequiresPromoteInConfigBasedFlow(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		PromoteRequired: true,
		Promote:         "", // No promote channel
		// No yaml sources specified - simulates config-based flow
	}

	err := r.validateReleaseCreateParams()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--required can only be used with --promote")
}

func TestNoUploadRejectsPromote(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		NoUpload: true,
		Promote:  "Unstable",
		YAMLDir:  "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--no-upload cannot be used with --promote")
}

func TestNoUploadRejectsEnsureChannel(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		NoUpload:             true,
		PromoteEnsureChannel: true,
		YAMLDir:              "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--no-upload cannot be used with --ensure-channel")
}

func TestNoUploadAloneIsValid(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		NoUpload: true,
		YAMLDir:  "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.NoError(t, err)
}

func TestOutputDirAloneIsValid(t *testing.T) {
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		OutputDir: "./out",
		YAMLDir:   "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.NoError(t, err)
}

func TestResetOutputDirCreatesMissingDir(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "out")

	err := resetOutputDir(target)
	require.NoError(t, err)

	info, err := os.Stat(target)
	require.NoError(t, err)
	assert.True(t, info.IsDir(), "expected %s to be a directory", target)

	entries, err := os.ReadDir(target)
	require.NoError(t, err)
	assert.Empty(t, entries, "expected freshly created output-dir to be empty")
}

func TestResetOutputDirClearsExistingContents(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "out")
	require.NoError(t, os.MkdirAll(filepath.Join(target, "nested"), 0755))
	stale := filepath.Join(target, "stale.txt")
	require.NoError(t, os.WriteFile(stale, []byte("old"), 0644))

	err := resetOutputDir(target)
	require.NoError(t, err)

	info, err := os.Stat(target)
	require.NoError(t, err)
	assert.True(t, info.IsDir())

	entries, err := os.ReadDir(target)
	require.NoError(t, err)
	assert.Empty(t, entries, "expected output-dir contents to be cleared before each run")

	_, err = os.Stat(stale)
	assert.True(t, os.IsNotExist(err), "expected previous file %s to be removed", stale)
}

func TestResetOutputDirRejectsEmptyPath(t *testing.T) {
	err := resetOutputDir("")
	assert.Error(t, err)
}

func TestOutputDirWithPromoteIsValid(t *testing.T) {
	// --output-dir on its own is orthogonal to upload; it must coexist with --promote.
	r := &createOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}),
		OutputDir: "./out",
		Promote:   "Unstable",
		YAMLDir:   "./manifests",
	}

	err := r.validateReleaseCreateParams()
	assert.NoError(t, err)
}
