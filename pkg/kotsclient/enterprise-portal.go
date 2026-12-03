package kotsclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/pkg/errors"
)

type GetEnterprisePortalStatusResponse struct {
	Status string `json:"status"`
}

func (c *VendorV3Client) GetEnterprisePortalStatus(appID string) (string, error) {
	var response = GetEnterprisePortalStatusResponse{}

	err := c.DoJSON(context.TODO(), "GET", fmt.Sprintf("/v3/app/%s/enterprise-portal/status", appID), http.StatusOK, nil, &response)
	if err != nil {
		return "", errors.Wrap(err, "get enterprise portal status")
	}

	return response.Status, nil
}

type UpdateEnterprisePortalStatusRequest struct {
	Status string `json:"status"`
}

func (c *VendorV3Client) UpdateEnterprisePortalStatus(appID string, status string) (string, error) {
	var response = GetEnterprisePortalStatusResponse{}

	req := UpdateEnterprisePortalStatusRequest{
		Status: status,
	}

	err := c.DoJSON(context.TODO(), "PUT", fmt.Sprintf("/v3/app/%s/enterprise-portal/status", appID), http.StatusOK, req, &response)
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

func (c *VendorV3Client) SendEnterprisePortalInvite(appID string, customerID string, emailAddress string) (string, error) {
	var response = InviteEnterprisePortalResponse{}

	var request = InviteEnterprisePortalRequest{
		CustomerID:   customerID,
		EmailAddress: emailAddress,
	}

	err := c.DoJSON(context.TODO(), "POST", fmt.Sprintf("/v3/app/%s/enterprise-portal/customer-user", appID), http.StatusCreated, request, &response)
	if err != nil {
		return "", errors.Wrap(err, "send enterprise portal invite")
	}

	return response.URL, nil
}

type EnterprisePortalUser struct {
	Email string `json:"email"`
}

func (c *VendorV3Client) ListEnterprisePortalUsers(appID string, includeInvites bool) ([]EnterprisePortalUser, error) {
	var response = struct {
		Users []EnterprisePortalUser `json:"users"`
	}{}

	endpoint := fmt.Sprintf("/v3/app/%s/enterprise-portal/customer-users", appID)
	if includeInvites {
		endpoint = fmt.Sprintf("%s?includeInvites=true", endpoint)
	}

	err := c.DoJSON(context.TODO(), "GET", endpoint, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "list enterprise portal users")
	}

	return response.Users, nil
}

type EnterprisePortalPreviewMetadataCustomer struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	Labels         []string `json:"labels"`
	ChannelID      string   `json:"channelId"`
	PinnedSequence *int64   `json:"pinnedSequence"`
}

type EnterprisePortalPreviewMetadataPin struct {
	Name         string `json:"name"`
	SourceBranch string `json:"sourceBranch"`
}

type EnterprisePortalPreviewMetadata struct {
	Version       int                                       `json:"version"`
	AppID         string                                    `json:"appId"`
	Customers     []EnterprisePortalPreviewMetadataCustomer `json:"customers"`
	HideUnmatched bool                                      `json:"hideUnmatched"`
	Branches      []string                                  `json:"branches"`
	Pins          []EnterprisePortalPreviewMetadataPin      `json:"pins"`
}

// GetEnterprisePortalPreviewMetadata accepts at most 100 customer IDs.
func (c *VendorV3Client) GetEnterprisePortalPreviewMetadata(ctx context.Context, appID string, customerIDs []string) (*EnterprisePortalPreviewMetadata, error) {
	var response = EnterprisePortalPreviewMetadata{}

	endpoint := fmt.Sprintf("/v3/app/%s/enterprise-portal/preview-metadata?%s", url.PathEscape(appID), url.Values{"customer_id": customerIDs}.Encode())
	err := c.DoJSON(ctx, "GET", endpoint, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "get enterprise portal preview metadata")
	}

	return &response, nil
}
