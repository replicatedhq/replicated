package print

import (
	"fmt"
	"io"
	"text/tabwriter"
	"text/template"

	"github.com/replicatedhq/replicated/pkg/types"
)

var (
	portsTmplHeaderSrc = `ID	CLUSTER PORT	PROTOCOL	EXPOSED PORT	WILDCARD	STATUS`
	portsTmplRowSrc    = `{{- range . }}
{{- $id := .AddonID }}
{{- $upstreamPort := .UpstreamPort }}
{{- $hostname := .Hostname }}
{{- $isWildcard := .IsWildcard }}
{{- $state := .State }}
{{- range .ExposedPorts }}
{{ $id }}	{{ $upstreamPort }}	{{ .Protocol }}	{{ formatURL .Protocol $hostname }}	{{ $isWildcard }}	{{ $state }}
{{- end }}
{{- end }}
`
)

var (
	portsTmplSrc      = fmt.Sprint(portsTmplHeaderSrc) + "\n" + portsTmplRowSrc
	portsTmpl         = template.Must(template.New("ports").Funcs(funcs).Parse(portsTmplSrc))
	portsTmplNoHeader = template.Must(template.New("ports").Funcs(funcs).Parse(portsTmplRowSrc))
)

const (
	clusterPortsMinWidth = 16
	clusterPortsTabWidth = 8
	clusterPortsPadding  = 4
	clusterPortsPadChar  = ' '
)

func ClusterPorts(outputFormat string, out io.Writer, ports []*types.ClusterPort, header bool) error {
	// we need a custom tab writer here because our column widths are large
	portsWriter := tabwriter.NewWriter(out, clusterPortsMinWidth, clusterPortsTabWidth, clusterPortsPadding, clusterPortsPadChar, tabwriter.TabIndent)

	switch outputFormat {
	case "table", "wide":
		if header {
			if err := portsTmpl.Execute(portsWriter, ports); err != nil {
				return err
			}
		} else {
			if err := portsTmplNoHeader.Execute(portsWriter, ports); err != nil {
				return err
			}
		}
	case "json":
		if err := JSON(portsWriter, ports); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}
	return portsWriter.Flush()
}

func ClusterPort(outputFormat string, out io.Writer, port *types.ClusterPort) error {
	// we need a custom tab writer here because our column widths are large
	portsWriter := tabwriter.NewWriter(out, clusterPortsMinWidth, clusterPortsTabWidth, clusterPortsPadding, clusterPortsPadChar, tabwriter.TabIndent)

	switch outputFormat {
	case "table":
		if err := portsTmpl.Execute(portsWriter, []*types.ClusterPort{port}); err != nil {
			return err
		}
	case "json":
		if err := JSON(portsWriter, port); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}
	return portsWriter.Flush()
}
