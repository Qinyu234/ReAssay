// 本文件是 PostgreSQL 专属的接线：驱动名、占位符、连接。
package store

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// postgresDriver 是 pgx 注册给 database/sql 的驱动名。
const postgresDriver = "pgx"

// isPostgresURL 认连接串；文件路径和空串都归 SQLite。
func isPostgresURL(url string) bool {
	lower := strings.ToLower(url)
	return strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://")
}

// openPostgres 连上去并建表。连接串原样交给 pgx，不拆不改。
func openPostgres(url string) (*Store, error) {
	db, err := sql.Open(postgresDriver, url)
	if err != nil {
		return nil, err
	}
	// 池子上限：这是个 CLI，不会有几十个并发，但长跑的进程不该把连接攒到
	// 服务端的 max_connections 上。默认值是「无上限」，那是库的默认，不是我们的。
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return prepareStore(db, rebindDollar, sqlLockSession)
}

// rebindDollar 把 ? 依次换成 $1..$n。
//
// 只按字节扫：库里的 SQL 没有引号里的 ?（Queries 那个测试会保证没有新语法
// 偷偷绕过这里）。不做通用解析器——那东西要处理注释、美元引号、转义，
// 写错了比不写更危险。
func rebindDollar(query string) string {
	var b strings.Builder
	b.Grow(len(query) + 8)
	n := 0
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}
