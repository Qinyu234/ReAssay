//! Metadata store.
//!
//! One SQLite database in WAL mode is the single metadata writer. Rows in the
//! record tables are inserted and never rewritten; a database trigger enforces
//! that, so append-only is a property of the store rather than a convention.

use reassay_hlc::Hlc;
use rusqlite::{params, Connection, OptionalExtension};
use std::fmt;
use std::path::Path;

const SCHEMA: &str = include_str!("schema.sql");

/// Store failures.
#[derive(Debug)]
pub enum StoreError {
    Sql(rusqlite::Error),
    Corrupt(&'static str),
}

impl StoreError {
    pub fn code(&self) -> &'static str {
        match self {
            StoreError::Sql(_) => "io",
            StoreError::Corrupt(_) => "corrupt",
        }
    }
}

impl fmt::Display for StoreError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            StoreError::Sql(_) => write!(
                f,
                "The metadata database could not be accessed. \
Check disk space and file permissions, then retry."
            ),
            StoreError::Corrupt(_) => write!(
                f,
                "The metadata record looks inconsistent. Restart the workspace; \
if this persists, rebuild the local metadata."
            ),
        }
    }
}

impl std::error::Error for StoreError {}

impl From<rusqlite::Error> for StoreError {
    fn from(error: rusqlite::Error) -> Self {
        StoreError::Sql(error)
    }
}

/// One recorded trace.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TraceRow {
    pub trace_id: [u8; 16],
    pub hlc: Hlc,
    pub instruction: String,
    pub principal: String,
    pub input_snapshot: Option<[u8; 32]>,
    pub output_snapshot: Option<[u8; 32]>,
    pub status: String,
    pub error_code: Option<String>,
}

/// One snapshot record.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SnapshotRow {
    pub snapshot_id: [u8; 32],
    pub workspace_id: String,
    pub parent: Option<[u8; 32]>,
    pub root_tree: [u8; 32],
    pub hlc: Hlc,
}

/// One mount record.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MountRow {
    pub workspace_id: String,
    pub mount_path: String,
    pub source_root: String,
    pub snapshot_id: Option<[u8; 32]>,
}

/// One session record.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionRow {
    pub id: String,
    pub model: String,
    pub archived: bool,
}

/// One appended session message.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionMessage {
    pub seq: u32,
    pub role: String,
    pub payload: String,
}

/// One context record.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ContextRow {
    pub id: String,
    pub model_spec: String,
    pub archived: bool,
}

/// One appended context event.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ContextEventRow {
    pub seq: u32,
    pub kind: String,
    pub payload: String,
}

/// A single-writer handle to the metadata database.
pub struct Store {
    conn: Connection,
}

impl fmt::Debug for Store {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("Store")
    }
}

impl Store {
    /// Open (or create) the database and apply the schema.
    pub fn open(path: &Path) -> Result<Store, StoreError> {
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent).map_err(|_| StoreError::Corrupt("data dir"))?;
        }
        let conn = Connection::open(path)?;
        conn.pragma_update(None, "journal_mode", "WAL")?;
        conn.pragma_update(None, "foreign_keys", "ON")?;
        conn.pragma_update(None, "busy_timeout", 5_000)?;
        conn.execute_batch(SCHEMA)?;
        Ok(Store { conn })
    }

    /// Open an in-memory database, for tests only.
    pub fn open_memory() -> Result<Store, StoreError> {
        let conn = Connection::open_in_memory()?;
        conn.pragma_update(None, "foreign_keys", "ON")?;
        conn.execute_batch(SCHEMA)?;
        Ok(Store { conn })
    }

    /// Append one trace. Fails if the trace id already exists.
    pub fn append_trace(&self, row: &TraceRow) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO traces (trace_id, hlc_wall_ms, hlc_counter, instruction, principal,
                                 input_snapshot, output_snapshot, status, error_code)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9)",
            params![
                row.trace_id.to_vec(),
                i64::try_from(row.hlc.wall_ms).unwrap_or(i64::MAX),
                i64::from(row.hlc.counter),
                row.instruction,
                row.principal,
                row.input_snapshot.map(|id| id.to_vec()),
                row.output_snapshot.map(|id| id.to_vec()),
                row.status,
                row.error_code,
            ],
        )?;
        Ok(())
    }

    /// Number of recorded traces.
    pub fn count_traces(&self) -> Result<u64, StoreError> {
        let count: i64 = self
            .conn
            .query_row("SELECT COUNT(*) FROM traces", [], |row| row.get(0))?;
        Ok(u64::try_from(count).unwrap_or(0))
    }

    /// Read traces in HLC order, keyset paginated.
    pub fn read_traces(&self, limit: u32, after: Option<Hlc>) -> Result<Vec<TraceRow>, StoreError> {
        let (wall, counter) = match after {
            Some(hlc) => (
                i64::try_from(hlc.wall_ms).unwrap_or(i64::MAX),
                i64::from(hlc.counter),
            ),
            None => (i64::MIN, i64::MIN),
        };
        let mut statement = self.conn.prepare(
            "SELECT trace_id, hlc_wall_ms, hlc_counter, instruction, principal,
                    input_snapshot, output_snapshot, status, error_code
             FROM traces
             WHERE (hlc_wall_ms > ?1) OR (hlc_wall_ms = ?1 AND hlc_counter > ?2)
             ORDER BY hlc_wall_ms, hlc_counter
             LIMIT ?3",
        )?;
        let rows = statement.query_map(params![wall, counter, i64::from(limit)], |row| {
            let trace_id: Vec<u8> = row.get(0)?;
            let input: Option<Vec<u8>> = row.get(5)?;
            let output: Option<Vec<u8>> = row.get(6)?;
            Ok(TraceRow {
                trace_id: to_array16(&trace_id)?,
                hlc: Hlc {
                    wall_ms: u64::try_from(row.get::<_, i64>(1)?).unwrap_or(0),
                    counter: u32::try_from(row.get::<_, i64>(2)?).unwrap_or(0),
                },
                instruction: row.get(3)?,
                principal: row.get(4)?,
                input_snapshot: input.map(|bytes| to_array32(&bytes)).transpose()?,
                output_snapshot: output.map(|bytes| to_array32(&bytes)).transpose()?,
                status: row.get(7)?,
                error_code: row.get(8)?,
            })
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }

    /// Insert one snapshot record.
    pub fn insert_snapshot(&self, row: &SnapshotRow) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO snapshots (snapshot_id, workspace_id, parent, root_tree, \
             hlc_wall_ms, hlc_counter)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6)",
            params![
                row.snapshot_id.to_vec(),
                row.workspace_id,
                row.parent.map(|id| id.to_vec()),
                row.root_tree.to_vec(),
                i64::try_from(row.hlc.wall_ms).unwrap_or(i64::MAX),
                i64::from(row.hlc.counter),
            ],
        )?;
        Ok(())
    }

    /// Insert one tree record (idempotent on id).
    pub fn insert_tree(&self, tree_id: &[u8; 32], entries_json: &str) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT OR IGNORE INTO trees (tree_id, entries_json) VALUES (?1, ?2)",
            params![tree_id.to_vec(), entries_json],
        )?;
        Ok(())
    }

    /// Insert one blob record (idempotent on id).
    pub fn insert_blob(&self, blob_id: &[u8; 32], raw_size: u64) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT OR IGNORE INTO blobs (blob_id, raw_size, stored_size) VALUES (?1, ?2, ?2)",
            params![
                blob_id.to_vec(),
                i64::try_from(raw_size).unwrap_or(i64::MAX)
            ],
        )?;
        Ok(())
    }

    /// Create a workspace.
    pub fn create_workspace(
        &self,
        workspace_id: &str,
        name: &str,
        hlc: Hlc,
    ) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO workspaces (workspace_id, name, created_hlc_wall_ms, created_hlc_counter)
             VALUES (?1, ?2, ?3, ?4)",
            params![
                workspace_id,
                name,
                i64::try_from(hlc.wall_ms).unwrap_or(i64::MAX),
                i64::from(hlc.counter)
            ],
        )?;
        Ok(())
    }

    /// Resolve a workspace id from its name.
    pub fn workspace_id_by_name(&self, name: &str) -> Result<Option<String>, StoreError> {
        let id = self
            .conn
            .query_row(
                "SELECT workspace_id FROM workspaces WHERE name = ?1",
                params![name],
                |row| row.get::<_, String>(0),
            )
            .optional()?;
        Ok(id)
    }

    /// List every workspace as `(workspace_id, name)`, ordered by name.
    pub fn list_workspaces(&self) -> Result<Vec<(String, String)>, StoreError> {
        let mut statement = self
            .conn
            .prepare("SELECT workspace_id, name FROM workspaces ORDER BY name")?;
        let rows = statement.query_map([], |row| {
            Ok((row.get::<_, String>(0)?, row.get::<_, String>(1)?))
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }

    /// Add or replace one mount.
    pub fn put_mount(&self, mount: &MountRow) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO mounts (workspace_id, mount_path, source_root, snapshot_id)
             VALUES (?1, ?2, ?3, ?4)
             ON CONFLICT (workspace_id, mount_path) DO UPDATE SET
               source_root = excluded.source_root,
               snapshot_id = excluded.snapshot_id",
            params![
                mount.workspace_id,
                mount.mount_path,
                mount.source_root,
                mount.snapshot_id.map(|id| id.to_vec())
            ],
        )?;
        Ok(())
    }

    /// Remove one mount. Returns true when a row was removed.
    pub fn remove_mount(&self, workspace_id: &str, mount_path: &str) -> Result<bool, StoreError> {
        let affected = self.conn.execute(
            "DELETE FROM mounts WHERE workspace_id = ?1 AND mount_path = ?2",
            params![workspace_id, mount_path],
        )?;
        Ok(affected > 0)
    }

    /// List mounts ordered by virtual path.
    pub fn list_mounts(&self, workspace_id: &str) -> Result<Vec<MountRow>, StoreError> {
        let mut statement = self.conn.prepare(
            "SELECT workspace_id, mount_path, source_root, snapshot_id
             FROM mounts WHERE workspace_id = ?1 ORDER BY mount_path",
        )?;
        let rows = statement.query_map(params![workspace_id], |row| {
            let snapshot: Option<Vec<u8>> = row.get(3)?;
            Ok(MountRow {
                workspace_id: row.get(0)?,
                mount_path: row.get(1)?,
                source_root: row.get(2)?,
                snapshot_id: snapshot.map(|bytes| to_array32(&bytes)).transpose()?,
            })
        })?;
        let mut out = Vec::new();
        for row in rows {
            out.push(row?);
        }
        Ok(out)
    }

    /// Insert one session record.
    pub fn insert_session(
        &self,
        session_id: &str,
        model: &str,
        hlc: Hlc,
    ) -> Result<(), StoreError> {
        self.conn.execute(
            "INSERT INTO sessions (session_id, model, archived, created_hlc_wall_ms,
             VALUES (?1, ?2, 0, ?3, ?4)",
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

    /// Seal or reopen a session. Message rows stay intact.
    pub fn set_session_archived(&self, session_id: &str, archived: bool) -> Result<(), StoreError> {
        self.conn.execute(
            "UPDATE sessions SET archived = ?2 WHERE session_id = ?1",
            params![session_id, i64::from(archived)],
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

fn to_array16(bytes: &[u8]) -> rusqlite::Result<[u8; 16]> {
    <[u8; 16]>::try_from(bytes).map_err(|_| rusqlite::Error::InvalidQuery)
}

fn to_array32(bytes: &[u8]) -> rusqlite::Result<[u8; 32]> {
    <[u8; 32]>::try_from(bytes).map_err(|_| rusqlite::Error::InvalidQuery)
}

#[cfg(test)]
mod tests;
