package print

import (
	"io"
	"sync"
	"text/template"
)

// Each table is compiled once, only if this invocation prints that layout.
type table func() (*template.Template, error)

func lazyTable(name, source string, functions ...template.FuncMap) table {
	return sync.OnceValues(func() (*template.Template, error) {
		t := template.New(name)
		for _, f := range functions {
			t.Funcs(f)
		}
		return t.Parse(source)
	})
}
func (t table) Execute(w io.Writer, data any) error {
	compiled, err := t()
	if err != nil {
		return err
	}
	return compiled.Execute(w, data)
}
