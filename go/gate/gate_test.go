package gate

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"reassay/world"
)

var skipDirs = map[string]bool{
	".git":         true,
	".tools":       true,
	".tmp":         true,
	".scratch":     true,
	".reassay":     true,
	"node_modules": true,
	"archive":      true,
}

var textExts = map[string]bool{
	".md":   true,
	".go":   true,
	".js":   true,
	".ps1":  true,
	".css":  true,
	".html": true,
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("cannot find the current directory: %v", err)
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "go", "go.mod")); err == nil && !info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no repository root containing go/go.mod found walking up from %s", dir)
		}
		dir = parent
	}
}

func relPath(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func gateFail(t *testing.T, file string, line int, expected, actual, fix string) {
	t.Helper()
	loc := file
	if line > 0 {
		loc = fmt.Sprintf("%s:%d", file, line)
	}
	t.Errorf("\nfile: %s\nexpected: %s\nactual: %s\nhow to fix: %s", loc, expected, actual, fix)
}

func walkRepo(t *testing.T, root string, fn func(path string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		fn(path)
		return nil
	})
	if err != nil {
		t.Fatalf("cannot walk the repository: %v", err)
	}
}

func eachLine(text string, fn func(lineNo int, line string)) {
	for i, line := range strings.Split(text, "\n") {
		fn(i+1, strings.TrimSuffix(line, "\r"))
	}
}

func Test01CoreDocsExist(t *testing.T) {
	root := repoRoot(t)
	files := []string{
		"README_zh.md",
		"docs/ARCHITECTURE.md",
		"docs/CONTRACTS.md",
		"docs/OBSERVABILITY_AND_EVALUATION.md",
	}
	for _, name := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		info, err := os.Stat(path)
		if err != nil {
			gateFail(t, name, 0, "file exists", "missing or unreadable: "+err.Error(),
				"ensure the core architecture documentation files and README_zh.md exist")
			continue
		}
		if info.IsDir() {
			gateFail(t, name, 0, "regular file", "is a directory", "turn that path into a regular file")
		}
	}
}

var staleNameRE = regexp.MustCompile(`\b(?:modeld|contextd|hostd)\b`)

func Test02NoStaleServiceNames(t *testing.T) {
	root := repoRoot(t)
	gateDir := filepath.Join(root, "go", "gate") + string(os.PathSeparator)
	walkRepo(t, root, func(path string) {
		if strings.HasPrefix(path, gateDir) {
			return
		}
		if !textExts[strings.ToLower(filepath.Ext(path))] {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			gateFail(t, relPath(t, root, path), 0, "file is readable", err.Error(), "check file permissions or whether it is in the scan scope")
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			hit := staleNameRE.FindString(line)
			if hit == "" {
				return
			}
			gateFail(t, relPath(t, root, path), lineNo,
				"the standalone words modeld / contextd / hostd no longer appear",
				fmt.Sprintf("found %q: %s", hit, strings.TrimSpace(line)),
				"use the current service names modelserver and projectserver/mcpserver")
		})
	})
}

func Test03InstructionVocabularyCount(t *testing.T) {
	kinds := world.Kinds()
	total, fsKinds, extKinds := len(kinds), 0, 0
	for _, kind := range kinds {
		switch {
		case strings.HasPrefix(string(kind), "fs."):
			fsKinds++
		case strings.HasPrefix(string(kind), "ext."):
			extKinds++
		}
	}
	if total != 17 {
		gateFail(t, "go/world/instruction.go", 55,
			"world.Kinds() returns 17 instruction kinds",
			fmt.Sprintf("actually %d kinds: %v", total, kinds),
			"when adding/removing a Kind, update world.Kinds(), docs/ARCHITECTURE.md, and inverses together")
	}
	if fsKinds != 15 {
		gateFail(t, "go/world/instruction.go", 55,
			"15 fs.* atomic filesystem operations",
			fmt.Sprintf("actually %d kinds: %v", fsKinds, kinds),
			"adding/removing filesystem operations requires updating the vocabulary and docs together")
	}
	if extKinds != 2 {
		gateFail(t, "go/world/instruction.go", 55,
			"2 ext.* external effects",
			fmt.Sprintf("actually %d kinds: %v", extKinds, kinds),
			"ext.effect and ext.effect_undo must come in pairs")
	}
}

type depRule struct {
	pkg            string
	denyReassay    bool
	allowedReassay map[string]bool
	forbidden      map[string]bool
	desc           string
}

func Test04DependencyDirections(t *testing.T) {
	root := repoRoot(t)
	rules := []depRule{
		{
			pkg:         "world",
			denyReassay: true,
			desc:        "world must not import any reassay/* package (it is one of the lowest layers of the dependency graph)",
		},
		{
			pkg:            "kernel",
			allowedReassay: map[string]bool{"reassay/world": true, "reassay/hlc": true},
			desc:           "kernel may import only world and hlc from reassay/*",
		},
		{
			pkg:            "llm",
			allowedReassay: map[string]bool{"reassay/telemetry": true},
			desc:           "llm may import only telemetry (to inject the W3C traceparent); all other reassay/* packages are forbidden",
		},
		{
			pkg: "modelserver",
			forbidden: map[string]bool{
				"reassay/world":      true,
				"reassay/fsman":      true,
				"reassay/filesystem": true,
				"reassay/bash":       true,
				"reassay/codemode":   true,
			},
			desc: "modelserver may own Session persistence but must not import filesystem execution packages",
		},
		{
			pkg: "mcpserver",
			forbidden: map[string]bool{
				"reassay/fsman":         true,
				"reassay/filesystem":    true,
				"reassay/bash":          true,
				"reassay/agent":         true,
				"reassay/perm":          true,
				"reassay/reversibility": true,
				"reassay/kernel":        true,
			},
			desc: "mcpserver must not import fsman/filesystem/bash/agent/perm/reversibility/kernel (execution goes through executor only)",
		},
		{
			pkg: "executor",
			allowedReassay: map[string]bool{
				"reassay/world":         true,
				"reassay/kernel":        true,
				"reassay/hlc":           true,
				"reassay/filesystem":    true,
				"reassay/bash":          true,
				"reassay/agent":         true,
				"reassay/perm":          true,
				"reassay/reversibility": true,
				"reassay/auth":          true,
				"reassay/llm":           true,
				"reassay/telemetry":     true,
			},
			desc: "executor may import only world/kernel/hlc/filesystem/bash/agent/perm/reversibility/auth/llm/telemetry from reassay/*; it must not import store/modelserver/mcpserver/configuration",
		},
		{
			pkg:         "store",
			denyReassay: true,
			desc:        "store must not import any reassay/* package (persistence does not depend back on upper layers)",
		},
	}

	for _, rule := range rules {
		dir := filepath.Join(root, "go", rule.pkg)
		imports := collectImports(t, dir)
		var reassayImports, bad []string
		for _, imp := range imports {
			if imp == "reassay" || strings.HasPrefix(imp, "reassay/") {
				reassayImports = append(reassayImports, imp)
			}
			switch {
			case rule.forbidden[imp]:
				bad = append(bad, imp)
			case rule.denyReassay && (imp == "reassay" || strings.HasPrefix(imp, "reassay/")):
				bad = append(bad, imp)
			case rule.allowedReassay != nil &&
				(imp == "reassay" || strings.HasPrefix(imp, "reassay/")):
				if !rule.allowedReassay[imp] {
					bad = append(bad, imp)
				}
			}
		}
		if len(bad) > 0 {
			sort.Strings(bad)
			gateFail(t, "go/"+rule.pkg, 0, rule.desc,
				fmt.Sprintf("forbidden imports: %v; all imports of this package: %v; reassay/* among them: %v",
					bad, imports, reassayImports),
				"move cross-layer dependencies into cmd/ assembly, or reverse to an allowed direction; do not import upper layers from library packages")
		} else {
			t.Logf("%s: import direction OK (reassay/*: %v)", rule.pkg, reassayImports)
		}
	}
}

func collectImports(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read directory %s: %v", dir, err)
	}
	set := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("cannot parse imports in %s: %v", path, err)
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("import path in %s is not a valid string: %v", path, err)
			}
			set[imp] = true
		}
	}
	imports := make([]string, 0, len(set))
	for imp := range set {
		imports = append(imports, imp)
	}
	sort.Strings(imports)
	return imports
}

var markdownLinkRE = regexp.MustCompile(`\]\(([^)]+)\)`)

func Test05MarkdownLinksResolve(t *testing.T) {
	root := repoRoot(t)
	walkRepo(t, root, func(path string) {
		if strings.ToLower(filepath.Ext(path)) != ".md" {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			for _, m := range markdownLinkRE.FindAllStringSubmatch(line, -1) {
				raw := strings.TrimSpace(m[1])
				if raw == "" {
					continue
				}
				if strings.HasPrefix(raw, "<") && strings.HasSuffix(raw, ">") {
					raw = strings.TrimSpace(raw[1 : len(raw)-1])
				}
				if i := strings.IndexAny(raw, " \t"); i >= 0 {
					raw = raw[:i]
				}
				switch {
				case strings.HasPrefix(raw, "http://"),
					strings.HasPrefix(raw, "https://"),
					strings.HasPrefix(raw, "mailto:"),
					strings.HasPrefix(raw, "#"):
					continue
				}
				target := raw
				if i := strings.IndexByte(target, '#'); i >= 0 {
					target = target[:i]
				}
				if i := strings.IndexByte(target, '?'); i >= 0 {
					target = target[:i]
				}
				if target == "" {
					continue
				}
				target = strings.ReplaceAll(target, "%20", " ")
				if strings.HasPrefix(target, "/") {
					continue
				}
				dest := filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
				if _, err := os.Stat(dest); err != nil {
					gateFail(t, relPath(t, root, path), lineNo,
						fmt.Sprintf("relative link target exists: %s", target),
						"target does not exist: "+err.Error(),
						"point the link at a real file/directory, or restore the missing file")
				}
			}
		})
	})
}

var fuzzFuncRE = regexp.MustCompile(`(?m)^func\s+(Fuzz[A-Za-z0-9_]*)\s*\(`)

func Test06FuzzTargetsExist(t *testing.T) {
	root := repoRoot(t)
	targets := make([]string, 0)
	walkRepo(t, root, func(path string) {
		if !strings.HasSuffix(path, "_test.go") {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			if m := fuzzFuncRE.FindStringSubmatch(line); m != nil {
				targets = append(targets, fmt.Sprintf("%s (%s:%d)", m[1], relPath(t, root, path), lineNo))
			}
		})
	})
	for _, target := range targets {
		t.Logf("fuzz target: %s", target)
	}
	if len(targets) < 3 {
		gateFail(t, "go/**/*_test.go", 0,
			"at least 3 func Fuzz functions across the repository",
			fmt.Sprintf("found only %d: %v", len(targets), targets),
			"add fuzz targets for parsers/paths/instructions/chain records")
	}
}
