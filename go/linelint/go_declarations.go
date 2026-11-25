package linelint

import (
	"go/ast"
	"go/token"
	"go/types"
)

type declaration struct {
	id    string
	label string
	path  string
	pos   token.Pos
}

type checkedPackage struct {
	graph   map[string][]string
	nodes   map[string]declaration
	objects map[types.Object]string
	fset    *token.FileSet
}

func (s *goScan) declarationFindings() []Finding {
	findings := make([]Finding, 0)
	for _, pkg := range s.packages {
		checked := s.checkPackage(pkg)
		labels := declarationLabels(checked)
		for _, cycle := range findCycles(checked.graph) {
			node := checked.nodes[cycle[0]]
			message := cycleMessage("top-level declaration cycle", cycle, labels)
			finding := newGoFinding(RuleDeclaration, node.path, node.pos, checked.fset, message)
			findings = append(findings, finding)
		}
	}
	return findings
}

func (s *goScan) checkPackage(pkg *goPackage) checkedPackage {
	info := &types.Info{Defs: make(map[*ast.Ident]types.Object), Uses: make(map[*ast.Ident]types.Object)}
	config := types.Config{Importer: packageImporter{scan: s}, Error: func(error) {}, DisableUnusedImportCheck: true}
	_, _ = config.Check(pkg.path, s.fset, packageFiles(pkg), info)
	checked := checkedPackage{
		graph:   make(map[string][]string),
		nodes:   make(map[string]declaration),
		objects: make(map[types.Object]string),
		fset:    s.fset,
	}
	registerDeclarations(pkg, info, &checked)
	addPackageEdges(pkg, info, &checked)
	return checked
}

func packageFiles(pkg *goPackage) []*ast.File {
	files := make([]*ast.File, 0, len(pkg.sources))
	for _, source := range pkg.sources {
		files = append(files, source.File)
	}
	return files
}

func declarationLabels(checked checkedPackage) map[string]string {
	labels := make(map[string]string, len(checked.nodes))
	for id, node := range checked.nodes {
		labels[id] = node.label
	}
	return labels
}
