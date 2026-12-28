package cmdutil

import (
	"fmt"
	"io"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

func (s *IOStreams) AddQuiet(cmd *cobra.Command) {
	cmd.Flags().BoolVarP(&s.Quiet, "quiet", "q", false, "Print only the created identifier, one per line")
}
func (s *IOStreams) Identifier(value any) error {
	_, err := fmt.Fprintln(s.Stdout, value)
	return err
}
func AllowWide(cmd *cobra.Command) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations["replicated.io/wide"] = "true"
	cmd.Long = cmd.Long + "\n\nUse --output wide to include additional columns."
}
func SupportsWide(cmd *cobra.Command) bool { return cmd.Annotations["replicated.io/wide"] == "true" }
func IsTerminalOutput(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && isatty.IsTerminal(f.Fd())
}
