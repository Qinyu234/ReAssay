mod context;
mod mounts;
mod sessions;
mod snapshots;
mod trace;

use reassay_hlc::Hlc;
use rusqlite::Connection;
use std::fmt;

pub(crate) const SCHEMA: &str = include_str!("schema.sql");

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

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SnapshotRow {
    pub snapshot_id: [u8; 32],
    pub workspace_id: String,
    pub parent: Option<[u8; 32]>,
    pub root_tree: [u8; 32],
    pub hlc: Hlc,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MountRow {
    pub workspace_id: String,
    pub mount_path: String,
    pub source_root: String,
    pub snapshot_id: Option<[u8; 32]>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionRow {
    pub id: String,
    pub model: String,
    pub archived: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionMessage {
    pub seq: u32,
    pub role: String,
    pub payload: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ContextRow {
    pub id: String,
    pub model_spec: String,
    pub archived: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ContextEventRow {
    pub seq: u32,
    pub kind: String,
    pub payload: String,
}

pub struct Store {
    conn: Connection,
}

impl fmt::Debug for Store {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("Store")
    }
}

pub(crate) fn to_array16(bytes: &[u8]) -> rusqlite::Result<[u8; 16]> {
    <[u8; 16]>::try_from(bytes).map_err(|_| rusqlite::Error::InvalidQuery)
}

pub(crate) fn to_array32(bytes: &[u8]) -> rusqlite::Result<[u8; 32]> {
    <[u8; 32]>::try_from(bytes).map_err(|_| rusqlite::Error::InvalidQuery)
}

#[cfg(test)]
mod tests;
