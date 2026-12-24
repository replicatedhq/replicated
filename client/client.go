package client

import (
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
)

type Client struct {
	KotsClient *kotsclient.VendorV3Client
}

func NewClient(platformOrigin string, apiToken string, kurlOrigin string) Client {
	return Client{KotsClient: &kotsclient.VendorV3Client{
		HTTPClient: *platformclient.NewHTTPClient(platformOrigin, apiToken),
	}}
}
