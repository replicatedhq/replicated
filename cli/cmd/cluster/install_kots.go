package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/pkg/errors"
	releaseTypes "github.com/replicatedhq/replicated/pkg/kots/release/types"
	"github.com/replicatedhq/replicated/pkg/kotsutil"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/types"
)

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
