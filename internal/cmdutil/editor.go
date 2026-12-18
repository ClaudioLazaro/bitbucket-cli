package cmdutil

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// EditorCommand resolves the editor command from configuration, VISUAL,
// EDITOR, and a platform default.
func (a *App) EditorCommand() string {
	if editor := strings.TrimSpace(a.Settings.Editor); editor != "" {
		return editor
	}
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if editor := strings.TrimSpace(os.Getenv(name)); editor != "" {
			return editor
		}
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "vi"
}

// EditText opens the user's editor on a temporary file seeded with initial
// and returns the edited contents.
func (a *App) EditText(ctx context.Context, initial string) (string, error) {
	file, err := os.CreateTemp("", "bk-edit-*.md")
	if err != nil {
		return "", err
	}
	path := file.Name()
	defer os.Remove(path)
	if _, err := file.WriteString(initial); err != nil {
		file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}

	editor := a.EditorCommand()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		parts := strings.Fields(editor)
		if len(parts) == 0 {
			return "", fmt.Errorf("empty editor command")
		}
		cmd = exec.CommandContext(ctx, parts[0], append(parts[1:], path)...)
	} else {
		// A shell keeps editor commands such as "code --wait" working and
		// passes the file path as a safely quoted positional argument.
		cmd = exec.CommandContext(ctx, "sh", "-c", editor+` "$1"`, "bk-editor", path)
	}
	cmd.Stdin = a.IO.In
	cmd.Stdout = a.IO.ErrOut
	cmd.Stderr = a.IO.ErrOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("editor %q failed: %w", editor, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
