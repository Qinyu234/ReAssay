// cc.go — cyclomatic complexity (McCabe / CC) over Go sources.
//
// Standard library only; no dependency on radon/gocyclo. Run:
//   go run scripts/cc.go go/*.go
//
// This is a measurement and a warning, not a build gate: the main code is
// written by another agent, so a complex function is reported, not failed.
// Set CC_THRESHOLD to change the line, CC_ALL=1 to print every function.

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strconv"
)

type row struct {
	file string
	line int
	name string
	cc   int
}

func complexity(body *ast.BlockStmt) int {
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

func main() {
	threshold := 12
	if raw := os.Getenv("CC_THRESHOLD"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			threshold = parsed
		}
	}
	showAll := os.Getenv("CC_ALL") == "1"

	var rows []row
	fset := token.NewFileSet()
	for _, path := range os.Args[1:] {
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, "parse:", err)
			os.Exit(2)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			pos := fset.Position(fn.Pos())
			rows = append(rows, row{path, pos.Line, fn.Name.Name, complexity(fn.Body)})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].cc > rows[j].cc })

	over := 0
	for _, r := range rows {
		if r.cc > threshold {
			over++
		}
		if showAll || r.cc > threshold || r.cc >= 8 {
			flag := "  "
			if r.cc > threshold {
				flag = "!!"
			}
			fmt.Printf("%s %-26s %s:%-4d cc=%d\n", flag, r.name, r.file, r.line, r.cc)
		}
	}
	fmt.Printf("\n%d functions across %d files; %d above CC threshold %d\n",
		len(rows), len(os.Args)-1, over, threshold)
	if over > 0 {
		fmt.Println("WARN: complex functions are refactoring candidates, not test failures.")
	}
}
