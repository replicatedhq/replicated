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
	deps := &Dependencies{}
	unset := deps.EnsureInteractive()
	if unset != nil && !errors.Is(unset, errNonInteractive) {
		t.Fatalf("unexpected error with CI unset: %v", unset)
	}

	// Stdin varies across runners. An empty CI value must behave the same
	// as an absent one for the same stdin.
	t.Setenv("CI", "")
	empty := deps.EnsureInteractive()
	if !errors.Is(empty, unset) {
		t.Fatalf("CI empty returned %v, CI unset returned %v", empty, unset)
	}
}
