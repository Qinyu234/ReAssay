package store

// 读事件是会话的观察：要能原样回读，只被 Reads() 收，和消息事件的 seq
// 交错时仍然严格递增。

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
		// 同一路径、同一摘要在一次调用里读两次：读是事件，不是状态，两条都留。
		Event{Type: "read", Dir: "out", Read: &second},
		Event{Type: "message", Dir: "in", Role: "assistant", Content: "完"},
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 5 {
		t.Fatalf("读到 %d 条，want 5", len(loaded.Events))
	}
	for i, ev := range loaded.Events {
		if ev.Seq != int64(i) {
			t.Fatalf("第 %d 条 seq = %d，want %d（读/写交错后必须严格递增）", i, ev.Seq, i)
		}
	}
	if loaded.Events[1].Read == nil || !reflect.DeepEqual(*loaded.Events[1].Read, first) {
		t.Fatalf("第一条读事件丢了字段：%+v", loaded.Events[1].Read)
	}
	if loaded.Events[3].Read == nil || !reflect.DeepEqual(*loaded.Events[3].Read, second) {
		t.Fatalf("第二条读事件丢了字段：%+v", loaded.Events[3].Read)
	}
	if loaded.Events[0].Read != nil || loaded.Events[2].Read != nil {
		t.Fatal("消息事件不该带读凭据")
	}

	reads := loaded.Reads()
	if !reflect.DeepEqual(reads, []ReadRef{first, second}) {
		t.Fatalf("Reads() = %+v, want %+v", reads, []ReadRef{first, second})
	}
	if got := len(loaded.Messages()); got != 3 {
		t.Fatalf("Messages() = %d 条，读事件不该混进去", got)
	}
}
