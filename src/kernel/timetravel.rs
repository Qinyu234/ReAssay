//! Timetravel：与鉴权同级；底物＝Kernel append-only log（非 FS）。
//! 拉取某 seq 时间点 → 用 forward 流物化/复制出工作区。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::{decode_pair, encode_pair, Command};
use crate::monitor::{
    instruction_world_subset_of, reconstruct_world_through, Monitor, INSTRUCTION,
};
use crate::record::{entry_hash, escape_field, Record, GENESIS_HASH};
use std::collections::BTreeMap;
use std::fs;
use std::io;
use std::path::Path;

pub use crate::engine::Engine;
pub use crate::monitor::{replay_internal_state, ReplayState};

/// 语义别名：undo / verify 均经 Engine，由 Log 驱动。
pub mod ops {
    use crate::engine::Engine;
    use crate::monitor::ReplayState;
    use std::io;

    pub fn undo(engine: &mut Engine, seq: u64) -> io::Result<u64> {
        engine.undo(seq)
    }

    pub fn verify(engine: &Engine) -> io::Result<ReplayState> {
        engine.verify()
    }
}

/// 按 log 的 forward 流重建指令级世界（`through_seq=None`＝全量）。
pub fn reconstruct_at(
    log_root: impl AsRef<Path>,
    through_seq: Option<u64>,
) -> io::Result<BTreeMap<String, Vec<u8>>> {
    let monitor = Monitor::open(log_root)?;
    reconstruct_world_through(&monitor, through_seq)
}

/// 拉取某个时间（instruction seq）并**复制出**工作区目录。
pub fn copy_workspace_at(
    log_root: impl AsRef<Path>,
    through_seq: Option<u64>,
    dest: impl AsRef<Path>,
) -> io::Result<u64> {
    let world = reconstruct_at(log_root, through_seq)?;
    let dest = dest.as_ref();
    if dest.exists() {
        fs::remove_dir_all(dest)?;
    }
    fs::create_dir_all(dest)?;
    let mut files = 0u64;
    for (relative, bytes) in &world {
        let mut path = dest.to_path_buf();
        for part in relative.split('/') {
            path.push(part);
        }
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)?;
        }
        fs::write(&path, bytes)?;
        files += 1;
    }
    Ok(files)
}

/// 验收1：forward/backward 可解码，且 forward 流重构 ⊆ 工作区。
pub fn assert_instruction_rebuild(
    log_root: impl AsRef<Path>,
    workspace: &FsWorkspace,
) -> io::Result<()> {
    let monitor = Monitor::open(log_root)?;
    let records = monitor.records()?;
    let pairs = crate::kernel::reverse::check_instruction_pairs(&records);
    if !pairs.ok {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            format!("instruction pairs: {}", pairs.detail),
        ));
    }
    // 触发 inverse∘forward 检测
    let world = reconstruct_world_through(&monitor, None)?;
    if !instruction_world_subset_of(&world, workspace)? {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "reconstructed instruction world not subset of workspace",
        ));
    }
    if pairs.checked == 0 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "no instructions to rebuild",
        ));
    }
    Ok(())
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum TamperSide {
    Forward,
    Backward,
}

/// 验收2辅助：篡改某条 instruction 的 forward 或 backward（写回 log）。
pub fn tamper_instruction(
    log_root: impl AsRef<Path>,
    seq: u64,
    side: TamperSide,
) -> io::Result<()> {
    let root = log_root.as_ref();
    let monitor = Monitor::open(root)?;
    let mut records = monitor.records()?;
    let idx = records
        .iter()
        .position(|r| r.seq == seq && r.kind == INSTRUCTION)
        .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, "instruction seq not found"))?;
    let (mut forward, mut inverse) = decode_pair(&records[idx].payload)?;
    match side {
        TamperSide::Forward => poison_command(&mut forward),
        TamperSide::Backward => poison_command(&mut inverse),
    }
    records[idx].payload = encode_pair(&forward, &inverse);
    rewrite_events(root, &records)
}

/// 验收2：篡改后复原/回放必须失败。
pub fn assert_restore_fails_after_tamper(
    log_root: impl AsRef<Path>,
    workspace: &FsWorkspace,
) -> io::Result<()> {
    let monitor = Monitor::open(log_root.as_ref())?;
    match replay_internal_state(&monitor, workspace) {
        Ok(state) if state.matched => Err(io::Error::new(
            io::ErrorKind::Other,
            "tampered log still matched workspace",
        )),
        Ok(_) => Ok(()),  // unmatched = 复原失败
        Err(_) => Ok(()), // inverse∘forward 崩 = 复原失败
    }
}

fn poison_command(cmd: &mut Command) {
    match cmd {
        Command::Write { content, .. }
        | Command::Append { content, .. }
        | Command::Edit { content, .. }
        | Command::Insert { content, .. } => {
            content.extend_from_slice(b"\n#TAMPER");
        }
        Command::DeletePath { path } | Command::RestorePath { path } => {
            path.push_str(".tamper");
        }
        Command::DeleteLines { path, .. } => path.push_str(".tamper"),
        Command::MakeDir { path } | Command::RemoveDir { path } => {
            path.push_str(".tamper");
        }
        Command::CopyPath { dst, .. } | Command::MovePath { dst, .. } => {
            dst.push_str(".tamper");
        }
    }
}

fn rewrite_events(log_root: &Path, records: &[Record]) -> io::Result<()> {
    let path = log_root.join("events.jsonl");
    let mut body = String::new();
    let mut prev = GENESIS_HASH.to_string();
    for rec in records {
        let kind_e = escape_field(&rec.kind);
        let payload_e = escape_field(&rec.payload);
        let hash = entry_hash(rec.seq, &prev, &kind_e, &payload_e);
        body.push_str(&format!(
            "{}\t{}\t{}\t{}\t{}\n",
            rec.seq, prev, hash, kind_e, payload_e
        ));
        prev = hash;
    }
    fs::write(path, body)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::engine::Engine;
    use crate::instruction::Command;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> (PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!("reassay-tt-{nanos}-{seq}"));
        fs::create_dir_all(&dir).unwrap();
        let engine = Engine::open(&dir).unwrap();
        (dir, engine)
    }

    #[test]
    fn green_rebuild_and_copy_at_seq() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        let s1 = engine
            .execute(Command::write("a.txt", b"one".to_vec()))
            .unwrap();
        engine
            .execute(Command::write("b.txt", b"two".to_vec()))
            .unwrap();
        assert_instruction_rebuild(&state, engine.workspace()).unwrap();

        let dest = dir.with_file_name(format!(
            "{}-copy",
            dir.file_name().unwrap().to_string_lossy()
        ));
        let n = copy_workspace_at(&state, Some(s1), &dest).unwrap();
        assert_eq!(n, 1);
        assert_eq!(fs::read_to_string(dest.join("a.txt")).unwrap(), "one");
        assert!(!dest.join("b.txt").exists());
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
        let _ = fs::remove_dir_all(dest);
    }

    #[test]
    fn red_tamper_forward_restore_fails() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        let seq = engine
            .execute(Command::write("a.txt", b"one".to_vec()))
            .unwrap();
        tamper_instruction(&state, seq, TamperSide::Forward).unwrap();
        assert_restore_fails_after_tamper(&state, engine.workspace()).unwrap();
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }

    #[test]
    fn red_tamper_backward_restore_fails() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        let seq = engine
            .execute(Command::write("a.txt", b"one".to_vec()))
            .unwrap();
        tamper_instruction(&state, seq, TamperSide::Backward).unwrap();
        assert_restore_fails_after_tamper(&state, engine.workspace()).unwrap();
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }
}
