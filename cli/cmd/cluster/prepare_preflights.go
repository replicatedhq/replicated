package cluster

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/logger"
	troubleshootanalyze "github.com/replicatedhq/troubleshoot/pkg/analyze"
	troubleshootv1beta2 "github.com/replicatedhq/troubleshoot/pkg/apis/troubleshoot/v1beta2"
	troubleshootcollect "github.com/replicatedhq/troubleshoot/pkg/collect"
	troubleshootloader "github.com/replicatedhq/troubleshoot/pkg/loader"
	"github.com/replicatedhq/troubleshoot/pkg/preflight"
	"helm.sh/helm/v3/pkg/release"
	"k8s.io/client-go/rest"
)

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
