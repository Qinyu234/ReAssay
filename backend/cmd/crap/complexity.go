package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Function is one analysed declared function or method.
type Function struct {
	// Package is the Go import path the function belongs to.
	Package string `json:"package"`
	// File is the base name of the source file.
	File string `json:"file"`
	// Name is the display name: "Func" or "Recv.Method".
	Name string `json:"name"`
	// Line and EndLine bound the function body in the source file.
	Line    int `json:"line"`
	EndLine int `json:"end_line"`
	// CC is the cyclomatic complexity, always >= 1.
	CC int `json:"cc"`
}

// Display renders the function as "pkg.Func" for reports.
func (f Function) Display() string {
	pkg := f.Package
	if i := strings.LastIndexByte(pkg, '/'); i >= 0 {
		pkg = pkg[i+1:]
	}
	return pkg + "." + f.Name
}

// skipDirs are never descended into.
var skipDirs = map[string]struct{}{
	".git": {}, "testdata": {}, "vendor": {}, "node_modules": {}, ".idea": {},
}

// AnalyzeDir parses every non-test .go file under dir and returns one Function
// per declared function, with cyclomatic complexity computed in-process.
//
// module is the module path from go.mod; import paths are derived from it and
// the file's directory so they line up with the names in a coverage profile.
//
// exclude, when non-nil, drops source files whose slash-separated path matches.
func AnalyzeDir(dir, module string, exclude *regexp.Regexp) ([]Function, error) {
	var out []Function
	fset := token.NewFileSet()

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if _, skip := skipDirs[d.Name()]; skip && path != dir {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		relSlash := filepath.ToSlash(path)
		if exclude != nil && exclude.MatchString(relSlash) {
			return nil
		}

		file, parseErr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if parseErr != nil {
			return fmt.Errorf("parse %s: %w", path, parseErr)
		}

		pkg := importPathFor(filepath.Dir(path), dir, module)
		base := filepath.Base(path)
		out = append(out, functionsInFile(fset, file, pkg, base)...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Package != out[j].Package {
			return out[i].Package < out[j].Package
		}
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out, nil
}

// importPathFor turns a directory into a Go import path relative to the module
// root. root is the analysis root (normally the module root).
func importPathFor(pkgDir, root, module string) string {
	rel, err := filepath.Rel(root, pkgDir)
	if err != nil || rel == "." || rel == "" {
		return module
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		// Directory outside the analysis root: synthesise a stable name from the
		// base so the report is still readable.
		return module + "/" + filepath.Base(pkgDir)
	}
	return module + "/" + rel
}

// functionsInFile extracts the declared functions of one parsed file.
func functionsInFile(fset *token.FileSet, file *ast.File, pkg, filename string) []Function {
	var out []Function
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		out = append(out, Function{
			Package: pkg,
			File:    filename,
			Name:    funcName(fn),
			Line:    fset.Position(fn.Body.Lbrace).Line,
			EndLine: fset.Position(fn.Body.Rbrace).Line,
			CC:      CyclomaticComplexity(fn.Body),
		})
	}
	return out
}

// funcName renders "Func" for a top-level function and "Recv.Method" for a
// method, using the base type name (so a pointer receiver still reads as Node).
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	return receiverName(fn.Recv.List[0].Type) + "." + fn.Name.Name
}

// receiverName unwraps pointer, generic and qualified receiver types down to a
// bare identifier.
func receiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.IndexExpr:
		return receiverName(t.X)
	case *ast.IndexListExpr:
		return receiverName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.ParenExpr:
		return receiverName(t.X)
	}
	return "?"
}

// CyclomaticComplexity returns the v1 cyclomatic complexity of a function body,
// using exactly the rule github.com/fzipp/gocyclo uses: start at 1, then add one
// for each if, for, range, and each && or ||; then add one for each `case`
// clause that has at least one expression, and each `select` communication
// clause with at least one expression.
//
// The `default:` clause and a bare `case <-done:` are NOT counted, because they
// add no predicate -- gocyclo ignores them and so must we, or the two tools
// disagree by one on every switch and the differential test
// (TestAgainstGocyclo) fails. Counting is done over the AST rather than by line
// scanning, so a case inside a nested switch is attributed where it appears.
func CyclomaticComplexity(body *ast.BlockStmt) int {
	if body == nil {
		return 1
	}
	cc := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			cc++
		case *ast.CaseClause:
			// A default clause has an empty expression list.
			if len(t.List) > 0 {
				cc++
			}
		case *ast.CommClause:
			// `default:` in a select has no communication statement.
			if t.Comm != nil {
				cc++
			}
		case *ast.BinaryExpr:
			if t.Op == token.LAND || t.Op == token.LOR {
				cc++
			}
		}
		return true
	})
	return cc
}

// ModulePath reads the module path from go.mod in dir. It fails loudly rather
// than guessing, because a wrong module path silently unmatches every coverage
// entry and would report every function as uncovered.
func ModulePath(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(rest), nil
		}
	}
	return "", fmt.Errorf("no module directive in %s/go.mod", dir)
}
