//! 单 session 操作（对齐 OpenCode：reset / branch / compact）。极简、可逆经 Engine。
//! REUSE 旁侧：[`session_ops.reuse/`](../session_ops.reuse/)。

use crate::engine::Engine;
use crate::instruction::Command;
use crate::message::{self, Block, Role};
use std::io;

/// 重置：清空对话块，重建空 session 元块。
pub fn reset(engine: &mut Engine, dialogue: &str) -> io::Result<u64> {
    message::validate_dialogue(dialogue)?;
    clear_dialogue(engine, dialogue)?;
    let meta = format!("session\nreset\n");
    let block = message::append_block(engine, dialogue, Role::System, &meta)?;
    Ok(block.seq)
}

/// 分支：新对话放入父对话压缩摘要，原对话保留。
pub fn branch(engine: &mut Engine, from: &str, to: &str, keep_recent: usize) -> io::Result<u64> {
    message::validate_dialogue(from)?;
    message::validate_dialogue(to)?;
    if from == to {
        return Err(invalid("branch target must differ"));
    }
    let summary = summarize(engine, from, keep_recent)?;
    clear_dialogue(engine, to)?;
    let meta = format!("session\nbranch_of={from}\n");
    let _ = message::append_block(engine, to, Role::System, &meta)?;
    let block = message::append_block(engine, to, Role::System, &summary)?;
    Ok(block.seq)
}

/// 压缩：旧块换成一条摘要 system，保留最近 `keep_recent` 条。
pub fn compact(engine: &mut Engine, dialogue: &str, keep_recent: usize) -> io::Result<u64> {
    message::validate_dialogue(dialogue)?;
    let blocks = message::list_blocks(engine, dialogue)?;
    if blocks.len() <= keep_recent + 1 {
        return Ok(blocks.last().map(|b| b.seq).unwrap_or(0));
    }
    let cut = blocks.len().saturating_sub(keep_recent);
    let older: Vec<&Block> = blocks.iter().take(cut).collect();
    let recent: Vec<Block> = blocks.iter().skip(cut).cloned().collect();
    let summary = render_summary(&older);

    // 删全部再写：摘要 + 最近块（角色/正文保留；seq 重排）
    clear_dialogue(engine, dialogue)?;
    let meta = format!("session\ncompact\nkept={keep_recent}\n");
    let _ = message::append_block(engine, dialogue, Role::System, &meta)?;
    let sum = message::append_block(engine, dialogue, Role::System, &summary)?;
    for b in recent {
        let _ = message::append_block(engine, dialogue, b.role, &b.body)?;
    }
    Ok(sum.seq)
}

fn summarize(engine: &Engine, dialogue: &str, keep_recent: usize) -> io::Result<String> {
    let blocks = message::list_blocks(engine, dialogue)?;
    let cut = blocks.len().saturating_sub(keep_recent);
    let older: Vec<&Block> = blocks
        .iter()
        .take(cut.max(blocks.len().saturating_sub(0)))
        .collect();
    // 分支：尽量带全貌；若过长仍截断
    let all: Vec<&Block> = blocks.iter().collect();
    let src = if older.is_empty() { all } else { older };
    Ok(render_summary(&src))
}

fn render_summary(blocks: &[&Block]) -> String {
    let mut out = String::from("# Compact summary\n\n");
    const MAX: usize = 4000;
    for b in blocks {
        let line = format!("- [{}] {}\n", b.role.as_str(), truncate(&b.body, 240));
        if out.len() + line.len() > MAX {
            out.push_str("- …\n");
            break;
        }
        out.push_str(&line);
    }
    out
}

fn truncate(s: &str, max: usize) -> String {
    let t = s.replace('\n', " ").replace('\t', " ");
    if t.len() <= max {
        t
    } else {
        format!("{}…", &t[..max])
    }
}

fn clear_dialogue(engine: &mut Engine, dialogue: &str) -> io::Result<()> {
    let blocks = message::list_blocks(engine, dialogue)?;
    for b in blocks {
        engine.execute(Command::delete(b.path()))?;
    }
    Ok(())
}

fn invalid(msg: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, msg)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::capability::PermissionId;
    use crate::fs_workspace::FsWorkspace;
    use crate::instruction::Registry;
    use crate::monitor::Monitor;
    use std::fs;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> (std::path::PathBuf, std::path::PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!("reassay-sess-{nanos}-{seq}"));
        fs::create_dir_all(&dir).unwrap();
        let state = dir.with_file_name(format!(
            "{}-state",
            dir.file_name().unwrap().to_string_lossy()
        ));
        let ws = FsWorkspace::open(&dir).unwrap();
        let mon = Monitor::open(&state).unwrap();
        (
            dir,
            state.clone(),
            Engine::with_registry(ws, Registry::standard(), mon, state),
        )
    }

    #[test]
    fn green_reset_branch_compact() {
        let (dir, state, mut engine) = temp_engine();
        let pid = PermissionId::new("local").unwrap();
        let _ = message::append_block(&mut engine, "main", Role::System, "session\n").unwrap();
        let _ = message::append_block(&mut engine, "main", Role::User, "one").unwrap();
        let _ = message::append_block(&mut engine, "main", Role::Assistant, "two").unwrap();
        let _ = message::append_block(&mut engine, "main", Role::User, "three").unwrap();

        compact(&mut engine, "main", 1).unwrap();
        let after = message::list_blocks(&engine, "main").unwrap();
        assert!(after.iter().any(|b| b.body.contains("Compact summary")));
        assert!(after.iter().any(|b| b.body == "three"));

        branch(&mut engine, "main", "side", 1).unwrap();
        assert!(!message::list_blocks(&engine, "side").unwrap().is_empty());

        reset(&mut engine, "main").unwrap();
        let reset_blocks = message::list_blocks(&engine, "main").unwrap();
        assert_eq!(reset_blocks.len(), 1);
        assert!(reset_blocks[0].body.contains("reset"));
        let _ = pid;
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }
}
