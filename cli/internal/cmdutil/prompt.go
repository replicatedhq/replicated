package cmdutil

import (
	"io"
	"os"
	"strings"

	"github.com/replicatedhq/replicated/internal/terminal"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
)

// errNonInteractive is returned when a prompt is required but the process is
// non-interactive (CI set, or stdin is not a terminal).
var errNonInteractive = errors.New("interactive prompt required but stdin is not a terminal")

// ensureInteractive fails fast when prompts would hang (CI / piped stdin).
func (r *Dependencies) EnsureInteractive() error {
	if r.NonInteractive {
		return errors.New("interactive prompt disabled by --non-interactive")
	}
	in := r.Stdin
	if in == nil {
		in = os.Stdin
	}
	if terminal.IsNonInteractive(in) {
		return errNonInteractive
	}
	return nil
}

// runPrompt runs a promptui.Prompt after verifying stdin is interactive.
func (r *Dependencies) RunPrompt(prompt promptui.Prompt) (string, error) {
	if err := r.EnsureInteractive(); err != nil {
		return "", err
	}
	if r.Stdin != nil {
		prompt.Stdin = io.NopCloser(r.Stdin)
	}
	if r.Stderr != nil {
		prompt.Stdout = promptOutput{r.Stderr}
	}
	return prompt.Run()
}

// runSelect runs a promptui.Select after verifying stdin is interactive.
func (r *Dependencies) RunSelect(prompt promptui.Select) (int, string, error) {
	if err := r.EnsureInteractive(); err != nil {
		return 0, "", err
	}
	if r.Stdin != nil {
		prompt.Stdin = io.NopCloser(r.Stdin)
	}
	if r.Stderr != nil {
		prompt.Stdout = promptOutput{r.Stderr}
	}
	return prompt.Run()
}
func PromptTemplates() *promptui.PromptTemplates {
	return &promptui.PromptTemplates{
		Prompt:  "{{ . | bold }} ",
		Valid:   "{{ . | green }} ",
		Invalid: "{{ . | red }} ",
		Success: "{{ . | bold }} ",
	}

}
func (r *Dependencies) PromptForConfirm() (string, error) {
	if err := r.EnsureInteractive(); err != nil {
		return "", errors.Wrap(err, "use --yes or -y to skip the confirmation prompt")
	}

	prompt := promptui.Prompt{
		Label:     "Create with these properties? (default Yes) [Y/n]",
		Templates: PromptTemplates(),
		Default:   "y",
		Validate: func(input string) error {
			switch strings.ToLower(input) {
			case "y", "n":
				return nil
			default:
				return errors.New(`please choose "y" or "n"`)
			}
		},
	}

	result, err := r.RunPrompt(prompt)
	if err == promptui.ErrInterrupt {
		return "", errors.New("interrupted")
	}
	return result, err
}

// promptui expects a closer, but the invocation owns the streams.
type promptOutput struct{ io.Writer }

func (promptOutput) Close() error { return nil }
