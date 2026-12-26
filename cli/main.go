package main

import (
	"fmt"
	"os"

	"github.com/replicatedhq/replicated/cli/cmd"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
)

func main() {
	if err := run(); err != nil {
		os.Exit(cmdutil.ExitCode(err))
	}
}

func run() error {
	root, err := cmd.NewRootCommand(os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return err
	}
	return root.Execute()
}
