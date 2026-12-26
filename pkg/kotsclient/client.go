package kotsclient

import "io"

// VendorV3Client communicates with the Replicated vendor API.
type VendorV3Client struct {
	LinterOrigin string
	DebugWriter  io.Writer
	apiKey       string
	apiOrigin    string
}
