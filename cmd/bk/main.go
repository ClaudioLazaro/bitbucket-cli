// Command bk is a Bitbucket command line interface.
package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/iostreams"
	"github.com/ClaudioLazaro/bitbucket-cli/pkg/cmd/root"
)

func main() {
	ios := iostreams.System()
	f := cmdutil.NewFactory(ios)
	rootCmd := root.NewCmdRoot(f)

	args, err := cmdutil.ExpandAlias(os.Args[1:], f)
	if err != nil {
		cmdutil.PrintError(ios, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if handled, code, err := cmdutil.DispatchExtension(ctx, args, ios); handled {
		if err != nil {
			cmdutil.PrintError(ios, err)
			os.Exit(1)
		}
		if code != 0 {
			os.Exit(code)
		}
		return
	}
	rootCmd.SetArgs(args)
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		cmdutil.PrintError(ios, err)
		var exitErr *cmdutil.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		os.Exit(1)
	}
}
