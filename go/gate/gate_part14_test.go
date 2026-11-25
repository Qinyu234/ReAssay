package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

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
				case strings.HasPrefix(raw, "http://"), strings.HasPrefix(raw,
					"https://"), strings.HasPrefix(raw, "mailto:"), strings.HasPrefix(raw, "#"):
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
					gateFail(gateFailArgs{t: t, file: relPath(t, root, path),
						line: lineNo, expected: fmt.Sprintf("relative link target exists: %s",
							target), actual: "target does not exist: " + err.Error(),
						fix: "point the link at a real file/directory, or restore the missing file"})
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
		gateFail(gateFailArgs{t: t, file: "go/**/*_test.go", line: 0,
			expected: "at least 3 func Fuzz functions across the repository",
			actual: fmt.Sprintf("found only %d: %v", len(targets),
				targets), fix: "add fuzz targets for parsers/paths/instructions/chain records"})
	}
}
