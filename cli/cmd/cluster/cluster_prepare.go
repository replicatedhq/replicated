package cluster

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	golog "log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	dockerregistrytypes "github.com/moby/moby/api/types/registry"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
	releaseTypes "github.com/replicatedhq/replicated/pkg/kots/release/types"
	"github.com/replicatedhq/replicated/pkg/kotsutil"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/types"
	troubleshootanalyze "github.com/replicatedhq/troubleshoot/pkg/analyze"
	troubleshootv1beta2 "github.com/replicatedhq/troubleshoot/pkg/apis/troubleshoot/v1beta2"
	troubleshootcollect "github.com/replicatedhq/troubleshoot/pkg/collect"
	troubleshootloader "github.com/replicatedhq/troubleshoot/pkg/loader"
	"github.com/replicatedhq/troubleshoot/pkg/preflight"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/cli/values"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/registry"
	"helm.sh/helm/v3/pkg/release"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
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

func prepareRelease(ctx context.Context, r *prepareOptions, log *logger.Logger) (*types.ReleaseInfo, error) {
	// create the release first because we want to fail early if there are linting issues
	// or if it's a builder plan team submitting a kots app or the other way around
	if r.YAML == "-" {
		bytes, err := io.ReadAll(r.Stdin)
		if err != nil {
			return nil, errors.Wrap(err, "read stdin")
		}
		r.YAML = string(bytes)
	}

	if r.YAMLFile != "" {
		bytes, err := r.ReadInput(r.YAMLFile)
		if err != nil {
			return nil, errors.Wrap(err, "read release yaml file")
		}
		r.YAML = string(bytes)
	}

	if r.YAMLDir != "" {
		fmt.Fprintln(r.Writer)
		log.ActionWithSpinner("Reading manifests from %s", r.YAMLDir)
		var err error
		r.YAML, err = cmdutil.MakeReleaseFromDir(r.YAMLDir)
		if err != nil {
			log.FinishSpinnerWithError()
			return nil, errors.Wrap(err, "make release from dir")
		}
		log.FinishSpinner()
	}

	if r.Chart != "" {
		fmt.Fprintln(r.Writer)
		log.ActionWithSpinner("Reading chart from %s", r.Chart)
		var err error
		r.YAML, err = cmdutil.MakeReleaseFromChart(r.Chart)
		if err != nil {
			log.FinishSpinnerWithError()
			return nil, errors.Wrap(err, "make release from chart")
		}
		log.FinishSpinner()
	}

	log.ActionWithSpinner("Creating Release")
	release, err := r.API.CreateRelease(ctx, r.AppID, r.YAML)
	if err != nil {
		log.FinishSpinnerWithError()
		return nil, errors.Wrap(err, "create release")
	}
	log.FinishSpinner()

	log.ChildActionWithoutSpinner("SEQUENCE: %d", release.Sequence)

	return release, nil
}

func getReadyAppRelease(ctx context.Context, r *prepareOptions, log *logger.Logger, release types.ReleaseInfo) (*types.AppRelease, error) {
	timeout := time.Duration(10 * time.Second)
	if len(release.Charts) > 0 {
		timeout = time.Duration(10*len(release.Charts)) * time.Second
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			return nil, errors.Errorf("timed out waiting for release to be ready after %s", timeout)
		default:
			appRelease, err := r.API.GetRelease(ctx, r.AppID, release.Sequence)
			if err != nil {
				return nil, errors.Wrap(err, "failed to get release")
			}

			ready, err := areReleaseChartsPushed(appRelease.Charts)
			if err != nil {
				return nil, errors.Wrap(err, "failed to check release charts")
			}

			if ready {
				return appRelease, nil
			}

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
			}
		}
	}
}

func areReleaseChartsPushed(charts []types.Chart) (bool, error) {
	pushedChartsCount := 0
	chartsCount := 0 // only include charts that will be pushed
	for _, chart := range charts {
		switch chart.Status {
		case types.ChartStatusPushed:
			pushedChartsCount++
			chartsCount++
		case types.ChartStatusUnknown, types.ChartStatusPushing:
			chartsCount++
		case types.ChartStatusError:
			return false, errors.Errorf("chart %q failed to push: %s", chart.Name, chart.Error)
		}
	}

	return pushedChartsCount == chartsCount, nil
}

func runPreflights(ctx context.Context, r *prepareOptions, log *logger.Logger, kubeConfig *rest.Config, release *release.Release) error {
	tsKinds, err := troubleshootloader.LoadSpecs(ctx, troubleshootloader.LoadOptions{
		RawSpec: string(release.Manifest),
	})
	if err != nil {
		return errors.Wrapf(err, "failed to load specs from helm chart release %s", release.Name)
	}

	var preflightSpec = new(troubleshootv1beta2.Preflight)
	for _, kind := range tsKinds.PreflightsV1Beta2 {
		preflightSpec = preflight.ConcatPreflightSpec(preflightSpec, &kind)
	}

	if preflightSpec == nil || len(preflightSpec.Spec.Analyzers) == 0 {
		return nil
	}

	progressChan := make(chan interface{}, 0)
	defer close(progressChan)

	go func() {
		for {
			msg, ok := <-progressChan
			if !ok {
				return
			}

			if err, ok := msg.(error); ok {
				fmt.Fprintf(r.Writer, "Error running preflights: %v\n", err)
			}
		}
	}()

	preflightSpec.Spec.Collectors = troubleshootcollect.DedupCollectors(preflightSpec.Spec.Collectors)
	preflightSpec.Spec.Analyzers = troubleshootanalyze.DedupAnalyzers(preflightSpec.Spec.Analyzers)

	collectOpts := preflight.CollectOpts{
		Namespace:              "",
		IgnorePermissionErrors: true,
		ProgressChan:           progressChan,
		KubernetesRestConfig:   kubeConfig,
	}

	collectResults, err := preflight.Collect(collectOpts, preflightSpec)
	if err != nil {
		if !errors.Is(err, troubleshootcollect.ErrInsufficientPermissionsToRun) {
			return errors.Wrap(err, "failed to collect preflight data")
		}

		clusterCollectResult, ok := collectResults.(preflight.ClusterCollectResult)
		if !ok {
			return errors.Errorf("unexpected preflight collector result type: %T", collectResults)
		}

		if errors.Is(err, troubleshootcollect.ErrInsufficientPermissionsToRun) {
			log.Info("skipping analyze due to RBAC errors")
			for _, collector := range clusterCollectResult.Collectors {
				for _, e := range collector.GetRBACErrors() {
					log.Info("rbac error: %v", e.Error())
				}
			}
			return errors.Errorf("insufficient permissions to run all collectors")
		}
	}

	analyzeResults := collectResults.Analyze()

	failedStrictPreflights := []string{}
	for _, analyzeResult := range analyzeResults {
		if analyzeResult.IsFail && analyzeResult.Strict {
			failedStrictPreflights = append(failedStrictPreflights, analyzeResult.Title)
		}
	}
	if len(failedStrictPreflights) > 0 {
		return errors.Errorf("Strict preflights failed: %s", strings.Join(failedStrictPreflights, ", "))
	}

	return nil
}

func installBuilderApp(ctx context.Context, r *prepareOptions, log *logger.Logger, kubeConfig []byte, customer *types.Customer, release *types.AppRelease) error {
	kubeconfigFile, err := os.CreateTemp("", "kubeconfig")
	if err != nil {
		return errors.Wrap(err, "failed to create kubeConfigFile file")
	}
	defer func() {
		kubeconfigFile.Close()
		os.Remove(kubeconfigFile.Name())
	}()
	if _, err := kubeconfigFile.Write(kubeConfig); err != nil {
		return errors.Wrap(err, "write kubeConfig file")
	}
	if err := kubeconfigFile.Chmod(0644); err != nil {
		return errors.Wrap(err, "chmod kubeConfig file")
	}

	kubeconfigFlag := flag.String("kubeconfig", kubeconfigFile.Name(), "kubeconfig file")
	restKubeConfig, err := clientcmd.BuildConfigFromFlags("", *kubeconfigFlag)
	if err != nil {
		return errors.Wrap(err, "build config from flags")
	}

	authConfig := dockerregistrytypes.AuthConfig{
		Username: customer.Email,
		Password: customer.InstallationID,
		Auth:     base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", customer.Email, customer.InstallationID))),
	}
	encodedAuthConfigJSON, err := json.Marshal(authConfig)
	if err != nil {
		return errors.Wrap(err, "failed to marshal auth config")
	}

	registryHostname := `registry.replicated.com`
	if r.RegistryOrigin != "" {
		registryHostname = r.RegistryOrigin
	}

	configJSON := fmt.Sprintf(`{"auths":{"%s":%s}}`, registryHostname, encodedAuthConfigJSON)
	credentialsFile, err := os.CreateTemp("", "credentials")
	if err != nil {
		return errors.Wrap(err, "failed to create credentials file")
	}
	defer func() {
		credentialsFile.Close()
		os.Remove(credentialsFile.Name())
	}()
	if _, err := credentialsFile.Write([]byte(configJSON)); err != nil {
		return errors.Wrap(err, "failed to write credentials file")
	}

	for _, chart := range release.Charts {
		if chart.Status != types.ChartStatusPushed {
			continue
		}

		dryRunRelease, err := installHelmChart(r, r.AppSlug, chart.Name, chart.Version, release.Sequence, registryHostname, kubeconfigFile.Name(), credentialsFile.Name(), true)
		if err != nil {
			return errors.Wrap(err, "dry run release")
		}

		log.ActionWithSpinner("Running preflights")
		if err = runPreflights(ctx, r, log, restKubeConfig, dryRunRelease); err != nil {
			log.FinishSpinnerWithError()
			return errors.Wrap(err, "run preflights")
		}
		log.FinishSpinner()

		release, err := installHelmChart(r, r.AppSlug, chart.Name, chart.Version, release.Sequence, registryHostname, kubeconfigFile.Name(), credentialsFile.Name(), false)
		if err != nil {
			return errors.Wrap(err, "install release")
		}

		fmt.Fprintf(r.Writer, "%s\n", release.Info.Notes)
	}

	return nil
}

func installHelmChart(r *prepareOptions, appSlug string, chartName string, chartVersion string, releaseSequence int64, registryHostname string, kubeconfigFile string, credentialsFile string, dryRun bool) (*release.Release, error) {
	settings := cli.New()
	settings.KubeConfig = kubeconfigFile

	values, err := r.ValueOpts.MergeValues(getter.All(settings))
	if err != nil {
		return nil, errors.Wrap(err, "failed to merge values")
	}

	registryClient, err := registry.NewClient(
		registry.ClientOptDebug(settings.Debug),
		registry.ClientOptWriter(io.Discard),
		registry.ClientOptCredentialsFile(credentialsFile),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create registry client")
	}

	actionConfig := new(action.Configuration)
	if err := actionConfig.Init(settings.RESTClientGetter(), settings.Namespace(), "secret", golog.Printf); err != nil {
		return nil, errors.Wrap(err, "init action config")
	}
	actionConfig.RegistryClient = registryClient

	client := action.NewInstall(actionConfig)
	client.ReleaseName = fmt.Sprintf("%s-%d", appSlug, releaseSequence)
	client.Namespace = r.Namespace
	client.Timeout = r.AppReadyTimeout
	client.Wait = true
	client.CreateNamespace = true

	if dryRun {
		client.DryRun = true
		client.ClientOnly = true
	}

	uri := fmt.Sprintf("oci://%s/%s/release__%d/%s", registryHostname, appSlug, releaseSequence, chartName)
	client.ChartPathOptions.Version = chartVersion
	cp, err := client.ChartPathOptions.LocateChart(uri, settings)
	if err != nil {
		return nil, errors.Wrapf(err, "locate chart %s:%s", uri, chartVersion)
	}

	chartReq, err := loader.Load(cp)
	if err != nil {
		return nil, errors.Wrap(err, "load chart")
	}

	helmRelease, err := client.Run(chartReq, values)
	if err != nil {
		return nil, errors.Wrap(err, "run helm install")
	}

	return helmRelease, nil
}

func installKotsApp(ctx context.Context, r *prepareOptions, log *logger.Logger, kubeConfig []byte, customer *types.Customer, release *types.AppRelease) error {
	var releaseYamls []releaseTypes.KotsSingleSpec
	if err := json.Unmarshal([]byte(release.Config), &releaseYamls); err != nil {
		return errors.Wrap(err, "failed to unmarshal release yamls")
	}

	kotsApp, err := kotsutil.GetKotsApplicationSpec(releaseYamls)
	if err != nil {
		return errors.Wrap(err, "failed to get KOTS application")
	}

	kotsCliVersion := ""
	if kotsApp != nil && kotsApp.Spec.TargetKotsVersion != "" {
		kotsCliVersion = kotsApp.Spec.TargetKotsVersion
	}

	kotsDir, err := os.MkdirTemp("", "kots")
	if err != nil {
		return errors.Wrap(err, "failed to create temp dir")
	}
	defer os.RemoveAll(kotsDir)
	kotCLI, err := installKotsCLI(ctx, r, kotsCliVersion, kotsDir)
	if err != nil {
		return errors.Wrap(err, "failed to install KOTS cli")
	}

	license, err := r.API.DownloadLicense(ctx, r.AppID, customer.ID)
	if err != nil {
		return errors.Wrapf(err, "failed to download license for customer %q", customer.Name)
	}

	licenseFile, err := os.CreateTemp(kotsDir, "license")
	if err != nil {
		return errors.Wrap(err, "failed to create license file")
	}
	defer func() {
		licenseFile.Close()
		os.Remove(licenseFile.Name())
	}()
	if _, err := licenseFile.Write(license); err != nil {
		return errors.Wrap(err, "failed to write license file")
	}

	kubeconfigFile, err := os.CreateTemp(kotsDir, "kubeconfig")
	if err != nil {
		return errors.Wrap(err, "failed to create kubeconfig file")
	}
	defer func() {
		kubeconfigFile.Close()
		os.Remove(kubeconfigFile.Name())
	}()
	if _, err := kubeconfigFile.Write(kubeConfig); err != nil {
		return errors.Wrap(err, "write kubeconfig file")
	}
	if err := kubeconfigFile.Chmod(0644); err != nil {
		return errors.Wrap(err, "chmod kubeconfig file")
	}

	installCmd := exec.CommandContext(ctx, kotCLI, "install",
		fmt.Sprintf("%s/%s", r.AppSlug, "test-channel"),
		"--kubeconfig", kubeconfigFile.Name(),
		"--license-file", licenseFile.Name(),
		"--namespace", r.Namespace,
		"--wait-duration", r.AppReadyTimeout.String(),
		"--shared-password", r.KotsSharedPassword,
		"--app-version-label", fmt.Sprintf("release__%d", release.Sequence),
		"--no-port-forward",
		"--skip-preflights",
	)
	if r.KotsConfigValuesFile != "" {
		if _, err := os.Stat(r.KotsConfigValuesFile); os.IsNotExist(err) {
			return errors.Wrapf(err, "config values file %q does not exist", r.KotsConfigValuesFile)
		}

		installCmd.Args = append(installCmd.Args, "--config-values", r.KotsConfigValuesFile)
	}

	log.Verbose()
	log.Debug("%s", installCmd.String())
	installCmd.Stdout = r.Writer
	installCmd.Stderr = r.Writer
	if err := installCmd.Run(); err != nil {
		return errors.Wrap(err, "failed to install KOTS and deploy app")
	}

	return nil
}

func installKotsCLI(ctx context.Context, r *prepareOptions, version string, kotsDir string) (string, error) {
	kotsInstallURL := "https://kots.io/install"
	if version != "" {
		kotsInstallURL = fmt.Sprintf("%s/%s", kotsInstallURL, version)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, kotsInstallURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", errors.Wrap(err, "failed to download kots")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.Errorf("failed to download kots: %s", resp.Status)
	}

	installScript, err := os.CreateTemp(kotsDir, "kots")
	if err != nil {
		return "", errors.Wrap(err, "failed to create temp file")
	}
	defer func() {
		installScript.Close()
		os.Remove(installScript.Name())
	}()
	if _, err := io.Copy(installScript, resp.Body); err != nil {
		return "", errors.Wrap(err, "failed to write KOTS binary")
	}
	if err := installScript.Chmod(0755); err != nil {
		return "", errors.Wrap(err, "chmod KOTS install script")
	}

	err = installScript.Close()
	if err != nil {
		return "", errors.Wrap(err, "failed to close install script")
	}

	installCmd := exec.CommandContext(ctx, installScript.Name())
	installCmd.Env = append(installCmd.Env, fmt.Sprintf("REPL_INSTALL_PATH=%s", kotsDir))
	installCmd.Stdout = r.Writer
	installCmd.Stderr = r.Writer
	if err := installCmd.Run(); err != nil {
		return "", errors.Wrap(err, "failed to run KOTS cli install")
	}

	kotsInstallPath := filepath.Join(kotsDir, "kubectl-kots")
	return kotsInstallPath, nil
}
