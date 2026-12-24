package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
)

func (c *Client) ListApps(excludeChannels bool) ([]types.AppAndChannels, error) {
	return c.KotsClient.ListApps(context.TODO(), excludeChannels)
}

func (c *Client) GetApp(appID string) (*types.App, error) {
	return c.KotsClient.GetApp(context.TODO(), appID, true)
}

func (c *Client) CreateApp(appOptions interface{}) (interface{}, error) {
	switch opts := appOptions.(type) {
	case kotsclient.CreateKOTSAppRequest:
		return c.KotsClient.CreateKOTSApp(context.TODO(), opts.Name)
	case *kotsclient.CreateKOTSAppRequest:
		if opts == nil {
			return nil, errors.New("create app options cannot be nil")
		}
		return c.KotsClient.CreateKOTSApp(context.TODO(), opts.Name)
	default:
		return nil, errors.Errorf("unsupported app options type %T", appOptions)
	}
}

func (c *Client) DeleteApp(appID string) error {
	app, err := c.KotsClient.GetApp(context.TODO(), appID, true)
	if err != nil {
		return err
	}

	return c.KotsClient.DeleteKOTSApp(context.TODO(), app.ID)
}
