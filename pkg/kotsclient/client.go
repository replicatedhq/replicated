package kotsclient

import (
	"io"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/platformclient"
)

var (
	ErrForbidden = errors.New("the action is not allowed for the current user or team")
)

type VendorV3Client struct {
	LinterOrigin string
	DebugWriter  io.Writer
	platformclient.HTTPClient
}
