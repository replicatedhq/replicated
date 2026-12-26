package cmdutil

import (
	"errors"
	"os"
	"testing"

	"github.com/creack/pty"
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

	check := func(t *testing.T, stdin *os.File, want error) {
		t.Helper()
		originalStdin := os.Stdin
		os.Stdin = stdin
		defer func() { os.Stdin = originalStdin }()
		deps := &Dependencies{}
		if got := deps.EnsureInteractive(); !errors.Is(got, want) {
			t.Fatalf("CI unset: got %v, want %v", got, want)
		}
		t.Setenv("CI", "")
		if got := deps.EnsureInteractive(); !errors.Is(got, want) {
			t.Fatalf("CI empty: got %v, want %v", got, want)
		}
	}
	t.Run("pipe", func(t *testing.T) {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		defer writer.Close()
		check(t, reader, errNonInteractive)
	})
	t.Run("terminal", func(t *testing.T) {
		master, tty, err := pty.Open()
		if err != nil {
			t.Skipf("pseudoterminal unavailable: %v", err)
		}
		defer master.Close()
		defer tty.Close()
		check(t, tty, nil)
	})
}
