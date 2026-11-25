package linelint

import "sort"

type dfsFrame struct {
	node string
	next int
}

type dfsState struct {
	graph  map[string][]string
	state  map[string]int
	stack  []string
	frames []dfsFrame
}

func findCycle(graph map[string][]string) []string {
	state := dfsState{
		graph: graph,
		state: make(map[string]int, len(graph)),
	}
	for _, root := range pendingNodes(graph, state.state) {
		if cycle := state.walk(root); len(cycle) > 0 {
			return cycle
		}
	}
	return nil
}

func pendingNodes(graph map[string][]string, state map[string]int) []string {
	nodes := make([]string, 0, len(graph))
	for node := range graph {
		if state[node] == 0 {
			nodes = append(nodes, node)
		}
	}
	sort.Strings(nodes)
	return nodes
}

func (s *dfsState) walk(root string) []string {
	s.state[root] = 1
	s.stack = append(s.stack, root)
	s.frames = append(s.frames, dfsFrame{node: root})
	return s.drain()
}

func (s *dfsState) drain() []string {
	for len(s.frames) > 0 {
		if cycle := s.step(); len(cycle) > 0 {
			return cycle
		}
	}
	return nil
}

func (s *dfsState) step() []string {
	frame := &s.frames[len(s.frames)-1]
	edges := s.graph[frame.node]
	if frame.next >= len(edges) {
		s.frames = s.frames[:len(s.frames)-1]
		s.stack = s.stack[:len(s.stack)-1]
		s.state[frame.node] = 2
		return nil
	}
	next := edges[frame.next]
	frame.next++
	return s.follow(next)
}

func (s *dfsState) follow(next string) []string {
	if s.state[next] == 1 {
		return s.cyclePath(next)
	}
	if s.state[next] != 0 {
		return nil
	}
	s.state[next] = 1
	s.stack = append(s.stack, next)
	s.frames = append(s.frames, dfsFrame{node: next})
	return nil
}

func (s *dfsState) cyclePath(node string) []string {
	for index, item := range s.stack {
		if item == node {
			cycle := append([]string(nil), s.stack[index:]...)
			return append(cycle, node)
		}
	}
	return nil
}
