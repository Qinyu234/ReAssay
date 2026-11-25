package main

import "strings"

func language(extension string) string {
	switch strings.ToLower(extension) {
	case ".go":
		return "Go"
	case ".js", ".mjs", ".cjs":
		return "JavaScript"
	case ".ts", ".tsx":
		return "TypeScript"
	case ".css":
		return "CSS"
	case ".html", ".htm":
		return "HTML"
	case ".json":
		return "JSON"
	case ".md":
		return "Markdown"
	case ".py":
		return "Python"
	case ".rs":
		return "Rust"
	case ".c", ".h":
		return "C"
	case ".java":
		return "Java"
	default:
		return "Plain text"
	}
}
