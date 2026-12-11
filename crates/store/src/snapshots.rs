use super::{SnapshotRow, Store, StoreError};
use rusqlite::params;

impl Store {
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
}
