package world

import "fmt"

func (c *Chain) UndoGroupMeta(w *World, group string, meta RecordMeta) (int, error) {
	count := 0
	err := c.WithWriteLock(func() error {
		records, err := c.records(true)
		if err != nil {
			return err
		}
		if len(records) == 0 {
			return fmt.Errorf("chain is empty")
		}
		if tail := records[len(records)-1].Group; tail != group {
			return fmt.Errorf("group %s is not at the chain tail; cannot undo only it", group)
		}
		for index := len(records) - 1; index >= 0 && records[index].Group == group; index-- {
			if group == "" && records[index].Kind == KindUndo {
				break
			}
			count++
		}
		if count == 0 {
			return fmt.Errorf("group %q has no ordinary records to undo (undo records have "+
				"their own group; undo the whole group)", group)
		}
		_, err = c.undoNLocked(w, count, meta)
		return err
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
