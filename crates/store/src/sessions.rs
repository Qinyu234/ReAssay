use super::{SessionMessage, SessionRow, Store, StoreError};
use reassay_hlc::Hlc;
use rusqlite::params;

impl Store {
    /// Insert one session record.
    pub fn insert_session(
        &self,
        session_id: &str,
        model: &str,
        hlc: Hlc,
    ) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO sessions (session_id, model, archived, created_hlc_wall_ms,
             created_hlc_counter) VALUES (?1, ?2, 0, ?3, ?4)",
            params![
                session_id,
                model,
                i64::try_from(hlc.wall_ms).unwrap_or(i64::MAX),
                i64::from(hlc.counter)
            ],
        )?;
        Ok(())
    }

    /// Append one message to a session. Rows are never rewritten.
    pub fn append_session_message(
        &self,
        session_id: &str,
        seq: u32,
        role: &str,
        payload: &str,
    ) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO session_messages (session_id, seq, role, payload)
             VALUES (?1, ?2, ?3, ?4)",
            params![session_id, i64::from(seq), role, payload],
        )?;
        Ok(())
    }

    /// Read a session's messages in sequence order.
    pub fn read_session_messages(
        &self,
        session_id: &str,
    ) -> Result<Vec<SessionMessage>, StoreError> {
        let mut statement = self.conn.prepare(
            "SELECT seq, role, payload FROM session_messages
             WHERE session_id = ?1 ORDER BY seq",
        )?;
        let rows = statement.query_map(params![session_id], |row| {
            Ok(SessionMessage {
                seq: u32::try_from(row.get::<_, i64>(0)?).unwrap_or(0),
                role: row.get(1)?,
                payload: row.get(2)?,
            })
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }

    /// List every session record, ordered by id.
    pub fn list_sessions(&self) -> Result<Vec<SessionRow>, StoreError> {
        let mut statement = self
            .conn
            .prepare("SELECT session_id, model, archived FROM sessions ORDER BY session_id")?;
        let rows = statement.query_map([], |row| {
            Ok(SessionRow {
                id: row.get(0)?,
                model: row.get(1)?,
                archived: row.get::<_, i64>(2)? != 0,
            })
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }

    /// Seal or reopen a session. Message rows stay intact.
    pub fn set_session_archived(&self, session_id: &str, archived: bool) -> Result<(), StoreError> {
        self.conn.execute(
            "UPDATE sessions SET archived = ?2 WHERE session_id = ?1",
            params![session_id, i64::from(archived)],
        )?;
        Ok(())
    }
}
