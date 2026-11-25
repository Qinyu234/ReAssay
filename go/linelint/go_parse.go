package linelint

import (
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
)

func parseSource(path string, data []byte, fset *token.FileSet) (*goSource, error) {
	file, err := parser.ParseFile(fset, path, data, parser.AllErrors)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	dir := filepath.ToSlash(filepath.Dir(path))
	return &goSource{Path: path, Dir: dir, File: file, Fset: fset}, nil
}

func scanGoFile(path string, data []byte, state *goScan) ([]Finding, error) {
	if filepath.Ext(path) != ".go" {
		return nil, nil
	}
	source, err := parseSource(path, data, state.fset)
	if err != nil {
		return nil, err
	}
	state.add(source)
	return goFindings(source), nil
}

func scanTextAndGo(path string, data []byte, state *goScan) ([]Finding, error) {
	findings := textFindings(path, data)
	goFindings, err := scanGoFile(path, data, state)
	if err != nil {
		return nil, err
	}
	return append(findings, goFindings...), nil
}

func goFindings(source *goSource) []Finding {
	findings := checkSignatures(source)
	findings = append(findings, checkLoops(source)...)
	return append(findings, checkComplexity(source)...)
}
