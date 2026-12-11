//! Shared test-only filesystem guard. Not part of the product workspace.

use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};

static NEXT: AtomicU64 = AtomicU64::new(0);

/// Recursively removed on drop. The drop asserts the removal so a leaked
/// directory fails the test that owns it. While a test is already panicking the
/// assertion is skipped, preserving the original failure, but removal is still
/// attempted.
fn create_scratch_dir(temp: PathBuf, fallback: PathBuf) -> PathBuf {
    let _ = std::fs::remove_dir_all(&temp);
    match std::fs::create_dir_all(&temp) {
        Ok(()) => temp,
        Err(error) if error.kind() == std::io::ErrorKind::PermissionDenied => {
            let _ = std::fs::remove_dir_all(&fallback);
            match std::fs::create_dir_all(&fallback) {
                Ok(()) => fallback,
                Err(error) => panic!(
                    "temporary directory creation failed: {}: {error}",
                    fallback.display()
                ),
            }
        }
        Err(error) => panic!(
            "temporary directory creation failed: {}: {error}",
            temp.display()
        ),
    }
}

pub struct TempDir(pub PathBuf);

impl TempDir {
    pub fn new(name: &str) -> TempDir {
        let stamp = NEXT.fetch_add(1, Ordering::Relaxed);
        let leaf = format!("{name}-{}-{stamp}", std::process::id());
        let temp = std::env::temp_dir().join(&leaf);
        let target_root = std::env::var_os("CARGO_TARGET_DIR")
            .map(PathBuf::from)
            .unwrap_or_else(|| PathBuf::from("target"));
        let fallback = target_root.join("reassay-test-temp").join(leaf);
        TempDir(create_scratch_dir(temp, fallback))
    }

    pub fn path(&self) -> PathBuf {
        self.0.clone()
    }
}

impl std::ops::Deref for TempDir {
    type Target = Path;

    fn deref(&self) -> &Path {
        &self.0
    }
}

impl AsRef<Path> for TempDir {
    fn as_ref(&self) -> &Path {
        &self.0
    }
}

impl AsRef<std::ffi::OsStr> for TempDir {
    fn as_ref(&self) -> &std::ffi::OsStr {
        self.0.as_os_str()
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let removal = std::fs::remove_dir_all(&self.0);
        if std::thread::panicking() {
            let _ = removal;
            return;
        }
        assert!(
            removal.is_ok(),
            "temporary directory cleanup failed: {}",
            self.0.display()
        );
        assert!(
            !self.0.exists(),
            "temporary directory still exists: {}",
            self.0.display()
        );
    }
}

pub type ScratchDir = TempDir;
