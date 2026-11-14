//! REUSE 旁侧：[`record.reuse/`](../record.reuse/)（证据链 / jsonl 耐撕）。
//!
//! Wire（P5）：`seq\tprev_hash\thash\tkind\tpayload\n`
//! Hash = SHA-256 hex of `seq\tprev_hash\tkind\tpayload`（kind/payload 已 escape）。

use crate::sha256;
use std::cell::RefCell;
use std::fs::{self, File, OpenOptions};
use std::io::{self, BufRead, BufReader, Seek, SeekFrom, Write};
use std::path::Path;

/// Genesis prevHash（64 个 `0`），对齐 evidence-ledger 契约。
pub const GENESIS_HASH: &str = "0000000000000000000000000000000000000000000000000000000000000000";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Record {
    pub seq: u64,
    pub prev_hash: String,
    pub hash: String,
    pub kind: String,
    pub payload: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChainVerify {
    pub ok: bool,
    pub length: usize,
    pub broken_at_seq: Option<u64>,
    pub reason: Option<String>,
}

pub struct RecordStore {
    /// 追加口一直开着：每条记录重新 `open` 一次在 Windows 上要多一份系统调用。
    file: File,
    /// 读口也开着，并按行记下字节偏移：`undo` 只取一条记录，
    /// 不能每次重开文件从头扫（杀毒软件会对每次 open 重扫整个文件，链一长就是 O(n²)）。
    reader: RefCell<File>,
    offsets: Vec<u64>,
    length: u64,
    next_seq: u64,
    tip_hash: String,
}

impl RecordStore {
    pub fn open(root: impl AsRef<Path>) -> io::Result<Self> {
        fs::create_dir_all(root.as_ref())?;
        let path = root.as_ref().join("events.jsonl");
        if !path.exists() {
            File::create(&path)?;
        }
        // DSH A2 风格：截掉无收尾 `\n` 的撕尾半行，避免 open 整段失败
        repair_torn_tail(&path)?;
        let mut next_seq = 1;
        let mut tip_hash = GENESIS_HASH.to_string();
        let mut offsets: Vec<u64> = Vec::new();
        let mut length = 0u64;
        let reader = File::open(&path)?;
        {
            let mut buffered = BufReader::new(&reader);
            let mut line = Vec::new();
            loop {
                line.clear();
                let read = buffered.read_until(b'\n', &mut line)?;
                if read == 0 {
                    break;
                }
                offsets.push(length);
                length += read as u64;
                let text = String::from_utf8_lossy(&line);
                if text.trim().is_empty() {
                    continue;
                }
                let rec = parse_line(text.trim_end_matches('\n').trim_end_matches('\r'))?;
                next_seq = next_seq.max(rec.seq.saturating_add(1));
                tip_hash = rec.hash;
            }
        }
        Ok(Self {
            file: OpenOptions::new().append(true).open(&path)?,
            reader: RefCell::new(reader),
            offsets,
            length,
            next_seq,
            tip_hash,
        })
    }

    pub fn tip_hash(&self) -> &str {
        &self.tip_hash
    }

    pub fn append(&mut self, kind: &str, payload: &str) -> io::Result<u64> {
        if kind.is_empty() {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "empty record kind",
            ));
        }
        let seq = self.next_seq;
        let prev_hash = self.tip_hash.clone();
        let kind_e = escape_field(kind);
        let payload_e = escape_field(payload);
        let hash = entry_hash(seq, &prev_hash, &kind_e, &payload_e);
        let line = format!("{seq}\t{prev_hash}\t{hash}\t{kind_e}\t{payload_e}\n");
        self.file.write_all(line.as_bytes())?;
        self.file.sync_all()?;
        self.offsets.push(self.length);
        self.length += line.len() as u64;
        self.next_seq += 1;
        self.tip_hash = hash;
        Ok(seq)
    }

    /// 只读一条记录：按偏移 seek，只解析那一行。
    pub fn record(&self, seq: u64) -> io::Result<Option<Record>> {
        let Some(offset) = seq
            .checked_sub(1)
            .and_then(|index| self.offsets.get(index as usize).copied())
        else {
            return Ok(None);
        };
        let mut reader = self.reader.borrow_mut();
        reader.seek(SeekFrom::Start(offset))?;
        let mut line = Vec::new();
        {
            let mut buffered = BufReader::new(&mut *reader);
            buffered.read_until(b'\n', &mut line)?;
        }
        if line.is_empty() {
            return Ok(None);
        }
        let text = String::from_utf8_lossy(&line);
        let record = parse_line(text.trim_end_matches('\n').trim_end_matches('\r'))?;
        // 偏移表与文件必须指同一条：序号对不上就是「没有这条」。
        Ok((record.seq == seq).then_some(record))
    }

    pub fn read_all(&self) -> io::Result<Vec<Record>> {
        let mut reader = self.reader.borrow_mut();
        reader.seek(SeekFrom::Start(0))?;
        let mut out = Vec::new();
        let mut line = Vec::new();
        let mut buffered = BufReader::new(&mut *reader);
        loop {
            line.clear();
            let read = buffered.read_until(b'\n', &mut line)?;
            if read == 0 {
                break;
            }
            let text = String::from_utf8_lossy(&line);
            let text = text.trim_end_matches('\n').trim_end_matches('\r');
            if text.trim().is_empty() {
                continue;
            }
            out.push(parse_line(text)?);
        }
        Ok(out)
    }

    /// 独立可验：prev 链接 + 内容重哈希（fail-closed）。
    pub fn verify_chain(&self) -> io::Result<ChainVerify> {
        Ok(verify_chain(&self.read_all()?))
    }
}
pub fn entry_hash(seq: u64, prev_hash: &str, kind_escaped: &str, payload_escaped: &str) -> String {
    let canonical = format!("{seq}\t{prev_hash}\t{kind_escaped}\t{payload_escaped}");
    sha256::hex(canonical.as_bytes())
}

pub fn verify_chain(entries: &[Record]) -> ChainVerify {
    let mut expected_prev = GENESIS_HASH.to_string();
    let mut expected_seq: u64 = 1;
    for entry in entries {
        if entry.seq != expected_seq {
            return ChainVerify {
                ok: false,
                length: entries.len(),
                broken_at_seq: Some(entry.seq),
                reason: Some(format!(
                    "seq {} out of order; expected {}",
                    entry.seq, expected_seq
                )),
            };
        }
        if entry.prev_hash != expected_prev {
            return ChainVerify {
                ok: false,
                length: entries.len(),
                broken_at_seq: Some(entry.seq),
                reason: Some(format!(
                    "prev_hash at seq {} does not link to preceding entry",
                    entry.seq
                )),
            };
        }
        let kind_e = escape_field(&entry.kind);
        let payload_e = escape_field(&entry.payload);
        let recomputed = entry_hash(entry.seq, &entry.prev_hash, &kind_e, &payload_e);
        if recomputed != entry.hash {
            return ChainVerify {
                ok: false,
                length: entries.len(),
                broken_at_seq: Some(entry.seq),
                reason: Some(format!(
                    "stored hash at seq {} does not match contents",
                    entry.seq
                )),
            };
        }
        expected_prev = entry.hash.clone();
        expected_seq = entry.seq.saturating_add(1);
    }
    ChainVerify {
        ok: true,
        length: entries.len(),
        broken_at_seq: None,
        reason: None,
    }
}

fn parse_line(line: &str) -> io::Result<Record> {
    let mut fields = line.splitn(5, '\t');
    let seq = fields
        .next()
        .and_then(|value| value.parse::<u64>().ok())
        .ok_or_else(|| invalid("invalid record sequence"))?;
    let prev_hash = fields
        .next()
        .ok_or_else(|| invalid("missing prev_hash"))?
        .to_string();
    let hash = fields
        .next()
        .ok_or_else(|| invalid("missing hash"))?
        .to_string();
    if prev_hash.len() != 64 || hash.len() != 64 {
        return Err(invalid("hash fields must be 64 hex chars"));
    }
    let kind = unescape_field(
        fields
            .next()
            .ok_or_else(|| invalid("missing record kind"))?,
    )?;
    let payload = unescape_field(
        fields
            .next()
            .ok_or_else(|| invalid("missing record payload"))?,
    )?;
    Ok(Record {
        seq,
        prev_hash,
        hash,
        kind,
        payload,
    })
}

fn repair_torn_tail(path: &Path) -> io::Result<()> {
    let bytes = fs::read(path)?;
    if bytes.is_empty() || bytes.last() == Some(&b'\n') {
        return Ok(());
    }
    match bytes.iter().rposition(|&b| b == b'\n') {
        Some(pos) => {
            let mut file = OpenOptions::new().write(true).truncate(true).open(path)?;
            file.write_all(&bytes[..=pos])?;
            file.sync_all()?;
        }
        None => {
            // 整文件无完整行：清空
            OpenOptions::new().write(true).truncate(true).open(path)?;
        }
    }
    Ok(())
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}

pub fn escape_field(value: &str) -> String {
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
    use std::path::PathBuf;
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
        let first = store.append("instruction", "write a\n\tb.txt").unwrap();
        let second = store.append("event", "model\treply").unwrap();
        drop(store);
        let mut reopened = RecordStore::open(&dir).unwrap();
        let all = reopened.read_all().unwrap();
        assert_eq!(all.len(), 2);
        assert_eq!(all[0].seq, first);
        assert_eq!(all[0].kind, "instruction");
        assert_eq!(all[0].payload, "write a\n\tb.txt");
        assert_eq!(all[0].prev_hash, GENESIS_HASH);
        assert_eq!(all[1].seq, second);
        assert_eq!(all[1].prev_hash, all[0].hash);
        assert_eq!(reopened.append("event", "next").unwrap(), second + 1);
        assert!(reopened.verify_chain().unwrap().ok);
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn open_truncates_torn_tail_without_newline() {
        let dir = temp_dir();
        let path = dir.join("events.jsonl");
        let mut store = RecordStore::open(&dir).unwrap();
        store.append("event", "ok").unwrap();
        drop(store);
        let mut bytes = fs::read(&path).unwrap();
        bytes.extend_from_slice(b"2\t");
        bytes.extend_from_slice(&[b'0'; 64]);
        bytes.extend_from_slice(b"\t");
        bytes.extend_from_slice(&[b'a'; 64]);
        bytes.extend_from_slice(b"\tevent\tpartial-no-nl");
        fs::write(&path, bytes).unwrap();
        let store = RecordStore::open(&dir).unwrap();
        let all = store.read_all().unwrap();
        assert_eq!(all.len(), 1);
        assert_eq!(all[0].seq, 1);
        assert_eq!(all[0].payload, "ok");
        assert!(store.verify_chain().unwrap().ok);
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn verify_chain_detects_tamper() {
        let dir = temp_dir();
        let mut store = RecordStore::open(&dir).unwrap();
        store.append("event", "a").unwrap();
        store.append("event", "b").unwrap();
        drop(store);
        let raw = fs::read_to_string(dir.join("events.jsonl")).unwrap();
        let tampered = raw.replacen("\tevent\ta\n", "\tevent\tX\n", 1);
        assert_ne!(raw, tampered);
        fs::write(dir.join("events.jsonl"), tampered).unwrap();
        let store = RecordStore::open(&dir).unwrap();
        let v = store.verify_chain().unwrap();
        assert!(!v.ok);
        assert_eq!(v.broken_at_seq, Some(1));
        fs::remove_dir_all(dir).unwrap();
    }

    /// tip 就是链尾：下一个 append 的 prev 必须接上它。
    #[test]
    fn tip_hash_is_the_last_record_hash() {
        let dir = temp_dir();
        let mut store = RecordStore::open(&dir).unwrap();
        assert_eq!(store.tip_hash(), GENESIS_HASH, "empty chain is genesis");
        store.append("event", "a").unwrap();
        let first = store.read_all().unwrap().pop().unwrap();
        assert_eq!(store.tip_hash(), first.hash);
        store.append("event", "b").unwrap();
        let second = store.read_all().unwrap().pop().unwrap();
        assert_eq!(store.tip_hash(), second.hash);
        assert_eq!(second.prev_hash, first.hash);
        fs::remove_dir_all(dir).unwrap();
    }

    /// 两个 hash 字段各自都必须是 64 个字符：短一个也要拒。
    #[test]
    fn a_short_hash_field_is_rejected() {
        let dir = temp_dir();
        let store = RecordStore::open(&dir).unwrap();
        let hash = "a".repeat(64);
        assert!(parse_line(&format!("1\t{hash}\t{hash}\tevent\tx")).is_ok());
        assert!(parse_line(&format!("1\t{}\t{hash}\tevent\tx", "a".repeat(63))).is_err());
        assert!(parse_line(&format!("1\t{hash}\t{}\tevent\tx", "a".repeat(63))).is_err());
        assert!(parse_line(&format!("1\t{hash}\t{}\tevent\tx", "a".repeat(65))).is_err());
        assert!(parse_line("x\ta\ta\tevent\tx").is_err());
        assert!(parse_line(&format!("1\t{hash}\t{hash}\tevent")).is_err());
        drop(store);
        fs::remove_dir_all(dir).unwrap();
    }

    /// 反斜杠、换行、制表符三种转义都要能原样过一遍往返。
    #[test]
    fn escapes_round_trip_through_a_field() {
        for value in [
            r"a\b",
            "a\nb",
            "a\tb",
            "a\rb",
            r"C:\work\dir",
            "混合\\与\t与\n",
        ] {
            let escaped = escape_field(value);
            assert!(!escaped.contains('\n'), "newline survived: {escaped:?}");
            assert!(!escaped.contains('\t'), "tab survived: {escaped:?}");
            assert_eq!(unescape_field(&escaped).unwrap(), value);
        }
        assert_eq!(escape_field(r"a\b"), r"a\\b");
        assert!(unescape_field(r"\q").is_err());
        assert!(unescape_field("tail\\").is_err());
    }
}
