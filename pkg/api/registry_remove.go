package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/pkg/errors"
)

func (c *Client) RemoveRegistry(ctx context.Context, endpoint string) error {
	err := c.DoJSON(ctx, "DELETE", fmt.Sprintf(`/v3/external_registry/%s`, url.QueryEscape(endpoint)), http.StatusNoContent, nil, nil)
	if err != nil {
		return errors.Wrap(err, "remove registry")
	}

	return nil
}
