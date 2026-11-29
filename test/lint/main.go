package main

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type finding struct {
	path string
	line int
	rule string
}

var skippedDirs = map[string]bool{
	".git":     true,
	".tools":   true,
	".scratch": true,
	".tmp":     true,
	".vscode":  true,
}

func main() {
	var findings []finding
	root := "."
	han := regexp.MustCompile(`\p{Han}`)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.IsDir() {
			if skippedDirs[entry.Name()] || path == filepath.Join("test", "src") || path == filepath.Join("staging", "reports") {
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		clean := filepath.ToSlash(filepath.Clean(path))
		if clean != "README_zh.md" && !strings.HasPrefix(clean, "aesthetic/") {
			for index, line := range strings.Split(string(data), "\n") {
				if han.MatchString(line) {
					findings = append(findings, finding{path: path, line: index + 1, rule: "chinese_outside_allowed_docs"})
				}
			}
		}
		ext := filepath.Ext(path)
		switch ext {
		case ".go":
			findings = append(findings, goComments(path, data)...)
		case ".ps1":
			findings = append(findings, lineComments(path, data, "#", nil)...)
		case ".css":
			findings = append(findings, lineComments(path, data, "//", []string{"/*"})...)
			findings = append(findings, rowBorderRules(path, data)...)
		case ".js", ".ts":
			findings = append(findings, lineComments(path, data, "//", []string{"/*"})...)
		case ".html":
			findings = append(findings, lineComments(path, data, "<!--", nil)...)
		}
		if strings.HasPrefix(clean, "web/") && (ext == ".ts" || ext == ".js") {
			findings = append(findings, frontendRules(clean, data)...)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	findings = append(findings, typescriptAssetRules()...)
	findings = append(findings, frozenDocRules()...)
	for _, item := range findings {
		fmt.Printf("%s:%d: %s\n", item.path, item.line, item.rule)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func frontendRules(path string, data []byte) []finding {
	var findings []finding
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) > 300 {
		findings = append(findings, finding{path: path, line: 301, rule: "frontend_file_too_long"})
	}
	for index, line := range lines {
		unsafe := strings.Contains(line, "innerHTML") || strings.Contains(line, "eval(") ||
			strings.Contains(line, "window.RA") || strings.Contains(line, "http://") || strings.Contains(line, "https://")
		if unsafe {
			findings = append(findings, finding{path: path, line: index + 1, rule: "unsafe_frontend_pattern"})
		}
	}
	return findings
}

func typescriptAssetRules() []finding {
	var findings []finding
	if _, err := os.Stat(filepath.Join("web", "tsconfig.json")); err != nil {
		findings = append(findings, finding{path: "web/tsconfig.json", line: 1, rule: "missing_typescript_config"})
	}
	err := filepath.WalkDir(filepath.Join("web", "src"), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".ts" || strings.HasSuffix(path, ".d.ts") {
			return nil
		}
		output := filepath.Join("web", strings.TrimSuffix(filepath.Base(path), ".ts")+".js")
		if _, err := os.Stat(output); err != nil {
			findings = append(findings, finding{path: path, line: 1, rule: "missing_generated_javascript"})
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		findings = append(findings, finding{path: "web/src", line: 1, rule: "typescript_source_walk"})
	}
	return findings
}

type frozenSpec struct {
	path   string
	lines  int
	anchor string
}

var frozenSpecs = []frozenSpec{
	{path: "README_zh.md", lines: 89, anchor: "FROZEN BASELINE"},
	{path: "docs/README.md", lines: 43, anchor: "FROZEN BASELINE"},
	{path: "ROADMAP.md", lines: 45, anchor: "FROZEN BASELINE"},
	{path: "docs/FROZEN.lock", lines: 27, anchor: "FROZEN (STRICT ANTI-TAMPER)"},
	{path: "docs/modules/01_kernel_base.md", lines: 106, anchor: "FROZEN BASELINE"},
	{path: "docs/modules/02_kernel_filesystem.md", lines: 78, anchor: "FROZEN BASELINE"},
	{path: "docs/modules/03_kernel_tape_config.md", lines: 89, anchor: "FROZEN BASELINE"},
	{path: "docs/modules/04_user_workspace_project_experiment.md", lines: 77, anchor: "FROZEN BASELINE"},
	{path: "docs/modules/05_user_web_desktop_cli.md", lines: 48, anchor: "FROZEN BASELINE"},
}

func rowBorderRules(path string, data []byte) []finding {
	var findings []finding
	rows := regexp.MustCompile(`\.(tree-item|rail-item|config-item|page-tab|cursor-tick|turn-card|revision-item|trace-node)\b`)
	state := regexp.MustCompile(`\.is-(current|selected|active|halted)\b`)
	decl := regexp.MustCompile(`^border(?:-(?:top|bottom|left|right))?\s*:\s*(.+)$`)
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	inRule := false
	ruleHasRow := false
	ruleHasState := false
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inRule {
			if strings.HasSuffix(trimmed, "{") {
				inRule = true
				ruleHasRow = rows.MatchString(trimmed)
				ruleHasState = state.MatchString(trimmed)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "}") {
			inRule = false
			ruleHasRow = false
			ruleHasState = false
			continue
		}
		match := decl.FindStringSubmatch(strings.TrimSuffix(trimmed, ";"))
		if match == nil || !ruleHasRow || ruleHasState {
			continue
		}
		value := strings.TrimSpace(match[1])
		if value == "" || value == "0" || value == "none" || strings.HasPrefix(value, "0 ") || strings.HasPrefix(value, "none ") {
			continue
		}
		findings = append(findings, finding{path: path, line: index + 1, rule: "row_border_forbidden"})
	}
	return findings
}

func frozenDocRules() []finding {
	var findings []finding
	for _, spec := range frozenSpecs {
		data, err := os.ReadFile(filepath.FromSlash(spec.path))
		if err != nil {
			findings = append(findings, finding{path: spec.path, line: 1, rule: "frozen_doc_missing"})
			continue
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		text = strings.TrimSuffix(text, "\n")
		lines := strings.Split(text, "\n")
		if len(lines) != spec.lines || !strings.Contains(text, spec.anchor) {
			findings = append(findings, finding{path: spec.path, line: len(lines), rule: "frozen_doc_tampered"})
		}
	}
	return findings
}

func goComments(path string, data []byte) []finding {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, data, parser.ParseComments)
	if err != nil {
		return []finding{{path: path, line: 1, rule: "go_parse"}}
	}
	var findings []finding
	for _, group := range file.Comments {
		for _, comment := range group.List {
			text := strings.TrimSpace(comment.Text)
			if strings.HasPrefix(text, "//go:") || strings.HasPrefix(text, "// +build") {
				continue
			}
			findings = append(findings, finding{path: path, line: fset.Position(comment.Pos()).Line, rule: "comment_in_code"})
		}
	}
	return findings
}

func lineComments(path string, data []byte, marker string, blockMarkers []string) []finding {
	var findings []finding
	for index, line := range strings.Split(string(data), "\n") {
		stripped := stripQuoted(line)
		if strings.Contains(stripped, marker) {
			findings = append(findings, finding{path: path, line: index + 1, rule: "comment_in_code"})
			continue
		}
		for _, marker := range blockMarkers {
			if strings.Contains(stripped, marker) {
				findings = append(findings, finding{path: path, line: index + 1, rule: "comment_in_code"})
				break
			}
		}
	}
	return findings
}

func stripQuoted(line string) string {
	var output strings.Builder
	quote := byte(0)
	for i := 0; i < len(line); i++ {
		char := line[i]
		if quote != 0 {
			if char == '\\' && i+1 < len(line) {
				i++
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '"' || char == '\'' || char == '`' {
			quote = char
			continue
		}
		output.WriteByte(char)
	}
	return output.String()
}
