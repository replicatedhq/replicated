package print

import (
	"bytes"
	"testing"

	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/require"
)

func TestPortOutput(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, VMPorts("json", &out, []*types.VMPort{}, true))
	require.Equal(t, "[]\n", out.String())
	out.Reset()
	require.NoError(t, ClusterPorts("table", &out, nil, true))
	require.Contains(t, out.String(), "PORT")
	require.Error(t, JSON(&out, make(chan int)))
}
func TestJSONWireFormat(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, JSON(&out, []string{"<&>"}))
	require.Equal(t, "[\n  \"\\u003c\\u0026\\u003e\"\n]\n", out.String())
}
