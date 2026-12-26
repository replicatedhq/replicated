package registry

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

// Google Artifact Registry
type addGarOptions struct {
	*Commands
	AuthType                   string
	Endpoint                   string
	ServiceAccountKey          string
	ServiceAccountKeyFromStdIn bool
	Token                      string
	TokenFromStdIn             bool
	Name                       string
	AppIDs                     string
}

func (c *Commands) InitRegistryAddGAR(parent *cobra.Command) {
	r := &addGarOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "gar",
		Args:         cobra.NoArgs,
		Short:        "Add a Google Artifact Registry",
		Long:         `Add a Google Artifact Registry using a service account key`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Endpoint, "endpoint", "", "The GAR endpoint")
	cmd.Flags().StringVar(&r.AuthType, "authtype", "serviceaccount", "Auth type for the registry")
	cmd.Flags().StringVar(&r.ServiceAccountKey, "serviceaccountkey", "", "The service account key to authenticate to the registry with")
	cmd.Flags().BoolVar(&r.ServiceAccountKeyFromStdIn, "serviceaccountkey-stdin", false, "Take the service account key from stdin")
	cmd.Flags().StringVar(&r.Token, "token", "", "The token to use to auth to the registry with")
	cmd.Flags().BoolVar(&r.TokenFromStdIn, "token-stdin", false, "Take the token from stdin")
	cmd.Flags().StringVar(&r.Name, "name", "", "Name for the registry")
	cmd.Flags().StringVar(&r.AppIDs, "app-ids", "", "Comma-separated list of app IDs to scope this registry to")

	cmd.RunE = r.registryAddGAR
}

func (r *addGarOptions) registryAddGAR(cmd *cobra.Command, args []string) error {

	if r.ServiceAccountKeyFromStdIn {
		var err error
		serviceAccountKey, err := r.readPasswordFromStdIn("Service Account Key")
		if err != nil {
			return errors.Wrap(err, "read secret service account key from stdin")
		}
		r.ServiceAccountKey = serviceAccountKey
	}

	if r.TokenFromStdIn {
		var err error
		token, err := r.readPasswordFromStdIn("Token")
		if err != nil {
			return errors.Wrap(err, "read token from stdin")
		}
		r.Token = token
	}

	addRegistryRequest, errs := r.validateRegistryAddGAR()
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

func (r *addGarOptions) validateRegistryAddGAR() (kotsclient.AddKOTSRegistryRequest, []error) {
	req := kotsclient.AddKOTSRegistryRequest{
		Provider: "gar",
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

	supportedAuthTypes := []string{"serviceaccount", "token"}
	if !contains(supportedAuthTypes, r.AuthType) {
		errs = append(errs, errors.New("authtype must be one of: serviceaccount, token"))
	} else {
		req.AuthType = r.AuthType
	}

	if req.AuthType == "serviceaccount" {
		if r.ServiceAccountKey == "" {
			errs = append(errs, errors.New("serviceaccountkey or serviceaccountkey-stdin must be specified"))
		} else {
			req.Username = "_json_key"
			req.Password = r.ServiceAccountKey
		}

	} else if req.AuthType == "token" {

		if r.Token == "" {
			errs = append(errs, errors.New("token is required"))
		} else {
			req.Username = "oauth2accesstoken"
			req.Password = r.Token
		}
	}

	return req, errs
}
