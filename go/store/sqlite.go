// 本文件是 SQLite 专属的接线：驱动名、连接串、PRAGMA。
package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgconn"
	"modernc.org/sqlite"
)

// SQLite 的驱动名，database/sql 用它找驱动。
const sqliteDriver = "sqlite"

// PRAGMA 是连接级状态：只对当前连接有效，所以用连接钩子铺到池里每一条。
var sqlitePragmas = []string{
	"pragma busy_timeout = 5000", // 另一个进程正在写时先等 5 秒，而不是立刻报 locked
	"pragma journal_mode = WAL",  // 读写不互斥
	"pragma foreign_keys = ON",
}

var configureOnce sync.Once

// configure 只做 SQLite 的配置：注册连接钩子，然后逼出一条连接把 PRAGMA 跑一遍。
func configure(db *sql.DB) error {
	configureOnce.Do(func() {
		sqlite.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext, dsn string) error {
			for _, pragma := range sqlitePragmas {
				if _, err := conn.ExecContext(context.Background(), pragma, nil); err != nil {
					return err
				}
			}
			return nil
		})
	})
	return db.Ping()
}

// sqliteDSN 在路径后加驱动参数：写事务一开始就拿写锁，
// 两个连接不会都读到同一个 max(seq)，第二个在 busy_timeout 里等。
func sqliteDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_txlock=immediate"
}

// isUnique 认主键/唯一键冲突：SQLite 的 1555（PRIMARY KEY）与 2067（UNIQUE），
// PostgreSQL 的 SQLSTATE 23505（unique_violation）。只用来触发一次重取编号，
// 别的约束错误照原样返回。
func isUnique(err error) bool {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code() == 1555 || sqliteErr.Code() == 2067
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
