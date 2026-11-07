package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Cyclomatic complexity (McCabe) over this package's own sources.
//
// It is a measurement, not a verdict: a complex function is a refactoring
// candidate, not a failed test. The report prints with -v, so shapes that grow are
// visible without adding a build gate someone will just raise.
//
// Same knobs as the old scripts/cc.go: CC_THRESHOLD (default 12), CC_ALL=1.

func TestCyclomaticComplexity(t *testing.T) {
	threshold := 12
	if raw := os.Getenv("CC_THRESHOLD"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			threshold = parsed
		}
	}
	showAll := os.Getenv("CC_ALL") == "1"

	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		file string
		line int
		name string
		cc   int
	}
	var rows []row
	files := 0
	fset := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		files++
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			// An init is a table built out of closures, not a function with
			// decisions of its own: counting the closures here would report the
			// whole capability table as one branchy blob. The capabilities are
			// reported where they are registered and tested.
			if fn.Name.Name == "init" {
				continue
			}
			rows = append(rows, row{path, fset.Position(fn.Pos()).Line, fn.Name.Name, cyclomatic(fn.Body)})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].cc != rows[j].cc {
			return rows[i].cc > rows[j].cc
		}
		return rows[i].name < rows[j].name
	})

	over := 0
	for _, r := range rows {
		if r.cc > threshold {
			over++
		}
		if showAll || r.cc > threshold || r.cc >= 8 {
			mark := "  "
			if r.cc > threshold {
				mark = "!!"
			}
			t.Logf("%s %-28s %s:%-4d cc=%d", mark, r.name, r.file, r.line, r.cc)
		}
	}
	t.Logf("%d functions across %d files; %d above CC threshold %d",
		len(rows), files, over, threshold)
}

// cyclomatic counts the decisions in one function body: 1 plus every branch, loop,
// select clause, non-default switch case, and short-circuit operator.
func cyclomatic(body *ast.BlockStmt) int {
	if body == nil {
		return 0
	}
	cc := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.CommClause:
			cc++
		case *ast.CaseClause:
			if x.List != nil { // a default clause adds no branch
				cc++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				cc++
			}
		}
		return true
	})
	return cc
}
