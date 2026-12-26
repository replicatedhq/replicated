package cmdutil

import (
	"errors"
	"testing"

	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/require"
)

func TestSelection(t *testing.T) {
	for _, tc := range []struct {
		s    Selection
		want []string
	}{
		{Selection{Args: []string{"a", "test", "a"}}, []string{"a", "b"}},
		{Selection{Args: []string{"a"}}, []string{"a"}},
		{Selection{Names: []string{"test", "test"}}, []string{"a", "b"}},
		{Selection{Tags: []string{"env=x", "os=y"}}, []string{"b"}},
		{Selection{Tags: []string{"env=other", "os=y"}}, []string{"b"}},
		{Selection{Tags: []string{"env=y", "os=x"}}, []string{}},
		{Selection{All: true}, []string{"a", "b", "c"}},
		{Selection{Args: []string{"a", "missing"}}, nil},
		{Selection{All: true, Args: []string{"a"}}, nil},
		{Selection{Args: []string{""}}, nil},
		{Selection{Tags: []string{"bad"}}, nil},
		{Selection{}, nil},
	} {
		calls := 0
		got, err := tc.s.Resolve("VM", func(id string) (bool, error) { return id == "a", nil }, func() ([]Target, error) {
			calls++
			return []Target{{ID: "a", Name: "test"}, {ID: "b", Name: "test", Tags: []types.Tag{{Key: "env", Value: "x"}, {Key: "os", Value: "y"}}}, {ID: "c", Name: "a"}}, nil
		})
		require.LessOrEqual(t, calls, 1)
		if tc.want == nil {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
		require.Equal(t, tc.want, got)
	}
}
func TestSelectionFailsClosed(t *testing.T) {
	denied := errors.New("denied")
	ids, err := (Selection{Args: []string{"a"}}).Resolve("VM", func(string) (bool, error) { return false, denied }, nil)
	require.ErrorIs(t, err, denied)
	require.Empty(t, ids)
	for _, id := range []string{"", "..", "../a", "a?b", "%2f"} {
		ids, err := (Selection{All: true}).Resolve("VM", nil, func() ([]Target, error) { return []Target{{ID: id}}, nil })
		require.Error(t, err)
		require.Empty(t, ids)
	}
}
