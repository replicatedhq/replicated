package client

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/types"
)

func (c *Client) SetInstanceTags(appID string, customerID string, instanceID string, tags []types.Tag) (*types.Instance, error) {
	instance, err := c.KotsClient.SetIntanceTags(appID, customerID, instanceID, tags)
	if err != nil {
		return nil, errors.Wrap(err, "failed to set instance tags")
	}
	return instance, nil
}
