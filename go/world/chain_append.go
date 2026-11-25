package world

func (c *Chain) Append(cmd string, pairs []Pair) (Record, error) {
	var record Record
	err := c.WithWriteLock(func() error {
		var err error
		record, err = c.appendRecordLocked(cmd, "", "", 0, "", RecordMeta{}, pairs)
		return err
	})
	return record, err
}

func (c *Chain) AppendAtom(cmd, call, group string, stage int, pairs []Pair) (Record, error) {
	var record Record
	err := c.WithWriteLock(func() error {
		var err error
		record, err = c.appendRecordLocked(cmd, call, group, stage, "", RecordMeta{}, pairs)
		return err
	})
	return record, err
}

func (c *Chain) AppendAtomMeta(cmd, call, group string, stage int, pairs []Pair, meta RecordMeta) (Record, error) {
	var record Record
	err := c.WithWriteLock(func() error {
		var err error
		record, err = c.appendRecordLocked(cmd, call, group, stage, "", meta, pairs)
		return err
	})
	return record, err
}

func (c *Chain) AppendAtomMetaLocked(cmd, call, group string,
	stage int, pairs []Pair, meta RecordMeta) (Record, error) {
	return c.appendRecordLocked(cmd, call, group, stage, "", meta, pairs)
}
