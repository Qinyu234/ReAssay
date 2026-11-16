//! REUSE 旁侧：[`checkpoint.reuse/`](../checkpoint.reuse/)（WorldBackend 形状）。

use crate::engine::Engine;
use crate::instruction::StoredEvent;
use crate::trial::{self, PathBytes};
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

pub fn save(engine: &Engine, name: &str) -> io::Result<PathBuf> {
    let root = checkpoint_dir(engine, name)?;
    if root.exists() {
        fs::remove_dir_all(&root)?;
    }
    let files = root.join("files");
    fs::create_dir_all(&files)?;
    let world = engine.workspace().snapshot()?;
    for (relative, bytes) in &world {
        let mut path = files.clone();
        for part in relative.split('/') {
            path.push(part);
        }
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)?;
        }
        fs::write(path, bytes)?;
    }
    fs::write(root.join("meta"), format!("files={}\n", world.len()))?;
    Ok(root)
}

pub fn load_path_bytes(engine: &Engine, name: &str) -> io::Result<PathBytes> {
    let files = checkpoint_dir(engine, name)?.join("files");
    if !files.is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            "checkpoint not found",
        ));
    }
    trial::snapshot(
        files.to_str().ok_or_else(|| {
            io::Error::new(io::ErrorKind::InvalidInput, "checkpoint path not utf-8")
        })?,
    )
}

pub fn restore(engine: &mut Engine, name: &str) -> io::Result<()> {
    let target = load_path_bytes(engine, name)?;
    let current = engine.workspace().snapshot()?;
    for path in current.keys() {
        if !target.contains_key(path) {
            engine.execute(StoredEvent::rm(path.clone()))?;
        }
    }
    for (path, bytes) in &target {
        match current.get(path) {
            Some(existing) if existing == bytes => {}
            _ => {
                engine.execute(StoredEvent::redirect(path.clone(), bytes.clone()))?;
            }
        }
    }
    let after = engine.workspace().snapshot()?;
    if trial::first_difference(&after, &target).is_some() {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            "restore did not match checkpoint",
        ));
    }
    Ok(())
}

fn checkpoint_dir(engine: &Engine, name: &str) -> io::Result<PathBuf> {
    validate_name(name)?;
    Ok(engine.state_dir().join("checkpoints").join(name))
}

fn validate_name(name: &str) -> io::Result<()> {
    if name.is_empty()
        || !name
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || c == '-' || c == '_')
    {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "checkpoint name must be [A-Za-z0-9_-]+",
        ));
    }
    if name == "." || name == ".." {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "invalid checkpoint name",
        ));
    }
    let _ = Path::new(name);
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::fs_workspace::FsWorkspace;
    use crate::instruction::KindSet;
    use crate::monitor::Monitor;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> (PathBuf, PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-ckpt-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let state = dir.with_file_name(format!(
            "{}-state",
            dir.file_name().unwrap().to_string_lossy()
        ));
        fs::create_dir_all(&dir).unwrap();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let monitor = Monitor::open(&state).unwrap();
        let engine = Engine::with_kinds(workspace, KindSet::standard(), monitor, state.clone());
        (dir, state, engine)
    }

    #[test]
    fn green_save_mutate_restore_matches() {
        let (dir, state, mut engine) = temp_engine();
        engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        save(&engine, "s0").unwrap();
        engine
            .execute(StoredEvent::redirect("a.txt", b"two".to_vec()))
            .unwrap();
        engine
            .execute(StoredEvent::redirect("b.txt", b"x".to_vec()))
            .unwrap();
        restore(&mut engine, "s0").unwrap();
        assert_eq!(engine.workspace().read("a.txt").unwrap(), "one");
        assert!(!engine.workspace().exists_file("b.txt").unwrap());
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn red_bad_name_rejected() {
        let (dir, state, engine) = temp_engine();
        assert!(save(&engine, "../x").is_err());
        assert!(save(&engine, "a/b").is_err());
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }
}
