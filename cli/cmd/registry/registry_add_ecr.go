package registry

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type addEcrOptions struct {
	*Commands
	Endpoint                 string
	AccessKeyID              string
	SecretAccessKey          string
	SecretAccessKeyFromStdIn bool
	Name                     string
	AppIDs                   string
}

func (c *Commands) InitRegistryAddECR(parent *cobra.Command) {
	r := &addEcrOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "ecr",
		Args:         cobra.NoArgs,
		Short:        "Add an ECR registry",
		Long:         `Add an ECR registry using an Access Key ID and Secret Access Key`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Endpoint, "endpoint", "", "The ECR endpoint")
	cmd.Flags().StringVar(&r.AccessKeyID, "accesskeyid", "", "The access key id to authenticate to the registry with")
	cmd.Flags().StringVar(&r.SecretAccessKey, "secretaccesskey", "", "The secret access key to authenticate to the registry with")
	cmd.Flags().BoolVar(&r.SecretAccessKeyFromStdIn, "secretaccesskey-stdin", false, "Take the secret access key from stdin")
	cmd.Flags().StringVar(&r.Name, "name", "", "Name for the registry")
	cmd.Flags().StringVar(&r.AppIDs, "app-ids", "", "Comma-separated list of app IDs to scope this registry to")

	cmd.RunE = r.registryAddECR
}

func (r *addEcrOptions) registryAddECR(cmd *cobra.Command, args []string) error {
	if r.SecretAccessKeyFromStdIn {
		var err error
		secretAccessKey, err := r.readPasswordFromStdIn("Secret Access Key")
		if err != nil {
			return errors.Wrap(err, "read secret access key from stdin")
		}
		r.SecretAccessKey = secretAccessKey
	}

	addRegistryRequest, errs := r.validateRegistryAddECR()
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

func (r *addEcrOptions) validateRegistryAddECR() (kotsclient.AddKOTSRegistryRequest, []error) {
	req := kotsclient.AddKOTSRegistryRequest{
		Provider: "ecr",
		AuthType: "accesskey",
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

	if r.AccessKeyID == "" {
		errs = append(errs, errors.New("accesskeyid must be specified"))
	} else {
		req.Username = r.AccessKeyID
	}

	if r.SecretAccessKey == "" {
		errs = append(errs, errors.New("secretaccesskey or secretaccesskey-stdin must be specified"))
	} else {
		req.Password = r.SecretAccessKey
	}

	return req, errs
}
