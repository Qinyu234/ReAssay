package cases

import "strings"

func indent(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	return "  " + strings.ReplaceAll(text, "\n", "\n  ")
}

func tail(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > 4000 {
		text = "..." + text[len(text)-4000:]
	}
	return text
}
