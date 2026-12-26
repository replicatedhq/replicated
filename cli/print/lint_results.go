package print

import (
	"text/tabwriter"

	"github.com/pkg/errors"
)

// LintOutput represents the complete lint output structure
// This is imported from cli/cmd but redefined here to avoid circular imports
type LintOutput interface{}

// LintResults formats and prints lint results in the specified format
func LintResults(format string, w *tabwriter.Writer, output interface{}) error {
	switch format {
	case "table":
		// Table format is handled by the display functions in lint.go
		// This function is only called for non-table formats
		return errors.New("table format should be handled by display functions")
	case "json":
		return printLintResultsJSON(w, output)
	default:
		return errors.Errorf("invalid format: %s. Supported formats: json, table", format)
	}
}

// printLintResultsJSON outputs lint results as formatted JSON
func printLintResultsJSON(w *tabwriter.Writer, output interface{}) error {
	// Marshal to JSON with pretty printing
	if err := JSON(w, output); err != nil {
		return errors.Wrap(err, "failed to write JSON output")
	}

	// Flush the writer
	if err := w.Flush(); err != nil {
		return errors.Wrap(err, "failed to flush output")
	}

	return nil
}
