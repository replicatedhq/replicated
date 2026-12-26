package registry

import (
	"fmt"
	"net/http"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/spf13/cobra"
)

type validateOptions struct {
	*Commands
	Image string
}

func (c *Commands) InitRegistryTest(parent *cobra.Command) {
	r := &validateOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "test NAME",
		Args:         cobra.ExactArgs(1),
		Short:        "test registry",
		Long:         `test registry`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Image, "image", "", "The image to test pulling")
	cmd.MarkFlagRequired("image")

	cmd.RunE = r.registryTest
}

func (r *validateOptions) registryTest(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return errors.New("missing registry name")
	}
	name := args[0]

	kotsRestClient := kotsclient.VendorV3Client{HTTPClient: *r.PlatformAPI}

	status, err := kotsRestClient.TestKOTSRegistry(name, r.Image)
	if err != nil {
		return errors.Wrap(err, "test registry")
	}

	if status == http.StatusOK {
		fmt.Fprintln(r.Stdout, "Registry conection appears ok")
	} else if status == http.StatusNotFound {
		fmt.Fprintln(r.Stdout, `Registry connection failed with MANIFEST_UNKNOWN.
Check that the credentials are ok and that the image exists.

If the image exists and the credentials were entered properly, then it's
likely that the credentials do not have access to pull the image specified.

For help, please visit https://docs.replicated.com/external-registry/troubleshooting`)
	} else {
		fmt.Fprintln(r.Stdout, "Registry connection failed with status", status)
	}

	return nil
}
