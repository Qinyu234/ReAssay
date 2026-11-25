package world

import "fmt"

func (c *Chain) Verify() error {
	return c.WithWriteLock(func() error {
		records, err := c.records(true)
		if err != nil {
			return err
		}
		return verifyRecords(records)
	})
}

func verifyRecords(records []Record) error {
	prev := ""
	for index, record := range records {
		line := index + 1
		wantSeq := int64(line)
		if record.Seq != wantSeq {
			return fmt.Errorf("chain line %d: seq = %d, want %d", line, record.Seq, wantSeq)
		}
		if record.Hash == "" {
			return fmt.Errorf("%w: line %d (seq %d)", ErrLegacyChain, line, record.Seq)
		}
		if record.Prev != prev {
			return fmt.Errorf("chain line %d (seq %d): prev = %q, want %q", line, record.Seq, record.Prev, prev)
		}
		hash, err := record.digest()
		if err != nil {
			return fmt.Errorf("chain line %d (seq %d): %w", line, record.Seq, err)
		}
		if hash != record.Hash {
			return fmt.Errorf("chain line %d (seq %d): hash = %s, recomputed %s", line, record.Seq, record.Hash, hash)
		}
		prev = record.Hash
	}
	return nil
}
