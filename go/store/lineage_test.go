package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func metaRow(t *testing.T, st *Store, id string) (string, string, int, string) {
	t.Helper()
	var parent, root, kind string
	var depth int
	if err := st.db.QueryRow(st.q(
		"select parent, root, depth, kind from session_meta where session_id = ?"), id).
		Scan(&parent, &root, &depth, &kind); err != nil {
		t.Fatalf("读 %s 的 session_meta：%v", id, err)
	}
	return parent, root, depth, kind
}

func assertLineage(t *testing.T, header Header, parent, root string, depth int, kind string) {
	t.Helper()
	if header.Parent != parent || header.Root != root || header.Depth != depth || header.Kind != kind {
		t.Fatalf("lineage = parent %q root %q depth %d kind %q，want %q %q %d %q",
			header.Parent, header.Root, header.Depth, header.Kind, parent, root, depth, kind)
	}
}

func TestCreateWritesRootMeta(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	root, err := st.Create(`/work/root`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	assertLineage(t, root.Header, "", root.ID(), 0, "root")

	parent, metaRoot, depth, kind := metaRow(t, st, root.ID())
	if parent != "" || metaRoot != root.ID() || depth != 0 || kind != "root" {
		t.Fatalf("session_meta = %q %q %d %q", parent, metaRoot, depth, kind)
	}

	loaded, err := st.Load(root.ID())
	if err != nil {
		t.Fatal(err)
	}
	assertLineage(t, loaded.Header, "", root.ID(), 0, "root")

	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 {
		t.Fatalf("List 返回 %d 段，want 1", len(sessions))
	}
	assertLineage(t, sessions[0].Header, "", root.ID(), 0, "root")

	resumed, err := st.Resume(`/work/root`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if resumed.ID() != root.ID() {
		t.Fatalf("Resume 拿到 %s，want %s", resumed.ID(), root.ID())
	}
	assertLineage(t, resumed.Header, "", root.ID(), 0, "root")
}

func TestCreateChildLineage(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	root, err := st.Create(`/work/root`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	child, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	grandchild, err := st.CreateChild(`/work/root`, "deepseek", "flash", child.ID(), 2)
	if err != nil {
		t.Fatal(err)
	}
	assertLineage(t, child.Header, root.ID(), root.ID(), 1, "subagent")
	assertLineage(t, grandchild.Header, child.ID(), root.ID(), 2, "subagent")

	if parent, metaRoot, depth, kind := metaRow(t, st, child.ID()); parent != root.ID() ||
		metaRoot != root.ID() || depth != 1 || kind != "subagent" {
		t.Fatalf("子会话 meta = %q %q %d %q", parent, metaRoot, depth, kind)
	}
	if parent, metaRoot, depth, kind := metaRow(t, st, grandchild.ID()); parent != child.ID() ||
		metaRoot != root.ID() || depth != 2 || kind != "subagent" {
		t.Fatalf("孙会话 meta = %q %q %d %q", parent, metaRoot, depth, kind)
	}

	for _, want := range []*Session{child, grandchild} {
		loaded, err := st.Load(want.ID())
		if err != nil {
			t.Fatal(err)
		}
		assertLineage(t, loaded.Header, want.Header.Parent, root.ID(),
			want.Header.Depth, "subagent")
	}
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 3 {
		t.Fatalf("List 返回 %d 段，want 3", len(sessions))
	}
	byID := map[string]Header{}
	for _, session := range sessions {
		byID[session.ID()] = session.Header
	}
	assertLineage(t, byID[child.ID()], root.ID(), root.ID(), 1, "subagent")
	assertLineage(t, byID[grandchild.ID()], child.ID(), root.ID(), 2, "subagent")
}

func TestChildrenOrderAndContents(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	root, err := st.Create(`/work/root`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	other, err := st.Create(`/work/other`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	first, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	third, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateChild(`/work/root`, "deepseek", "flash", first.ID(), 2); err != nil {
		t.Fatal(err)
	}
	if err := first.Append(Event{Role: "user", Content: "子任务问题"}); err != nil {
		t.Fatal(err)
	}

	children, err := st.Children(root.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(children) != 3 {
		t.Fatalf("Children 返回 %d 段，want 3", len(children))
	}
	want := []string{first.ID(), second.ID(), third.ID()}
	for index, session := range children {
		if session.ID() != want[index] {
			t.Fatalf("第 %d 个子会话是 %s，want %s（应按创建顺序）",
				index, session.ID(), want[index])
		}
		assertLineage(t, session.Header, root.ID(), root.ID(), 1, "subagent")
	}
	if len(children[0].Events) != 1 || children[0].Events[0].Content != "子任务问题" {
		t.Fatalf("Children 没有带事件：%+v", children[0].Events)
	}

	otherChildren, err := st.Children(other.ID())
	if err != nil {
		t.Fatal(err)
	}
	if otherChildren == nil || len(otherChildren) != 0 {
		t.Fatalf("无子会话应当返回空列表，得到 %#v", otherChildren)
	}
	missing, err := st.Children("s999")
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 0 {
		t.Fatalf("不存在的父会话返回了 %d 段", len(missing))
	}
	empty, err := st.Children("")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("空父会话返回了 %d 段，want 0", len(empty))
	}
}

func TestCreateChildRejectsKilledParent(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	root, err := st.Create(`/work/root`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Append(Event{Role: "user", Content: "先问一句"}); err != nil {
		t.Fatal(err)
	}
	if err := root.Kill("结束"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), 1); !errors.Is(err, ErrKilled) {
		t.Fatalf("已终止父会话 CreateChild error = %v，want ErrKilled", err)
	}

	var count int
	if err := st.db.QueryRow(st.q("select count(*) from sessions")).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("拒绝后库里留下 %d 段会话，want 1（不能有半截子会话）", count)
	}
	loaded, err := st.Load(root.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Killed() {
		t.Fatal("父会话应当仍是终止状态")
	}
	if err := loaded.Append(Event{Role: "user", Content: "终止后追加"}); !errors.Is(err, ErrKilled) {
		t.Fatalf("终止后 Append error = %v，want ErrKilled", err)
	}
	if err := loaded.Kill("再次终止"); !errors.Is(err, ErrKilled) {
		t.Fatalf("再次 Kill error = %v，want ErrKilled", err)
	}
	if _, err := st.CreateChild(`/work/root`, "deepseek", "flash", "s999", 1); err == nil {
		t.Fatal("不存在的父会话建出了子会话")
	}
	if _, err := st.CreateChild(`/work/root`, "deepseek", "flash", "", 1); err == nil {
		t.Fatal("空父会话建出了子会话")
	}
	if _, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), -1); err == nil {
		t.Fatal("负深度建出了子会话")
	}
}

func TestLegacyDatabaseWithoutSessionMeta(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	raw, err := sql.Open(sqliteDriver, sqliteDSN(path))
	if err != nil {
		t.Fatal(err)
	}
	legacy := []string{
		`create table sessions(
  id text primary key,
  provider text not null,
  model text not null,
  project text not null default '',
  cwd text not null default '',
  created_at bigint not null,
  updated_at bigint not null default 0
)`,
		`create index sessions_combo on sessions(provider, model, project, updated_at desc)`,
		`create table events(
  session_id text not null,
  seq bigint not null,
  time bigint not null default 0,
  type text not null default 'message',
  dir text not null default '',
  role text not null default '',
  fs_seq bigint not null default 0,
  fs_group text not null default '',
  payload text not null default '{}',
  primary key (session_id, seq)
)`,
		`create index events_by_fs on events(fs_group)`,
		`insert into sessions(id, provider, model, project, cwd, created_at, updated_at)
values('s1', 'deepseek', 'flash', '--w--', '/w', 1000, 1000)`,
		`insert into events(session_id, seq, time, type, dir, role, fs_seq, fs_group, payload)
values('s1', 0, 1000, 'message', 'out', 'user', 0, '',
'{"seq":0,"type":"message","time":1000,"dir":"out","role":"user","content":"旧事件"}')`,
	}
	for _, statement := range legacy {
		if _, err := raw.Exec(statement); err != nil {
			raw.Close()
			t.Fatalf("建旧库：%v\n%s", err, statement)
		}
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := Open(path)
	if err != nil {
		t.Fatalf("打开旧库：%v", err)
	}
	defer st.Close()

	loaded, err := st.Load("s1")
	if err != nil {
		t.Fatalf("读旧会话：%v", err)
	}
	assertLineage(t, loaded.Header, "", "s1", 0, "root")
	if loaded.Header.CreatedAt != 1000 {
		t.Fatalf("旧会话时间戳 = %d，want 1000", loaded.Header.CreatedAt)
	}
	if len(loaded.Events) != 1 || loaded.Events[0].Content != "旧事件" {
		t.Fatalf("旧会话事件 = %+v", loaded.Events)
	}
	if loaded.Killed() {
		t.Fatal("旧会话不该已终止")
	}

	child, err := st.CreateChild(`/w`, "deepseek", "flash", "s1", 1)
	if err != nil {
		t.Fatalf("旧会话不能当父会话：%v", err)
	}
	assertLineage(t, child.Header, "s1", "s1", 1, "subagent")
	if parent, root, depth, kind := metaRow(t, st, child.ID()); parent != "s1" ||
		root != "s1" || depth != 1 || kind != "subagent" {
		t.Fatalf("子会话 meta = %q %q %d %q", parent, root, depth, kind)
	}
	children, err := st.Children("s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(children) != 1 || children[0].ID() != child.ID() {
		t.Fatalf("旧会话的 Children = %+v", children)
	}
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("旧库加子会话后 List = %d 段，want 2", len(sessions))
	}
}

func TestCompactCostAndReasoningRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "roundtrip.db")
	st := openAt(t, path)
	session, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	compact := &Compact{FromSeq: 0, ToSeq: 7, KeepLast: 6, Summary: "压缩摘要"}
	if err := session.Append(
		Event{Type: "message", Role: "assistant", Content: "答",
			Reasoning: 12, CostUSD: 0.125, PriceVersion: "2025-11"},
		Event{Type: "compact", Dir: "in", Content: "压缩摘要", Compact: compact,
			Reasoning: 3, CostUSD: 0.5, PriceVersion: "2025-11"},
	); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	st = openAt(t, path)
	defer st.Close()
	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 2 {
		t.Fatalf("读回 %d 条事件，want 2", len(loaded.Events))
	}
	assistant := loaded.Events[0]
	if assistant.Reasoning != 12 || assistant.CostUSD != 0.125 ||
		assistant.PriceVersion != "2025-11" {
		t.Fatalf("推理/费用字段丢了：%+v", assistant)
	}
	if assistant.Compact != nil {
		t.Fatalf("普通消息带了 compact：%+v", assistant.Compact)
	}
	event := loaded.Events[1]
	if event.Compact == nil || !reflect.DeepEqual(*event.Compact, *compact) {
		t.Fatalf("compact 字段丢了：%+v", event.Compact)
	}
	if event.Reasoning != 3 || event.CostUSD != 0.5 || event.PriceVersion != "2025-11" {
		t.Fatalf("compact 事件费用字段丢了：%+v", event)
	}

	var payload string
	if err := st.db.QueryRow(st.q(
		"select payload from events where session_id = ? and seq = 1"), session.ID()).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"compact"`, `"reasoning":3`, `"cost_usd":0.5`, `"price_version":"2025-11"`} {
		if !strings.Contains(payload, key) {
			t.Fatalf("payload 里没有 %s：%s", key, payload)
		}
	}

	old := []byte(`{"seq":1,"type":"message","time":5,"role":"assistant","content":"旧","output":9}`)
	var legacy Event
	if err := json.Unmarshal(old, &legacy); err != nil {
		t.Fatalf("旧事件 JSON 解不开：%v", err)
	}
	if legacy.Reasoning != 0 || legacy.CostUSD != 0 || legacy.PriceVersion != "" ||
		legacy.Compact != nil || legacy.Content != "旧" || legacy.Output != 9 {
		t.Fatalf("旧事件解出了新字段：%+v", legacy)
	}
	encoded, err := json.Marshal(Event{Type: "message", Role: "user", Content: "问"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"reasoning", "cost_usd", "price_version", "compact"} {
		if strings.Contains(string(encoded), `"`+key+`"`) {
			t.Fatalf("零值字段 %s 被写进了 JSON：%s", key, encoded)
		}
	}
}

func TestAuditFieldsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	st := openAt(t, path)
	root, err := st.Create(`/work/audit`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	child, err := st.CreateChild(`/work/audit`, "deepseek", "flash", root.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Append(Event{
		Type: "spawn", Child: child.ID(), Depth: 1, Persona: "reviewer",
		Capability: "digest-abc", Warning: "部分能力被收窄",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	st = openAt(t, path)
	defer st.Close()
	loaded, err := st.Load(root.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 1 {
		t.Fatalf("读回 %d 条事件，want 1", len(loaded.Events))
	}
	event := loaded.Events[0]
	if event.Child != child.ID() || event.Depth != 1 || event.Persona != "reviewer" ||
		event.Capability != "digest-abc" || event.Warning != "部分能力被收窄" {
		t.Fatalf("审计字段丢了：%+v", event)
	}

	var payload string
	if err := st.db.QueryRow(st.q(
		"select payload from events where session_id = ? and seq = 0"), root.ID()).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		`"child":"` + child.ID() + `"`,
		`"depth":1`,
		`"persona":"reviewer"`,
		`"capability":"digest-abc"`,
		`"warning":"部分能力被收窄"`,
	} {
		if !strings.Contains(payload, key) {
			t.Fatalf("payload 里没有 %s：%s", key, payload)
		}
	}

	var old Event
	if err := json.Unmarshal(
		[]byte(`{"seq":0,"type":"message","time":9,"role":"user","content":"旧事件"}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.Child != "" || old.Depth != 0 || old.Persona != "" ||
		old.Capability != "" || old.Warning != "" || old.Content != "旧事件" {
		t.Fatalf("旧 JSON 解出了审计字段：%+v", old)
	}

	encoded, err := json.Marshal(Event{Type: "message", Role: "user", Content: "问"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"child", "depth", "persona", "capability", "warning"} {
		if strings.Contains(string(encoded), `"`+key+`"`) {
			t.Fatalf("零值字段 %s 被写进了 JSON：%s", key, encoded)
		}
	}
}

func TestQueriesCoverLineageSQL(t *testing.T) {
	joined := strings.Join(Queries(), "\n")
	for _, needle := range []string{
		"session_meta",
		"insert into session_meta",
		"coalesce(m.parent",
		"coalesce(m.root",
		"coalesce(m.depth",
		"coalesce(m.kind",
		"where m.parent = ?",
	} {
		if !strings.Contains(joined, needle) {
			t.Fatalf("Queries() 里没有 %q", needle)
		}
	}
}

func TestChildrenAfterKilledChild(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	root, err := st.Create(`/work/root`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	child, err := st.CreateChild(`/work/root`, "deepseek", "flash", root.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Kill("子任务取消"); err != nil {
		t.Fatal(err)
	}
	children, err := st.Children(root.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(children) != 1 || !children[0].Killed() {
		t.Fatalf("终止的子会话应当仍在 Children 里：%+v", children)
	}
	if _, err := st.CreateChild(`/work/root`, "deepseek", "flash", child.ID(), 2); !errors.Is(err, ErrKilled) {
		t.Fatalf("已终止子会话还能再建孙会话：%v", err)
	}
}
