package imagepolicy

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func (r *Commands) ResolveImageAccessPolicyApp(cmd *cobra.Command, selector string) error {
	if selector == "" {
		return fmt.Errorf("specify a Replicated app with --app")
	}
	app, err := r.API.GetApp(cmd.Context(), selector, true)
	if err != nil {
		return fmt.Errorf("get app: %w", err)
	}
	if !app.IsKotsApp || app.ID == "" {
		return fmt.Errorf("image access policies require a KOTS app")
	}
	r.AppID, r.AppSlug = app.ID, app.Slug
	return nil
}

func (r *Commands) InitAppImageAccessPolicyCommand(parent *cobra.Command) *cobra.Command {
	group := &cobra.Command{Use: "image-access-policy", Short: "Manage application image access policies"}
	parent.AddCommand(group)
	group.AddCommand(&cobra.Command{
		Use: "get", Short: "Read the configured image access policy",
		Args: cobra.NoArgs, SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return r.getAppImageAccessPolicy(cmd)
		},
	})
	var filename string
	set := &cobra.Command{
		Use: "set", Short: "Replace the image access policy from a JSON file or stdin",
		SilenceUsage: true,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 && !cmd.Flags().Changed("file") {
				return fmt.Errorf("pass the policy path with --file %q instead of a positional argument", args[0])
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return r.setAppImageAccessPolicy(cmd, filename)
		},
	}
	set.Flags().StringVarP(&filename, "file", "f", "", "Path to a JSON policy file, or - to read from stdin")
	_ = set.MarkFlagRequired("file")
	group.AddCommand(set)
	return group
}

func (r *Commands) InitCustomerImageAccessPolicyCommand(parent *cobra.Command) *cobra.Command {
	group := &cobra.Command{Use: "image-access-policy", Short: "Manage customer image access policies"}
	parent.AddCommand(group)
	group.AddCommand(&cobra.Command{
		Use: "get CUSTOMER", Short: "Read the configured image access policy",
		Args: cobra.ExactArgs(1), SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.getCustomerImageAccessPolicy(cmd, args[0])
		},
	})
	var filename string
	set := &cobra.Command{
		Use: "set CUSTOMER", Short: "Replace the image access policy from a JSON file or stdin",
		SilenceUsage: true,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 2 && !cmd.Flags().Changed("file") {
				return fmt.Errorf("pass the policy path with --file %q instead of a positional argument", args[1])
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.setCustomerImageAccessPolicy(cmd, args[0], filename)
		},
	}
	set.Flags().StringVarP(&filename, "file", "f", "", "Path to a JSON policy file, or - to read from stdin")
	_ = set.MarkFlagRequired("file")
	group.AddCommand(set)
	group.AddCommand(&cobra.Command{
		Use: "clear CUSTOMER", Short: "Remove the override and inherit the application default",
		Args: cobra.ExactArgs(1), SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.clearCustomerImageAccessPolicy(cmd, args[0])
		},
	})
	return group
}

func (r *Commands) getAppImageAccessPolicy(cmd *cobra.Command) error {
	if !r.HasApp() {
		return fmt.Errorf("specify a Replicated app with --app")
	}
	path := "/v3/app/" + url.PathEscape(r.AppID) + "/image_access_policy"
	if r.API == nil {
		return fmt.Errorf("API client is not configured")
	}
	response, err := r.API.DoJSONWithoutUnmarshal(cmd.Context(), http.MethodGet, path, "")
	if err != nil {
		return err
	}
	var detail struct {
		Policy string `json:"policy"`
	}
	if err := json.Unmarshal(response, &detail); err != nil {
		return fmt.Errorf("decode app image access policy response: %w", err)
	}
	if strings.TrimSpace(detail.Policy) == "" {
		return fmt.Errorf("app image access policy response is missing a non-empty policy field")
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), detail.Policy)
	return err
}

func (r *Commands) getCustomerImageAccessPolicy(cmd *cobra.Command, selector string) error {
	if !r.HasApp() {
		return fmt.Errorf("specify a Replicated app with --app")
	}
	resolved, err := r.ResolveCustomer(cmd.Context(), r.API, selector, false)
	if err != nil {
		return err
	}
	customerID := url.PathEscape(resolved.ID)
	path := "/v3/app/" + url.PathEscape(r.AppID) + "/customer/" + customerID
	if r.API == nil {
		return fmt.Errorf("API client is not configured")
	}
	response, err := r.API.DoJSONWithoutUnmarshal(cmd.Context(), http.MethodGet, path, "")
	if err != nil {
		return err
	}
	var detail struct {
		Customer struct {
			ImageAccessPolicy string `json:"imageAccessPolicy"`
		} `json:"customer"`
	}
	if err := json.Unmarshal(response, &detail); err != nil {
		return fmt.Errorf("decode customer image access policy response: %w", err)
	}
	policy := detail.Customer.ImageAccessPolicy
	if policy == "" {
		policy = "null"
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), policy)
	return err
}

func (r *Commands) setAppImageAccessPolicy(cmd *cobra.Command, filename string) error {
	if !r.HasApp() {
		return fmt.Errorf("specify a Replicated app with --app")
	}
	path := "/v3/app/" + url.PathEscape(r.AppID) + "/image_access_policy"
	var data []byte
	var err error
	if filename == "-" {
		data, err = io.ReadAll(cmd.InOrStdin())
	} else {
		data, err = os.ReadFile(filename)
	}
	if err != nil {
		return fmt.Errorf("read image access policy: %w", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return fmt.Errorf("image access policy must be a JSON object")
	}
	body, err := json.Marshal(map[string]string{"policy": string(data)})
	if err != nil {
		return err
	}
	return cmdutil.DoAPIRequest(cmd.Context(), r.API, r.Stdout, http.MethodPut, path, string(body))
}

func (r *Commands) setCustomerImageAccessPolicy(cmd *cobra.Command, selector, filename string) error {
	if !r.HasApp() {
		return fmt.Errorf("specify a Replicated app with --app")
	}
	resolved, err := r.ResolveCustomer(cmd.Context(), r.API, selector, false)
	if err != nil {
		return err
	}
	customerID := url.PathEscape(resolved.ID)
	path := "/v3/app/" + url.PathEscape(r.AppID) + "/customer/" + customerID
	var data []byte
	if filename == "-" {
		data, err = io.ReadAll(cmd.InOrStdin())
	} else {
		data, err = os.ReadFile(filename)
	}
	if err != nil {
		return fmt.Errorf("read image access policy: %w", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return fmt.Errorf("image access policy must be a JSON object")
	}
	body, err := json.Marshal(map[string]string{"image_access_policy": string(data)})
	if err != nil {
		return err
	}
	if r.API == nil {
		return fmt.Errorf("API client is not configured")
	}
	if _, err := r.API.DoJSONWithoutUnmarshal(cmd.Context(), http.MethodGet, path, ""); err != nil {
		return fmt.Errorf("verify customer app: %w", err)
	}
	return cmdutil.DoAPIRequest(cmd.Context(), r.API, r.Stdout, http.MethodPatch, "/v3/customer/"+customerID, string(body))
}

func (r *Commands) clearCustomerImageAccessPolicy(cmd *cobra.Command, selector string) error {
	if !r.HasApp() {
		return fmt.Errorf("specify a Replicated app with --app")
	}
	resolved, err := r.ResolveCustomer(cmd.Context(), r.API, selector, false)
	if err != nil {
		return err
	}
	customerID := url.PathEscape(resolved.ID)
	path := "/v3/app/" + url.PathEscape(r.AppID) + "/customer/" + customerID
	if r.API == nil {
		return fmt.Errorf("API client is not configured")
	}
	if _, err := r.API.DoJSONWithoutUnmarshal(cmd.Context(), http.MethodGet, path, ""); err != nil {
		return fmt.Errorf("verify customer app: %w", err)
	}
	return cmdutil.DoAPIRequest(cmd.Context(), r.API, r.Stdout, http.MethodPatch, "/v3/customer/"+customerID, `{"image_access_policy":null}`)
}
