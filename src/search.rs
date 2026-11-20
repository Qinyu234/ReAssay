//! 当前世界 `grep` / `glob`。
//! 历史：正式＝对 `log_record` 现场 SQL；jsonl 兜底见 `kernel::query` / `logq`。

use crate::engine::Engine;
use crate::fs_workspace::FsWorkspace;
use crate::kernel::{self, LogHit};
use std::io;

pub const MAX_HITS: usize = 500;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct GrepHit {
    pub path: String,
    pub line: u32,
    pub text: String,
}

impl GrepHit {
    /// 一行命中文本：`-n` 时带 1 起算行号（bash 的 `path:line:text`）。
    pub fn render(&self, line_numbers: bool) -> String {
        if line_numbers {
            format!("{}:{}:{}", self.path, self.line, self.text)
        } else {
            format!("{}:{}", self.path, self.text)
        }
    }
}

/// `grep` 的开关：`-i` 大小写不敏感，`-n` 输出 1 起算行号。
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub struct GrepOptions {
    pub ignore_case: bool,
    pub line_numbers: bool,
    /// `-v`：留下**不**匹配的行（bash 语义）。
    pub invert: bool,
}

/// 单行匹配；`ignore_case` 时按 ASCII 大小写不敏感。
pub fn line_matches(needle: &str, line: &str, ignore_case: bool) -> bool {
    if needle.is_empty() {
        return false;
    }
    if ignore_case {
        contains_ascii_case_insensitive(line, needle)
    } else {
        line.contains(needle)
    }
}

/// `str::contains` 的 ASCII 大小写不敏感版（无分配，口径同 `eq_ignore_ascii_case`）。
fn contains_ascii_case_insensitive(haystack: &str, needle: &str) -> bool {
    let hay = haystack.as_bytes();
    let pin = needle.as_bytes();
    pin.len() <= hay.len()
        && hay
            .windows(pin.len())
            .any(|window| window.eq_ignore_ascii_case(pin))
}

/// 纯文本匹配：返回 1 起算的行号与该行原文。管道过滤器复用同一份。
pub fn grep_text(needle: &str, text: &str, ignore_case: bool) -> Vec<(usize, String)> {
    grep_text_with(needle, text, ignore_case, false)
}

/// 同 [`grep_text`]，`invert` 时留下不匹配的行（`grep -v`）。
pub fn grep_text_with(
    needle: &str,
    text: &str,
    ignore_case: bool,
    invert: bool,
) -> Vec<(usize, String)> {
    text.lines()
        .enumerate()
        .filter(|(_, line)| line_matches(needle, line, ignore_case) != invert)
        .map(|(index, line)| (index + 1, line.to_string()))
        .collect()
}

/// 简单 glob：`*` / `?`；`**`＝跨段。
pub fn glob_match(pattern: &str, path: &str) -> bool {
    glob_match_rec(pattern.as_bytes(), path.as_bytes())
}

fn glob_match_rec(pat: &[u8], text: &[u8]) -> bool {
    let mut pi = 0;
    let mut ti = 0;
    while pi < pat.len() {
        match pat[pi] {
            b'*' if pi + 1 < pat.len() && pat[pi + 1] == b'*' => {
                let rest = &pat[pi + 2..];
                let rest = if rest.first() == Some(&b'/') {
                    &rest[1..]
                } else {
                    rest
                };
                if rest.is_empty() {
                    return true;
                }
                let mut t = ti;
                loop {
                    if glob_match_rec(rest, &text[t..]) {
                        return true;
                    }
                    if t >= text.len() {
                        return false;
                    }
                    t += 1;
                }
            }
            b'*' => {
                pi += 1;
                if pi == pat.len() {
                    return !text[ti..].contains(&b'/');
                }
                while ti <= text.len() {
                    if glob_match_rec(&pat[pi..], &text[ti..]) {
                        return true;
                    }
                    if ti == text.len() || text[ti] == b'/' {
                        break;
                    }
                    ti += 1;
                }
                return false;
            }
            b'?' => {
                if ti >= text.len() || text[ti] == b'/' {
                    return false;
                }
                pi += 1;
                ti += 1;
            }
            c => {
                if ti >= text.len() || text[ti] != c {
                    return false;
                }
                pi += 1;
                ti += 1;
            }
        }
    }
    ti == text.len()
}

pub fn glob_workspace(ws: &FsWorkspace, pattern: &str) -> io::Result<Vec<String>> {
    let mut out = Vec::new();
    for path in ws.list()? {
        if glob_match(pattern, &path) {
            out.push(path);
        }
    }
    Ok(out)
}

pub fn grep_workspace(
    ws: &FsWorkspace,
    needle: &str,
    path_glob: Option<&str>,
    options: GrepOptions,
) -> io::Result<Vec<GrepHit>> {
    if needle.is_empty() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "grep needle required",
        ));
    }
    let mut hits = Vec::new();
    for path in ws.list()? {
        if let Some(g) = path_glob {
            if !glob_match(g, &path) {
                continue;
            }
        }
        let Ok(body) = ws.read(&path) else {
            continue;
        };
        for (line, text) in grep_text_with(needle, &body, options.ignore_case, options.invert) {
            hits.push(GrepHit {
                path: path.clone(),
                line: line as u32,
                text: truncate(&text, 200),
            });
            if hits.len() >= MAX_HITS {
                return Ok(hits);
            }
        }
    }
    Ok(hits)
}

/// 问 Kernel log（非 timeline 世界重建）。
pub fn log_query_engine(
    engine: &Engine,
    needle: &str,
    from_seq: Option<u64>,
    to_seq: Option<u64>,
) -> io::Result<Vec<LogHit>> {
    kernel::query_log(engine.state_dir(), needle, from_seq, to_seq)
}

fn truncate(s: &str, max: usize) -> String {
    if s.len() <= max {
        s.to_string()
    } else {
        format!("{}…", &s[..max])
    }
}

/// 对象库检索（内容寻址）：扫 blob，经 links 回挂路径。世界 `grep` 仍只看可见快照。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ObjectHit {
    pub digest: String,
    pub path: String,
    pub line: u32,
    pub text: String,
}

impl ObjectHit {
    pub fn render(&self, line_numbers: bool) -> String {
        let body = GrepHit {
            path: self.path.clone(),
            line: self.line,
            text: self.text.clone(),
        }
        .render(line_numbers);
        format!(
            "{body}\tdigest={}",
            &self.digest[..12.min(self.digest.len())]
        )
    }
}

pub fn grep_objects(
    store: &crate::objects::ObjectStore,
    needle: &str,
    options: GrepOptions,
) -> io::Result<Vec<ObjectHit>> {
    if needle.is_empty() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "grep needle required",
        ));
    }
    let links = store.list_links()?;
    let mut by_digest: std::collections::BTreeMap<String, Vec<String>> =
        std::collections::BTreeMap::new();
    for (path, digest) in links {
        by_digest.entry(digest).or_default().push(path);
    }
    let mut hits = Vec::new();
    for digest in store.list_digests()? {
        let Some(bytes) = store.get(&digest)? else {
            continue;
        };
        let Ok(text) = std::str::from_utf8(&bytes) else {
            continue;
        };
        let paths = by_digest
            .get(&digest)
            .cloned()
            .unwrap_or_else(|| vec![format!("sha256:{digest}")]);
        for (line, body) in grep_text_with(needle, text, options.ignore_case, options.invert) {
            for path in &paths {
                hits.push(ObjectHit {
                    digest: digest.clone(),
                    path: path.clone(),
                    line: line as u32,
                    text: truncate(&body, 200),
                });
                if hits.len() >= MAX_HITS {
                    return Ok(hits);
                }
            }
        }
    }
    Ok(hits)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::instruction::StoredEvent;
    use std::fs;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> (std::path::PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!("reassay-search-{nanos}-{seq}"));
        fs::create_dir_all(&dir).unwrap();
        let engine = Engine::open_as(&dir, crate::user::UserId::local()).unwrap();
        (dir, engine)
    }

    #[test]
    fn glob_star_and_qmark() {
        assert!(glob_match("*.rs", "euler6.rs"));
        assert!(!glob_match("*.rs", "a/b.rs"));
        assert!(glob_match("**/*.rs", "a/b.rs"));
        assert!(glob_match("a?c", "abc"));
    }

    #[test]
    fn green_grep_glob_and_log_query() {
        let (dir, mut engine) = temp_engine();
        let state = engine.state_dir().to_path_buf();
        engine
            .execute(StoredEvent::redirect("a.txt", b"hello alpha\n".to_vec()))
            .unwrap();
        engine
            .execute(StoredEvent::redirect("b.txt", b"gamma\n".to_vec()))
            .unwrap();

        let g = grep_workspace(engine.workspace(), "hello", None, GrepOptions::default()).unwrap();
        assert_eq!(g.len(), 1);
        assert_eq!(g[0].path, "a.txt");

        // `-i` 与 `-n` 走同一份匹配器；`grep_text` 供管道过滤器复用。
        assert!(line_matches("HELLO", "hello alpha", true));
        assert!(!line_matches("HELLO", "hello alpha", false));
        assert_eq!(
            grep_text("hello", "hello alpha\nbye\nHELLO beta\n", true),
            vec![
                (1, "hello alpha".to_string()),
                (3, "HELLO beta".to_string())
            ]
        );

        let paths = glob_workspace(engine.workspace(), "*.txt").unwrap();
        assert_eq!(paths, vec!["a.txt".to_string(), "b.txt".to_string()]);

        let hits = log_query_engine(&engine, "alpha", None, None).unwrap();
        assert!(!hits.is_empty());
        assert!(hits.iter().any(|h| h.kind == "instruction"));

        let _ = fs::remove_dir_all(&dir);
        let _ = fs::remove_dir_all(state);
    }
}
