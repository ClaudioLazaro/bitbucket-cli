package cmdutil

import (
	"testing"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/iostreams"
)

func newTestCommand() *cobra.Command {
	return &cobra.Command{Use: "test"}
}

func testAppIO() *iostreams.IOStreams {
	io, _, _, _ := iostreams.Test()
	return io
}

func TestEditorCommandPrecedence(t *testing.T) {
	ioTest := testAppIO()
	app := &App{IO: ioTest}
	t.Setenv("VISUAL", "visual-editor")
	t.Setenv("EDITOR", "env-editor")
	if got := app.EditorCommand(); got != "visual-editor" {
		t.Fatalf("EditorCommand = %q", got)
	}
	app.Settings.Editor = "config-editor"
	if got := app.EditorCommand(); got != "config-editor" {
		t.Fatalf("EditorCommand = %q, want config override", got)
	}
}
