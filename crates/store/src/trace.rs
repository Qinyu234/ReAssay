use super::{to_array16, to_array32, Store, StoreError, TraceRow, SCHEMA};
use reassay_hlc::Hlc;
use rusqlite::{params, Connection, OptionalExtension};
use std::path::Path;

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

    /// Highest HLC recorded so far, used to seed the clock after a restart.
    pub fn latest_hlc(&self) -> Result<Option<Hlc>, StoreError> {
        let row: Option<(i64, i64)> = self
            .conn
            .query_row(
                "SELECT hlc_wall_ms, hlc_counter FROM traces
                 ORDER BY hlc_wall_ms DESC, hlc_counter DESC LIMIT 1",
                [],
                |row| Ok((row.get(0)?, row.get(1)?)),
            )
            .optional()?;
        Ok(row.map(|(wall, counter)| Hlc {
            wall_ms: u64::try_from(wall).unwrap_or(0),
            counter: u32::try_from(counter).unwrap_or(0),
        }))
    }

    /// Read one trace by id.
    pub fn read_trace(&self, trace_id: &[u8; 16]) -> Result<Option<TraceRow>, StoreError> {
        let mut statement = self.conn.prepare(
            "SELECT trace_id, hlc_wall_ms, hlc_counter, instruction, principal,
                    input_snapshot, output_snapshot, status, error_code
             FROM traces WHERE trace_id = ?1",
        )?;
        let mut rows = statement.query_map(params![trace_id.to_vec()], |row| {
            let id: Vec<u8> = row.get(0)?;
            let input: Option<Vec<u8>> = row.get(5)?;
            let output: Option<Vec<u8>> = row.get(6)?;
            Ok(TraceRow {
                trace_id: to_array16(&id)?,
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
        match rows.next() {
            Some(row) => Ok(Some(row?)),
            None => Ok(None),
        }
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
}
