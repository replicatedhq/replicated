package registry

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type addGhcrOptions struct {
	*Commands
	Username       string
	Token          string
	TokenFromStdIn bool
	Name           string
	AppIDs         string
}

func (c *Commands) InitRegistryAddGHCR(parent *cobra.Command) {
	r := &addGhcrOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "ghcr",
		Args:         cobra.NoArgs,
		Short:        "Add a GitHub Container Registry",
		Long:         `Add a GitHub Container Registry using a username and personal access token (PAT)`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Username, "username", "", "The userame to authenticate to the registry with")
	cmd.Flags().StringVar(&r.Token, "token", "", "The token to use to auth to the registry with")
	cmd.Flags().BoolVar(&r.TokenFromStdIn, "token-stdin", false, "Take the token from stdin")
	cmd.Flags().StringVar(&r.Name, "name", "", "Name for the registry")
	cmd.Flags().StringVar(&r.AppIDs, "app-ids", "", "Comma-separated list of app IDs to scope this registry to")

	cmd.RunE = r.registryAddGHCR
}

func (r *addGhcrOptions) registryAddGHCR(cmd *cobra.Command, args []string) error {
	if r.TokenFromStdIn {
		var err error
		token, err := r.readPasswordFromStdIn("Token")
		if err != nil {
			return errors.Wrap(err, "read token from stdin")
		}
		r.Token = token
	}

	addRegistryRequest, errs := r.validateRegistryAddGHCR()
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

func (r *addGhcrOptions) validateRegistryAddGHCR() (kotsclient.AddKOTSRegistryRequest, []error) {
	req := kotsclient.AddKOTSRegistryRequest{
		Provider: "ghcr",
		AuthType: "token",
		Endpoint: "ghcr.io",
	}

	// Handle name/slug
	if r.Name != "" {
		req.Slug = r.Name
	} else {
		req.Slug = req.Endpoint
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

	if r.Username == "" {
		errs = append(errs, errors.New("username is required"))
	} else {
		req.Username = r.Username
	}

	if r.Token == "" {
		errs = append(errs, errors.New("token is required"))
	} else {
		req.Password = r.Token
	}

	return req, errs
}
