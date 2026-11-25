package linelint

import (
	"fmt"
	"go/ast"
	"go/token"
)

func checkComplexity(source *goSource) []Finding {
	findings := make([]Finding, 0)
	ast.Inspect(source.File, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			findings = append(findings, complexityFinding(source, node)...)
		}
		return true
	})
	return findings
}

func complexityFinding(source *goSource, node ast.Node) []Finding {
	body := functionBody(node)
	complexity := complexityOf(body)
	if complexity <= MaxComplexity {
		return nil
	}
	crap := complexity*complexity + complexity
	message := fmt.Sprintf("cyclomatic complexity %d gives CRAP %d; maximum CRAP is %d", complexity, crap, MaxCRAP)
	pos := functionPosition(node)
	return []Finding{newGoFinding(RuleComplexity, source.Path, pos, source.fset(), message)}
}

func functionBody(node ast.Node) *ast.BlockStmt {
	switch function := node.(type) {
	case *ast.FuncDecl:
		return function.Body
	case *ast.FuncLit:
		return function.Body
	}
	return nil
}

func functionPosition(node ast.Node) token.Pos {
	switch function := node.(type) {
	case *ast.FuncDecl:
		return function.Name.Pos()
	case *ast.FuncLit:
		return function.Pos()
	}
	return token.NoPos
}

func complexityOf(node ast.Node) int {
	complexity := 1
	ast.Inspect(node, func(current ast.Node) bool {
		if _, ok := current.(*ast.FuncLit); ok {
			return false
		}
		complexity += constructCount(current)
		return true
	})
	return complexity
}
