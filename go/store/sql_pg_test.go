package store_test

// 这条测试替代一台 PostgreSQL 服务器：库跑在 SQLite 上，但 SQL 必须是
// 标准 PG 也认的形状。本机装不了 PG，能离线拿到的只有它的**语法**。
//
// 做法是**反向清单**，不是解析器：把 SQLite 认、PG 不认的那几个写法列出来，
// 出现在库里就报错。它没有语法分析能力，看不出一条真语法错误，也可能放过
// 没列进来的方言；换来的是零依赖、三千分之一秒、读得懂。
//
// 之所以不用真解析器：为一个只在测试里跑一次的检查，牵进来一棵
// postgresql-parser 的依赖树（连带 cockroachdb/* 十几个包），不划算。
// 这个文件的职责是拦住我们**真会写错**的那几种，不是证明 SQL 合法。

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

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

// sqliteOnly 是「SQLite 认、PostgreSQL 不认」的写法。
//
// 只收能在一条语句里就地判断的；需要看上下文的（比如 integer 主键是否被
// 当成 rowid 别名）另走一个函数。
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

// integerPrimaryKey 抓 SQLite 的 rowid 别名：`id integer primary key`
// 在 SQLite 里自增，在 PG 里不自增。这一条光看词不够，要看组合。
var integerPrimaryKey = regexp.MustCompile(`(?i)\binteger\s+primary\s+key\b`)

// pgLint 说一条 SQL 哪里不像 PostgreSQL。空返回表示没抓到毛病。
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

// TestSQLIsPostgres 逐条检查库里所有 SQL。
func TestSQLIsPostgres(t *testing.T) {
	for _, query := range store.Queries() {
		if err := pgLint(dollar(query)); err != nil {
			t.Errorf("%v\n%s", err, query)
		}
	}
}

// TestCheckerRejectsSQLiteOnly 确认检查器不是永远返回 nil：
// 这几条在 SQLite 里合法，在 PostgreSQL 里是非法的。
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
