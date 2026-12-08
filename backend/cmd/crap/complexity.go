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

type Function struct {
	Package string `json:"package"`

	File string `json:"file"`

	Name string `json:"name"`

	Line    int `json:"line"`
	EndLine int `json:"end_line"`

	CC int `json:"cc"`
}

func (f Function) Display() string {
	pkg := f.Package
	if i := strings.LastIndexByte(pkg, '/'); i >= 0 {
		pkg = pkg[i+1:]
	}
	return pkg + "." + f.Name
}

var skipDirs = map[string]struct{}{
	".git": {}, "testdata": {}, "vendor": {}, "node_modules": {}, ".idea": {},
}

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

func importPathFor(pkgDir, root, module string) string {
	rel, err := filepath.Rel(root, pkgDir)
	if err != nil || rel == "." || rel == "" {
		return module
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {

		return module + "/" + filepath.Base(pkgDir)
	}
	return module + "/" + rel
}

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

func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	return receiverName(fn.Recv.List[0].Type) + "." + fn.Name.Name
}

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

			if len(t.List) > 0 {
				cc++
			}
		case *ast.CommClause:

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
