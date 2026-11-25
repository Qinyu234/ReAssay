package linelint

import (
	"fmt"
	"go/ast"
	"go/token"
)

func checkSignatures(source *goSource) []Finding {
	findings := make([]Finding, 0)
	ast.Inspect(source.File, func(node ast.Node) bool {
		switch function := node.(type) {
		case *ast.FuncDecl:
			findings = append(findings, signatureFindings(source, function.Type, function.Name.Pos())...)
		case *ast.FuncLit:
			findings = append(findings, signatureFindings(source, function.Type, function.Pos())...)
		}
		return true
	})
	return findings
}

func signatureFindings(source *goSource, fn *ast.FuncType, pos token.Pos) []Finding {
	findings := make([]Finding, 0)
	params := countFields(fn.Params)
	if params > MaxParams {
		message := fmt.Sprintf("function has %d parameters; maximum is %d", params, MaxParams)
		findings = append(findings, newGoFinding(RuleParameters, source.Path, pos, source.fset(), message))
	}
	results := countFields(fn.Results)
	if results > MaxResults {
		message := fmt.Sprintf("function has %d results; maximum is %d", results, MaxResults)
		findings = append(findings, newGoFinding(RuleResults, source.Path, pos, source.fset(), message))
	}
	return findings
}

func countFields(fields *ast.FieldList) int {
	if fields == nil {
		return 0
	}
	count := 0
	for _, field := range fields.List {
		count += fieldCount(field)
	}
	return count
}

func fieldCount(field *ast.Field) int {
	if len(field.Names) == 0 {
		return 1
	}
	return len(field.Names)
}
