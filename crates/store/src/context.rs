use super::{ContextEventRow, ContextRow, Store, StoreError};
use rusqlite::params;

impl Store {
    /// Insert one context record.
    pub fn insert_context(&self, context_id: &str, model_spec: &str) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO contexts (context_id, model_spec, archived) VALUES (?1, ?2, 0)",
            params![context_id, model_spec],
        )?;
        Ok(())
    }

    /// Append one context event. Rows are never rewritten.
    pub fn append_context_event(
        &self,
        context_id: &str,
        seq: u32,
        kind: &str,
        payload: &str,
    ) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO context_events (context_id, seq, kind, payload)
             VALUES (?1, ?2, ?3, ?4)",
            params![context_id, i64::from(seq), kind, payload],
        )?;
        Ok(())
    }

    /// Read a context's events in sequence order.
    pub fn read_context_events(
        &self,
        context_id: &str,
    ) -> Result<Vec<ContextEventRow>, StoreError> {
        let mut statement = self.conn.prepare(
            "SELECT seq, kind, payload FROM context_events
             WHERE context_id = ?1 ORDER BY seq",
        )?;
        let rows = statement.query_map(params![context_id], |row| {
            Ok(ContextEventRow {
                seq: u32::try_from(row.get::<_, i64>(0)?).unwrap_or(0),
                kind: row.get(1)?,
                payload: row.get(2)?,
            })
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }

    /// Seal or reopen a context. History rows stay intact.
    pub fn set_context_archived(&self, context_id: &str, archived: bool) -> Result<(), StoreError> {
        self.conn.execute(
            "UPDATE contexts SET archived = ?2 WHERE context_id = ?1",
            params![context_id, i64::from(archived)],
        )?;
        Ok(())
    }

    /// List every context record, ordered by id.
    pub fn list_contexts(&self) -> Result<Vec<ContextRow>, StoreError> {
        let mut statement = self
            .conn
            .prepare("SELECT context_id, model_spec, archived FROM contexts ORDER BY context_id")?;
        let rows = statement.query_map([], |row| {
            Ok(ContextRow {
                id: row.get(0)?,
                model_spec: row.get(1)?,
                archived: row.get::<_, i64>(2)? != 0,
            })
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }
}
