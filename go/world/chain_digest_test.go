package world

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDigestInputCoversEveryRecordField(t *testing.T) {
	record := Record{
		Seq:     7,
		At:      time.Date(2026, 11, 21, 4, 0, 0, 0, time.UTC),
		Cmd:     "echo hi > a.txt",
		Pairs:   []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")}}},
		Group:   "g1",
		Stage:   2,
		Call:    "call_1",
		Kind:    KindUndo,
		Actor:   "model",
		Owner:   "run_7",
		Stamp:   "0000019000000000-0000000001-node",
		Prev:    strings.Repeat("a", 64),
		Hash:    strings.Repeat("b", 64),
		TraceID: "4bf92f3577b34da6a3ce929d0e0e4736",
		SpanID:  "00f067aa0ba902b7",
	}
	recordJSON, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	inputJSON, err := json.Marshal(recordDigestInput{
		Seq: record.Seq, At: record.At, Cmd: record.Cmd, Pairs: record.Pairs,
		Group: record.Group, Stage: record.Stage, Call: record.Call, Kind: record.Kind,
		Actor: record.Actor, Owner: record.Owner, Stamp: record.Stamp, Prev: record.Prev,
		TraceID: record.TraceID, SpanID: record.SpanID,
	})
	if err != nil {
		t.Fatal(err)
	}

	recordKeys := jsonKeys(t, recordJSON)
	inputKeys := jsonKeys(t, inputJSON)

	delete(recordKeys, "hash")
	if len(recordKeys) != len(inputKeys) {
		t.Fatalf("digest input keys %v do not match record keys %v", inputKeys, recordKeys)
	}
	for key := range recordKeys {
		if !inputKeys[key] {
			t.Fatalf("digest input is missing record field %q (keys %v)", key, inputKeys)
		}
	}
	if inputKeys["hash"] {
		t.Fatal("digest input must not contain the hash field")
	}
}
