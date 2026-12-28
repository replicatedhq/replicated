package print

import (
	"text/tabwriter"

	"github.com/replicatedhq/replicated/pkg/types"
)

var channelsTmplSrc = `ID	NAME	RELEASE	VERSION
{{ range . -}}
{{ .ID }}	{{ .Name }}	{{ if ge .ReleaseSequence 1 }}{{ .ReleaseSequence }}{{else}}	{{end}}	{{ .ReleaseLabel }}
{{ end }}`

var channelsTmpl = lazyTable("channels", channelsTmplSrc)

func Channels(outputFormat string, w *tabwriter.Writer, channels []*types.Channel) error {
	if outputFormat == "table" {
		if err := channelsTmpl.Execute(w, channels); err != nil {
			return err
		}
	} else if outputFormat == "json" {
		if err := JSON(w, channels); err != nil {
			return err
		}
	}
	return w.Flush()
}
