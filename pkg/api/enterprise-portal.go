package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/pkg/errors"
)

type GetEnterprisePortalStatusResponse struct {
	Status string `json:"status"`
}

func (c *Client) GetEnterprisePortalStatus(ctx context.Context, appID string) (string, error) {
	var response = GetEnterprisePortalStatusResponse{}

	err := c.DoJSON(ctx, "GET", fmt.Sprintf("/v3/app/%s/enterprise-portal/status", appID), http.StatusOK, nil, &response)
	if err != nil {
		return "", errors.Wrap(err, "get enterprise portal status")
	}

	return response.Status, nil
}

type UpdateEnterprisePortalStatusRequest struct {
	Status string `json:"status"`
}

func (c *Client) UpdateEnterprisePortalStatus(ctx context.Context, appID string, status string) (string, error) {
	var response = GetEnterprisePortalStatusResponse{}

	req := UpdateEnterprisePortalStatusRequest{
		Status: status,
	}

	err := c.DoJSON(ctx, "PUT", fmt.Sprintf("/v3/app/%s/enterprise-portal/status", appID), http.StatusOK, req, &response)
	if err != nil {
		return "", errors.Wrap(err, "update enterprise portal status")
	}

	return response.Status, nil
}

type InviteEnterprisePortalResponse struct {
	URL string `json:"url"`
}

type InviteEnterprisePortalRequest struct {
	CustomerID   string `json:"customer_id"`
	EmailAddress string `json:"email_address"`
}

func (c *Client) SendEnterprisePortalInvite(ctx context.Context, appID string, customerID string, emailAddress string) (string, error) {
	var response = InviteEnterprisePortalResponse{}

	var request = InviteEnterprisePortalRequest{
		CustomerID:   customerID,
		EmailAddress: emailAddress,
	}

	err := c.DoJSON(ctx, "POST", fmt.Sprintf("/v3/app/%s/enterprise-portal/customer-user", appID), http.StatusCreated, request, &response)
	if err != nil {
		return "", errors.Wrap(err, "send enterprise portal invite")
	}

	return response.URL, nil
}

type EnterprisePortalUser struct {
	Email string `json:"email"`
}

func (c *Client) ListEnterprisePortalUsers(ctx context.Context, appID string, includeInvites bool) ([]EnterprisePortalUser, error) {
	var response = struct {
		Users []EnterprisePortalUser `json:"users"`
	}{}

	endpoint := fmt.Sprintf("/v3/app/%s/enterprise-portal/customer-users", appID)
	if includeInvites {
		endpoint = fmt.Sprintf("%s?includeInvites=true", endpoint)
	}

	err := c.DoJSON(ctx, "GET", endpoint, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "list enterprise portal users")
	}

	return response.Users, nil
}
