package cluster

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"helm.sh/helm/v3/pkg/cli/values"
)

type prepareOptions struct {
	*Commands
	ID                     string
	Name                   string
	KubernetesDistribution string
	KubernetesVersion      string
	NodeCount              int
	DiskGiB                int64
	TTL                    string
	InstanceType           string
	WaitDuration           time.Duration
	Entitlements           []string
	YAML                   string
	YAMLFile               string
	YAMLDir                string
	Chart                  string
	ValueOpts              values.Options
	Namespace              string
	KotsConfigValuesFile   string
	KotsSharedPassword     string
	AppReadyTimeout        time.Duration
}

func (c *Commands) InitClusterPrepare(parent *cobra.Command) *cobra.Command {
	r := &prepareOptions{Commands: c}
	cmd := &cobra.Command{
		Use: "prepare",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("cluster prepare provisions a new cluster. Use --name to name it. Unexpected arguments %q", args)
			}
			return nil
		},
		Short: "Provision a new cluster for testing using flags only.",
		Long: `The 'cluster prepare' command provisions a Kubernetes cluster and installs an application using a Helm chart or KOTS YAML configuration.

Use --name to name the new cluster. This command does not accept an existing cluster ID or name as a positional argument.

This command is designed to be used in CI environments to prepare a cluster for testing by deploying a Helm chart or KOTS application with entitlements and custom values. You can specify the cluster configuration, such as the Kubernetes distribution, version, node count, and instance type, and then install your application automatically.

Alternatively, if you prefer deploying KOTS applications, you can specify YAML manifests for the release and use the '--shared-password' flag for the KOTS admin console.

You can also pass entitlement values to configure the cluster's customer entitlements.

Note:
- The '--chart' flag cannot be used with '--yaml', '--file', or '--dir'.
- If deploying a Helm chart, use the '--set' flags to pass chart values. When deploying a KOTS application, the '--shared-password' flag is required.`,
		Example: `replicated cluster prepare --distribution eks --version 1.27 --instance-type c6.xlarge --node-count 3 --chart ./your-chart.tgz --values ./values.yaml --set chart-key=value --set chart-key2=value2`,
		RunE:    r.prepareCluster,
	}

	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		return validateClusterPrepareFlags(*r)
	}

	parent.AddCommand(cmd)
	cmdutil.InputAliases(cmd)

	cmd.Flags().StringVar(&r.Name, "name", "", "Cluster name")
	cmd.Flags().StringVar(&r.KubernetesDistribution, "distribution", "", "Kubernetes distribution of the cluster to provision")
	cmd.Flags().StringVar(&r.KubernetesVersion, "version", "", "Kubernetes version to provision (format is distribution dependent)")
	cmd.Flags().IntVar(&r.NodeCount, "node-count", int(1), "Node count.")
	cmd.Flags().Int64Var(&r.DiskGiB, "disk", int64(50), "Disk Size (GiB) to request per node.")
	cmd.Flags().StringVar(&r.TTL, "ttl", "", "Cluster TTL (duration, max 48h)")
	cmd.Flags().StringVar(&r.InstanceType, "instance-type", "", "the type of instance to use clusters (e.g. x5.xlarge)")
	cmd.Flags().DurationVar(&r.WaitDuration, "wait", time.Minute*5, "Wait duration for cluster to be ready.")

	// todo maybe remove
	cmd.Flags().StringVar(&r.ID, "cluster-id", "", "The ID of an existing cluster to use instead of creating a new one.")

	cmd.Flags().StringSliceVar(&r.Entitlements, "entitlements", []string{}, "The entitlements to set on the customer. Can be specified multiple times.")

	// for premium plans (kots etc)
	cmd.Flags().StringVar(&r.YAML, "yaml", "", "The YAML config for this release. Use '-' to read from stdin. Cannot be used with the --file flag.")
	cmd.Flags().StringVarP(&r.YAMLFile, "file", "f", "", "Input file or - for stdin")
	cmd.Flags().StringVar(&r.YAMLDir, "dir", "", "The directory containing multiple yamls for a KOTS release. Cannot be used with the --yaml flag.")
	cmd.Flags().StringVar(&r.KotsConfigValuesFile, "config-values-file", "", "Path to a manifest containing config values (must be apiVersion: kots.io/v1beta1, kind: ConfigValues).")
	cmd.Flags().StringVar(&r.KotsSharedPassword, "shared-password", "", "Shared password for the KOTS admin console.")

	// for builders plan (chart only)
	cmd.Flags().StringVar(&r.Chart, "chart", "", "Path to the helm chart package to deploy")
	addValueOptionsFlags(cmd.Flags(), &r.ValueOpts)

	cmd.Flags().StringVar(&r.Namespace, "namespace", "default", "The namespace into which to deploy the KOTS application or Helm chart.")
	cmd.Flags().DurationVar(&r.AppReadyTimeout, "app-ready-timeout", time.Minute*5, "Timeout to wait for the application to be ready. Must be in Go duration format (e.g., 10s, 2m).")

	_ = cmd.MarkFlagRequired("distribution")

	// TODO add json output
	return cmd
}

// https://github.com/helm/helm/blob/37cc2fa5cefb7f5bb97905b09a2a19b8c05c989f/cmd/helm/flags.go#L45
func addValueOptionsFlags(f *pflag.FlagSet, v *values.Options) {
	f.StringSliceVar(&v.ValueFiles, "values", []string{}, "Specify values in a YAML file or a URL (can specify multiple).")
	f.StringArrayVar(&v.Values, "set", []string{}, "Set values on the command line (can specify multiple or separate values with commas: key1=val1,key2=val2).")
	f.StringArrayVar(&v.StringValues, "set-string", []string{}, "Set STRING values on the command line (can specify multiple or separate values with commas: key1=val1,key2=val2).")
	f.StringArrayVar(&v.FileValues, "set-file", []string{}, "Set values from respective files specified via the command line (can specify multiple or separate values with commas: key1=path1,key2=path2).")
	f.StringArrayVar(&v.JSONValues, "set-json", []string{}, "Set JSON values on the command line (can specify multiple or separate values with commas: key1=jsonval1,key2=jsonval2).")
	f.StringArrayVar(&v.LiteralValues, "set-literal", []string{}, "Set a literal STRING value on the command line.")
}

func validateClusterPrepareFlags(args prepareOptions) error {
	if args.Chart == "" && args.YAML == "" && args.YAMLFile == "" && args.YAMLDir == "" {
		return errors.New("The --chart, --yaml, --file, or --dir flag is required")
	}

	if args.Chart != "" && (args.YAML != "" || args.YAMLFile != "" || args.YAMLDir != "") {
		return errors.New("The --chart flag cannot be used with the --yaml, --file, or --dir flag")
	}

	if args.YAML != "" && (args.YAMLFile != "" || args.YAMLDir != "") {
		return errors.New("The --yaml flag cannot be used with the --file or --dir flag")
	}

	if args.YAMLFile != "" && args.YAMLDir != "" {
		return errors.New("The --file flag cannot be used with the --dir flag")
	}

	if args.Chart != "" {
		if args.KotsSharedPassword != "" {
			return errors.New("The --shared-password flag cannot be used when deploying a Helm chart")
		}

		if args.KotsConfigValuesFile != "" {
			return errors.New("The --config-values-file flag cannot be used when deploying a Helm chart")
		}
	} else {
		if args.KotsSharedPassword == "" {
			return errors.New("The --shared-password flag is required when deploying a KOTS app")
		}

		if len(args.ValueOpts.FileValues) > 0 || len(args.ValueOpts.JSONValues) > 0 || len(args.ValueOpts.LiteralValues) > 0 ||
			len(args.ValueOpts.StringValues) > 0 || len(args.ValueOpts.Values) > 0 || len(args.ValueOpts.ValueFiles) > 0 {
			return errors.New("The --set, --set-file, --set-json, --set-literal, --set-string, and --values flags cannot be used when deploying a KOTS app")
		}
	}

	return nil
}

func (r *prepareOptions) prepareCluster(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	log := r.Progress()

	release, err := prepareRelease(cmd.Context(), r, log)
	if err != nil {
		return errors.Wrap(err, "prepare release")
	}

	ctx := cmd.Context()
	wg := sync.WaitGroup{}
	clusterName := ""
	clusterID := ""

	if r.ID == "" {
		if r.Name == "" {
			r.Name = generateClusterName()
		}

		clusterOpts := api.CreateClusterOpts{
			Name:                   r.Name,
			KubernetesDistribution: r.KubernetesDistribution,
			KubernetesVersion:      r.KubernetesVersion,
			NodeCount:              r.NodeCount,
			DiskGiB:                r.DiskGiB,
			TTL:                    r.TTL,
			InstanceType:           r.InstanceType,
		}
		clusterName = r.Name

		cl, err := r.createAndWaitForCluster(cmd.Context(), clusterOpts, 0)
		if err != nil {
			return errors.Wrap(err, "create cluster")
		}
		clusterID = cl.ID

		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			if _, err := waitForCluster(cmd.Context(), r.API, cl.ID, r.WaitDuration); err != nil {
				fmt.Fprintf(r.Stdout, "Failed to wait for cluster %s to be ready: %v\n", cl.ID, err)
			}

			log.ActionWithoutSpinner("Cluster %s (%s) created.\n", cl.Name, cl.ID)
		}(&wg)
	} else {
		// need to get the cluster info to get the name to pass to the customer
		cluster, err := r.API.GetCluster(cmd.Context(), r.ID)
		if err != nil {
			return errors.Wrap(err, "get cluster")
		}
		clusterName = cluster.Name
		clusterID = cluster.ID
	}

	if clusterID == "" {
		return errors.New("failed to find cluster")
	}

	log.ActionWithSpinner("Waiting for release to be ready")
	appRelease, err := getReadyAppRelease(cmd.Context(), r, log, *release)
	if err != nil || appRelease == nil {
		log.FinishSpinnerWithError()
		if err == nil {
			return errors.New("release not ready")
		}
		return errors.Wrap(err, "release not ready")
	}
	log.FinishSpinner()

	var entitlements []api.EntitlementValue
	for _, set := range r.Entitlements {
		setParts := strings.SplitN(set, "=", 2)
		if len(setParts) != 2 {
			return errors.Errorf("invalid entitlement %q", set)
		}
		entitlements = append(entitlements, api.EntitlementValue{
			Name:  setParts[0],
			Value: setParts[1],
		})
	}

	// create a test customer with the correct entitlement values
	email := fmt.Sprintf("%s@replicated.com", clusterName)
	customerOpts := api.CreateCustomerOpts{
		Name:                 clusterName,
		Channels:             []api.CustomerChannel{},
		AppID:                r.AppID,
		LicenseType:          "test",
		Email:                email,
		EntitlementValues:    entitlements,
		IsKotsInstallEnabled: true,
	}

	if appRelease.IsHelmOnly {
		customerOpts.IsKotsInstallEnabled = false
	}
	log.ActionWithSpinner("Creating Customer")
	customer, err := r.API.CreateCustomer(cmd.Context(), customerOpts)
	if err != nil {
		log.FinishSpinnerWithError()
		return errors.Wrap(err, "failed to create customer")
	}
	log.FinishSpinner()

	log.ChildActionWithoutSpinner("Customer %s (%s) created.\n", customer.Name, customer.ID)

	// wait for the wait group
	wg.Wait()

	kubeConfig, err := r.API.GetClusterKubeconfig(cmd.Context(), clusterID)
	if err != nil {
		return errors.Wrap(err, "failed to get cluster kubeconfig")
	}

	if appRelease.IsHelmOnly {
		if err := installBuilderApp(ctx, r, log, kubeConfig, customer, appRelease); err != nil {
			return errors.Wrap(err, "failed to install builder app")
		}
	} else {
		if err := installKotsApp(ctx, r, log, kubeConfig, customer, appRelease); err != nil {
			return errors.Wrap(err, "failed to install kots")
		}
	}

	return nil
}
