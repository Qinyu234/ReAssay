package commentlint

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

type Finding struct {
	Path   string
	Line   int
	Column int
	Text   string
}

var excludedDirs = map[string]bool{
	".git":         true,
	".tmp":         true,
	".tools":       true,
	".scratch":     true,
	"node_modules": true,
	"dist":         true,
	"vendor":       true,
	"archive":      true,
}

var sourceExts = map[string]bool{
	".go":   true,
	".js":   true,
	".css":  true,
	".html": true,
	".dfy":  true,
	".ps1":  true,
}

var directiveRE = regexp.MustCompile(`^[ \t]*//go:(build|embed)\b`)

func Scan(root string) ([]Finding, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("解析根目录失败: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("读取根目录失败: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("根路径不是目录: %s", absRoot)
	}

	paths := make([]string, 0)
	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != absRoot && excludedDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if sourceExts[strings.ToLower(filepath.Ext(path))] {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("遍历目录失败: %w", err)
	}
	sort.Strings(paths)

	findings := make([]Finding, 0)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取文件失败 %s: %w", path, err)
		}
		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		ext := strings.ToLower(filepath.Ext(path))
		var fileFindings []Finding
		switch ext {
		case ".go":
			fileFindings, err = scanGo(rel, data)
			if err != nil {
				return nil, err
			}
		case ".js":
			fileFindings = scanJS(rel, data)
		case ".css":
			fileFindings = scanCSS(rel, data)
		case ".html":
			fileFindings = scanHTML(rel, data)
		case ".dfy":
			fileFindings = scanDafny(rel, data)
		case ".ps1":
			fileFindings = scanPowerShell(rel, data)
		}
		findings = append(findings, fileFindings...)
	}
	return findings, nil
}

func scanGo(path string, data []byte) ([]Finding, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, data, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("解析 Go 文件失败 %s: %w", path, err)
	}
	tokenFile := fset.File(file.Pos())
	if tokenFile == nil {
		return nil, fmt.Errorf("解析 Go 文件失败 %s: 文件位置无效", path)
	}
	findings := make([]Finding, 0, len(file.Comments))
	for _, group := range file.Comments {
		start := tokenFile.Offset(group.Pos())
		end := tokenFile.Offset(group.End())
		if start < 0 || end > len(data) || start >= end {
			continue
		}
		raw := string(data[start:end])
		if allDirectives(raw) {
			continue
		}
		position := fset.Position(group.Pos())
		findings = append(findings, Finding{
			Path:   path,
			Line:   position.Line,
			Column: position.Column,
			Text:   cleanText(raw),
		})
	}
	return findings, nil
}

func allDirectives(raw string) bool {
	raw = normalizeNewlines(raw)
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		if !directiveRE.MatchString(strings.TrimSuffix(line, "\r")) {
			return false
		}
	}
	return len(lines) > 0
}

func scanJS(path string, data []byte) []Finding {
	findings := make([]Finding, 0)
	for i := 0; i < len(data); {
		switch {
		case data[i] == '\'':
			i = skipQuoted(data, i, '\'')
		case data[i] == '"':
			i = skipQuoted(data, i, '"')
		case data[i] == '`':
			i = skipQuoted(data, i, '`')
		case data[i] == '/' && i+1 < len(data) && data[i+1] == '/':
			start := i
			i += 2
			for i < len(data) && data[i] != '\n' {
				i++
			}
			findings = append(findings, newFinding(path, data, start, i))
		case data[i] == '/' && i+1 < len(data) && data[i+1] == '*':
			start := i
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			if i+1 < len(data) {
				i += 2
			} else {
				i = len(data)
			}
			findings = append(findings, newFinding(path, data, start, i))
		default:
			i++
		}
	}
	return findings
}

func scanCSS(path string, data []byte) []Finding {
	findings := make([]Finding, 0)
	for i := 0; i < len(data); {
		switch {
		case data[i] == '\'':
			i = skipQuoted(data, i, '\'')
		case data[i] == '"':
			i = skipQuoted(data, i, '"')
		case data[i] == '/' && i+1 < len(data) && data[i+1] == '*':
			start := i
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			if i+1 < len(data) {
				i += 2
			} else {
				i = len(data)
			}
			findings = append(findings, newFinding(path, data, start, i))
		default:
			i++
		}
	}
	return findings
}

func scanHTML(path string, data []byte) []Finding {
	findings := make([]Finding, 0)
	for i := 0; i < len(data); {
		if i+4 <= len(data) && string(data[i:i+4]) == "<!--" {
			start := i
			end := -1
			for j := i + 4; j+3 <= len(data); j++ {
				if string(data[j:j+3]) == "-->" {
					end = j + 3
					break
				}
			}
			if end < 0 {
				end = len(data)
			}
			findings = append(findings, newFinding(path, data, start, end))
			i = end
			continue
		}
		i++
	}
	return findings
}

func scanDafny(path string, data []byte) []Finding {
	findings := make([]Finding, 0)
	for i := 0; i < len(data); {
		switch {
		case data[i] == '"' && i > 0 && data[i-1] == '@':
			i = skipVerbatim(data, i)
		case data[i] == '\'':
			i = skipQuoted(data, i, '\'')
		case data[i] == '"':
			i = skipQuoted(data, i, '"')
		case data[i] == '/' && i+1 < len(data) && data[i+1] == '/':
			start := i
			i += 2
			for i < len(data) && data[i] != '\n' {
				i++
			}
			findings = append(findings, newFinding(path, data, start, i))
		case data[i] == '/' && i+1 < len(data) && data[i+1] == '*':
			start := i
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			if i+1 < len(data) {
				i += 2
			} else {
				i = len(data)
			}
			findings = append(findings, newFinding(path, data, start, i))
		default:
			i++
		}
	}
	return findings
}

func skipQuoted(data []byte, start int, quote byte) int {
	i := start + 1
	for i < len(data) {
		if data[i] == '\\' {
			i += 2
			continue
		}
		if data[i] == quote {
			return i + 1
		}
		i++
	}
	return len(data)
}

func skipVerbatim(data []byte, start int) int {
	i := start + 1
	for i < len(data) {
		if data[i] == '"' {
			if i+1 < len(data) && data[i+1] == '"' {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return len(data)
}

func scanPowerShell(path string, data []byte) []Finding {
	findings, openQuote := scanPowerShellLines(path, data, true)
	if openQuote {
		findings, _ = scanPowerShellLines(path, data, false)
	}
	return findings
}

func scanPowerShellLines(path string, data []byte, multiline bool) ([]Finding, bool) {
	findings := make([]Finding, 0)
	lineStart := 0
	lineNumber := 0
	inBlock := false
	blockStart := 0
	hereEnd := ""
	var quote byte
	prevBoundary := true
	for lineStart <= len(data) {
		lineEnd := lineStart
		for lineEnd < len(data) && data[lineEnd] != '\n' {
			lineEnd++
		}
		textEnd := lineEnd
		if textEnd > lineStart && data[textEnd-1] == '\r' {
			textEnd--
		}
		text := string(data[lineStart:textEnd])
		prevBoundary = true
		if lineNumber == 0 && strings.HasPrefix(text, "#!") {
			lineStart = lineEnd + 1
			lineNumber++
			continue
		}
		i := 0
		if hereEnd != "" {
			if !strings.HasPrefix(text, hereEnd) {
				lineStart = lineEnd + 1
				lineNumber++
				continue
			}
			i = len(hereEnd)
			hereEnd = ""
		}
		if inBlock {
			idx := strings.Index(text, "#>")
			if idx < 0 {
				lineStart = lineEnd + 1
				lineNumber++
				continue
			}
			findings = append(findings, newFinding(path, data, blockStart, lineStart+idx+2))
			inBlock = false
			i = idx + 2
		}
		if quote != 0 {
			end, closed := findPowerShellQuoteEnd(text, 0, quote)
			if !closed {
				lineStart = lineEnd + 1
				lineNumber++
				continue
			}
			quote = 0
			i = end
		}
		for i < len(text) {
			if text[i] == '$' && i+1 < len(text) && text[i+1] == '{' {
				idx := strings.IndexByte(text[i+2:], '}')
				if idx < 0 {
					i = len(text)
				} else {
					i = i + 2 + idx + 1
				}
				prevBoundary = false
				continue
			}
			if i+1 < len(text) && text[i] == '<' && text[i+1] == '#' {
				start := lineStart + i
				idx := strings.Index(text[i+2:], "#>")
				if idx < 0 {
					inBlock = true
					blockStart = start
					i = len(text)
					continue
				}
				end := lineStart + i + 2 + idx + 2
				findings = append(findings, newFinding(path, data, start, end))
				i = i + 2 + idx + 2
				prevBoundary = true
				continue
			}
			switch text[i] {
			case '\'', '"':
				end, closed := findPowerShellQuoteEnd(text, i+1, text[i])
				if !closed && multiline {
					quote = text[i]
					i = len(text)
					continue
				}
				i = end
				prevBoundary = true
			case '@':
				if i+1 < len(text) && (text[i+1] == '\'' || text[i+1] == '"') &&
					strings.TrimSpace(text[i+2:]) == "" {
					hereEnd = string(text[i+1]) + "@"
					i = len(text)
					continue
				}
				prevBoundary = false
				i++
			case '#':
				if prevBoundary {
					findings = append(findings, newFinding(path, data, lineStart+i, textEnd))
					i = len(text)
					continue
				}
				prevBoundary = false
				i++
			default:
				prevBoundary = endsPowerShellToken(text[i])
				i++
			}
		}
		lineStart = lineEnd + 1
		lineNumber++
	}
	if inBlock {
		findings = append(findings, newFinding(path, data, blockStart, len(data)))
	}
	if quote != 0 {
		return findings, true
	}
	return findings, false
}

func findPowerShellQuoteEnd(text string, from int, quote byte) (int, bool) {
	i := from
	for i < len(text) {
		if quote == '"' {
			if text[i] == '`' {
				i += 2
				continue
			}
			if text[i] == '"' {
				return i + 1, true
			}
			i++
			continue
		}
		if text[i] == '\'' {
			if i+1 < len(text) && text[i+1] == '\'' {
				i += 2
				continue
			}
			return i + 1, true
		}
		i++
	}
	return len(text), false
}

func endsPowerShellToken(c byte) bool {
	switch c {
	case ' ', '\t', ';', '|', '&', '(', '{', ')', '}', ']', ',':
		return true
	}
	return false
}

func newFinding(path string, data []byte, start, end int) Finding {
	if end > len(data) {
		end = len(data)
	}
	line, column := lineColumn(data, start)
	return Finding{
		Path:   path,
		Line:   line,
		Column: column,
		Text:   cleanText(string(data[start:end])),
	}
}

func lineColumn(data []byte, offset int) (int, int) {
	line, column := 1, 1
	if offset > len(data) {
		offset = len(data)
	}
	for i := 0; i < offset; i++ {
		if data[i] == '\n' {
			line++
			column = 1
			continue
		}
		column++
	}
	return line, column
}

func normalizeNewlines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

func cleanText(text string) string {
	text = normalizeNewlines(text)
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > 160 {
		text = string([]rune(text)[:160])
	}
	return text
}
