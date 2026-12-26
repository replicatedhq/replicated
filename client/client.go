package client

import (
	"github.com/replicatedhq/replicated/pkg/kotsclient"
)

type Client struct {
	KotsClient *kotsclient.VendorV3Client
}

func NewClient(platformOrigin string, apiToken string, kurlOrigin string) Client {
	return Client{KotsClient: kotsclient.New(platformOrigin, apiToken)}
}
