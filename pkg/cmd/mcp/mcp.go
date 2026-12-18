// Package mcp implements the `bk mcp` command.
package mcpcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/build"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/mcp"
)

// NewCmdMCP returns the mcp command group.
func NewCmdMCP(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Model Context Protocol integration",
	}
	cmd.AddCommand(newCmdServe(f))
	return cmd
}

func newCmdServe(f *cmdutil.Factory) *cobra.Command {
	var readOnly bool
	var executable string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve bk tools over MCP on standard input/output",
		Long: `Run a Model Context Protocol (MCP) server on stdio.

Each tool invocation runs the bk binary with the corresponding command, so it
uses the same configuration, credentials, and flags. Use --read-only to expose
only tools that do not change remote state.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if executable == "" {
				executable = os.Getenv("BK_MCP_EXECUTABLE")
			}
			if executable == "" {
				var err error
				executable, err = os.Executable()
				if err != nil {
					return fmt.Errorf("determine bk executable: %w", err)
				}
			}
			runner := func(ctx context.Context, argv []string) (string, string, int, error) {
				child := exec.CommandContext(ctx, executable, argv...)
				var stdout, stderr bytes.Buffer
				child.Stdout = &stdout
				child.Stderr = &stderr
				child.Stdin = nil
				child.Env = os.Environ()
				err := child.Run()
				code := 0
				if err != nil {
					var exitErr *exec.ExitError
					if errors.As(err, &exitErr) {
						code = exitErr.ExitCode()
					} else {
						return stdout.String(), stderr.String(), 1, err
					}
				}
				return stdout.String(), stderr.String(), code, nil
			}
			server := &mcp.Server{
				Name:     "bk",
				Version:  build.Version,
				Runner:   runner,
				ReadOnly: readOnly,
				Tools:    mcp.DefaultTools(),
			}
			return server.Serve(cmd.Context(), f.IO.In, f.IO.Out)
		},
	}
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "Expose only read-only tools")
	cmd.Flags().StringVar(&executable, "executable", "", "bk executable used for tool calls (default: current binary)")
	_ = cmd.Flags().MarkHidden("executable")
	return cmd
}
