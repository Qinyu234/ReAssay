//! Timetravel：与鉴权同级；底物＝Kernel append-only log（非 FS）。
//! 拉取某 seq 时间点 → 用 forward 流物化/复制出工作区。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::{decode_pair, encode_pair, StoredEvent};
use crate::monitor::{
    instruction_path_bytes_subset_of, reconstruct_path_bytes_through, Monitor, INSTRUCTION,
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
    reconstruct_path_bytes_through(&monitor, through_seq)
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
    let world = reconstruct_path_bytes_through(&monitor, None)?;
    if !instruction_path_bytes_subset_of(&world, workspace)? {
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

fn poison_command(cmd: &mut StoredEvent) {
    match cmd {
        StoredEvent::Redirect { content, .. }
        | StoredEvent::RedirectAppend { content, .. }
        | StoredEvent::SedSubst { content, .. }
        | StoredEvent::SedInsert { content, .. } => {
            content.extend_from_slice(b"\n#TAMPER");
        }
        StoredEvent::Rm { path } | StoredEvent::RmUndo { path } => {
            path.push_str(".tamper");
        }
        StoredEvent::SedDelete { path, .. } => path.push_str(".tamper"),
        StoredEvent::Restore {
            path, pre, post, ..
        } => {
            path.push_str(".tamper");
            pre.extend_from_slice(b"\n#TAMPER");
            post.extend_from_slice(b"\n#TAMPER");
        }
        StoredEvent::Mkdir { path } | StoredEvent::Rmdir { path } => {
            path.push_str(".tamper");
        }
        StoredEvent::Cp { dst, .. } | StoredEvent::Mv { dst, .. } => {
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
    use crate::instruction::StoredEvent;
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
        let engine = Engine::open_as(&dir, crate::user::UserId::local()).unwrap();
        (dir, engine)
    }

    #[test]
    fn green_rebuild_and_copy_at_seq() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        let s1 = engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        engine
            .execute(StoredEvent::redirect("b.txt", b"two".to_vec()))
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
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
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
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        tamper_instruction(&state, seq, TamperSide::Backward).unwrap();
        assert_restore_fails_after_tamper(&state, engine.workspace()).unwrap();
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }

    /// 两个别名入口都真的走 Engine：撤销会追加一条新指令，自检看得到世界。
    #[test]
    fn green_ops_wrappers_undo_and_verify() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        let seq = engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        let undo_seq = ops::undo(&mut engine, seq).unwrap();
        assert!(undo_seq > seq, "undo appends its own instruction");
        assert!(!engine.workspace().exists_file("a.txt").unwrap());
        let report = ops::verify(&engine).unwrap();
        assert!(report.matched);
        assert_eq!(report.instructions, 2);
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }

    /// 复制时间点：文件数按世界算（不是常量 1），内容逐字节一样。
    #[test]
    fn green_copy_counts_every_file() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        engine
            .execute(StoredEvent::redirect("b.txt", b"two".to_vec()))
            .unwrap();
        let dest = dir.with_file_name(format!(
            "{}-copy2",
            dir.file_name().unwrap().to_string_lossy()
        ));
        let files = copy_workspace_at(&state, None, &dest).unwrap();
        assert_eq!(files, 2);
        assert_eq!(fs::read_to_string(dest.join("a.txt")).unwrap(), "one");
        assert_eq!(fs::read_to_string(dest.join("b.txt")).unwrap(), "two");
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
        let _ = fs::remove_dir_all(dest);
    }

    /// 验收 1 的两条拒绝：日志里没有指令；指令世界不是工作区子集。
    #[test]
    fn red_rebuild_needs_instructions_and_a_matching_world() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        // 只有事件：没有可重建的指令。
        engine
            .event(crate::monitor::EventKind::External, "ext/x", "payload")
            .unwrap();
        let error = assert_instruction_rebuild(&state, engine.workspace()).unwrap_err();
        assert!(error.to_string().contains("no instructions"), "{error}");

        // 有指令，但工作区被改过：重构世界不再是它的子集。
        engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        assert_instruction_rebuild(&state, engine.workspace()).unwrap();
        engine.workspace().write("a.txt", "tampered").unwrap();
        let error = assert_instruction_rebuild(&state, engine.workspace()).unwrap_err();
        assert!(error.to_string().contains("not subset"), "{error}");

        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }

    /// 只许篡改 instruction 的那一行：给一个 event 的 seq 要答「查无此指令」。
    #[test]
    fn red_tamper_refuses_a_seq_that_is_not_an_instruction() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        let event_seq = engine
            .event(crate::monitor::EventKind::External, "ext/x", "payload")
            .unwrap();
        let error = tamper_instruction(&state, event_seq, TamperSide::Forward).unwrap_err();
        assert_eq!(error.kind(), io::ErrorKind::NotFound);
        assert!(error.to_string().contains("instruction seq"), "{error}");
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }

    /// 没被篡改的日志必须**不能**通过「篡改后复原应失败」这道检查。
    #[test]
    fn red_an_untampered_log_fails_the_tamper_check() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        let error = assert_restore_fails_after_tamper(&state, engine.workspace()).unwrap_err();
        assert!(error.to_string().contains("still matched"), "{error}");
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }

    /// 篡改必须真的改到日志：改完再读，payload 与原文不同。
    #[test]
    fn green_tamper_rewrites_the_payload() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        let seq = engine
            .execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        let before = Monitor::open(&state)
            .unwrap()
            .records()
            .unwrap()
            .into_iter()
            .find(|record| record.seq == seq)
            .unwrap()
            .payload;
        tamper_instruction(&state, seq, TamperSide::Forward).unwrap();
        let after = Monitor::open(&state)
            .unwrap()
            .records()
            .unwrap()
            .into_iter()
            .find(|record| record.seq == seq)
            .unwrap()
            .payload;
        assert_ne!(before, after, "tampering must change the payload");
        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(&state);
    }
}
