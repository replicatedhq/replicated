package client

import (
	"github.com/replicatedhq/replicated/pkg/types"
)

// ListReleases returns the app's releases, newest first. A limit of 0 returns all releases.
// pageSize sets how many releases are fetched per request; 0 uses the default.
func (c *Client) ListReleases(appID string, limit int, pageSize int) ([]types.ReleaseInfo, error) {
	return c.KotsClient.ListReleases(appID, limit, pageSize)
}

func (c *Client) CreateRelease(appID string, yaml string) (*types.ReleaseInfo, error) {
	return c.KotsClient.CreateRelease(appID, yaml)
}

func (c *Client) UpdateRelease(appID string, sequence int64, yaml string) error {
	return c.KotsClient.UpdateRelease(appID, sequence, yaml)
}

func (c *Client) TestRelease(appID string, sequence int64) (string, error) {
	return c.KotsClient.TestRelease(appID, sequence)
}

func (c *Client) GetRelease(appID string, sequence int64) (*types.AppRelease, error) {
	return c.KotsClient.GetRelease(appID, sequence)
}

func (c *Client) PromoteRelease(appID string, opts types.PromoteReleaseOptions) (*types.PromoteReleaseResponse, error) {
	return c.KotsClient.PromoteRelease(appID, opts)
}

// data is a []byte describing a tarred yaml-dir, created by tarYAMLDir()
// this Client abstraction continue to spring more leaks :)
func (c *Client) LintRelease(data []byte, isBuildersRelease bool, contentType string) ([]types.LintMessage, error) {
	return c.KotsClient.LintRelease(data, isBuildersRelease, contentType)
}

// ListReleasesPaged returns one page of the app's releases, newest first. page is 0-indexed.
func (c *Client) ListReleasesPaged(appID string, page int, pageSize int) ([]types.ReleaseInfo, error) {
	return c.KotsClient.ListReleasesPaged(appID, page, pageSize)
}
