//! Agent 记忆（ADR-0040）：住在 L0 世界，不另造 API。
//! 一条记忆＝`memory/<topic>.md`，正文 ≤4096 字节，必须带 `source_seq`。

use crate::engine::Engine;
use crate::instruction::StoredEvent;
use std::io;

pub const MAX_BODY_BYTES: usize = 4096;
pub const MEMORY_ROOT: &str = "memory";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MemoryNote {
    pub topic: String,
    pub source_seq: u64,
    pub updated_seq: Option<u64>,
    pub tags: Vec<String>,
    pub body: String,
}

impl MemoryNote {
    pub fn path(&self) -> String {
        format!("{MEMORY_ROOT}/{}.md", sanitize_topic(&self.topic))
    }

    pub fn render(&self) -> io::Result<String> {
        if self.topic.trim().is_empty() {
            return Err(invalid("memory topic required"));
        }
        if self.body.len() > MAX_BODY_BYTES {
            return Err(invalid(&format!(
                "memory body exceeds {MAX_BODY_BYTES} bytes"
            )));
        }
        let tags = self.tags.join(",");
        let updated = self
            .updated_seq
            .map(|s| s.to_string())
            .unwrap_or_else(|| self.source_seq.to_string());
        Ok(format!(
            "---\nid: {}\nsource_seq: {}\nupdated_seq: {}\ntags: {}\n---\n{}",
            sanitize_topic(&self.topic),
            self.source_seq,
            updated,
            tags,
            self.body
        ))
    }
}

/// 写入一条记忆（＝普通 redirect 入链）。无 `source_seq` 拒。
pub fn put(engine: &mut Engine, note: &MemoryNote) -> io::Result<u64> {
    if note.source_seq == 0 {
        return Err(invalid("memory source_seq required (non-zero)"));
    }
    let text = note.render()?;
    engine.execute(StoredEvent::redirect(note.path(), text.into_bytes()))
}

/// 读回；缺文件＝NotFound。
pub fn get(engine: &Engine, topic: &str) -> io::Result<MemoryNote> {
    let path = format!("{MEMORY_ROOT}/{}.md", sanitize_topic(topic));
    let text = engine.workspace().read(&path)?;
    parse_note(topic, &text)
}

fn parse_note(topic: &str, text: &str) -> io::Result<MemoryNote> {
    let Some(rest) = text.strip_prefix("---\n") else {
        return Err(invalid("memory note missing front matter"));
    };
    let Some((fm, body)) = rest.split_once("\n---\n") else {
        return Err(invalid("memory note missing front matter end"));
    };
    let mut source_seq = None;
    let mut updated_seq = None;
    let mut tags = Vec::new();
    for line in fm.lines() {
        if let Some(v) = line.strip_prefix("source_seq:") {
            source_seq = Some(
                v.trim()
                    .parse()
                    .map_err(|_| invalid("memory source_seq must be u64"))?,
            );
        } else if let Some(v) = line.strip_prefix("updated_seq:") {
            updated_seq = Some(
                v.trim()
                    .parse()
                    .map_err(|_| invalid("memory updated_seq must be u64"))?,
            );
        } else if let Some(v) = line.strip_prefix("tags:") {
            tags = v
                .split(',')
                .map(|t| t.trim().to_string())
                .filter(|t| !t.is_empty())
                .collect();
        }
    }
    let source_seq = source_seq.ok_or_else(|| invalid("memory source_seq required"))?;
    if source_seq == 0 {
        return Err(invalid("memory source_seq required (non-zero)"));
    }
    Ok(MemoryNote {
        topic: topic.to_string(),
        source_seq,
        updated_seq,
        tags,
        body: body.to_string(),
    })
}

fn sanitize_topic(topic: &str) -> String {
    topic
        .chars()
        .map(|c| {
            if c.is_ascii_alphanumeric() || c == '-' || c == '_' {
                c
            } else {
                '-'
            }
        })
        .collect()
}

fn invalid(msg: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, msg)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> io::Result<(PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-mem-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let _ = fs::remove_dir_all(&dir);
        fs::create_dir_all(&dir)?;
        Ok((
            dir.clone(),
            Engine::open_as(&dir, crate::user::UserId::local())?,
        ))
    }

    fn cleanup(engine: &Engine, dir: &PathBuf) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    #[test]
    fn green_put_get_roundtrip() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let note = MemoryNote {
            topic: "handoff".into(),
            source_seq: 12,
            updated_seq: Some(12),
            tags: vec!["protocol".into()],
            body: "use append-only chain\n".into(),
        };
        let seq = put(&mut engine, &note)?;
        assert!(seq >= 1);
        let got = get(&engine, "handoff")?;
        assert_eq!(got.source_seq, 12);
        assert_eq!(got.body, "use append-only chain\n");
        cleanup(&engine, &dir);
        Ok(())
    }

    #[test]
    fn red_rejects_oversized_and_zero_source() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let zero = MemoryNote {
            topic: "x".into(),
            source_seq: 0,
            updated_seq: None,
            tags: vec![],
            body: "a".into(),
        };
        assert!(put(&mut engine, &zero).is_err());
        let big = MemoryNote {
            topic: "x".into(),
            source_seq: 1,
            updated_seq: None,
            tags: vec![],
            body: "x".repeat(MAX_BODY_BYTES + 1),
        };
        assert!(big.render().is_err());
        cleanup(&engine, &dir);
        Ok(())
    }
}
