package api

import (
	"context"
	"net/http"

	"github.com/pkg/errors"
)

type GetUserResponse struct {
	GitHubUsername string `json:"gitHubUsername"`
}

func (c *Client) GetGitHubUsername(ctx context.Context) (string, error) {
	var response GetUserResponse

	err := c.DoJSON(ctx, "GET", "/v1/user", http.StatusOK, nil, &response)
	if err != nil {
		return "", errors.Wrap(err, "failed to fetch GitHub username from vendor API")
	}

	return response.GitHubUsername, nil
}
