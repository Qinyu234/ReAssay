use super::*;
use reassay_path::RelPath;
use std::fs;
use std::path::{Path, PathBuf};

mod atoms;
mod oracle;
mod write;

use reassay_test_support::TempDir;

fn rel(raw: &str) -> RelPath {
    RelPath::parse(raw).unwrap()
}

#[test]
fn panicking_drop_still_removes_the_directory() {
    let observed = std::sync::Arc::new(std::sync::Mutex::new(None));
    let slot = observed.clone();
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let dir = TempDir::new("panic-cleanup");
        *slot.lock().unwrap() = Some(dir.path());
        panic!("deliberate failure");
    }));
    assert!(result.is_err());
    let path = observed.lock().unwrap().clone().unwrap();
    assert!(!path.exists(), "panic path must still remove the directory");
}

#[test]
fn leaked_directory_fails_the_owning_test() {
    let dir = TempDir::new("synthetic-leak");
    let path = dir.path();
    fs::remove_dir_all(&path).unwrap();
    fs::write(&path, b"x").unwrap();
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| drop(dir)));
    assert!(result.is_err(), "failed cleanup must panic the owning test");
    fs::remove_file(&path).unwrap();
    assert!(!path.exists(), "manual cleanup must leave nothing behind");
}

fn tree_hash(base: &Path) -> [u8; 32] {
    use sha2::{Digest, Sha256};
    let mut hasher = Sha256::new();
    let mut walk: Vec<PathBuf> = vec![base.to_path_buf()];
    while let Some(dir) = walk.pop() {
        let Ok(entries) = fs::read_dir(&dir) else {
            continue;
        };
        for entry in entries.flatten() {
            hash_entry(base, entry.path(), &mut walk, &mut hasher);
        }
    }
    hasher.finalize().into()
}

fn hash_entry(base: &Path, path: PathBuf, walk: &mut Vec<PathBuf>, hasher: &mut impl sha2::Digest) {
    if path.is_dir() {
        walk.push(path);
        return;
    }
    let relative = path.strip_prefix(base).unwrap();
    hasher.update(relative.to_string_lossy().as_bytes());
    if let Ok(bytes) = fs::read(&path) {
        hasher.update(bytes);
    }
}

#[cfg(unix)]
fn is_executable(metadata: &fs::Metadata) -> bool {
    use std::os::unix::fs::PermissionsExt;
    metadata.permissions().mode() & 0o111 != 0
}

#[cfg(not(unix))]
fn is_executable(_metadata: &fs::Metadata) -> bool {
    false
}

fn tree_snapshot(base: &Path) -> Vec<(String, Option<Vec<u8>>, bool)> {
    let mut out = Vec::new();
    let mut walk = vec![base.to_path_buf()];
    while let Some(dir) = walk.pop() {
        for entry in fs::read_dir(&dir).unwrap() {
            let path = entry.unwrap().path();
            let relative = path
                .strip_prefix(base)
                .unwrap()
                .to_string_lossy()
                .replace('\\', "/");
            let metadata = fs::symlink_metadata(&path).unwrap();
            if metadata.is_dir() {
                out.push((format!("{relative}/"), None, false));
                walk.push(path);
            } else {
                out.push((
                    relative,
                    Some(fs::read(&path).unwrap()),
                    is_executable(&metadata),
                ));
            }
        }
    }
    out.sort();
    out
}
