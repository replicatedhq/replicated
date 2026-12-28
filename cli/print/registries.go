package print

import (
	"text/tabwriter"

	"github.com/replicatedhq/replicated/pkg/types"
)

var registriesTmplSrc = `NAME	PROVIDER	ENDPOINT	APP_IDS	AUTHTYPE
{{ range . -}}
{{ .Slug }}	{{ .Provider }}	{{ .Endpoint }}	{{ if .AppIds }}{{ join .AppIds "," }}{{ else }}-{{ end }}	{{ .AuthType }}
{{ end }}`

var registriesTmpl = lazyTable("registries", registriesTmplSrc, funcs)

func Registries(outputFormat string, w *tabwriter.Writer, registries []types.Registry) error {
	if outputFormat == "table" {
		if err := registriesTmpl.Execute(w, registries); err != nil {
			return err
		}
	} else if outputFormat == "json" {
		if err := JSON(w, registries); err != nil {
			return err
		}
	}

	return w.Flush()
}

var registryLogsTmplSrc = `DATE	IMAGE	ACTION	STATUS	SUCCESS
{{ range . -}}
{{ .CreatedAt }}	{{ if not .Image }}{{ else }}{{ .Image }}{{ end }} 	{{ .Action }}	{{ if not .Status }}{{ else }}{{ .Status }}{{ end }}	{{ .Success }}
{{ end }}`

var registryLogsTmpl = lazyTable("registryLogs", registryLogsTmplSrc, funcs)

func RegistryLogs(w *tabwriter.Writer, logs []types.RegistryLog) error {
	if err := registryLogsTmpl.Execute(w, logs); err != nil {
		return err
	}

	return w.Flush()
}
