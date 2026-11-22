package store

import (
	"strings"
	"testing"
)

func insertSession(t *testing.T, st *Store, id, provider, model string) {
	t.Helper()
	if _, err := st.db.Exec(st.q(sqlInsertSession),
		id, provider, model, "p", "/w", 1, 1); err != nil {
		t.Fatalf("插 %q：%v", id, err)
	}
}

func TestIDComparisonIsCaseSensitive(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	insertSession(t, st, "S1", "deepseek", "a")
	insertSession(t, st, "s1", "deepseek", "b")

	upper, err := st.Load("S1")
	if err != nil {
		t.Fatalf("S1 没了：%v", err)
	}
	lower, err := st.Load("s1")
	if err != nil {
		t.Fatalf("s1 没了：%v", err)
	}
	if upper.Header.Model == lower.Header.Model {
		t.Fatalf("S1 和 s1 被当成同一行：model=%s", upper.Header.Model)
	}
}

func TestTextKeyHasNoPrefixLength(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	long := strings.Repeat("会话-", 60)
	insertSession(t, st, long, "deepseek", "long")
	other := long + "-x"
	insertSession(t, st, other, "deepseek", "longer")

	if _, err := st.Load(long); err != nil {
		t.Fatalf("长主键读不回来：%v", err)
	}
	if _, err := st.Load(other); err != nil {
		t.Fatalf("长主键读不回来（后缀不同）：%v", err)
	}
}

func TestIntegersAreExact(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	want := int64(1)<<53 + 1
	session, err := st.Resume("/w", "deepseek", "exact")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(Event{Type: "message", Role: "assistant", Time: want, Output: 3}); err != nil {
		t.Fatal(err)
	}

	again, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	events := again.Messages()
	if len(events) != 1 {
		t.Fatalf("读回 %d 条事件", len(events))
	}
	if events[0].Time != want {
		t.Fatalf("时间戳被改了：存 %d 读 %d", want, events[0].Time)
	}
}

func TestTextSurvivesExactly(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	tricky := "中文\nemoji 🙂\n反斜杠 \\ 引号 \" ' 制表\t NUL:\x00 结束\n" + strings.Repeat("长", 40000)

	session, err := st.Resume("/w", "deepseek", "bytes")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(Event{Type: "message", Role: "user", Content: tricky}); err != nil {
		t.Fatal(err)
	}

	again, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	events := again.Messages()
	if len(events) != 1 {
		t.Fatalf("读回 %d 条事件", len(events))
	}
	if events[0].Content != tricky {
		t.Fatalf("内容被改了：存 %d 字节，读 %d 字节", len(tricky), len(events[0].Content))
	}
}
