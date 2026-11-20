//! F06 / B4：只读投影 `V = fold(chain)`（ADR-0045）。
//! F07 / B10：可复原 / 不可比——对两份投影做必要字段完备性检查，
//! 输出 `Restorable` 或 `Incomparable { missing }`；不补全、不近似、
//! **不**替代 `trial::first_difference`（字节首差仍是 F13）。
//!
//! 字段按「能否支撑一次 `can(op,V)` 判定」裁剪：`tip` / `contents` / `verbs` / `denials`，
//! 外加降级后的无逆元动词静态清单。不落新状态、不接 Engine 权限门。
//! 人读树与 `--json` 同源。

use crate::engine::Engine;
use crate::machine::surface_verbs;
use crate::monitor::{reconstruct_path_bytes_through, DENIAL};
use crate::record::GENESIS_HASH;
use crate::sha256;
use std::collections::BTreeMap;
use std::io;

/// 表面动词里**不**自带 `StoredEvent` 正逆配对的静态清单（0045：`irreversible` 降级形态）。
/// 观测 / 出站 / 适配器入口：对受保护内容的效应若发生，已重表达成可逆 `fs.*` 原语。
pub const IRREVERSIBLE_VERBS: &[&str] = &[
    "pwd", "ls", "du", "find", "diff", "logq", "glob", "cat", "grep", "head", "tail", "wc", "cd",
    "cargo", "curl", "git", "go", "jar", "java", "javac", "node", "npm", "pip", "pip3", "py",
    "python", "python3", "rustc", "start", "uv", "sql",
];

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Tip {
    pub seq: u64,
    pub hash: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ContentEntry {
    pub path: String,
    pub sha256: String,
    pub bytes: Vec<u8>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct VerbEntry {
    pub name: String,
    /// 该动词本身是否带指令级逆元（静态表，不是「已发生不可撤销」）。
    pub has_inverse: bool,
    /// 当前 `V` 是否具备判定所需字段（本轮：世界字节齐全 ⇒ 可判）。
    pub decidable: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DenialEntry {
    pub seq: u64,
    pub attempt: String,
    pub reason: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Projection {
    pub tip: Tip,
    pub contents: Vec<ContentEntry>,
    pub verbs: Vec<VerbEntry>,
    pub denials: Vec<DenialEntry>,
    pub irreversible_verbs: Vec<&'static str>,
}

/// F07：两条投影能不能拿来比（字段齐不齐），不是世界相不相等。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Comparability {
    Restorable,
    Incomparable { missing: Vec<String> },
}

impl Comparability {
    pub fn render_text(&self) -> String {
        match self {
            Self::Restorable => "comparability=restorable\n".to_string(),
            Self::Incomparable { missing } => {
                let mut out = String::from("comparability=incomparable\nmissing\n");
                for item in missing {
                    out.push_str(&format!("  {item}\n"));
                }
                out
            }
        }
    }

    pub fn render_json(&self) -> String {
        match self {
            Self::Restorable => {
                "{\n  \"comparability\": \"restorable\",\n  \"missing\": []\n}\n".to_string()
            }
            Self::Incomparable { missing } => {
                let mut out =
                    String::from("{\n  \"comparability\": \"incomparable\",\n  \"missing\": [");
                for (index, item) in missing.iter().enumerate() {
                    if index > 0 {
                        out.push_str(", ");
                    }
                    out.push_str(&json_str(item));
                }
                out.push_str("]\n}\n");
                out
            }
        }
    }
}

/// 单侧投影缺哪些必要字段（侧前缀 `left.` / `right.`）。
pub fn missing_fields(projection: &Projection, side: &str) -> Vec<String> {
    let mut missing = Vec::new();
    if projection.tip.hash.len() != 64 || !is_hex(&projection.tip.hash) {
        missing.push(format!("{side}.tip.hash"));
    }
    if projection.verbs.is_empty() {
        missing.push(format!("{side}.verbs"));
    }
    // denials 允许空表；形状是 Vec，始终存在。逐条只要求 seq 可用（u64 恒有）。
    for (index, entry) in projection.contents.iter().enumerate() {
        let label = if entry.path.is_empty() {
            format!("{side}.contents[{index}]")
        } else {
            format!("{side}.contents.{}", entry.path)
        };
        if entry.path.is_empty() {
            missing.push(format!("{label}.path"));
        }
        if entry.sha256.len() != 64 || !is_hex(&entry.sha256) {
            missing.push(format!("{label}.sha256"));
        } else if sha256::hex(&entry.bytes) != entry.sha256 {
            missing.push(format!("{label}.bytes"));
        }
    }
    missing
}

/// 给两条投影：齐套 ⇒ Restorable；否则 Incomparable + 缺失清单（不补全、不近似）。
pub fn compare(left: &Projection, right: &Projection) -> Comparability {
    let mut missing = missing_fields(left, "left");
    missing.extend(missing_fields(right, "right"));
    if missing.is_empty() {
        Comparability::Restorable
    } else {
        Comparability::Incomparable { missing }
    }
}

fn is_hex(value: &str) -> bool {
    value
        .bytes()
        .all(|b| matches!(b, b'0'..=b'9' | b'a'..=b'f' | b'A'..=b'F'))
}

impl Projection {
    /// 从链纯派生；不读盘上工作区当真相（世界来自 `reconstruct_path_bytes_through`）。
    pub fn fold(engine: &Engine) -> io::Result<Self> {
        let records = engine.records()?;
        let tip = match records.last() {
            Some(last) => Tip {
                seq: last.seq,
                hash: last.hash.clone(),
            },
            None => Tip {
                seq: 0,
                hash: GENESIS_HASH.to_string(),
            },
        };

        let path_bytes = reconstruct_path_bytes_through(engine.monitor(), None)?;
        let mut contents = Vec::with_capacity(path_bytes.len());
        for (path, bytes) in path_bytes {
            contents.push(ContentEntry {
                sha256: sha256::hex(&bytes),
                path,
                bytes,
            });
        }

        let contents_complete = true;
        let mut verbs = Vec::new();
        for name in surface_verbs() {
            let has_inverse = !IRREVERSIBLE_VERBS.contains(&name);
            verbs.push(VerbEntry {
                name: name.to_string(),
                has_inverse,
                decidable: contents_complete,
            });
        }

        let mut denials = Vec::new();
        for record in &records {
            if record.kind != DENIAL {
                continue;
            }
            let (attempt, reason) = split_denial_payload(&record.payload)?;
            denials.push(DenialEntry {
                seq: record.seq,
                attempt,
                reason,
            });
        }

        Ok(Self {
            tip,
            contents,
            verbs,
            denials,
            irreversible_verbs: IRREVERSIBLE_VERBS.to_vec(),
        })
    }

    /// 投影里的 `(path, bytes)`（冷启动续跑：只凭投影装回工作区）。
    pub fn contents_map(&self) -> BTreeMap<String, Vec<u8>> {
        self.contents
            .iter()
            .map(|entry| (entry.path.clone(), entry.bytes.clone()))
            .collect()
    }

    /// 把投影世界写回工作区（不落链——视图可丢，这是重算后的 cache 装载）。
    pub fn materialize_into(&self, engine: &Engine) -> io::Result<()> {
        let workspace = engine.workspace();
        for path in workspace.list()? {
            workspace.remove(&path)?;
        }
        for entry in &self.contents {
            workspace.write_bytes(&entry.path, &entry.bytes)?;
        }
        Ok(())
    }

    pub fn render_text(&self) -> String {
        let mut out = String::new();
        out.push_str(&format!(
            "tip\n  seq {}\n  hash {}\n",
            self.tip.seq, self.tip.hash
        ));
        out.push_str("contents\n");
        if self.contents.is_empty() {
            out.push_str("  (empty)\n");
        } else {
            for entry in &self.contents {
                out.push_str(&format!(
                    "  {}  sha256={}  bytes={}\n",
                    entry.path,
                    entry.sha256,
                    entry.bytes.len()
                ));
            }
        }
        out.push_str("verbs\n");
        for verb in &self.verbs {
            out.push_str(&format!(
                "  {}  inverse={}  decidable={}\n",
                verb.name, verb.has_inverse, verb.decidable
            ));
        }
        out.push_str("denials\n");
        if self.denials.is_empty() {
            out.push_str("  (none)\n");
        } else {
            for denial in &self.denials {
                out.push_str(&format!(
                    "  seq={}  attempt={}  reason={}\n",
                    denial.seq,
                    escape_text(&denial.attempt),
                    escape_text(&denial.reason)
                ));
            }
        }
        out.push_str("irreversible_verbs\n");
        for name in &self.irreversible_verbs {
            out.push_str(&format!("  {name}\n"));
        }
        out
    }

    pub fn render_json(&self) -> String {
        let mut out = String::from("{\n");
        out.push_str(&format!(
            "  \"tip\": {{\"seq\": {}, \"hash\": {}}},\n",
            self.tip.seq,
            json_str(&self.tip.hash)
        ));
        out.push_str("  \"contents\": [\n");
        for (index, entry) in self.contents.iter().enumerate() {
            let comma = if index + 1 == self.contents.len() {
                ""
            } else {
                ","
            };
            out.push_str(&format!(
                "    {{\"path\": {}, \"sha256\": {}, \"bytes_hex\": {}}}{comma}\n",
                json_str(&entry.path),
                json_str(&entry.sha256),
                json_str(&to_hex(&entry.bytes))
            ));
        }
        out.push_str("  ],\n");
        out.push_str("  \"verbs\": [\n");
        for (index, verb) in self.verbs.iter().enumerate() {
            let comma = if index + 1 == self.verbs.len() {
                ""
            } else {
                ","
            };
            out.push_str(&format!(
                "    {{\"name\": {}, \"has_inverse\": {}, \"decidable\": {}}}{comma}\n",
                json_str(&verb.name),
                verb.has_inverse,
                verb.decidable
            ));
        }
        out.push_str("  ],\n");
        out.push_str("  \"denials\": [\n");
        for (index, denial) in self.denials.iter().enumerate() {
            let comma = if index + 1 == self.denials.len() {
                ""
            } else {
                ","
            };
            out.push_str(&format!(
                "    {{\"seq\": {}, \"attempt\": {}, \"reason\": {}}}{comma}\n",
                denial.seq,
                json_str(&denial.attempt),
                json_str(&denial.reason)
            ));
        }
        out.push_str("  ],\n");
        out.push_str("  \"irreversible_verbs\": [");
        for (index, name) in self.irreversible_verbs.iter().enumerate() {
            if index > 0 {
                out.push_str(", ");
            }
            out.push_str(&json_str(name));
        }
        out.push_str("]\n}\n");
        out
    }
}

/// 从 `--json` 投影装回 `(path, bytes)`（冷启动续跑：只用投影，不回读盘）。
pub fn contents_from_json(json: &str) -> io::Result<BTreeMap<String, Vec<u8>>> {
    let block = extract_array_block(json, "\"contents\"")?;
    let mut contents = BTreeMap::new();
    for object in split_top_objects(&block) {
        let path = extract_string_field(&object, "path")?;
        let sha = extract_string_field(&object, "sha256")?;
        let hex = extract_string_field(&object, "bytes_hex")?;
        let bytes = from_hex(&hex)?;
        let digest = sha256::hex(&bytes);
        if digest != sha {
            return Err(io::Error::new(
                io::ErrorKind::InvalidData,
                "contents entry sha256 does not match bytes_hex",
            ));
        }
        contents.insert(path, bytes);
    }
    Ok(contents)
}

fn split_denial_payload(payload: &str) -> io::Result<(String, String)> {
    let mut parts = payload.splitn(2, '\t');
    let attempt = parts.next().unwrap_or("");
    let reason = parts.next().unwrap_or("");
    Ok((
        crate::record::unescape_field(attempt)?,
        crate::record::unescape_field(reason)?,
    ))
}

fn escape_text(value: &str) -> String {
    value
        .replace('\\', "\\\\")
        .replace('\n', "\\n")
        .replace('\r', "\\r")
        .replace('\t', "\\t")
}

fn json_str(value: &str) -> String {
    let mut out = String::from("\"");
    for ch in value.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c.is_control() => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

fn to_hex(bytes: &[u8]) -> String {
    let mut out = String::with_capacity(bytes.len() * 2);
    for byte in bytes {
        out.push_str(&format!("{byte:02x}"));
    }
    out
}

fn from_hex(value: &str) -> io::Result<Vec<u8>> {
    if value.len() % 2 != 0 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "invalid hex content",
        ));
    }
    let bytes = value.as_bytes();
    let mut out = Vec::with_capacity(bytes.len() / 2);
    for pair in bytes.chunks(2) {
        let high = hex_digit(pair[0])?;
        let low = hex_digit(pair[1])?;
        out.push((high << 4) | low);
    }
    Ok(out)
}

fn hex_digit(byte: u8) -> io::Result<u8> {
    match byte {
        b'0'..=b'9' => Ok(byte - b'0'),
        b'a'..=b'f' => Ok(byte - b'a' + 10),
        b'A'..=b'F' => Ok(byte - b'A' + 10),
        _ => Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "invalid hex digit",
        )),
    }
}

fn extract_array_block(json: &str, key: &str) -> io::Result<String> {
    let Some(start_key) = json.find(key) else {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "missing contents array",
        ));
    };
    let after = &json[start_key + key.len()..];
    let Some(bracket) = after.find('[') else {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "missing contents array bracket",
        ));
    };
    let body = &after[bracket + 1..];
    let mut depth = 1usize;
    for (index, ch) in body.char_indices() {
        match ch {
            '[' => depth += 1,
            ']' => {
                depth -= 1;
                if depth == 0 {
                    return Ok(body[..index].to_string());
                }
            }
            _ => {}
        }
    }
    Err(io::Error::new(
        io::ErrorKind::InvalidData,
        "unclosed contents array",
    ))
}

fn split_top_objects(block: &str) -> Vec<String> {
    let mut out = Vec::new();
    let mut depth = 0usize;
    let mut start = None;
    for (index, ch) in block.char_indices() {
        match ch {
            '{' => {
                if depth == 0 {
                    start = Some(index);
                }
                depth += 1;
            }
            '}' => {
                depth = depth.saturating_sub(1);
                if depth == 0 {
                    if let Some(from) = start {
                        out.push(block[from..=index].to_string());
                        start = None;
                    }
                }
            }
            _ => {}
        }
    }
    out
}

fn extract_string_field(object: &str, field: &str) -> io::Result<String> {
    let needle = format!("\"{field}\"");
    let Some(at) = object.find(&needle) else {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "missing json string field",
        ));
    };
    let after = &object[at + needle.len()..];
    let Some(colon) = after.find(':') else {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "missing json field colon",
        ));
    };
    let value = after[colon + 1..].trim_start();
    parse_json_string(value)
}

fn parse_json_string(value: &str) -> io::Result<String> {
    let mut chars = value.chars();
    if chars.next() != Some('"') {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "expected json string",
        ));
    }
    let mut out = String::new();
    while let Some(ch) = chars.next() {
        match ch {
            '"' => return Ok(out),
            '\\' => match chars.next() {
                Some('"') => out.push('"'),
                Some('\\') => out.push('\\'),
                Some('n') => out.push('\n'),
                Some('r') => out.push('\r'),
                Some('t') => out.push('\t'),
                Some('u') => {
                    let mut hex = String::new();
                    for _ in 0..4 {
                        hex.push(chars.next().ok_or_else(|| {
                            io::Error::new(io::ErrorKind::InvalidData, "bad unicode escape")
                        })?);
                    }
                    let code = u32::from_str_radix(&hex, 16).map_err(|_| {
                        io::Error::new(io::ErrorKind::InvalidData, "bad unicode escape")
                    })?;
                    out.push(char::from_u32(code).ok_or_else(|| {
                        io::Error::new(io::ErrorKind::InvalidData, "bad unicode escape")
                    })?);
                }
                _ => {
                    return Err(io::Error::new(
                        io::ErrorKind::InvalidData,
                        "bad json escape",
                    ))
                }
            },
            c => out.push(c),
        }
    }
    Err(io::Error::new(
        io::ErrorKind::InvalidData,
        "unclosed json string",
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::instruction::StoredEvent;
    use std::path::PathBuf;
    use std::time::{SystemTime, UNIX_EPOCH};

    fn temp_engine() -> (PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let dir =
            std::env::temp_dir().join(format!("reassay-projection-{}-{nanos}", std::process::id()));
        let _ = std::fs::remove_dir_all(&dir);
        if let Ok(state) = crate::engine::state_root(&dir) {
            let _ = std::fs::remove_dir_all(state);
        }
        std::fs::create_dir_all(&dir).unwrap();
        let engine = Engine::open_as(&dir, crate::user::UserId::local()).unwrap();
        (dir, engine)
    }

    #[test]
    fn green_fold_carries_path_and_full_content() {
        let (dir, mut engine) = temp_engine();
        engine
            .execute(StoredEvent::redirect("a.txt", b"hello".to_vec()))
            .unwrap();
        let projection = Projection::fold(&engine).unwrap();
        assert_eq!(projection.tip.seq, 1);
        assert_eq!(projection.contents.len(), 1);
        assert_eq!(projection.contents[0].path, "a.txt");
        assert_eq!(projection.contents[0].bytes, b"hello");
        assert_eq!(projection.contents[0].sha256, sha256::hex(b"hello"));
        let json = projection.render_json();
        let round = contents_from_json(&json).unwrap();
        assert_eq!(
            round.get("a.txt").map(Vec::as_slice),
            Some(b"hello".as_slice())
        );
        let _ = std::fs::remove_dir_all(&dir);
        if let Ok(state) = crate::engine::state_root(&dir) {
            let _ = std::fs::remove_dir_all(state);
        }
    }

    #[test]
    fn green_text_and_json_share_tip_and_world() {
        let (dir, mut engine) = temp_engine();
        engine
            .execute(StoredEvent::redirect("n.txt", b"x".to_vec()))
            .unwrap();
        let projection = Projection::fold(&engine).unwrap();
        let text = projection.render_text();
        let json = projection.render_json();
        assert!(text.contains(&projection.tip.hash));
        assert!(json.contains(&projection.tip.hash));
        assert!(text.contains("n.txt"));
        assert!(json.contains("n.txt"));
        assert!(text.contains("irreversible_verbs"));
        assert!(json.contains("irreversible_verbs"));
        assert_eq!(projection.verbs.len(), surface_verbs().len());
        assert!(projection.irreversible_verbs.contains(&"curl"));
        let _ = std::fs::remove_dir_all(&dir);
        if let Ok(state) = crate::engine::state_root(&dir) {
            let _ = std::fs::remove_dir_all(state);
        }
    }

    fn complete_pair() -> (Projection, Projection) {
        let (left_dir, mut left) = temp_engine();
        let (right_dir, mut right) = temp_engine();
        left.execute(StoredEvent::redirect("a.txt", b"one".to_vec()))
            .unwrap();
        right
            .execute(StoredEvent::redirect("a.txt", b"two".to_vec()))
            .unwrap();
        let left_p = Projection::fold(&left).unwrap();
        let right_p = Projection::fold(&right).unwrap();
        let _ = std::fs::remove_dir_all(&left_dir);
        let _ = std::fs::remove_dir_all(&right_dir);
        if let Ok(state) = crate::engine::state_root(&left_dir) {
            let _ = std::fs::remove_dir_all(state);
        }
        if let Ok(state) = crate::engine::state_root(&right_dir) {
            let _ = std::fs::remove_dir_all(state);
        }
        (left_p, right_p)
    }

    #[test]
    fn green_complete_projections_are_restorable_even_if_worlds_differ() {
        let (left, right) = complete_pair();
        assert_ne!(left.contents_map(), right.contents_map());
        assert_eq!(compare(&left, &right), Comparability::Restorable);
        let text = Comparability::Restorable.render_text();
        assert!(text.contains("restorable"));
        assert!(!text.contains("大致"));
    }

    #[test]
    fn red_missing_tip_hash_is_incomparable() {
        let (mut left, right) = complete_pair();
        left.tip.hash.clear();
        match compare(&left, &right) {
            Comparability::Incomparable { missing } => {
                assert!(missing.iter().any(|m| m == "left.tip.hash"));
                assert!(!missing.is_empty());
            }
            Comparability::Restorable => panic!("must not claim restorable or roughly equal"),
        }
    }

    #[test]
    fn red_missing_world_bytes_is_incomparable() {
        let (mut left, right) = complete_pair();
        left.contents[0].bytes.clear();
        match compare(&left, &right) {
            Comparability::Incomparable { missing } => {
                assert!(missing
                    .iter()
                    .any(|m| m.contains("left.contents.a.txt.bytes")));
            }
            Comparability::Restorable => panic!("must not approximate away a byte mismatch"),
        }
    }

    #[test]
    fn red_empty_verbs_is_incomparable() {
        let (mut left, right) = complete_pair();
        left.verbs.clear();
        match compare(&left, &right) {
            Comparability::Incomparable { missing } => {
                assert!(missing.iter().any(|m| m == "left.verbs"));
            }
            Comparability::Restorable => panic!("empty verbs must not be treated as comparable"),
        }
    }
}
