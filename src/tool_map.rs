//! 工具 → 合并后 `fs.*` 归属表（解释面，非执行机制）。
//! 落在 `<state>/maps/tool_fs.tsv`；SQL 侧 schema 见 `data/sql/schema/*.sql`。

use std::fs;
use std::io::{self, Write};
use std::path::{Path, PathBuf};

const HEADER: &str = "tool\targv_digest\tseq\trecorded_at\n";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MapRow {
    pub tool: String,
    pub argv_digest: String,
    pub seq: u64,
}

pub fn map_path(state_root: impl AsRef<Path>) -> PathBuf {
    state_root.as_ref().join("maps").join("tool_fs.tsv")
}

/// 记录一次工具合并产生的 instruction seq 列表。
pub fn record(
    state_root: impl AsRef<Path>,
    tool: &str,
    argv: &[String],
    seqs: &[u64],
) -> io::Result<()> {
    if seqs.is_empty() {
        return Ok(());
    }
    let path = map_path(&state_root);
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)?;
    }
    let argv_digest = crate::sha256::hex(argv.join("\0").as_bytes());
    let mut file = fs::OpenOptions::new()
        .create(true)
        .append(true)
        .open(&path)?;
    if file.metadata()?.len() == 0 {
        file.write_all(HEADER.as_bytes())?;
    }
    let now = now_stamp();
    for seq in seqs {
        writeln!(file, "{tool}\t{argv_digest}\t{seq}\t{now}")?;
    }
    Ok(())
}

pub fn list(state_root: impl AsRef<Path>) -> io::Result<Vec<MapRow>> {
    let path = map_path(state_root);
    let text = match fs::read_to_string(&path) {
        Ok(text) => text,
        Err(error) if error.kind() == io::ErrorKind::NotFound => return Ok(Vec::new()),
        Err(error) => return Err(error),
    };
    let mut out = Vec::new();
    for (i, line) in text.lines().enumerate() {
        if i == 0 && line.starts_with("tool\t") {
            continue;
        }
        if line.trim().is_empty() {
            continue;
        }
        let mut parts = line.split('\t');
        let tool = parts.next().unwrap_or("").to_string();
        let argv_digest = parts.next().unwrap_or("").to_string();
        let seq = parts.next().and_then(|s| s.parse().ok()).unwrap_or(0);
        if !tool.is_empty() && seq > 0 {
            out.push(MapRow {
                tool,
                argv_digest,
                seq,
            });
        }
    }
    Ok(out)
}

/// 按 instruction seq 反查工具归属。
pub fn tool_for_seq(state_root: impl AsRef<Path>, seq: u64) -> io::Result<Option<MapRow>> {
    Ok(list(state_root)?.into_iter().find(|row| row.seq == seq))
}

fn now_stamp() -> String {
    use std::time::{SystemTime, UNIX_EPOCH};
    let secs = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs())
        .unwrap_or(0);
    secs.to_string()
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::time::{SystemTime, UNIX_EPOCH};

    #[test]
    fn green_record_and_lookup() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let dir = std::env::temp_dir().join(format!("reassay-toolmap-{nanos}"));
        fs::create_dir_all(&dir).unwrap();
        record(&dir, "git", &["checkout".into(), "HEAD".into()], &[10, 11]).unwrap();
        let rows = list(&dir).unwrap();
        assert_eq!(rows.len(), 2);
        assert_eq!(rows[0].tool, "git");
        assert_eq!(tool_for_seq(&dir, 11).unwrap().unwrap().seq, 11);
        let _ = fs::remove_dir_all(dir);
    }
}
