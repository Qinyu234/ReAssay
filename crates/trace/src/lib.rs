//! Content-addressed snapshot projection.
//!
//! One accepted instruction produces one trace. A snapshot is the tree the trace
//! projects to. Trees are Merkle-shaped: a directory hash covers entry names,
//! kinds, and child hashes.

use reassay_path::RelPath;
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::fmt;
use std::fs;
use std::io;
use std::path::Path;

/// Default cap on files visited by one projection.
pub const DEFAULT_MAX_FILES: usize = 20_000;
/// Files larger than this are recorded as skipped, not read.
pub const MAX_FILE_BYTES: u64 = 32 * 1024 * 1024;

/// A file at or below the cap is read; a file above it is recorded oversized.
pub fn is_oversized(len: u64) -> bool {
    len > MAX_FILE_BYTES
}

/// Errors raised while projecting a directory.
#[derive(Debug)]
pub enum ProjectionError {
    Io { path: String, source: io::Error },
    TooManyFiles { limit: usize },
}

impl ProjectionError {
    pub fn code(&self) -> &'static str {
        match self {
            ProjectionError::Io { .. } => "io",
            ProjectionError::TooManyFiles { .. } => "too_many_files",
        }
    }
}

impl fmt::Display for ProjectionError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ProjectionError::Io { path, .. } => write!(
                f,
                "Could not read \"{path}\" while collecting the workspace snapshot. \
Check file permissions and that the file is not locked."
            ),
            ProjectionError::TooManyFiles { limit } => write!(
                f,
                "Too many files to collect into one snapshot (limit {limit}). \
Narrow the folder or raise the limit."
            ),
        }
    }
}

impl std::error::Error for ProjectionError {}

/// One directory entry in a projected tree.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct TreeEntry {
    pub name: String,
    pub kind: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub hash: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub exec: Option<bool>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub size: Option<u64>,
}

/// Everything one projection produced.
#[derive(Debug, Default)]
pub struct Projection {
    pub tree_id: [u8; 32],
    pub entries_json: String,
    pub blobs: Vec<([u8; 32], Vec<u8>)>,
    pub trees: Vec<([u8; 32], String)>,
    pub files: usize,
    pub symlinks: usize,
    pub oversized: usize,
}

/// SHA-256 of bytes as a hex string.
pub use reassay_fsatoms::hex;

/// SHA-256 of bytes.
pub fn sha256(bytes: &[u8]) -> [u8; 32] {
    let mut hasher = Sha256::new();
    hasher.update(bytes);
    hasher.finalize().into()
}

/// Sort key matching git's directory rule: directories compare as `name/`.
fn sort_key(entry: &TreeEntry) -> String {
    if entry.kind == "dir" {
        format!("{}/", entry.name)
    } else {
        entry.name.clone()
    }
}

/// Hash one entry list into a tree id.
pub fn tree_id(entries: &[TreeEntry]) -> [u8; 32] {
    let mut sorted = entries.to_vec();
    sorted.sort_by_key(sort_key);
    let json = serde_json::to_string(&sorted).unwrap_or_default();
    sha256(json.as_bytes())
}

/// Project a host directory into a snapshot.
pub fn project_dir(root: &Path, max_files: usize) -> Result<Projection, ProjectionError> {
    let mut budget = max_files;
    let mut projection = Projection::default();
    project_inner(root, "", &mut budget, &mut projection)?;
    Ok(projection)
}

/// Every child of `dir` that may enter the tree, sorted by name.
fn children_of(
    dir: &Path,
    virtual_prefix: &str,
) -> Result<Vec<(String, PathKind)>, ProjectionError> {
    let io_error = |path: &str, source| ProjectionError::Io {
        path: path.to_string(),
        source,
    };
    let read = fs::read_dir(dir).map_err(|source| io_error(virtual_prefix, source))?;
    let mut children: Vec<(String, PathKind)> = Vec::new();
    for item in read {
        let item = item.map_err(|source| io_error(virtual_prefix, source))?;
        let name = item.file_name().to_string_lossy().to_string();
        if name == ".reassay" || name == ".git" {
            continue;
        }
        if RelPath::parse(&name).is_err() {
            continue;
        }
        let file_type = item.file_type().map_err(|source| io_error(&name, source))?;
        let kind = if file_type.is_symlink() {
            PathKind::Symlink
        } else if file_type.is_dir() {
            PathKind::Dir
        } else {
            PathKind::File
        };
        children.push((name, kind));
    }
    children.sort_by(|left, right| left.0.cmp(&right.0));
    Ok(children)
}

fn project_inner(
    dir: &Path,
    virtual_prefix: &str,
    budget: &mut usize,
    out: &mut Projection,
) -> Result<[u8; 32], ProjectionError> {
    let mut entries: Vec<TreeEntry> = Vec::new();
    let children = children_of(dir, virtual_prefix)?;

    for (name, kind) in children {
        let child_virtual = if virtual_prefix.is_empty() {
            name.clone()
        } else {
            format!("{virtual_prefix}/{name}")
        };
        let entry = match kind {
            PathKind::Symlink => project_symlink_entry(name, out),
            PathKind::Dir => project_dir_entry(dir, &name, &child_virtual, budget, out)?,
            PathKind::File => project_file_entry(dir, &name, &child_virtual, budget, out)?,
        };
        entries.push(entry);
    }

    let id = tree_id(&entries);
    let json = serde_json::to_string(&entries).unwrap_or_else(|_| "[]".to_string());
    out.trees.push((id, json));
    if virtual_prefix.is_empty() {
        out.entries_json = serde_json::to_string(&entries).unwrap_or_else(|_| "[]".to_string());
        out.tree_id = id;
    }
    Ok(id)
}

fn project_symlink_entry(name: String, out: &mut Projection) -> TreeEntry {
    out.symlinks += 1;
    TreeEntry {
        name,
        kind: "symlink".to_string(),
        hash: None,
        exec: None,
        size: None,
    }
}

fn project_dir_entry(
    dir: &Path,
    name: &str,
    child_virtual: &str,
    budget: &mut usize,
    out: &mut Projection,
) -> Result<TreeEntry, ProjectionError> {
    let child_hash = project_inner(&dir.join(name), child_virtual, budget, out)?;
    Ok(TreeEntry {
        name: name.to_string(),
        kind: "dir".to_string(),
        hash: Some(hex(&child_hash)),
        exec: None,
        size: None,
    })
}

fn project_file_entry(
    dir: &Path,
    name: &str,
    child_virtual: &str,
    budget: &mut usize,
    out: &mut Projection,
) -> Result<TreeEntry, ProjectionError> {
    if *budget == 0 {
        return Err(ProjectionError::TooManyFiles {
            limit: DEFAULT_MAX_FILES,
        });
    }
    *budget -= 1;
    let path = dir.join(name);
    let metadata = fs::metadata(&path).map_err(|source| ProjectionError::Io {
        path: child_virtual.to_string(),
        source,
    })?;
    if is_oversized(metadata.len()) {
        out.oversized += 1;
        return Ok(TreeEntry {
            name: name.to_string(),
            kind: "file".to_string(),
            hash: None,
            exec: Some(is_exec(&metadata)),
            size: Some(metadata.len()),
        });
    }
    let bytes = fs::read(&path).map_err(|source| ProjectionError::Io {
        path: child_virtual.to_string(),
        source,
    })?;
    let blob = sha256(&bytes);
    out.blobs.push((blob, bytes));
    out.files += 1;
    Ok(TreeEntry {
        name: name.to_string(),
        kind: "file".to_string(),
        hash: Some(hex(&blob)),
        exec: Some(is_exec(&metadata)),
        size: Some(metadata.len()),
    })
}

enum PathKind {
    File,
    Dir,
    Symlink,
}

#[cfg(unix)]
fn is_exec(metadata: &fs::Metadata) -> bool {
    use std::os::unix::fs::PermissionsExt;
    metadata.permissions().mode() & 0o111 != 0
}

#[cfg(not(unix))]
fn is_exec(_metadata: &fs::Metadata) -> bool {
    false
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs as stdfs;

    use reassay_test_support::{ScratchDir, TempDir};

    fn temp_dir(name: &str) -> ScratchDir {
        TempDir::new(&format!("reassay-trace-{name}"))
    }

    #[test]
    fn error_codes_and_messages_are_typed() {
        let io = ProjectionError::Io {
            path: "a/b".to_string(),
            source: io::Error::new(io::ErrorKind::NotFound, "missing"),
        };
        assert_eq!(io.code(), "io");
        assert!(io.to_string().contains("a/b"));

        let too_many = ProjectionError::TooManyFiles { limit: 12 };
        assert_eq!(too_many.code(), "too_many_files");
        assert!(too_many.to_string().contains("12"));
    }

    #[test]
    fn empty_dir_has_a_stable_hash() {
        let dir = temp_dir("empty");
        let first = project_dir(&dir, 100).unwrap();
        let second = project_dir(&dir, 100).unwrap();
        let first_bytes = format!("{first:?}").into_bytes();
        let second_bytes = format!("{second:?}").into_bytes();
        assert_eq!(first_bytes, second_bytes, "two outputs match byte-for-byte");
        assert_eq!(first.files, 0);
    }
    #[test]
    fn same_bytes_produce_the_same_tree_id() {
        let a = temp_dir("same-a");
        let b = temp_dir("same-b");
        stdfs::write(a.join("x.txt"), b"hello").unwrap();
        stdfs::write(b.join("x.txt"), b"hello").unwrap();
        let first = format!("{:?}", project_dir(&a, 100).unwrap()).into_bytes();
        let second = format!("{:?}", project_dir(&b, 100).unwrap()).into_bytes();
        assert_eq!(first, second, "two projections match byte-for-byte");
    }
    #[test]
    fn different_bytes_produce_a_different_tree_id() {
        let dir = temp_dir("diff");
        stdfs::write(dir.join("x.txt"), b"one").unwrap();
        let first = project_dir(&dir, 100).unwrap().tree_id;
        stdfs::write(dir.join("x.txt"), b"two").unwrap();
        let second = project_dir(&dir, 100).unwrap().tree_id;
        assert_ne!(first, second);
    }
    #[test]
    fn nested_dirs_are_projected() {
        let dir = temp_dir("nested");
        stdfs::create_dir_all(dir.join("a/b")).unwrap();
        stdfs::write(dir.join("a/b/c.txt"), b"deep").unwrap();
        let projection = project_dir(&dir, 100).unwrap();
        assert_eq!(projection.files, 1);
        assert!(projection.trees.len() >= 3);
        assert!(projection.entries_json.contains("\"a\""));
    }
    #[test]
    fn oversized_files_are_counted_without_reading_or_hashing() {
        let dir = temp_dir("oversized-entry");
        let path = dir.join("large.bin");
        let file = stdfs::File::create(&path).unwrap();
        file.set_len(MAX_FILE_BYTES + 1).unwrap();
        drop(file);

        let projection = project_dir(&dir, 100).unwrap();
        assert_eq!(projection.oversized, 1);
        assert_eq!(projection.files, 0);
        assert_eq!(projection.blobs, []);
        let entries: Vec<TreeEntry> = serde_json::from_str(&projection.entries_json).unwrap();
        let entry = entries
            .iter()
            .find(|entry| entry.name == "large.bin")
            .unwrap();
        assert_eq!(entry.hash, None);
        assert_eq!(entry.size, Some(MAX_FILE_BYTES + 1));
    }

    #[cfg(not(unix))]
    #[test]
    fn non_unix_exec_bit_is_reported_false() {
        let dir = temp_dir("non-unix-exec");
        stdfs::write(dir.join("x"), b"x").unwrap();
        let projection = project_dir(&dir, 100).unwrap();
        let entries: Vec<TreeEntry> = serde_json::from_str(&projection.entries_json).unwrap();
        let entry = entries.iter().find(|entry| entry.name == "x").unwrap();
        assert_eq!(entry.exec, Some(false));
    }

    #[test]
    fn file_budget_is_enforced() {
        let dir = temp_dir("budget");
        for index in 0..5 {
            stdfs::write(dir.join(format!("f{index}.txt")), b"x").unwrap();
        }
        let error = project_dir(&dir, 2).unwrap_err();
        assert!(matches!(error, ProjectionError::TooManyFiles { .. }));
    }

    #[cfg(unix)]
    #[test]
    fn exec_bit_is_recorded_in_projection() {
        use std::os::unix::fs::PermissionsExt;
        let dir = temp_dir("exec");
        let exec = dir.join("run.sh");
        stdfs::write(&exec, b"#!/bin/sh").unwrap();
        stdfs::set_permissions(&exec, stdfs::Permissions::from_mode(0o755)).unwrap();
        let plain = dir.join("plain.txt");
        stdfs::write(&plain, b"x").unwrap();

        let projection = project_dir(&dir, 100).unwrap();
        let entries: Vec<TreeEntry> = serde_json::from_str(&projection.entries_json).unwrap();
        let run = entries.iter().find(|e| e.name == "run.sh").unwrap();
        let plain_e = entries.iter().find(|e| e.name == "plain.txt").unwrap();
        assert_eq!(run.exec, Some(true));
        assert_eq!(plain_e.exec, Some(false));
    }

    #[cfg(unix)]
    #[test]
    fn symlink_is_counted_not_followed() {
        let dir = temp_dir("symlink");
        stdfs::write(dir.join("target.txt"), b"x").unwrap();
        std::os::unix::fs::symlink(dir.join("target.txt"), dir.join("link")).unwrap();
        let projection = project_dir(&dir, 100).unwrap();
        assert_eq!(projection.symlinks, 1);
        assert!(projection.entries_json.contains("\"link\""));
    }
    #[test]
    fn hidden_dot_dirs_are_skipped() {
        let dir = temp_dir("hidden");
        stdfs::create_dir_all(dir.join(".git")).unwrap();
        stdfs::create_dir_all(dir.join(".reassay")).unwrap();
        stdfs::write(dir.join("visible.txt"), b"ok").unwrap();
        let projection = project_dir(&dir, 100).unwrap();
        assert!(projection.entries_json.contains("visible.txt"));
        assert!(!projection.entries_json.contains(".git"));
        assert!(!projection.entries_json.contains(".reassay"));
    }

    #[test]
    fn oversized_threshold_is_fixed() {
        assert_eq!(MAX_FILE_BYTES, 32 * 1024 * 1024);
    }

    #[test]
    fn oversized_boundary_is_exclusive() {
        assert!(!is_oversized(MAX_FILE_BYTES));
        assert!(is_oversized(MAX_FILE_BYTES + 1));
        assert!(!is_oversized(0));
    }

    #[test]
    fn tree_id_is_order_independent() {
        let a = TreeEntry {
            name: "a".into(),
            kind: "file".into(),
            hash: Some("00".into()),
            exec: Some(false),
            size: Some(1),
        };
        let b = TreeEntry {
            name: "b".into(),
            kind: "file".into(),
            hash: Some("11".into()),
            exec: Some(false),
            size: Some(1),
        };
        assert_eq!(tree_id(&[a.clone(), b.clone()]), tree_id(&[b, a]));
    }

    #[test]
    fn directory_sorts_as_if_it_had_a_trailing_slash() {
        let file = TreeEntry {
            name: "a.txt".into(),
            kind: "file".into(),
            hash: Some("00".into()),
            exec: Some(false),
            size: Some(1),
        };
        let dir = TreeEntry {
            name: "a".into(),
            kind: "dir".into(),
            hash: Some("11".into()),
            exec: None,
            size: None,
        };
        let mut sorted = [file, dir];
        sorted.sort_by_key(sort_key);
        assert_eq!(sorted[0].name, "a.txt");
        assert_eq!(sorted[1].name, "a");
    }

    #[test]
    fn hex_is_lowercase_and_fixed_width() {
        assert_eq!(hex(&[0x00, 0xab, 0xff]), "00abff");
        assert_eq!(hex(&sha256(b"")).len(), 64);
    }
}
