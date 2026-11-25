package store

import (
	"reflect"
	"testing"
)

func TestReadEventsRoundTrip(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}

	first := ReadRef{
		Path: "a.txt", Digest: "aaa", Bytes: 8, Lines: 2,
		Offset: 1, Limit: 2000, Via: "bash:cat", Call: "c1",
	}
	second := ReadRef{
		Path: "a.txt", Digest: "aaa", Via: "read", Call: "c1",
	}
	if err := session.Append(
		Event{Type: "message", Dir: "in", Role: "assistant", ToolCalls: []ToolCall{{ID: "c1", Name: "bash"}}},
		Event{Type: "read", Dir: "out", Read: &first},
		Event{Type: "message", Dir: "out", Role: "tool", ToolCallID: "c1", Content: "ok"},
		Event{Type: "read", Dir: "out", Read: &second},
		Event{Type: "message", Dir: "in", Role: "assistant", Content: "done"},
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 5 {
		t.Fatalf("read %d records, want 5", len(loaded.Events))
	}
	for i, ev := range loaded.Events {
		if ev.Seq != int64(i) {
			t.Fatalf("record %d has seq = %d, want %d (must strictly increase across interleaved reads and writes)", i, ev.Seq, i)
		}
	}
	if loaded.Events[1].Read == nil || !reflect.DeepEqual(*loaded.Events[1].Read, first) {
		t.Fatalf("the first read event lost fields: %+v", loaded.Events[1].Read)
	}
	if loaded.Events[3].Read == nil || !reflect.DeepEqual(*loaded.Events[3].Read, second) {
		t.Fatalf("the second read event lost fields: %+v", loaded.Events[3].Read)
	}
	if loaded.Events[0].Read != nil || loaded.Events[2].Read != nil {
		t.Fatal("message events should not carry read credentials")
	}

	reads := loaded.Reads()
	if !reflect.DeepEqual(reads, []ReadRef{first, second}) {
		t.Fatalf("Reads() = %+v, want %+v", reads, []ReadRef{first, second})
	}
	if got := len(loaded.Messages()); got != 3 {
		t.Fatalf("Messages() = %d, read events should not be mixed in", got)
	}
}
