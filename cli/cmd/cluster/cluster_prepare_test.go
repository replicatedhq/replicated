package cluster

import (
	"testing"

	"github.com/replicatedhq/replicated/pkg/types"
	"helm.sh/helm/v3/pkg/cli/values"
)

func Test_areReleaseChartsReady(t *testing.T) {
	tests := []struct {
		name    string
		charts  []types.Chart
		want    bool
		wantErr bool
	}{
		{"nil charts", nil, true, false},
		{"no charts", []types.Chart{}, true, false},
		{"one chart, status unkown", []types.Chart{{Status: types.ChartStatusUnknown}}, false, false},
		{"one chart, status pushing", []types.Chart{{Status: types.ChartStatusPushing}}, false, false},
		{"one chart, status pushed", []types.Chart{{Status: types.ChartStatusPushed}}, true, false},
		{"one chart, status error", []types.Chart{{Status: types.ChartStatusError}}, false, true},
		{"two charts, status pushed", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusPushed}}, true, false},
		{"two charts, status pushed and pushing", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusPushing}}, false, false},
		{"two charts, status pushed and error", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusError}}, false, true},
		{"two charts, status pushed and unknown", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusUnknown}}, false, false},
		{"two charts, status pushing and error", []types.Chart{{Status: types.ChartStatusPushing}, {Status: types.ChartStatusError}}, false, true},
		{"two charts, status pushing and unknown", []types.Chart{{Status: types.ChartStatusPushing}, {Status: types.ChartStatusUnknown}}, false, false},
		{"two charts, status error and unknown", []types.Chart{{Status: types.ChartStatusError}, {Status: types.ChartStatusUnknown}}, false, true},
		{"two charts, status error and error", []types.Chart{{Status: types.ChartStatusError}, {Status: types.ChartStatusError}}, false, true},
		{"three charts, status pushed, pushing, and error", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusPushing}, {Status: types.ChartStatusError}}, false, true},
		{"three charts, status pushed, pushing, and unknown", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusPushing}, {Status: types.ChartStatusUnknown}}, false, false},
		{"three charts, status pushed, error, and unknown", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusError}, {Status: types.ChartStatusUnknown}}, false, true},
		{"four charts, status pushed, pushing, error, and unknown", []types.Chart{{Status: types.ChartStatusPushed}, {Status: types.ChartStatusPushing}, {Status: types.ChartStatusError}, {Status: types.ChartStatusUnknown}}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := areReleaseChartsPushed(tt.charts)
			if (err != nil) != tt.wantErr {
				t.Errorf("areReleaseChartsReady() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("areReleaseChartsReady() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_validateClusterPrepareFlags(t *testing.T) {
	type args struct {
		args prepareOptions
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"no flags", args{prepareOptions{}}, true},
		{"chart and yaml", args{prepareOptions{Chart: "foo", YAML: "bar"}}, true},
		{"chart and yaml file", args{prepareOptions{Chart: "foo", YAMLFile: "bar"}}, true},
		{"chart and yaml dir", args{prepareOptions{Chart: "foo", YAMLDir: "bar"}}, true},
		{"yaml and yaml file", args{prepareOptions{YAML: "foo", YAMLFile: "bar"}}, true},
		{"yaml and yaml dir", args{prepareOptions{YAML: "foo", YAMLDir: "bar"}}, true},
		{"yaml file and yaml dir", args{prepareOptions{YAMLFile: "foo", YAMLDir: "bar"}}, true},
		{"chart and shared-password", args{prepareOptions{Chart: "foo", KotsSharedPassword: "bar"}}, true},
		{"chart and config-values-file", args{prepareOptions{Chart: "foo", KotsConfigValuesFile: "bar"}}, true},
		{"yaml and empty shared-password", args{prepareOptions{YAML: "foo", KotsSharedPassword: ""}}, true},
		{"yaml file and empty shared-password", args{prepareOptions{YAMLFile: "foo", KotsSharedPassword: ""}}, true},
		{"yaml dir and empty shared-password", args{prepareOptions{YAMLDir: "foo", KotsSharedPassword: ""}}, true},
		{"yaml and value opts set", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test", ValueOpts: values.Options{Values: []string{"test"}}}}, true},
		{"yaml and value opts set files", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test", ValueOpts: values.Options{ValueFiles: []string{"test"}}}}, true},
		{"yaml and value opts set string values", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test", ValueOpts: values.Options{StringValues: []string{"test"}}}}, true},
		{"yaml and value opts set file values", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test", ValueOpts: values.Options{FileValues: []string{"test"}}}}, true},
		{"yaml and value opts set json values", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test", ValueOpts: values.Options{JSONValues: []string{"test"}}}}, true},
		{"yaml and value opts set literal values", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test", ValueOpts: values.Options{LiteralValues: []string{"test"}}}}, true},
		{"yaml and shared password", args{prepareOptions{YAML: "foo", KotsSharedPassword: "test"}}, false},
		{"yaml file and shared password", args{prepareOptions{YAMLFile: "foo", KotsSharedPassword: "test"}}, false},
		{"charts only", args{prepareOptions{Chart: "foo"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateClusterPrepareFlags(tt.args.args); (err != nil) != tt.wantErr {
				t.Errorf("validateClusterPrepareFlags() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
