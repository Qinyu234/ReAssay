package filesystem

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
)

type HardLink struct {
	RelPath  string `json:"rel_path"`
	Relation string `json:"relation"`
}

type SymbolAnalysis struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Signature  string   `json:"signature"`
	StartLine  int      `json:"start_line"`
	EndLine    int      `json:"end_line"`
	ParamCount int      `json:"param_count"`
	Complexity int      `json:"complexity"`
	Callers    []string `json:"callers,omitempty"`
	Callees    []string `json:"callees,omitempty"`
	Refs       []string `json:"refs,omitempty"`
}

type FileAnalysis struct {
	RelPath   string           `json:"rel_path"`
	State     PathState        `json:"state"`
	HardLinks []HardLink       `json:"hard_links"`
	Symbols   []SymbolAnalysis `json:"symbols"`
}

type analyzedFile struct {
	Path    string `json:"path"`
	Data    []byte
	Info    fs.FileInfo
	Symbols []SymbolAnalysis
}

func AnalyzeFile(ctx context.Context, root *os.Root, relPath string) (FileAnalysis, error) {
	if root == nil {
		return FileAnalysis{}, ErrPathUnsafe
	}
	cleaned, err := ValidatePath(relPath, false)
	if err != nil {
		return FileAnalysis{}, err
	}
	engine := &Engine{root: root, cwd: ".", readSet: make(map[string]PathState), mutated: make(map[string]bool)}
	state, err := engine.State(cleaned)
	if err != nil {
		return FileAnalysis{}, err
	}
	if !state.Exists || state.Kind != "file" {
		return FileAnalysis{}, ErrPathUnsafe
	}
	files := make([]analyzedFile, 0)
	err = fs.WalkDir(root.FS(), ".", func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if _, err := ValidatePath(filePath, false); err != nil {
			return nil
		}
		data, err := root.ReadFile(filePath)
		if err != nil || len(data) > 8<<20 {
			return ErrTooLarge
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		files = append(files, analyzedFile{Path: filePath, Data: data, Info: info, Symbols: parseSymbols(filePath, data)})
		return nil
	})
	if err != nil {
		return FileAnalysis{}, err
	}
	analysis := FileAnalysis{RelPath: cleaned, State: state, HardLinks: make([]HardLink, 0), Symbols: make([]SymbolAnalysis, 0)}
	for _, file := range files {
		if file.Path == cleaned {
			analysis.Symbols = append(analysis.Symbols, file.Symbols...)
			continue
		}
		info, err := root.Stat(file.Path)
		if err != nil {
			return FileAnalysis{}, err
		}
		targetInfo, err := root.Stat(cleaned)
		if err != nil {
			return FileAnalysis{}, err
		}
		if os.SameFile(info, targetInfo) {
			analysis.HardLinks = append(analysis.HardLinks, HardLink{RelPath: file.Path, Relation: "co_mutated"})
		}
		if importsFile(file.Data, file.Path, cleaned) {
			analysis.HardLinks = append(analysis.HardLinks, HardLink{RelPath: file.Path, Relation: "direct_import"})
		}
		if importsFile(mustReadRoot(root, cleaned), cleaned, file.Path) {
			analysis.HardLinks = append(analysis.HardLinks, HardLink{RelPath: file.Path, Relation: "imported_by"})
		}
		if pairedFile(file.Path, cleaned) {
			analysis.HardLinks = append(analysis.HardLinks, HardLink{RelPath: file.Path, Relation: "paired_test"})
		}
	}
	populateReferences(&analysis, files)
	sort.Slice(analysis.HardLinks, func(left, right int) bool {
		if analysis.HardLinks[left].RelPath == analysis.HardLinks[right].RelPath {
			return analysis.HardLinks[left].Relation < analysis.HardLinks[right].Relation
		}
		return analysis.HardLinks[left].RelPath < analysis.HardLinks[right].RelPath
	})
	return analysis, nil
}

func parseSymbols(filePath string, data []byte) []SymbolAnalysis {
	lines := strings.Split(string(data), "\n")
	patterns := []struct {
		Kind       string
		Expression *regexp.Regexp
	}{
		{Kind: "func", Expression: regexp.MustCompile(`(?m)^func\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)`)},
		{Kind: "func", Expression: regexp.MustCompile(`(?m)^(?:export\s+)?(?:async\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*\(([^)]*)\)`)},
		{Kind: "type", Expression: regexp.MustCompile(`(?m)^type\s+([A-Za-z_][A-Za-z0-9_]*)\s+(?:struct|interface)\b`)},
		{Kind: "type", Expression: regexp.MustCompile(`(?m)^(?:export\s+)?(?:class|interface|type)\s+([A-Za-z_$][A-Za-z0-9_$]*)`)},
		{Kind: "const", Expression: regexp.MustCompile(`(?m)^(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=`)},
		{Kind: "func", Expression: regexp.MustCompile(`(?m)^def\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)`)},
		{Kind: "type", Expression: regexp.MustCompile(`(?m)^class\s+([A-Za-z_][A-Za-z0-9_]*)\s*[:(]`)},
	}
	symbols := make([]SymbolAnalysis, 0)
	seen := make(map[string]bool)
	for _, definition := range patterns {
		for _, match := range definition.Expression.FindAllStringSubmatchIndex(string(data), -1) {
			name := string(data[match[2]:match[3]])
			if seen[name] {
				continue
			}
			seen[name] = true
			startLine := strings.Count(string(data[:match[0]]), "\n") + 1
			endLine := symbolEndLine(lines, startLine)
			parameters := ""
			if len(match) > 4 && match[4] >= 0 {
				parameters = string(data[match[4]:match[5]])
			}
			paramCount := 0
			if strings.TrimSpace(parameters) != "" {
				paramCount = strings.Count(parameters, ",") + 1
			}
			signature := strings.TrimSpace(lines[startLine-1])
			body := strings.Join(lines[startLine-1:endLine], "\n")
			complexity := 1
			for _, token := range []string{"if ", "for ", "while ", "case ", "&&", "||", " elif ", "catch ("} {
				complexity += strings.Count(body, token)
			}
			symbols = append(symbols, SymbolAnalysis{Name: name, Kind: definition.Kind, Signature: signature, StartLine: startLine, EndLine: endLine, ParamCount: paramCount, Complexity: complexity})
		}
	}
	sort.Slice(symbols, func(left, right int) bool { return symbols[left].StartLine < symbols[right].StartLine })
	return symbols
}

func symbolEndLine(lines []string, start int) int {
	depth := 0
	opened := false
	for index := start - 1; index < len(lines); index++ {
		line := lines[index]
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		opened = opened || strings.Contains(line, "{")
		if opened && depth <= 0 {
			return index + 1
		}
		if strings.HasPrefix(strings.TrimSpace(line), "def ") || strings.HasPrefix(strings.TrimSpace(line), "class ") {
			if index > start-1 && len(strings.TrimSpace(line)) > 0 {
				return index
			}
		}
	}
	if start < len(lines) {
		return start
	}
	return len(lines)
}

func populateReferences(analysis *FileAnalysis, files []analyzedFile) {
	for symbolIndex := range analysis.Symbols {
		symbol := &analysis.Symbols[symbolIndex]
		callers := make(map[string]bool)
		callees := make(map[string]bool)
		refs := make([]string, 0)
		for _, file := range files {
			lines := strings.Split(string(file.Data), "\n")
			for lineIndex, line := range lines {
				if !strings.Contains(line, symbol.Name) {
					continue
				}
				refs = append(refs, fmt.Sprintf("%s:%d", file.Path, lineIndex+1))
				if !strings.Contains(line, symbol.Name+"(") {
					continue
				}
				for _, candidate := range file.Symbols {
					if candidate.StartLine <= lineIndex+1 && lineIndex+1 <= candidate.EndLine && candidate.Name != symbol.Name {
						callers[candidate.Name] = true
					}
				}
				if file.Path == analysis.RelPath && symbol.StartLine <= lineIndex+1 && lineIndex+1 <= symbol.EndLine {
					for _, candidate := range analysis.Symbols {
						if candidate.Name != symbol.Name && strings.Contains(line, candidate.Name+"(") {
							callees[candidate.Name] = true
						}
					}
				}
			}
		}
		for caller := range callers {
			symbol.Callers = append(symbol.Callers, caller)
		}
		for callee := range callees {
			symbol.Callees = append(symbol.Callees, callee)
		}
		symbol.Refs = uniqueSorted(refs)
		symbol.Callers = uniqueSorted(symbol.Callers)
		symbol.Callees = uniqueSorted(symbol.Callees)
	}
}

func importsFile(source []byte, sourcePath, targetPath string) bool {
	text := string(source)
	targetBase := strings.TrimSuffix(path.Base(targetPath), path.Ext(targetPath))
	targetRel := strings.TrimSuffix(targetPath, path.Ext(targetPath))
	for _, token := range []string{"\"" + targetBase + "\"", "'" + targetBase + "'", "\"./" + targetBase + "\"", "'./" + targetBase + "'", "\"" + targetRel + "\"", "'" + targetRel + "'"} {
		if strings.Contains(text, token) {
			return true
		}
	}
	return false
}

func pairedFile(left, right string) bool {
	left = strings.TrimSuffix(path.Base(left), path.Ext(left))
	right = strings.TrimSuffix(path.Base(right), path.Ext(right))
	return strings.TrimSuffix(left, "_test") == right || strings.TrimSuffix(right, "_test") == left || strings.TrimSuffix(left, ".test") == right || strings.TrimSuffix(right, ".test") == left || strings.TrimSuffix(left, ".spec") == right || strings.TrimSuffix(right, ".spec") == left
}

func uniqueSorted(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	sort.Strings(values)
	output := values[:0]
	for _, value := range values {
		if len(output) == 0 || output[len(output)-1] != value {
			output = append(output, value)
		}
	}
	return output
}

func mustReadRoot(root *os.Root, value string) []byte {
	data, _ := root.ReadFile(value)
	return data
}
