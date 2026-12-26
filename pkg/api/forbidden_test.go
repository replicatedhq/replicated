package api

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestForbiddenResponseCodes(t *testing.T) {
	for _, tc := range []struct {
		body   string
		denied bool
	}{
		{`{"error":{"code":"permission_denied"}}`, true},
		{`{"error":{"code":"rbac_denied","message":"custom"}}`, true},
		{`{"error":{"message":"Access to clusters is denied"}}`, true},
		{`{"error":{"code":"feature_disabled"}}`, false},
		{"unrecognized error", false},
	} {
		err := parseForbiddenError([]byte(tc.body))
		require.ErrorIs(t, err, ErrForbidden)
		var forbidden ForbiddenError
		require.ErrorAs(t, err, &forbidden)
		require.Equal(t, tc.denied, forbidden.AccessDenied(), tc.body)
	}
}
