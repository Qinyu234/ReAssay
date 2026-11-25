package linelint

import "go/token"

func (s *goScan) importGraph() map[string][]string {
	graph := make(map[string][]string)
	for _, pkg := range s.packages {
		graph[pkg.id] = append(graph[pkg.id], s.importEdges(pkg)...)
	}
	return graph
}

func (s *goScan) importEdges(pkg *goPackage) []string {
	edges := make([]string, 0, len(pkg.imports))
	for _, imported := range pkg.imports {
		target := s.byImport[imported.path]
		if target == nil {
			continue
		}
		edges = append(edges, target.id)
	}
	return edges
}

func (s *goScan) importFindings() []Finding {
	graph := s.importGraph()
	labels := s.importLabels()
	findings := make([]Finding, 0)
	for _, cycle := range findCycles(graph) {
		position := s.locations[cycle[0]]
		message := cycleMessage("package import cycle", cycle, labels)
		findings = append(findings, positionFinding(RuleImport, position, message))
	}
	return findings
}

func (s *goScan) importLabels() map[string]string {
	labels := make(map[string]string, len(s.packages))
	for _, pkg := range s.packages {
		labels[pkg.id] = pkg.id
	}
	return labels
}

func positionFinding(rule string, position token.Position, message string) Finding {
	return newFinding(rule, position.Filename, position.Line, position.Column, message)
}
