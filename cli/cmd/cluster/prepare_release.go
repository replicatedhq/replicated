package cluster

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/logger"
	"github.com/replicatedhq/replicated/pkg/types"
)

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
