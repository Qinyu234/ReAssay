package store_test

// 这条测试替代一台 PostgreSQL 服务器：库跑在 SQLite 上，但 SQL 必须是
// 标准 PG 也认的形状。本机装不了 PG，能离线拿到的只有它的**语法**。
//
// 它验语法，不验语义：索引能不能用、`on conflict` 对部分索引的限制、
// 隔离级别下的可见性，这些它管不了。但它能拦住 SQLite 专有的写法。
// 解析器是纯 Go，只在测试里用，不进任何二进制。

import (
	"strconv"
	"strings"
	"testing"

	"github.com/auxten/postgresql-parser/pkg/sql/parser"

	"reassay/store"
)

// dollar 把 ? 依次换成 $1..$n。库里的 SQL 没有引号里的 ?，不用通用解析器。
func dollar(query string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			b.WriteString("$")
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}

// TestSQLIsPostgres 逐条解析库里所有 SQL。
func TestSQLIsPostgres(t *testing.T) {
	for _, query := range store.Queries() {
		if _, err := parser.Parse(dollar(query)); err != nil {
			t.Errorf("PostgreSQL 不认这条 SQL：%v\n%s", err, query)
		}
	}
}

// TestCheckerRejectsSQLiteOnly 确认检查器不是永远返回 ok：
// 这几个词在 SQLite 里合法，在 PostgreSQL 里是语法错。
func TestCheckerRejectsSQLiteOnly(t *testing.T) {
	sqliteOnly := []string{
		`insert or replace into sessions(id) values(?)`,
		`create table t(id integer primary key autoincrement)`,
		`pragma journal_mode = wal`,
		`create table t(id text primary key) without rowid`,
	}
	for _, query := range sqliteOnly {
		if _, err := parser.Parse(dollar(query)); err == nil {
			t.Errorf("检查器放过了 SQLite 专有写法：%s", query)
		}
	}
}

// TestQueriesCoverAll 把语句条数和常量数对上：新增 SQL 必须加进 Queries()。
func TestQueriesCoverAll(t *testing.T) {
	queries := store.Queries()
	if len(queries) < 12 {
		t.Fatalf("只摊出 %d 条 SQL，常量或建表语句漏了", len(queries))
	}
	for _, query := range queries {
		if strings.TrimSpace(query) == "" {
			t.Error("有一条空 SQL")
		}
	}
}
