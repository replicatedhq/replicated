package terminal

import (
	"os"
	"testing"
)

// Test CI detection independently of the runner's terminal capabilities.
func TestIsCI(t *testing.T) {
	original, present := os.LookupEnv("CI")
	t.Cleanup(func() {
		var err error
		if present {
			err = os.Setenv("CI", original)
		} else {
			err = os.Unsetenv("CI")
		}
		if err != nil {
			t.Error(err)
		}
	})
	if err := os.Unsetenv("CI"); err != nil {
		t.Fatal(err)
	}
	if isCI() {
		t.Fatal("absent CI should allow interactive use")
	}
	t.Setenv("CI", "")
	if isCI() {
		t.Fatal("empty CI should allow interactive use")
	}
	t.Setenv("CI", "true")
	if !isCI() {
		t.Fatal("CI=true should disable interactive use")
	}
}
