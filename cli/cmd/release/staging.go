package release

import (
	"fmt"
	"os"
	"path/filepath"
)

// Only directories allocated by MkdirTemp may be recursively cleaned up.
func newStage(output string) (string, error) {
	if output == "" {
		return os.MkdirTemp("", "replicated-release-")
	}
	dest, err := filepath.Abs(output)
	if err != nil {
		return "", err
	}
	if err := checkOutput(dest); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	return os.MkdirTemp(filepath.Dir(dest), ".replicated-stage-")
}
func checkOutput(dest string) error {
	info, err := os.Lstat(dest)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	cwd, err := os.Stat(".")
	if err != nil {
		return err
	}
	if !info.IsDir() || os.SameFile(info, cwd) || filepath.Dir(dest) == dest {
		return fmt.Errorf("unsafe output directory %q", dest)
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("output directory %q is not empty. Choose a new or empty directory", dest)
	}
	return nil
}
func publishStage(stage, output string) error {
	dest, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	if err := checkOutput(dest); err != nil {
		return err
	}
	// Rename cannot replace an existing directory on all platforms.
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Rename(stage, dest)
}
