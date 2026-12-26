package print

import (
	"fmt"
	"text/tabwriter"
	"text/template"

	"github.com/replicatedhq/replicated/pkg/types"
)

var policiesTmplSrc = `ID	NAME	DESCRIPTION	READ ONLY
{{ range . -}}
{{ .ID }}	{{ .Name }}	{{ .Description }}	{{ .ReadOnly }}
{{ end }}`

var policiesTmpl = template.Must(template.New("policies").Parse(policiesTmplSrc))

func Policies(outputFormat string, w *tabwriter.Writer, policies []*types.Policy) error {
	switch outputFormat {
	case "table":
		if err := policiesTmpl.Execute(w, policies); err != nil {
			return err
		}
	case "json":
		if err := JSON(w, policies); err != nil {
			return err
		}
	default:
		return fmt.Errorf("invalid output format: %s", outputFormat)
	}
	return w.Flush()
}

func Policy(outputFormat string, w *tabwriter.Writer, policy *types.Policy) error {
	switch outputFormat {
	case "table":
		if err := policiesTmpl.Execute(w, []*types.Policy{policy}); err != nil {
			return err
		}
	case "json":
		if err := JSON(w, policy); err != nil {
			return err
		}
	default:
		return fmt.Errorf("invalid output format: %s", outputFormat)
	}
	return w.Flush()
}
