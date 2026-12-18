package text

import (
	"regexp"
	"strings"
)

var (
	ansiEscape    = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	codeSpan      = regexp.MustCompile("`([^`]+)`")
	linkPattern   = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	boldPattern   = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__`)
	italicPattern = regexp.MustCompile(`\*([^*\s][^*]*)\*|_([^_\s][^_]*)_`)
)

const (
	mdReset = "\x1b[0m"
	mdBold  = "\x1b[1m"
	mdDim   = "\x1b[2m"
	mdCode  = "\x1b[36m"
)

// RenderMarkdown renders a small Markdown subset for terminal output. It
// strips existing ANSI escapes from the input and only emits color codes when
// color is true. When color is false, markup characters are removed but the
// text is kept.
func RenderMarkdown(markdown string, color bool, width int) string {
	cleaned := ansiEscape.ReplaceAllString(strings.ReplaceAll(markdown, "\r\n", "\n"), "")
	cleaned = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r >= 0x20 {
			return r
		}
		return -1
	}, cleaned)

	var out []string
	inFence := false
	wrap := func(code, value string) string {
		if !color || value == "" {
			return value
		}
		return code + value + mdReset
	}
	for _, line := range strings.Split(cleaned, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			out = append(out, wrap(mdDim+mdCode, "  "+line))
			continue
		}
		if trimmed == "" {
			out = append(out, "")
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			title := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			out = append(out, wrap(mdBold, title))
			continue
		}
		if strings.HasPrefix(trimmed, ">") {
			quote := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			out = append(out, wrap(mdDim, "│ "+renderInline(quote, color)))
			continue
		}
		if trimmed == "---" || trimmed == "***" {
			line := "────────────────"
			if !color {
				line = "----------"
			}
			out = append(out, line)
			continue
		}
		if len(line) >= 2 && (line[0] == '-' || line[0] == '*' || line[0] == '+') && line[1] == ' ' {
			out = append(out, "• "+renderInline(line[2:], color))
			continue
		}
		out = append(out, renderInline(line, color))
	}
	return strings.Join(out, "\n")
}

func renderInline(line string, color bool) string {
	type placeholder struct {
		token string
		value string
	}
	var placeholders []placeholder
	hide := func(match string, rendered func(string) string) string {
		token := "\x00" + string(rune('a'+len(placeholders)%26)) + string(rune('0'+len(placeholders)/26)) + "\x00"
		raw := match
		if codeSpan.MatchString(match) {
			raw = codeSpan.FindStringSubmatch(match)[1]
		}
		value := rendered(raw)
		placeholders = append(placeholders, placeholder{token: token, value: value})
		return token
	}
	// Code spans first so other markers inside them are left alone.
	line = codeSpan.ReplaceAllStringFunc(line, func(match string) string {
		content := codeSpan.FindStringSubmatch(match)[1]
		return hide(match, func(string) string {
			if color {
				return mdCode + content + mdReset
			}
			return content
		})
	})
	line = linkPattern.ReplaceAllStringFunc(line, func(match string) string {
		parts := linkPattern.FindStringSubmatch(match)
		return hide(match, func(string) string {
			if color {
				return parts[1] + " " + mdDim + "(" + parts[2] + ")" + mdReset
			}
			return parts[1] + " (" + parts[2] + ")"
		})
	})
	line = boldPattern.ReplaceAllStringFunc(line, func(match string) string {
		parts := boldPattern.FindStringSubmatch(match)
		content := parts[1]
		if content == "" {
			content = parts[2]
		}
		if color {
			return mdBold + content + mdReset
		}
		return content
	})
	line = italicPattern.ReplaceAllStringFunc(line, func(match string) string {
		parts := italicPattern.FindStringSubmatch(match)
		content := parts[1]
		if content == "" {
			content = parts[2]
		}
		if color {
			return "\x1b[3m" + content + mdReset
		}
		return content
	})
	for _, item := range placeholders {
		line = strings.ReplaceAll(line, item.token, item.value)
	}
	return line
}
