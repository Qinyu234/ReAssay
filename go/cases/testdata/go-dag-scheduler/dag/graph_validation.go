package dag

import "fmt"

func (g *Graph) Validate() error {
	for node, dependencies := range g.dependencies {
		if _, exists := g.nodes[node]; !exists {
			return fmt.Errorf("edge references unknown node %q", node)
		}
		for _, dependency := range dependencies {
			if _, exists := g.nodes[dependency]; !exists {
				return fmt.Errorf("node %q references unknown dependency %q", node, dependency)
			}
		}
	}
	return g.validateAcyclic()
}

func (g *Graph) validateAcyclic() error {
	state := make(map[string]uint8)
	var visit func(string) error
	visit = func(name string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("cycle detected at %q", name)
		case 2:
			return nil
		}
		state[name] = 1
		for _, dependency := range g.dependencies[name] {
			if err := visit(dependency); err != nil {
				return err
			}
		}
		state[name] = 2
		return nil
	}
	for _, name := range g.Nodes() {
		if err := visit(name); err != nil {
			return err
		}
	}
	return nil
}
