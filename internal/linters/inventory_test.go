package linters

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScanProject(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, file := range []string{"project.yaml", ".hidden.yaml"} {
		require.NoError(t, os.WriteFile(file, []byte(`kind: Preflight
---
kind: SupportBundle
---
kind: HelmChart
spec:
  chart:
    name: example
    chartVersion: 1.0.0
`), 0600))
	}
	inv, err := Scan(t.Context())
	require.NoError(t, err)
	require.Len(t, inv.Manifests, 1)
	require.Equal(t, []string{"project.yaml"}, inv.Preflights)
	require.Equal(t, inv.Preflights, inv.Bundles)
}
