package print

import (
	"fmt"
	"text/tabwriter"
	"text/template"

	"github.com/replicatedhq/replicated/pkg/types"
)

var nodeGroupsTmplSrc = `ID	NAME	DEFAULT	INSTANCE TYPE	NODES	DISK
{{ range . -}}
{{ .ID }}	{{ .Name }}	{{ .IsDefault }}	{{ .InstanceType }}	{{.NodeCount}}	{{.DiskGiB}}
{{ end }}`

var nodeGroupsTmpl = template.Must(template.New("nodegroups").Parse(nodeGroupsTmplSrc))

func NodeGroups(outputFormat string, w *tabwriter.Writer, nodeGroups []*types.NodeGroup) error {
	switch outputFormat {
	case "table", "wide":
		if err := nodeGroupsTmpl.Execute(w, nodeGroups); err != nil {
			return err
		}
	case "json":
		if err := JSON(w, nodeGroups); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}
	return w.Flush()
}
