package api

import (
	"context"
	"fmt"
	"net/http"
)

type UpdateVMRBACPolicyRequest struct {
	PolicyID string `json:"policy_id"`
}

func (c *Client) UpdateVMRBACPolicy(ctx context.Context, vmID, policyID string) error {
	req := UpdateVMRBACPolicyRequest{
		PolicyID: policyID,
	}
	endpoint := fmt.Sprintf("/v3/vm/%s/rbac-policy", vmID)
	return c.DoJSON(ctx, "PUT", endpoint, http.StatusNoContent, req, nil)
}
