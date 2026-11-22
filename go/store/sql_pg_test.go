package store_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"reassay/store"
)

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

var sqliteOnly = []struct {
	needle string
	why    string
}{
	{"autoincrement", "PG 用 identity 或序列，没有 autoincrement"},
	{"insert or replace", "PG 用 on conflict do update"},
	{"insert or ignore", "PG 用 on conflict do nothing"},
	{"without rowid", "SQLite 专有建表选项"},
	{"pragma ", "SQLite 专有"},
	{"ifnull(", "PG 用 coalesce"},
	{"strftime(", "SQLite 的日期函数"},
	{"julianday(", "SQLite 的日期函数"},
	{"datetime(", "SQLite 的日期函数；PG 用 timestamp"},
	{"group_concat(", "PG 用 string_agg"},
	{"last_insert_rowid(", "PG 用 returning"},
	{" glob ", "PG 用 like 或正则"},
	{"attach database", "SQLite 专有"},
	{"vacuum into", "SQLite 专有"},
}

var integerPrimaryKey = regexp.MustCompile(`(?i)\binteger\s+primary\s+key\b`)

func pgLint(query string) error {
	lower := strings.ToLower(query)
	for _, bad := range sqliteOnly {
		if strings.Contains(lower, bad.needle) {
			return &lintError{bad.needle, bad.why}
		}
	}
	if integerPrimaryKey.MatchString(query) {
		return &lintError{"integer primary key", "SQLite 的 rowid 别名；PG 不自增"}
	}
	return nil
}

type lintError struct {
	needle string
	why    string
}

func (e *lintError) Error() string {
	return "SQLite 专有写法：" + e.needle + "（" + e.why + "）"
}

func TestSQLIsPostgres(t *testing.T) {
	for _, query := range store.Queries() {
		if err := pgLint(dollar(query)); err != nil {
			t.Errorf("%v\n%s", err, query)
		}
	}
}

func TestCheckerRejectsSQLiteOnly(t *testing.T) {
	samples := []string{
		`insert or replace into sessions(id) values(?)`,
		`create table t(id integer primary key autoincrement)`,
		`pragma journal_mode = wal`,
		`create table t(id text primary key) without rowid`,
		`select ifnull(cwd, '') from sessions`,
		`create table t(id integer primary key)`,
	}
	for _, query := range samples {
		if err := pgLint(dollar(query)); err == nil {
			t.Errorf("检查器放过了 SQLite 专有写法：%s", query)
		}
	}
}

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
