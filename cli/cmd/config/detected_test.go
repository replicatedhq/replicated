package config

import (
	"testing"

	"github.com/replicatedhq/replicated/internal/project"
	"github.com/stretchr/testify/require"
)

func TestApplyDetected(t *testing.T) {
	c := &project.Config{}
	applyDetected(c, &project.DetectedResources{Manifests: []string{"manifests/**"}, SupportBundles: []string{"bundle.yaml"}, Preflights: []string{"preflight.yaml"}})
	require.Equal(t, []string{"manifests/**", "./bundle.yaml"}, c.Manifests)
	require.Equal(t, "./preflight.yaml", c.Preflights[0].Path)
}
