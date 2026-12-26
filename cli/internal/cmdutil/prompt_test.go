package cmdutil

import (
	"errors"
	"os"
	"testing"

	"github.com/manifoldco/promptui"
)

func TestEnsureInteractiveInCI(t *testing.T) {
	t.Setenv("CI", "true")

	if err := (&Dependencies{}).EnsureInteractive(); err == nil {
		t.Fatal("expected ensureInteractive to fail when CI is set")
	} else if !errors.Is(err, errNonInteractive) {
		t.Fatalf("expected errNonInteractive, got %v", err)
	}

	if _, err := (&Dependencies{}).RunPrompt(promptui.Prompt{Label: "test"}); err == nil {
		t.Fatal("expected runPrompt to fail when CI is set")
	}

	if _, _, err := (&Dependencies{}).RunSelect(promptui.Select{Label: "test", Items: []string{"a"}}); err == nil {
		t.Fatal("expected runSelect to fail when CI is set")
	}
}

func TestEnsureInteractiveWithoutCI(t *testing.T) {
	info, err := os.Stdin.Stat()
	interactive := err == nil && info.Mode()&os.ModeCharDevice != 0

	for _, state := range []string{"empty", "unset"} {
		t.Run(state, func(t *testing.T) {
			// Register restoration of the original environment before either case.
			t.Setenv("CI", "")
			if state == "unset" {
				if err := os.Unsetenv("CI"); err != nil {
					t.Fatal(err)
				}
			}

			err := (&Dependencies{}).EnsureInteractive()
			if interactive {
				if err != nil {
					t.Fatalf("expected interactive stdin, got %v", err)
				}
			} else if !errors.Is(err, errNonInteractive) {
				t.Fatalf("expected errNonInteractive, got %v", err)
			}
		})
	}
}
