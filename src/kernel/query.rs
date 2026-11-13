//! Kernel log 的 **jsonl 薄查询**（未挂 SQL 时兜底）。
//! 正式路径：对 `log_record` 现场拼 DQL（ADR-0027）；不堆预设场景。
//! `for timeline { grep/glob }` 等业务明确后再加。

use crate::instruction::decode_pair;
use crate::monitor::{Monitor, INSTRUCTION};
use std::io;
use std::path::Path;

pub const MAX_HITS: usize = 500;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct LogHit {
    pub seq: u64,
    pub kind: String,
    pub snippet: String,
}

pub fn query_log(
    log_root: impl AsRef<Path>,
    needle: &str,
    from_seq: Option<u64>,
    to_seq: Option<u64>,
) -> io::Result<Vec<LogHit>> {
    if needle.is_empty() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "log query needle required",
        ));
    }
    let monitor = Monitor::open(log_root)?;
    let mut hits = Vec::new();
    for rec in monitor.records()? {
        if from_seq.is_some_and(|f| rec.seq < f) {
            continue;
        }
        if to_seq.is_some_and(|t| rec.seq > t) {
            continue;
        }
        if !record_matches(&rec.kind, &rec.payload, needle) {
            continue;
        }
        let raw = format!("{}\t{}", rec.kind, rec.payload);
        let snippet = truncate(&raw.replace('\n', "\\n").replace('\t', "\\t"), 240);
        hits.push(LogHit {
            seq: rec.seq,
            kind: rec.kind,
            snippet,
        });
        if hits.len() >= MAX_HITS {
            break;
        }
    }
    Ok(hits)
}

fn record_matches(kind: &str, payload: &str, needle: &str) -> bool {
    if kind.contains(needle) || payload.contains(needle) {
        return true;
    }
    // content 在 log 里是 hex；对 instruction 再扫解码后的 path / utf-8 正文
    if kind == INSTRUCTION {
        if let Ok((forward, inverse)) = decode_pair(payload) {
            return command_text_matches(&forward, needle)
                || command_text_matches(&inverse, needle);
        }
    }
    false
}

fn command_text_matches(cmd: &crate::instruction::Command, needle: &str) -> bool {
    if cmd.path().contains(needle) {
        return true;
    }
    match cmd {
        crate::instruction::Command::Redirect { content, .. }
        | crate::instruction::Command::RedirectAppend { content, .. }
        | crate::instruction::Command::SedSubst { content, .. }
        | crate::instruction::Command::SedInsert { content, .. } => {
            String::from_utf8_lossy(content).contains(needle)
        }
        crate::instruction::Command::Cp { src, dst }
        | crate::instruction::Command::Mv { src, dst } => {
            src.contains(needle) || dst.contains(needle)
        }
        _ => false,
    }
}

fn truncate(s: &str, max: usize) -> String {
    if s.len() <= max {
        s.to_string()
    } else {
        format!("{}…", &s[..max])
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::engine::Engine;
    use crate::instruction::Command;
    use std::fs;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    #[test]
    fn green_query_finds_instruction_payload() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!("reassay-kquery-{nanos}-{seq}"));
        fs::create_dir_all(&dir).unwrap();
        let mut engine = Engine::open(&dir).unwrap();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(Command::redirect("n.txt", b"keyword-xyz\n".to_vec()))
            .unwrap();
        let by_body = query_log(&state, "keyword-xyz", None, None).unwrap();
        assert!(!by_body.is_empty());
        let by_path = query_log(&state, "n.txt", None, None).unwrap();
        assert!(!by_path.is_empty());
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }
}
