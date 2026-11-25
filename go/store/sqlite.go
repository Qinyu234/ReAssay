package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"

	"modernc.org/sqlite"
)

const sqliteDriver = "sqlite"

var sqlitePragmas = []string{
	"pragma busy_timeout = 5000",
	"pragma journal_mode = WAL",
	"pragma foreign_keys = ON",
}

var configureOnce sync.Once

var configureErr error

func configure(db *sql.DB) error {
	configureOnce.Do(func() {
		configureErr = registerFold()
		if configureErr != nil {
			return
		}
		sqlite.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext, dsn string) error {
			for _, pragma := range sqlitePragmas {
				if _, err := conn.ExecContext(context.Background(), pragma, nil); err != nil {
					return err
				}
			}
			return nil
		})
	})
	if configureErr != nil {
		return configureErr
	}
	return db.Ping()
}

func sqliteDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_txlock=immediate"
}

func isUnique(err error) bool {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code() == 1555 || sqliteErr.Code() == 2067
	}
	return false
}
