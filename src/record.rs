use std::fs::{self, File, OpenOptions};
use std::io::{self, BufRead, BufReader, Write};
use std::path::{Path, PathBuf};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Record {
    pub seq: u64,
    pub kind: String,
    pub payload: String,
}

pub struct RecordStore {
    path: PathBuf,
    next_seq: u64,
}

impl RecordStore {
    pub fn open(root: impl AsRef<Path>) -> io::Result<Self> {
        fs::create_dir_all(root.as_ref())?;
        let path = root.as_ref().join("events.jsonl");
        if !path.exists() {
            File::create(&path)?;
        }
        let mut next_seq = 1;
        let file = File::open(&path)?;
        for line in BufReader::new(file).lines() {
            let line = line?;
            if line.trim().is_empty() {
                continue;
            }
            let seq = line
                .split('\t')
                .next()
                .and_then(|value| value.parse::<u64>().ok())
                .ok_or_else(|| invalid("invalid record sequence"))?;
            next_seq = next_seq.max(seq.saturating_add(1));
        }
        Ok(Self { path, next_seq })
    }

    pub fn append(&mut self, kind: &str, payload: &str) -> io::Result<u64> {
        if kind.is_empty() {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "empty record kind",
            ));
        }
        let seq = self.next_seq;
        let line = format!(
            "{}\t{}\t{}\n",
            seq,
            escape_field(kind),
            escape_field(payload)
        );
        let mut file = OpenOptions::new()
            .create(true)
            .append(true)
            .open(&self.path)?;
        file.write_all(line.as_bytes())?;
        file.sync_all()?;
        self.next_seq += 1;
        Ok(seq)
    }

    pub fn read_all(&self) -> io::Result<Vec<Record>> {
        let file = File::open(&self.path)?;
        let mut out = Vec::new();
        for line in BufReader::new(file).lines() {
            let line = line?;
            if line.trim().is_empty() {
                continue;
            }
            let mut fields = line.splitn(3, '\t');
            let seq = fields
                .next()
                .and_then(|value| value.parse::<u64>().ok())
                .ok_or_else(|| invalid("invalid record sequence"))?;
            let kind =
                unescape_field(fields.next().ok_or_else(|| invalid("missing record kind"))?)?;
            let payload =
                unescape_field(fields.next().ok_or_else(|| invalid("missing record payload"))?)?;
            out.push(Record { seq, kind, payload });
        }
        Ok(out)
    }
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}

pub(crate) fn escape_field(value: &str) -> String {
    let mut out = String::with_capacity(value.len());
    for c in value.chars() {
        match c {
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            _ => out.push(c),
        }
    }
    out
}

pub(crate) fn unescape_field(value: &str) -> io::Result<String> {
    let mut out = String::with_capacity(value.len());
    let mut chars = value.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
            continue;
        }
        match chars.next() {
            Some('\\') => out.push('\\'),
            Some('n') => out.push('\n'),
            Some('r') => out.push('\r'),
            Some('t') => out.push('\t'),
            Some(_) => return Err(invalid("invalid escape")),
            None => return Err(invalid("trailing escape")),
        }
    }
    Ok(out)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_dir() -> PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!(
            "reassay-record-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&path).unwrap();
        path
    }

    #[test]
    fn append_and_reopen_preserves_sequence_and_payload() {
        let dir = temp_dir();
        let mut store = RecordStore::open(&dir).unwrap();
        let first = store
            .append("instruction", "write a\n\tb.txt")
            .unwrap();
        let second = store.append("event", "model\treply").unwrap();
        drop(store);
        let mut reopened = RecordStore::open(&dir).unwrap();
        assert_eq!(
            reopened.read_all().unwrap(),
            vec![
                Record {
                    seq: first,
                    kind: "instruction".to_string(),
                    payload: "write a\n\tb.txt".to_string(),
                },
                Record {
                    seq: second,
                    kind: "event".to_string(),
                    payload: "model\treply".to_string(),
                },
            ]
        );
        assert_eq!(reopened.append("event", "next").unwrap(), second + 1);
        fs::remove_dir_all(dir).unwrap();
    }
}
