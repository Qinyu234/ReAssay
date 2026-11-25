package linelint

import "sort"

func normalizeGraph(graph map[string][]string) map[string][]string {
	normalized := make(map[string][]string, len(graph))
	for node, edges := range graph {
		normalized[node] = uniqueEdges(edges)
	}
	return normalized
}

func uniqueEdges(edges []string) []string {
	unique := make([]string, 0, len(edges))
	seen := make(map[string]bool, len(edges))
	for _, edge := range edges {
		if seen[edge] {
			continue
		}
		seen[edge] = true
		unique = append(unique, edge)
	}
	sort.Strings(unique)
	return unique
}

func findCycles(graph map[string][]string) [][]string {
	remaining := normalizeGraph(graph)
	cycles := make([][]string, 0)
	for {
		cycle := findCycle(remaining)
		if len(cycle) == 0 {
			return cycles
		}
		cycles = append(cycles, cycle)
		removeCycle(remaining, cycle)
	}
}

func removeCycle(graph map[string][]string, cycle []string) {
	for _, node := range cycle {
		delete(graph, node)
	}
}
