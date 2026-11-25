package linelint

import (
	"fmt"
	"go/ast"
)

type loopFrame struct {
	node  ast.Node
	depth int
}

func checkLoops(source *goSource) []Finding {
	findings := make([]Finding, 0)
	ast.Inspect(source.File, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			findings = append(findings, loopFinding(source, node)...)
		}
		return true
	})
	return findings
}

func loopFinding(source *goSource, node ast.Node) []Finding {
	loop, depth := deepestLoop(functionBody(node))
	if depth <= MaxLoopDepth {
		return nil
	}
	message := fmt.Sprintf("loop nesting depth %d exceeds maximum %d", depth, MaxLoopDepth)
	pos := loop.Pos()
	return []Finding{newGoFinding(RuleLoopDepth, source.Path, pos, source.fset(), message)}
}

func deepestLoop(root ast.Node) (ast.Node, int) {
	stack := []loopFrame{{node: root}}
	var deepest ast.Node
	maximum := 0
	for len(stack) > 0 {
		frame := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		ast.Inspect(frame.node, func(node ast.Node) bool {
			if !isLoop(node) {
				return !isFunctionLiteral(node)
			}
			depth := frame.depth + 1
			if depth > maximum {
				deepest = node
				maximum = depth
			}
			stack = append(stack, loopFrame{node: loopBody(node), depth: depth})
			return false
		})
	}
	return deepest, maximum
}

func isLoop(node ast.Node) bool {
	switch node.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return true
	default:
		return false
	}
}

func isFunctionLiteral(node ast.Node) bool {
	_, ok := node.(*ast.FuncLit)
	return ok
}

func loopBody(node ast.Node) *ast.BlockStmt {
	switch loop := node.(type) {
	case *ast.ForStmt:
		return loop.Body
	case *ast.RangeStmt:
		return loop.Body
	}
	return nil
}
