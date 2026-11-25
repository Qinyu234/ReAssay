package world

import (
	"fmt"
	"time"
)

func (c *Chain) prepareRecordLocked(cmd, call, group string, stage int, kind string, meta RecordMeta, pairs []Pair) (Record, error) {
	if c.appendFailure != nil {
		return Record{}, c.appendFailure
	}
	checked := pairs
	if kind == KindUndo {
		checked = make([]Pair, len(pairs))
		for index, pair := range pairs {
			checked[index] = Pair{Forward: pair.Inverse, Inverse: pair.Forward}
		}
	}
	if err := Checkpoint(checked); err != nil {
		return Record{}, err
	}
	records, err := c.records(true)
	if err != nil {
		return Record{}, err
	}
	if err := verifyRecords(records); err != nil {
		return Record{}, fmt.Errorf("refusing to append to a chain that fails verification: %w", err)
	}
	prev := ""
	if len(records) > 0 {
		prev = records[len(records)-1].Hash
	}
	record := Record{
		Seq: int64(len(records)) + 1, At: time.Now(), Cmd: cmd,
		Pairs: pairs, Group: group, Stage: stage, Call: call, Kind: kind,
		Actor: meta.Actor, Owner: meta.Owner, Stamp: meta.Stamp, Prev: prev,
		TraceID: meta.TraceID, SpanID: meta.SpanID,
	}
	if kind == KindUndo && record.Group == "" {
		record.Group = fmt.Sprintf("undo@%d", record.Seq)
	}
	hash, err := record.digest()
	if err != nil {
		return Record{}, err
	}
	record.Hash = hash
	return record, nil
}
