package registry

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type addGcrOptions struct {
	*Commands
	Endpoint                   string
	ServiceAccountKey          string
	ServiceAccountKeyFromStdIn bool
	Name                       string
	AppIDs                     string
}

func (c *Commands) InitRegistryAddGCR(parent *cobra.Command) {
	r := &addGcrOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "gcr",
		Args:         cobra.NoArgs,
		Short:        "Add a Google Container Registry",
		Long:         `Add a Google Container Registry using a service account key`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Endpoint, "endpoint", "", "The GCR endpoint")
	cmd.Flags().StringVar(&r.ServiceAccountKey, "serviceaccountkey", "", "The service account key to authenticate to the registry with")
	cmd.Flags().BoolVar(&r.ServiceAccountKeyFromStdIn, "serviceaccountkey-stdin", false, "Take the service account key from stdin")
	cmd.Flags().StringVar(&r.Name, "name", "", "Name for the registry")
	cmd.Flags().StringVar(&r.AppIDs, "app-ids", "", "Comma-separated list of app IDs to scope this registry to")

	cmd.RunE = r.registryAddGCR
}

func (r *addGcrOptions) registryAddGCR(cmd *cobra.Command, args []string) error {
	if r.ServiceAccountKeyFromStdIn {
		var err error
		serviceAccountKey, err := r.readPasswordFromStdIn("Service Account Key")
		if err != nil {
			return errors.Wrap(err, "read secret service account key from stdin")
		}
		r.ServiceAccountKey = serviceAccountKey
	}

	addRegistryRequest, errs := r.validateRegistryAddGCR()
	if len(errs) > 0 {
		joinedErrs := []string{}
		for _, err := range errs {
			joinedErrs = append(joinedErrs, err.Error())
		}

		return errors.New(strings.Join(joinedErrs, ", "))
	}

	addRegistryRequest.SkipValidation, _ = cmd.Flags().GetBool("skip-validation")

	kotsRestClient := kotsclient.VendorV3Client{HTTPClient: *r.PlatformAPI}

	registry, err := kotsRestClient.AddKOTSRegistry(addRegistryRequest)
	if err != nil {
		return errors.Wrap(err, "add registry")
	}

	registries := []types.Registry{
		*registry,
	}

	return print.Registries(r.OutputFormat, r.Writer, registries)

}

func (r *addGcrOptions) validateRegistryAddGCR() (kotsclient.AddKOTSRegistryRequest, []error) {
	req := kotsclient.AddKOTSRegistryRequest{
		Provider: "gcr",
		AuthType: "serviceaccount",
		Username: "_json_key",
	}

	// Handle name/slug
	if r.Name != "" {
		req.Slug = r.Name
	} else {
		req.Slug = r.Endpoint
	}

	// Parse app IDs
	if r.AppIDs != "" {
		appIds := strings.Split(r.AppIDs, ",")
		for i, id := range appIds {
			appIds[i] = strings.TrimSpace(id)
		}
		req.AppIds = appIds
	}
	errs := []error{}

	if r.Endpoint == "" {
		errs = append(errs, errors.New("endpoint must be specified"))
	} else {
		req.Endpoint = r.Endpoint
	}

	if r.ServiceAccountKey == "" {
		errs = append(errs, errors.New("serviceaccountkey or serviceaccountkey-stdin must be specified"))
	} else {
		req.Password = r.ServiceAccountKey
	}

	return req, errs
}
