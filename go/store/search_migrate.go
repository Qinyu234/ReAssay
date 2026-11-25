package store

import (
	"context"
	"database/sql"
	"fmt"
)

type searchUpdate struct {
	rowid int64
	text  string
}

func ensureSearchText(db *sql.DB) error {
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := prepareSearch(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func prepareSearch(tx *sql.Tx) error {
	if err := ensureSearchColumn(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`create index if not exists events_search on events(search_text)`); err != nil {
		return err
	}
	return backfillSearch(tx)
}

func ensureSearchColumn(tx *sql.Tx) error {
	found, err := hasSearchColumn(tx)
	if err != nil || found {
		return err
	}
	_, err = tx.Exec(`alter table events add column search_text text not null default ''`)
	return err
}

func hasSearchColumn(tx *sql.Tx) (bool, error) {
	var count int
	err := tx.QueryRow(`select count(*) from pragma_table_info('events') where name = 'search_text'`).Scan(&count)
	return count > 0, err
}

func backfillSearch(tx *sql.Tx) error {
	for {
		updates, err := pendingSearch(tx)
		if err != nil {
			return err
		}
		if len(updates) == 0 {
			return nil
		}
		if err := applySearchUpdates(tx, updates); err != nil {
			return err
		}
	}
}

func applySearchUpdates(tx *sql.Tx, updates []searchUpdate) error {
	for _, item := range updates {
		if _, err := tx.Exec(`update events set search_text = ? where rowid = ?`, item.text, item.rowid); err != nil {
			return fmt.Errorf("backfill event %d: %w", item.rowid, err)
		}
	}
	return nil
}

func pendingSearch(tx *sql.Tx) ([]searchUpdate, error) {
	rows, err := tx.Query(`select rowid, payload from events where search_text = '' limit 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var updates []searchUpdate
	for rows.Next() {
		var item searchUpdate
		var payload string
		if err := rows.Scan(&item.rowid, &payload); err != nil {
			return nil, err
		}
		item.text = searchText([]byte(payload))
		updates = append(updates, item)
	}
	return updates, rows.Err()
}
