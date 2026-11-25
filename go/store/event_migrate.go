package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

type eventIDUpdate struct {
	rowid int64
	id    string
}

func ensureEventIDs(db *sql.DB) error {
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureEventIDColumn(tx); err != nil {
		return err
	}
	if err := backfillEventIDs(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`create unique index if not exists events_id on events(session_id, id) where id <> ''`); err != nil {
		return err
	}
	return tx.Commit()
}

func ensureEventIDColumn(tx *sql.Tx) error {
	var count int
	err := tx.QueryRow(`select count(*) from pragma_table_info('events') where name = 'id'`).Scan(&count)
	if err != nil || count > 0 {
		return err
	}
	_, err = tx.Exec(`alter table events add column id text not null default ''`)
	return err
}

func backfillEventIDs(tx *sql.Tx) error {
	for {
		updates, err := pendingEventIDs(tx)
		if err != nil || len(updates) == 0 {
			return err
		}
		for _, item := range updates {
			if _, err := tx.Exec(`update events set id = ? where rowid = ?`, item.id, item.rowid); err != nil {
				return fmt.Errorf("backfill event id %d: %w", item.rowid, err)
			}
		}
	}
}

func pendingEventIDs(tx *sql.Tx) ([]eventIDUpdate, error) {
	rows, err := tx.Query(`select rowid, payload from events where id = '' limit 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var updates []eventIDUpdate
	for rows.Next() {
		var item eventIDUpdate
		var payload string
		if err := rows.Scan(&item.rowid, &payload); err != nil {
			return nil, err
		}
		var event Event
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			return nil, err
		}
		item.id = event.ID
		if item.id != "" {
			updates = append(updates, item)
		}
	}
	return updates, rows.Err()
}
