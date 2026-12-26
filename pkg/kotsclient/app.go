package kotsclient

import (
	"context"
	"fmt"
	"net/http"

	"github.com/pkg/errors"
	kotsclienttypes "github.com/replicatedhq/replicated/pkg/kotsclient/types"
	"github.com/replicatedhq/replicated/pkg/types"
)

func (c *VendorV3Client) ListApps(ctx context.Context, excludeChannels bool) ([]types.AppAndChannels, error) {
	var response = kotsclienttypes.KotsAppResponse{}

	err := c.DoJSON(ctx, "GET", fmt.Sprintf("/v3/apps?excludeChannels=%t", excludeChannels), http.StatusOK, nil, &response)
	if err != nil {
		return nil, errors.Wrap(err, "list apps")
	}

	results := make([]types.AppAndChannels, 0)
	for _, kotsApp := range response.Apps {
		app := types.AppAndChannels{
			App: &types.App{
				ID:           kotsApp.Id,
				IsKotsApp:    kotsApp.IsKotsApp,
				Name:         kotsApp.Name,
				Slug:         kotsApp.Slug,
				IsFoundation: kotsApp.IsFoundation,
				Scheduler:    "kots",
			},
			Channels: kotsApp.Channels,
		}
		results = append(results, app)
	}

	return results, nil
}

func (c *VendorV3Client) GetApp(ctx context.Context, selector string, excludeChannels bool) (*types.App, error) {
	apps, err := c.ListApps(ctx, excludeChannels)
	if err != nil {
		return nil, err
	}

	if selector == "" {
		return nil, errors.New("app selector is required")
	}
	var match *types.App
	ambiguous := false
	for _, entry := range apps {
		app := entry.App
		if app.ID == selector {
			return app, nil
		}
		if app.Slug == selector || app.Name == selector {
			if match != nil && match.ID != app.ID {
				ambiguous = true
			}
			match = app
		}
	}
	if ambiguous {
		return nil, errors.Errorf("app %q is ambiguous, use an app ID", selector)
	}
	if match == nil {
		return nil, errors.New("App not found: " + selector)
	}
	return match, nil
}
