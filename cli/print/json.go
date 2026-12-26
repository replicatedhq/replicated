package print

import (
	"encoding/json"
	"io"
)

// JSON writes one indented result and propagates encoding and write errors.
func JSON(out io.Writer, value any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
