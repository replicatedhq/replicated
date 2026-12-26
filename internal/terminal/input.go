package terminal

import (
	"io"
	"os"

	"golang.org/x/term"
)

func isCI() bool {
	return os.Getenv("CI") != ""
}

// IsNonInteractive reports whether prompts should be disabled for this input.
func IsNonInteractive(in io.Reader) bool {
	file, ok := in.(*os.File)
	return isCI() || !ok || file == nil || !term.IsTerminal(int(file.Fd()))
}
