package cluster

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	golog "log"
	"os"

	dockerregistrytypes "github.com/moby/moby/api/types/registry"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/types"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/registry"
	"helm.sh/helm/v3/pkg/release"
	"k8s.io/client-go/tools/clientcmd"
)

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
