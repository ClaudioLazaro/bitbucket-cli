package text

import (
	"strings"
	"testing"
)

func TestRenderMarkdownColor(t *testing.T) {
	input := "# Title\n\nSome **bold** and `code` and [link](https://example.com)\n\n- item one\n> quote\n```\nraw **not bold**\n```"
	out := RenderMarkdown(input, true, 80)
	for _, want := range []string{
		"\x1b[1mTitle\x1b[0m",
		"\x1b[1mbold\x1b[0m",
		"\x1b[36mcode\x1b[0m",
		"link \x1b[2m(https://example.com)\x1b[0m",
		"• item one",
		"│ quote",
		"raw **not bold**",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%q", want, out)
		}
	}
}

func TestRenderMarkdownPlainStripsMarkupAndANSI(t *testing.T) {
	input := "\x1b[31mRED\x1b[0m **bold** `code` [text](https://x)\n- item\n```\nblock\n```"
	out := RenderMarkdown(input, false, 80)
	if strings.Contains(out, "\x1b") {
		t.Fatalf("plain output contains escapes: %q", out)
	}
	if strings.Contains(out, "**") || strings.Contains(out, "`") || strings.Contains(out, "](") {
		t.Fatalf("markup not stripped: %q", out)
	}
	for _, want := range []string{"RED", "bold", "code", "text (https://x)", "• item", "block"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q: %q", want, out)
		}
	}
}

func TestRenderMarkdownSanitizesControlSequences(t *testing.T) {
	out := RenderMarkdown("hello \x1b]8;;javascript:alert(1)\x07link\x1b]8;;\x07", false, 80)
	if strings.ContainsAny(out, "\x1b\x07") {
		t.Fatalf("control characters leaked: %q", out)
	}
}
