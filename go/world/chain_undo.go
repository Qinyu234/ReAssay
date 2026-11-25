package world

import (
	"errors"
	"fmt"
)

type undoStep struct {
	cmd     string
	inverse Op
	forward Op
}

func rollbackUndo(w *World, applied []undoStep) error {
	var errs []error
	for index := len(applied) - 1; index >= 0; index-- {
		if err := applied[index].forward.Apply(w); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", applied[index].cmd, err))
		}
	}
	return errors.Join(errs...)
}

func (c *Chain) UndoN(w *World, count int) (Record, error) {
	return c.UndoNMeta(w, count, RecordMeta{})
}

func (c *Chain) UndoNMeta(w *World, count int, meta RecordMeta) (Record, error) {
	var record Record
	err := c.WithWriteLock(func() error {
		var err error
		record, err = c.undoNLocked(w, count, meta)
		return err
	})
	return record, err
}

func collectUndoSteps(records []Record, count int) []undoStep {
	steps := make([]undoStep, 0, count)
	for index := len(records) - 1; index >= 0; index-- {
		record := records[index]
		for pair := len(record.Pairs) - 1; pair >= 0; pair-- {
			steps = append(steps, undoStep{
				cmd:     record.Cmd,
				inverse: record.Pairs[pair].Inverse,
				forward: record.Pairs[pair].Forward,
			})
		}
	}
	return steps
}
