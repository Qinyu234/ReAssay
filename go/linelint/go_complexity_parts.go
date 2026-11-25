package linelint

import (
	"go/ast"
	"go/token"
)

func constructCount(node ast.Node) int {
	return ifCount(node) + loopCount(node) + caseCount(node) + commCount(node) + logicCount(node)
}

func ifCount(node ast.Node) int {
	if _, ok := node.(*ast.IfStmt); ok {
		return 1
	}
	return 0
}

func loopCount(node ast.Node) int {
	switch node.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return 1
	default:
		return 0
	}
}

func caseCount(node ast.Node) int {
	branch, ok := node.(*ast.CaseClause)
	if !ok || len(branch.List) == 0 {
		return 0
	}
	return 1
}

func commCount(node ast.Node) int {
	branch, ok := node.(*ast.CommClause)
	if !ok || branch.Comm == nil {
		return 0
	}
	return 1
}

func logicCount(node ast.Node) int {
	binary, ok := node.(*ast.BinaryExpr)
	if !ok || !isLogical(binary.Op) {
		return 0
	}
	return 1
}

func isLogical(operator token.Token) bool {
	switch operator {
	case token.LAND, token.LOR:
		return true
	default:
		return false
	}
}
