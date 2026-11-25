package filesystem

import (
	"errors"
	"fmt"

	"reassay/world"
)

func rollbackAtom(w *world.World, pairs []world.Pair) error {
	var errs []error
	for index := len(pairs) - 1; index >= 0; index-- {
		if err := pairs[index].Inverse.Apply(w); err != nil {
			errs = append(errs, fmt.Errorf("item %d: %w", index+1, err))
		}
	}
	return errors.Join(errs...)
}

func (m *Manager) rollbackWrite(pairs []world.Pair, cause error) error {
	if err := rollbackAtom(m.world, pairs); err != nil {
		return fmt.Errorf("%w; rollback failed: %v (the world may be left mid-way with "+"an interrupt marker)", cause, err)
	}
	if err := m.chain.End(); err != nil {
		return fmt.Errorf("%w; rollback succeeded but the interrupt marker could not be cleared: %v", cause, err)
	}
	return fmt.Errorf("%w; this change was rolled back", cause)
}

func changedPaths(pairs []world.Pair) []string {
	if len(pairs) == 0 {
		return nil
	}
	return world.Record{Pairs: pairs}.Paths()
}
