package cmdutil

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// pagerCommand resolves the pager from the host config, BK_PAGER, or PAGER.
func (a *App) pagerCommand() string {
	pager := strings.TrimSpace(a.Settings.Pager)
	if pager == "" {
		pager = strings.TrimSpace(os.Getenv("PAGER"))
	}
	return pager
}

// WithPager runs fn with a.IO.Out bound to a pager when stdout is a terminal
// and a pager is configured. If the pager cannot start, fn writes directly to
// the terminal.
func (a *App) WithPager(ctx context.Context, fn func() error) error {
	pager := a.pagerCommand()
	if pager == "" || !a.IO.IsStdoutTTY() {
		return fn()
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", pager)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", pager)
	}
	cmd.Stdout = a.IO.Out
	cmd.Stderr = a.IO.ErrOut
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fn()
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return fn()
	}
	original := a.IO.Out
	a.IO.Out = stdin
	fnErr := fn()
	a.IO.Out = original
	_ = stdin.Close()
	waitErr := cmd.Wait()
	if fnErr != nil {
		return fnErr
	}
	return waitErr
}
