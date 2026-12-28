package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() { <-ctx.Done(); stop() }()
	root.SilenceUsage = true
	root.SilenceErrors = true
	selected, err := root.ExecuteContextC(ctx)
	if selected == nil {
		selected = root
	}
	cmdutil.PrintIfError(selected, err)
	return err
}
