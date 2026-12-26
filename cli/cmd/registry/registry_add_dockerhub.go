package registry

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type addDockerhubOptions struct {
	*Commands
	AuthType          string
	Username          string
	Password          string
	PasswordFromStdIn bool
	Token             string
	TokenFromStdIn    bool
	Name              string
	AppIDs            string
}

func (c *Commands) InitRegistryAddDockerHub(parent *cobra.Command) *cobra.Command {
	r := &addDockerhubOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "dockerhub",
		Args:         cobra.NoArgs,
		Short:        "Add a DockerHub registry",
		Long:         `Add a DockerHub registry using a username/password or an account token`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.AuthType, "authtype", "password", "Auth type for the registry")
	cmd.Flags().StringVar(&r.Username, "username", "", "The userame to authenticate to the registry with")
	cmd.Flags().StringVar(&r.Password, "password", "", "The password to authenticate to the registry with")
	cmd.Flags().BoolVar(&r.PasswordFromStdIn, "password-stdin", false, "Take the password from stdin")
	cmd.Flags().StringVar(&r.Token, "token", "", "The token to authenticate to the registry with")
	cmd.Flags().BoolVar(&r.TokenFromStdIn, "token-stdin", false, "Take the token from stdin")
	cmd.Flags().StringVar(&r.Name, "name", "", "Name for the registry")
	cmd.Flags().StringVar(&r.AppIDs, "app-ids", "", "Comma-separated list of app IDs to scope this registry to")

	cmd.RunE = r.registryAddDockerHub

	return cmd
}

func (r *addDockerhubOptions) registryAddDockerHub(cmd *cobra.Command, args []string) error {
	if r.PasswordFromStdIn {
		var err error
		password, err := r.readPasswordFromStdIn("Password")
		if err != nil {
			return errors.Wrap(err, "read password from stdin")
		}
		r.Password = password
	}
	if r.TokenFromStdIn {
		var err error
		password, err := r.readPasswordFromStdIn("Token")
		if err != nil {
			return errors.Wrap(err, "read token from stdin")
		}
		r.Password = password
	}

	addRegistryRequest, errs := r.validateRegistryAddDockerHub()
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

func (r *addDockerhubOptions) validateRegistryAddDockerHub() (kotsclient.AddKOTSRegistryRequest, []error) {
	req := kotsclient.AddKOTSRegistryRequest{
		Provider: "dockerhub",
		Endpoint: "index.docker.io",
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

	supportedAuthTypes := []string{"password", "token"}
	if !contains(supportedAuthTypes, r.AuthType) {
		errs = append(errs, errors.New("authtype must be one of: password, token"))
	} else {
		req.AuthType = r.AuthType
	}

	if r.Username == "" {
		errs = append(errs, errors.New("username is required"))
	} else {
		req.Username = r.Username
	}

	if r.Password == "" {
		if r.AuthType == "password" {
			errs = append(errs, errors.New("password must be specified"))
		} else {
			errs = append(errs, errors.New("token or token-stdin must be specified"))
		}
	} else {
		req.Password = r.Password
	}

	return req, errs
}
