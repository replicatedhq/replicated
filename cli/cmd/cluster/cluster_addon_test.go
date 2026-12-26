package cluster

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/require"
)

func TestAddonTimeoutBeforeFirstCheck(t *testing.T) {
	created := &types.ClusterAddon{ID: "created"}
	got, err := waitForAddon(t.Context(), nil, "cluster", created, 0)
	require.Same(t, created, got)
	require.ErrorIs(t, err, cmdutil.ErrWaitDurationExceeded)
}
