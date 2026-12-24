package client

import (
	"github.com/replicatedhq/replicated/pkg/types"
)

func (c *Client) CreateInstaller(appId string, yaml string) (*types.InstallerSpec, error) {
	return c.KotsClient.CreateInstaller(appId, yaml)
}

func (c *Client) ListInstallers(appId string) ([]types.InstallerSpec, error) {
	return c.KotsClient.ListInstallers(appId)
}

func (c *Client) PromoteInstaller(appId string, sequence int64, channelID string, versionLabel string) error {
	return c.KotsClient.PromoteInstaller(appId, sequence, channelID, versionLabel)
}
