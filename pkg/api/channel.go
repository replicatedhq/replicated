package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/types"
)

type ListChannelsResponse struct {
	Channels []*types.KotsChannel `json:"channels"`
}

type listChannelReleasesResponse struct {
	Releases []*types.ChannelRelease `json:"releases"`
}

func (c *Client) ListKotsChannels(ctx context.Context, appID string, channelName string, excludeDetails bool) ([]*types.KotsChannel, error) {
	var response = ListChannelsResponse{}
	v := url.Values{}
	if channelName != "" {
		v.Set("channelName", channelName)
	}
	if excludeDetails {
		v.Set("excludeDetail", "true")
	}

	url := fmt.Sprintf("/v3/app/%s/channels?%s", appID, v.Encode())
	err := c.DoJSON(ctx, "GET", url, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "list channels")
	}

	return response.Channels, nil
}

func (c *Client) ListChannels(ctx context.Context, appID string, channelName string) ([]*types.Channel, error) {
	kotsChannels, err := c.ListKotsChannels(ctx, appID, channelName, true)
	if err != nil {
		return nil, err
	}

	channels := make([]*types.Channel, 0)
	for _, kotsChannel := range kotsChannels {
		channels = append(channels, kotsChannel.ToChannel())
	}

	return channels, nil
}

func (c *Client) CreateChannel(ctx context.Context, appID, name, description string) (*types.Channel, error) {
	request := types.CreateChannelRequest{
		Name:        name,
		Description: description,
	}

	type createChannelResponse struct {
		Channel types.KotsChannel `json:"channel"`
	}
	var response createChannelResponse

	url := fmt.Sprintf("/v3/app/%s/channel", appID)
	err := c.DoJSON(ctx, "POST", url, http.StatusCreated, request, &response)
	if err != nil {
		return nil, errors.Wrap(err, "create channel")
	}

	return response.Channel.ToChannel(), nil
}

func (c *Client) GetChannel(ctx context.Context, appID string, channelID string, includeInstallerImages string) (*types.Channel, error) {
	// Preserve the full request when the caller explicitly asks for installer images.
	channel, err := c.getKotsChannel(ctx, appID, channelID, includeInstallerImages, includeInstallerImages == "")
	if err != nil {
		return nil, errors.Wrap(err, "get kots channel")
	}

	return channel.ToChannel(), nil
}

func (c *Client) GetKotsChannel(ctx context.Context, appID string, channelID string, includeInstallerImages string) (*types.KotsChannel, error) {
	return c.getKotsChannel(ctx, appID, channelID, includeInstallerImages, false)
}

// GetKotsChannelMetadata returns channel details without the release history.
func (c *Client) GetKotsChannelMetadata(ctx context.Context, appID, channelID string) (*types.KotsChannel, error) {
	return c.getKotsChannel(ctx, appID, channelID, "", true)
}

func (c *Client) getKotsChannel(ctx context.Context, appID, channelID, includeInstallerImages string, excludeReleases bool) (*types.KotsChannel, error) {
	type getChannelResponse struct {
		Channel types.KotsChannel `json:"channel"`
	}

	response := getChannelResponse{}
	reqURL := fmt.Sprintf("/v3/app/%s/channel/%s", appID, url.QueryEscape(channelID))
	params := url.Values{}
	if includeInstallerImages != "" {
		params.Set("includeInstallerImages", includeInstallerImages)
	}
	if excludeReleases {
		params.Set("excludeReleases", "true")
	}
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}
	err := c.DoJSON(ctx, "GET", reqURL, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "get app channel")
	}

	return &response.Channel, nil
}

func (c *Client) ArchiveChannel(ctx context.Context, appID, channelID string) error {
	url := fmt.Sprintf("/v3/app/%s/channel/%s", appID, url.QueryEscape(channelID))

	err := c.DoJSON(ctx, "DELETE", url, http.StatusOK, nil, nil)
	if err != nil {
		return errors.Wrap(err, "archive app channel")
	}

	return nil
}

func (c *Client) UpdateSemanticVersioning(ctx context.Context, appID string, channel *types.Channel, enableSemver bool) error {
	request := types.PatchChannelRequest{
		SemverRequired: &enableSemver,
	}

	response := struct {
		Channel types.KotsChannel `json:"channel"`
	}{}

	url := fmt.Sprintf("/v3/app/%s/channel/%s", appID, channel.ID)
	err := c.DoJSON(ctx, "PATCH", url, http.StatusOK, request, &response)
	if err != nil {
		return errors.Wrap(err, "edit semantic versioning for channel")
	}

	return nil
}

func (c *Client) DemoteChannelRelease(ctx context.Context, appID string, channelID string, channelSequence int64) (*types.ChannelRelease, error) {
	url := fmt.Sprintf("/v3/app/%s/channel/%s/release/%d/demote", appID, url.QueryEscape(channelID), channelSequence)

	response := struct {
		Release types.ChannelRelease `json:"release"`
	}{}

	err := c.DoJSON(ctx, "POST", url, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "demote channel release")
	}

	return &response.Release, nil
}

func (c *Client) UnDemoteChannelRelease(ctx context.Context, appID string, channelID string, channelSequence int64) (*types.ChannelRelease, error) {
	url := fmt.Sprintf("/v3/app/%s/channel/%s/release/%d/undemote", appID, url.QueryEscape(channelID), channelSequence)

	response := struct {
		Release types.ChannelRelease `json:"release"`
	}{}

	err := c.DoJSON(ctx, "POST", url, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "un-demote channel release")
	}

	return &response.Release, nil
}

func (c *Client) ListChannelReleases(ctx context.Context, appID string, channelID string, includeInstallerImages string) ([]*types.ChannelRelease, error) {
	allReleases := []*types.ChannelRelease{}
	page := 0
	pageSize := 20

	for {
		releases, err := c.ListChannelReleasesPaged(ctx, appID, channelID, includeInstallerImages, page, pageSize)
		if err != nil {
			return nil, err
		}
		if len(releases) == 0 {
			break
		}
		allReleases = append(allReleases, releases...)
		page += 1
	}

	return allReleases, nil
}

func (c *Client) ListChannelReleasesByVersion(ctx context.Context, appID string, channelID string, versionLabel string, includeInstallerImages string) ([]*types.ChannelRelease, error) {
	response := listChannelReleasesResponse{}
	v := url.Values{}
	v.Set("versionLabel", versionLabel)
	if includeInstallerImages != "" {
		v.Set("includeInstallerImages", includeInstallerImages)
	}
	// A versionLabel filter should return a small number of releases, so a
	// single page is sufficient. This avoids the cost of paginating through a
	// large channel history when looking for a specific version.
	v.Set("pageSize", "20")

	reqURL := fmt.Sprintf("/v3/app/%s/channel/%s/releases", appID, url.QueryEscape(channelID))
	if encoded := v.Encode(); encoded != "" {
		reqURL = fmt.Sprintf("%s?%s", reqURL, encoded)
	}
	err := c.DoJSON(ctx, "GET", reqURL, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "list channel releases by version")
	}

	return response.Releases, nil
}

func (c *Client) ListChannelReleasesPaged(ctx context.Context, appID string, channelID string, includeInstallerImages string, page int, pageSize int) ([]*types.ChannelRelease, error) {
	response := listChannelReleasesResponse{}
	v := url.Values{}
	if includeInstallerImages != "" {
		v.Set("includeInstallerImages", includeInstallerImages)
	}
	// Pagination is opt-in via pageSize. Once enabled, currentPage is sent
	// alongside it (0-indexed, matching the API and other callers like
	// ListReleases). page is only meaningful when pageSize is set.
	if pageSize > 0 {
		v.Set("currentPage", strconv.Itoa(page))
		v.Set("pageSize", strconv.Itoa(pageSize))
	}

	reqURL := fmt.Sprintf("/v3/app/%s/channel/%s/releases", appID, url.QueryEscape(channelID))
	if encoded := v.Encode(); encoded != "" {
		reqURL = fmt.Sprintf("%s?%s", reqURL, encoded)
	}
	err := c.DoJSON(ctx, "GET", reqURL, http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "list channel releases")
	}

	return response.Releases, nil
}
