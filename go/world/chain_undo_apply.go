package world

import "fmt"

func (c *Chain) undoNLocked(w *World, count int, meta RecordMeta) (Record, error) {
	records, err := c.records(true)
	if err != nil {
		return Record{}, err
	}
	if count <= 0 || count > len(records) {
		return Record{}, fmt.Errorf("can only undo 1 to %d records, got %d", len(records), count)
	}
	if err := verifyRecords(records); err != nil {
		return Record{}, fmt.Errorf("chain verification failed; refusing to undo: %w", err)
	}
	steps := collectUndoSteps(records[len(records)-count:], count)

	if err := c.Begin(fmt.Sprintf("undo %d", count)); err != nil {
		return Record{}, err
	}
	pairs := make([]Pair, 0, len(steps))
	applied := make([]undoStep, 0, len(steps))
	for _, step := range steps {
		if err := step.inverse.Apply(w); err != nil {
			original := fmt.Errorf("failed to undo %s: %w", step.cmd, err)
			if rollbackErr := rollbackUndo(w, applied); rollbackErr != nil {
				return Record{}, fmt.Errorf("%w; rollback also failed (the world may be left half-way; pending.json is kept): %v", original, rollbackErr)
			}
			if endErr := c.End(); endErr != nil {
				return Record{}, fmt.Errorf("%w; rollback succeeded but the undo marker could not be cleared: %v", original, endErr)
			}
			return Record{}, original
		}
		applied = append(applied, step)
		pairs = append(pairs, Pair{Forward: step.inverse, Inverse: step.forward})
	}
	record, err := c.appendRecordLocked(fmt.Sprintf("undo %d", count), "", "", 0, KindUndo, meta, pairs)
	if err != nil {
		if rollbackErr := rollbackUndo(w, applied); rollbackErr != nil {
			return Record{}, fmt.Errorf("%w; rollback also failed (the world may be left half-way; pending.json is kept): %v", err, rollbackErr)
		}
		if endErr := c.End(); endErr != nil {
			return Record{}, fmt.Errorf("%w; rollback succeeded but the undo marker could not be cleared: %v", err, endErr)
		}
		return Record{}, err
	}
	return record, c.End()
}
