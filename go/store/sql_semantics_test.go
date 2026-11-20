package store

// 这个文件不是测功能，是测**对引擎的依赖**。
//
// 选型只留 SQLite 和 PostgreSQL，理由不是它们常见，而是它们不偷偷改数据。
// 每个用例对应一条我们真要的东西；注释里写着哪一类引擎会在这一条上破。
// 这些依赖必须是可观察的：光在文档里写「我们用标准 SQL」不算。

import (
	"strings"
	"testing"
)

// insertSession 直接写一行会话头，用来造公开 API 造不出的 id。
func insertSession(t *testing.T, st *Store, id, provider, model string) {
	t.Helper()
	if _, err := st.db.Exec(translateSQL(sqlInsertSession),
		id, provider, model, "p", "/w", 1, 1); err != nil {
		t.Fatalf("插 %q：%v", id, err)
	}
}

// 依赖一：文本比较是**逐字节**的。
//
// MySQL 的默认排序规则（utf8mb4_*_ai_ci）不区分大小写，'S1' 和 's1' 是同一个
// 主键——会话名会互相顶掉，而且不报错，只是少一行。SQLite 和 PG 都是逐字节比。
func TestIDComparisonIsCaseSensitive(t *testing.T) {
	st := openSQLite(t)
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

// 依赖二：主键可以是**不限长的文本**，不要前缀长度。
//
// MySQL 的 TEXT 列进索引必须给前缀长度（`id text(20) primary key`），
// 也就是主键只比前 20 个字节——长 id 会静默撞车。
func TestTextKeyHasNoPrefixLength(t *testing.T) {
	st := openSQLite(t)
	defer st.Close()

	long := strings.Repeat("会话-", 60) // 远超任何前缀长度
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

// 依赖三：整数是整数，不是浮点。
//
// 毫秒时间戳过了 2^53 就会在浮点里丢位；有的引擎把整数列当 double 存。
// 时间戳差 1 毫秒看起来没事，但 seq 差 1 就是另一条记录。
func TestIntegersAreExact(t *testing.T) {
	st := openSQLite(t)
	defer st.Close()

	want := int64(1)<<53 + 1 // 浮点存不下的那个数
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

// 依赖四：文本原样往返——不截断、不转码、不吃掉引号和控制字符。
//
// 非严格模式的 MySQL 会截断超长字符串、把非法字符换成 '?'，只给一条 warning。
// 会话内容被截断等于记录失真，这比报错糟得多。
func TestTextSurvivesExactly(t *testing.T) {
	st := openSQLite(t)
	defer st.Close()

	// 中文、emoji、换行、反斜杠、引号、NUL，再补长到超过 64KB。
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
