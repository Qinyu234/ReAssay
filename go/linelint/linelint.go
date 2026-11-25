package linelint

import (
	"fmt"
	"go/token"
	"os"
	"path/filepath"
)

func Scan(root string) ([]Finding, error) {
	absRoot, paths, modules, err := prepare(root)
	if err != nil {
		return nil, err
	}
	state := newGoScan(token.NewFileSet(), modules)
	findings, err := scanFiles(absRoot, paths, state)
	if err != nil {
		return nil, err
	}
	state.finalize()
	findings = append(findings, state.importFindings()...)
	findings = append(findings, state.declarationFindings()...)
	sortFindings(findings)
	return findings, nil
}

func scanFiles(root string, paths []string, state *goScan) ([]Finding, error) {
	findings := make([]Finding, 0)
	for _, path := range paths {
		fileFindings, err := scanFile(root, path, state)
		if err != nil {
			return nil, err
		}
		findings = append(findings, fileFindings...)
	}
	return findings, nil
}

func scanFile(root, path string, state *goScan) ([]Finding, error) {
	data, text, err := readTextFile(path)
	if err != nil {
		return nil, err
	}
	if !text {
		return nil, nil
	}
	return scanRelativeFile(root, path, data, state)
}

func scanRelativeFile(root, path string, data []byte, state *goScan) ([]Finding, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return nil, fmt.Errorf("relative path %s: %w", path, err)
	}
	return scanTextAndGo(filepath.ToSlash(rel), data, state)
}

func readTextFile(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", path, err)
	}
	return data, isText(data), nil
}
