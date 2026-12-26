package registry

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type addQuayOptions struct {
	*Commands
	Username          string
	Password          string
	PasswordFromStdIn bool
	Name              string
	AppIDs            string
}

func (c *Commands) InitRegistryAddQuay(parent *cobra.Command) *cobra.Command {
	r := &addQuayOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "quay",
		Args:         cobra.NoArgs,
		Short:        "Add a quay.io registry",
		Long:         `Add a quay.io registry using a username/password (or a robot account)`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Username, "username", "", "The userame to authenticate to the registry with")
	cmd.Flags().StringVar(&r.Password, "password", "", "The password to authenticate to the registry with")
	cmd.Flags().BoolVar(&r.PasswordFromStdIn, "password-stdin", false, "Take the password from stdin")
	cmd.Flags().StringVar(&r.Name, "name", "", "Name for the registry")
	cmd.Flags().StringVar(&r.AppIDs, "app-ids", "", "Comma-separated list of app IDs to scope this registry to")

	cmd.RunE = r.registryAddQuay

	return cmd
}

func (r *addQuayOptions) registryAddQuay(cmd *cobra.Command, args []string) error {
	if r.PasswordFromStdIn {
		var err error
		password, err := r.readPasswordFromStdIn("Password")
		if err != nil {
			return errors.Wrap(err, "read password from stdin")
		}
		r.Password = password
	}

	addRegistryRequest, errs := r.validateRegistryAddQuay()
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

func (r *addQuayOptions) validateRegistryAddQuay() (kotsclient.AddKOTSRegistryRequest, []error) {
	req := kotsclient.AddKOTSRegistryRequest{
		Provider: "quay",
		Endpoint: "quay.io",
		AuthType: "password",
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

	if r.Password == "" {
		errs = append(errs, errors.New("password must be specified"))
	} else {
		req.Password = r.Password
	}

	return req, errs
}
