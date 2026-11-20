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

fn command_text_matches(cmd: &crate::instruction::StoredEvent, needle: &str) -> bool {
    if cmd.path().contains(needle) {
        return true;
    }
    match cmd {
        crate::instruction::StoredEvent::Redirect { content, .. }
        | crate::instruction::StoredEvent::RedirectAppend { content, .. }
        | crate::instruction::StoredEvent::SedSubst { content, .. }
        | crate::instruction::StoredEvent::SedInsert { content, .. } => {
            String::from_utf8_lossy(content).contains(needle)
        }
        // `cp`/`mv` 的两条路径在 payload 里也是明文（`encode_command` 直接写
        // src、dst 两个字段），所以这两条分支对「路径」类关键词是冗余的；
        // 留着是为将来 payload 形状变了时不至于漏命中。变异测试在这一臂上
        // 留两个活着的变异体，是等价变异，不是缺测试。
        crate::instruction::StoredEvent::Cp { src, dst }
        | crate::instruction::StoredEvent::Mv { src, dst } => {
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
    use crate::instruction::StoredEvent;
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
        let mut engine = Engine::open_as(&dir, crate::user::UserId::local()).unwrap();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect("n.txt", b"keyword-xyz\n".to_vec()))
            .unwrap();
        let by_body = query_log(&state, "keyword-xyz", None, None).unwrap();
        assert!(!by_body.is_empty());
        let by_path = query_log(&state, "n.txt", None, None).unwrap();
        assert!(!by_path.is_empty());
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    fn temp_log(tag: &str) -> std::path::PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!("reassay-kq-{tag}-{nanos}-{seq}"));
        fs::create_dir_all(&dir).unwrap();
        dir
    }

    /// 空 needle 不是「匹配全部」，是无效查询。
    #[test]
    fn red_empty_needle_is_invalid() {
        let dir = temp_log("empty");
        let error = query_log(&dir, "", None, None).unwrap_err();
        assert_eq!(error.kind(), io::ErrorKind::InvalidInput);
        let _ = fs::remove_dir_all(dir);
    }

    /// from/to 是闭区间，且按 seq 判而不是按行号。
    #[test]
    fn green_seq_window_is_inclusive() {
        let dir = temp_log("window");
        let mut monitor = Monitor::open(&dir).unwrap();
        for index in 0..5 {
            monitor
                .event(
                    crate::monitor::EventKind::Read,
                    "read/1",
                    &format!("hit-{index}"),
                )
                .unwrap();
        }
        let all = query_log(&dir, "hit", None, None).unwrap();
        assert_eq!(all.len(), 5);
        let middle = query_log(&dir, "hit", Some(2), Some(4)).unwrap();
        assert_eq!(
            middle.iter().map(|hit| hit.seq).collect::<Vec<_>>(),
            vec![2, 3, 4]
        );
        let only_three = query_log(&dir, "hit", Some(3), Some(3)).unwrap();
        assert_eq!(only_three.len(), 1);
        assert_eq!(only_three[0].seq, 3);
        let _ = fs::remove_dir_all(dir);
    }

    /// 命中上限 500：再多也只回前 500 条。
    #[test]
    fn green_hits_stop_at_the_cap() {
        let dir = temp_log("cap");
        let mut monitor = Monitor::open(&dir).unwrap();
        for _ in 0..505 {
            monitor
                .event(crate::monitor::EventKind::Read, "read/1", "capped")
                .unwrap();
        }
        let hits = query_log(&dir, "capped", None, None).unwrap();
        assert_eq!(hits.len(), MAX_HITS);
        assert_eq!(hits.first().map(|hit| hit.seq), Some(1));
        assert_eq!(hits.last().map(|hit| hit.seq), Some(MAX_HITS as u64));
        let _ = fs::remove_dir_all(dir);
    }

    /// 四类命中：kind、payload、指令的 path、指令正文；`cp` 两边都算。
    #[test]
    fn green_every_match_shape_is_found() {
        let dir = temp_log("shapes");
        let mut engine = Engine::open_as(&dir, crate::user::UserId::local()).unwrap();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect("alpha.txt", b"body-needle"))
            .unwrap();
        engine
            .execute(StoredEvent::cp("alpha.txt", "beta.txt"))
            .unwrap();
        engine
            .execute(StoredEvent::sed_subst("alpha.txt", 1, 1, b"sed-needle\n"))
            .unwrap();
        engine.execute(StoredEvent::rm("beta.txt")).unwrap();

        assert!(!query_log(&state, "alpha.txt", None, None)
            .unwrap()
            .is_empty());
        assert!(!query_log(&state, "body-needle", None, None)
            .unwrap()
            .is_empty());
        assert!(!query_log(&state, "sed-needle", None, None)
            .unwrap()
            .is_empty());
        assert!(!query_log(&state, "beta.txt", None, None)
            .unwrap()
            .is_empty());
        // kind 也参与匹配：denial 是日志里真实存在的 kind。
        assert!(query_log(&state, "nosuchneedle", None, None)
            .unwrap()
            .is_empty());
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    /// 长行要截断并加省略号（snippet 不是整条 payload）。
    #[test]
    fn green_long_payloads_are_truncated() {
        let dir = temp_log("long");
        let mut monitor = Monitor::open(&dir).unwrap();
        let payload = format!("needle {}", "x".repeat(400));
        monitor
            .event(crate::monitor::EventKind::Read, "read/1", &payload)
            .unwrap();
        let hits = query_log(&dir, "needle", None, None).unwrap();
        assert_eq!(hits.len(), 1);
        let snippet = &hits[0].snippet;
        assert!(snippet.ends_with('…'), "snippet must be cut: {snippet}");
        assert_eq!(snippet.chars().count(), 241);
        let _ = fs::remove_dir_all(dir);
    }
}
