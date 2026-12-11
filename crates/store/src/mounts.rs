use super::{to_array32, MountRow, Store, StoreError};
use reassay_hlc::Hlc;
use rusqlite::{params, OptionalExtension};

impl Store {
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
}
