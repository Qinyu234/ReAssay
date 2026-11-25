package world

func (c *Chain) Undo(w *World) (Record, error) {
	return c.UndoN(w, 1)
}

func (c *Chain) Head() (int64, error) {
	records, err := c.Records()
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}
	return records[len(records)-1].Seq, nil
}

func (c *Chain) HeadHash() (string, bool, error) {
	records, err := c.Records()
	if err != nil {
		return "", false, err
	}
	if len(records) == 0 {
		return "", false, nil
	}
	return records[len(records)-1].Hash, true, nil
}

func (c *Chain) Tail() (Record, bool, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, false, err
	}
	if len(records) == 0 {
		return Record{}, false, nil
	}
	return records[len(records)-1], true, nil
}

func (c *Chain) UndoGroup(w *World, group string) (int, error) {
	return c.UndoGroupMeta(w, group, RecordMeta{})
}
