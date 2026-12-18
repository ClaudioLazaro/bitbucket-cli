package cmdutil

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
)

func TestEditTextRunsEditor(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "editor.sh")
	content := "#!/bin/sh\nprintf 'Edited Title\\n\\nEdited Body\\n' > \"$1\"\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}
	app := &App{IO: testAppIO(), Settings: config.Settings{Editor: script}}
	out, err := app.EditText(context.Background(), "seed")
	if err != nil {
		t.Fatalf("EditText: %v", err)
	}
	if out != "Edited Title\n\nEdited Body\n" {
		t.Fatalf("out = %q", out)
	}
}
