package registry

import (
	"fmt"
	"io"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/tools"
	"github.com/spf13/cobra"
)

func (r *Commands) InitRegistryAdd(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "add",
		Short:        "add",
		Long:         `add`,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.PersistentFlags().Bool("skip-validation", false, "Skip validation of the registry (not recommended)")

	return cmd
}

func contains(vals []string, val string) bool {
	for _, v := range vals {
		if v == val {
			return true
		}
	}
	return false
}

func (r *Commands) readPasswordFromStdIn(label string) (string, error) {
	// --password-stdin / --token-stdin with a pipe: read the secret from stdin
	// instead of opening an interactive prompt that would hang in CI.
	if tools.IsNonInteractive() {
		data, err := io.ReadAll(r.Stdin)
		if err != nil {
			return "", errors.Wrap(err, "read password from stdin")
		}
		password := strings.TrimSpace(string(data))
		if password == "" {
			return "", errors.New("password cannot be empty")
		}
		return password, nil
	}

	if err := r.EnsureInteractive(); err != nil {
		return "", err
	}
	prompt := promptui.Prompt{
		Label:     fmt.Sprintf("%s:", label),
		Mask:      '*',
		Templates: cmdutil.PromptTemplates(),
		Default:   "",
		Validate: func(input string) error {
			if len(input) == 0 {
				return errors.New("password cannot be empty")
			}
			return nil
		},
	}

	for {
		result, err := prompt.Run()
		if err != nil {
			if err == promptui.ErrInterrupt {
				return "", errors.New("interrupted")
			}
			continue
		}

		return result, nil
	}
}
