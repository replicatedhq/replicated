package print

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLazyTable(t *testing.T) {
	valid := lazyTable("test", "{{.}}")
	a, err := valid()
	require.NoError(t, err)
	b, err := valid()
	require.NoError(t, err)
	require.Same(t, a, b)
	invalid := lazyTable("bad", "{{")
	require.Error(t, invalid.Execute(io.Discard, nil))
}
