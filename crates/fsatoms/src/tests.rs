use super::*;
use reassay_path::RelPath;
use std::fs;
use std::path::{Path, PathBuf};

mod atoms;
mod oracle;
mod write;

struct TempDir(PathBuf);

impl TempDir {
    fn new(name: &str) -> TempDir {
        let dir =
            std::env::temp_dir().join(format!("reassay-fsatoms-{name}-{}", std::process::id()));
        let _ = fs::remove_dir_all(&dir);
        fs::create_dir_all(&dir).unwrap();
        TempDir(dir)
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.0);
    }
}

fn rel(raw: &str) -> RelPath {
    RelPath::parse(raw).unwrap()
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
            let path = entry.path();
            if path.is_dir() {
                walk.push(path);
            } else {
                let relative = path.strip_prefix(base).unwrap();
                hasher.update(relative.to_string_lossy().as_bytes());
                if let Ok(bytes) = fs::read(&path) {
                    hasher.update(bytes);
                }
            }
        }
    }
    hasher.finalize().into()
}
