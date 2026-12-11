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
