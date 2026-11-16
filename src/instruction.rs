use crate::fs_workspace::FsWorkspace;
use crate::record::{escape_field, unescape_field};
use std::io;

pub const FS_REDIRECT: &str = "fs.redirect";
pub const FS_SED_SUBST: &str = "fs.sed_subst";
pub const FS_SED_INSERT: &str = "fs.sed_insert";
pub const FS_REDIRECT_APPEND: &str = "fs.redirect_append";
pub const FS_RM: &str = "fs.rm";
pub const FS_RM_UNDO: &str = "fs.rm_undo";
pub const FS_CP: &str = "fs.cp";
pub const FS_MV: &str = "fs.mv";
pub const FS_MKDIR: &str = "fs.mkdir";
pub const FS_RMDIR: &str = "fs.rmdir";
pub const FS_SED_DELETE: &str = "fs.sed_delete";

/// 已落盘、带 forward/inverse 的 difference 事实（≈ ES Event）。
/// **不是**标准 CQRS Command（意图、不存储）；同名冲突见 `docs/reference-es.md` §3。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum StoredEvent {
    Redirect {
        path: String,
        content: Vec<u8>,
    },
    SedSubst {
        path: String,
        from: u64,
        to: u64,
        content: Vec<u8>,
    },
    SedInsert {
        path: String,
        after: u64,
        content: Vec<u8>,
    },
    RedirectAppend {
        path: String,
        content: Vec<u8>,
    },
    Rm {
        path: String,
    },
    RmUndo {
        path: String,
    },
    Cp {
        src: String,
        dst: String,
    },
    Mv {
        src: String,
        dst: String,
    },
    /// `mkdir`：建目录；逆元＝Rmdir。
    Mkdir {
        path: String,
    },
    /// `rmdir`：只删空目录；逆元＝Mkdir。
    Rmdir {
        path: String,
    },
    /// `sed Nd`：删一段行；逆元＝把那段行写回（行级）。
    SedDelete {
        path: String,
        from: u64,
        to: u64,
    },
}

#[allow(dead_code)]
impl StoredEvent {
    pub fn redirect(path: impl Into<String>, content: impl Into<Vec<u8>>) -> Self {
        Self::Redirect {
            path: path.into(),
            content: content.into(),
        }
    }

    pub fn rm(path: impl Into<String>) -> Self {
        Self::Rm { path: path.into() }
    }

    pub fn sed_subst(
        path: impl Into<String>,
        from: u64,
        to: u64,
        content: impl Into<Vec<u8>>,
    ) -> Self {
        Self::SedSubst {
            path: path.into(),
            from,
            to,
            content: content.into(),
        }
    }

    pub fn append_redirect(path: impl Into<String>, content: impl Into<Vec<u8>>) -> Self {
        Self::RedirectAppend {
            path: path.into(),
            content: content.into(),
        }
    }

    pub fn sed_insert(path: impl Into<String>, after: u64, content: impl Into<Vec<u8>>) -> Self {
        Self::SedInsert {
            path: path.into(),
            after,
            content: content.into(),
        }
    }

    pub fn rm_undo(path: impl Into<String>) -> Self {
        Self::RmUndo { path: path.into() }
    }

    pub fn cp(src: impl Into<String>, dst: impl Into<String>) -> Self {
        Self::Cp {
            src: src.into(),
            dst: dst.into(),
        }
    }

    pub fn mv(src: impl Into<String>, dst: impl Into<String>) -> Self {
        Self::Mv {
            src: src.into(),
            dst: dst.into(),
        }
    }

    pub fn mkdir(path: impl Into<String>) -> Self {
        Self::Mkdir { path: path.into() }
    }

    pub fn rmdir(path: impl Into<String>) -> Self {
        Self::Rmdir { path: path.into() }
    }

    pub fn sed_delete(path: impl Into<String>, from: u64, to: u64) -> Self {
        Self::SedDelete {
            path: path.into(),
            from,
            to,
        }
    }

    pub fn kind(&self) -> &'static str {
        match self {
            Self::Redirect { .. } => FS_REDIRECT,
            Self::SedSubst { .. } => FS_SED_SUBST,
            Self::SedInsert { .. } => FS_SED_INSERT,
            Self::RedirectAppend { .. } => FS_REDIRECT_APPEND,
            Self::Rm { .. } => FS_RM,
            Self::RmUndo { .. } => FS_RM_UNDO,
            Self::Cp { .. } => FS_CP,
            Self::Mv { .. } => FS_MV,
            Self::Mkdir { .. } => FS_MKDIR,
            Self::Rmdir { .. } => FS_RMDIR,
            Self::SedDelete { .. } => FS_SED_DELETE,
        }
    }

    pub fn path(&self) -> &str {
        match self {
            Self::Redirect { path, .. }
            | Self::SedSubst { path, .. }
            | Self::SedInsert { path, .. }
            | Self::RedirectAppend { path, .. }
            | Self::Rm { path }
            | Self::RmUndo { path }
            | Self::Mkdir { path }
            | Self::Rmdir { path }
            | Self::SedDelete { path, .. } => path,
            Self::Cp { src, .. } | Self::Mv { src, .. } => src,
        }
    }

    /// 该指令会触达的全部路径（含 `cp`/`mv` 的目标）。
    pub fn targets(&self) -> Vec<&str> {
        match self {
            Self::Cp { src, dst } | Self::Mv { src, dst } => vec![src, dst],
            other => vec![other.path()],
        }
    }

    pub fn inverse(&self, workspace: &FsWorkspace) -> io::Result<Self> {
        match self {
            Self::Redirect { path, .. } => prior_or_delete(workspace, path),
            Self::SedSubst {
                path,
                from,
                to,
                content,
            } => edit_inverse(workspace, path, *from, *to, content),
            Self::SedInsert { path, .. } => prior_as_write(workspace, path),
            Self::RedirectAppend { path, .. } => prior_as_write(workspace, path),
            Self::Rm { path } => {
                workspace.read_bytes(path)?;
                Ok(Self::RmUndo { path: path.clone() })
            }
            Self::RmUndo { path } => Ok(Self::Rm { path: path.clone() }),
            Self::Cp { dst, .. } => prior_or_delete(workspace, dst),
            Self::Mv { src, dst } => Ok(Self::Mv {
                src: dst.clone(),
                dst: src.clone(),
            }),
            Self::Mkdir { path } => Ok(Self::Rmdir { path: path.clone() }),
            Self::Rmdir { path } => Ok(Self::Mkdir { path: path.clone() }),
            Self::SedDelete { path, from, to } => Ok(Self::SedInsert {
                path: path.clone(),
                after: from.saturating_sub(1),
                content: Doc::parse(&workspace.read_bytes(path)?)?.range(*from, *to)?,
            }),
        }
    }

    pub fn apply(&self, workspace: &FsWorkspace) -> io::Result<()> {
        match self {
            Self::Redirect { path, content } => workspace.write_bytes(path, content),
            Self::RedirectAppend { path, content } => {
                let prior = workspace.read_bytes(path)?;
                let mut next = prior;
                next.extend_from_slice(content);
                workspace.write_bytes(path, &next)
            }
            Self::SedSubst {
                path,
                from,
                to,
                content,
            } => {
                let prior = workspace.read_bytes(path)?;
                let next = splice_lines(&prior, *from, *to, content)?;
                workspace.write_bytes(path, &next)
            }
            Self::SedInsert {
                path,
                after,
                content,
            } => {
                let prior = workspace.read_bytes(path)?;
                let next = insert_lines(&prior, *after, content)?;
                workspace.write_bytes(path, &next)
            }
            Self::Rm { path } => workspace.remove(path),
            Self::RmUndo { path } => {
                if workspace.exists_file(path)? {
                    return Err(io::Error::new(
                        io::ErrorKind::AlreadyExists,
                        "restore target already present",
                    ));
                }
                Err(io::Error::new(
                    io::ErrorKind::Unsupported,
                    "rm undo needs the engine object store",
                ))
            }
            Self::Cp { src, dst } => {
                let bytes = workspace.read_bytes(src)?;
                workspace.write_bytes(dst, &bytes)
            }
            Self::Mv { src, dst } => workspace.rename_path(src, dst),
            Self::Mkdir { path } => workspace.create_dir(path),
            Self::Rmdir { path } => workspace.remove_empty_dir(path),
            Self::SedDelete { path, from, to } => {
                let doc = Doc::parse(&workspace.read_bytes(path)?)?;
                workspace.write_bytes(path, &doc.splice(*from, *to, &[])?.render())
            }
        }
    }
}

fn prior_or_delete(workspace: &FsWorkspace, path: &str) -> io::Result<StoredEvent> {
    if workspace.exists_file(path)? {
        let prior = workspace.read_bytes(path)?;
        Ok(StoredEvent::Redirect {
            path: path.to_string(),
            content: prior,
        })
    } else {
        Ok(StoredEvent::Rm {
            path: path.to_string(),
        })
    }
}

/// 行级逆元：只把被替换的那几行换回去。新内容占 `n` 行，
/// 故逆元目标是 `from ..= from+n-1`，内容＝原行区间文本。
fn edit_inverse(
    workspace: &FsWorkspace,
    path: &str,
    from: u64,
    to: u64,
    content: &[u8],
) -> io::Result<StoredEvent> {
    let prior = workspace.read_bytes(path)?;
    let doc = Doc::parse(&prior)?;
    let old = doc.range(from, to)?;
    let new_count = text_lines(content)?.len() as u64;
    Ok(StoredEvent::SedSubst {
        path: path.to_string(),
        from,
        to: from + new_count - 1,
        content: old,
    })
}

fn prior_as_write(workspace: &FsWorkspace, path: &str) -> io::Result<StoredEvent> {
    let prior = workspace.read_bytes(path)?;
    Ok(StoredEvent::Redirect {
        path: path.to_string(),
        content: prior,
    })
}

/// 行模型：**显式携带"末行有无换行"**。
/// 行号一律 1 起算（与 `sed 2d` / `1,3p` 一致；`sed` 的 `0` 是特殊地址，不支持）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Doc {
    pub lines: Vec<String>,
    pub trailing_newline: bool,
}

impl Doc {
    pub fn parse(prior: &[u8]) -> io::Result<Self> {
        let text = std::str::from_utf8(prior)
            .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
        if text.is_empty() {
            return Ok(Self {
                lines: Vec::new(),
                trailing_newline: true,
            });
        }
        let trailing_newline = text.ends_with('\n');
        let mut lines: Vec<String> = text.split('\n').map(str::to_string).collect();
        if trailing_newline {
            lines.pop();
        }
        Ok(Self {
            lines,
            trailing_newline,
        })
    }

    pub fn render(&self) -> Vec<u8> {
        if self.lines.is_empty() {
            return Vec::new();
        }
        let mut out = self.lines.join("\n");
        if self.trailing_newline {
            out.push('\n');
        }
        out.into_bytes()
    }

    pub fn count(&self) -> u64 {
        self.lines.len() as u64
    }

    /// 原行区间文本（行间 `\n`，**不带**末尾换行）——逆元只存这一段。
    pub fn range(&self, from: u64, to: u64) -> io::Result<Vec<u8>> {
        self.check(from, to)?;
        Ok(self.lines[from as usize - 1..to as usize]
            .join("\n")
            .into_bytes())
    }

    fn check(&self, from: u64, to: u64) -> io::Result<()> {
        if from == 0 || to < from || to > self.count() {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "line range out of bounds (lines are 1-based)",
            ));
        }
        Ok(())
    }

    /// 用 `replacement` 行替换 `from..=to` 行。
    pub fn splice(&self, from: u64, to: u64, replacement: &[String]) -> io::Result<Self> {
        self.check(from, to)?;
        let mut lines = Vec::with_capacity(self.lines.len());
        lines.extend_from_slice(&self.lines[..from as usize - 1]);
        lines.extend_from_slice(replacement);
        lines.extend_from_slice(&self.lines[to as usize..]);
        Ok(Self {
            lines,
            trailing_newline: self.trailing_newline,
        })
    }

    /// 在第 `after` 行之后插入（`after == 0` 即插到最前）。
    pub fn insert(&self, after: u64, insertion: &[String]) -> io::Result<Self> {
        if after > self.count() {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "insert anchor out of bounds",
            ));
        }
        let mut lines = Vec::with_capacity(self.lines.len() + insertion.len());
        lines.extend_from_slice(&self.lines[..after as usize]);
        lines.extend_from_slice(insertion);
        lines.extend_from_slice(&self.lines[after as usize..]);
        Ok(Self {
            lines,
            trailing_newline: self.trailing_newline,
        })
    }
}

/// 把一段字节当作文本行（`""` ＝ 一个空行）。
pub fn text_lines(text: &[u8]) -> io::Result<Vec<String>> {
    let text = std::str::from_utf8(text)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
    let mut lines: Vec<String> = text.split('\n').map(str::to_string).collect();
    // 末尾 `\n` 是行终止符，不额外产生一个空行。
    if text.ends_with('\n') {
        lines.pop();
    }
    Ok(lines)
}

pub fn splice_lines(prior: &[u8], from: u64, to: u64, replacement: &[u8]) -> io::Result<Vec<u8>> {
    let doc = Doc::parse(prior)?;
    let lines = text_lines(replacement)?;
    Ok(doc.splice(from, to, &lines)?.render())
}

pub fn insert_lines(prior: &[u8], after: u64, insertion: &[u8]) -> io::Result<Vec<u8>> {
    let doc = Doc::parse(prior)?;
    let lines = text_lines(insertion)?;
    Ok(doc.insert(after, &lines)?.render())
}

/// 准入集合：`Engine` 用它判断「这种命令是否被登记过」。
///
/// 它**只是白名单**，不是插件系统：命令的种类、逆元、编解码都由 [`Command`]
/// 自己给出，注册者不需要实现任何东西。谁想加一种命令，必须先有 `Command` 变体。
#[derive(Debug, Clone, Default)]
pub struct KindSet {
    kinds: Vec<&'static str>,
}

impl KindSet {
    pub fn standard() -> Self {
        Self {
            kinds: vec![
                FS_REDIRECT,
                FS_SED_SUBST,
                FS_SED_INSERT,
                FS_REDIRECT_APPEND,
                FS_RM,
                FS_RM_UNDO,
                FS_CP,
                FS_MV,
                FS_MKDIR,
                FS_RMDIR,
                FS_SED_DELETE,
            ],
        }
    }

    #[cfg(test)]
    pub fn empty() -> Self {
        Self { kinds: Vec::new() }
    }

    pub fn kinds(&self) -> &[&'static str] {
        &self.kinds
    }

    pub fn admits(&self, command: &StoredEvent) -> io::Result<()> {
        if self.kinds.contains(&command.kind()) {
            return Ok(());
        }
        Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            "unregistered command kind",
        ))
    }
}

pub fn encode_pair(forward: &StoredEvent, inverse: &StoredEvent) -> String {
    format!(
        "{}\u{1f}{}",
        encode_command(forward),
        encode_command(inverse)
    )
}

pub fn decode_pair(value: &str) -> io::Result<(StoredEvent, StoredEvent)> {
    let parts: Vec<&str> = value.split('\u{1f}').collect();
    if parts.len() != 2 {
        return Err(invalid("invalid instruction pair"));
    }
    Ok((decode_command(parts[0])?, decode_command(parts[1])?))
}

fn encode_command(command: &StoredEvent) -> String {
    let fields: Vec<String> = match command {
        StoredEvent::Redirect { path, content } => {
            vec![FS_REDIRECT.into(), path.clone(), to_hex(content)]
        }
        StoredEvent::RedirectAppend { path, content } => {
            vec![FS_REDIRECT_APPEND.into(), path.clone(), to_hex(content)]
        }
        StoredEvent::SedSubst {
            path,
            from,
            to,
            content,
        } => vec![
            FS_SED_SUBST.into(),
            path.clone(),
            from.to_string(),
            to.to_string(),
            to_hex(content),
        ],
        StoredEvent::SedInsert {
            path,
            after,
            content,
        } => vec![
            FS_SED_INSERT.into(),
            path.clone(),
            after.to_string(),
            to_hex(content),
        ],
        StoredEvent::Rm { path } => vec![FS_RM.into(), path.clone()],
        StoredEvent::RmUndo { path } => vec![FS_RM_UNDO.into(), path.clone()],
        StoredEvent::Cp { src, dst } => {
            vec![FS_CP.into(), src.clone(), dst.clone()]
        }
        StoredEvent::Mv { src, dst } => {
            vec![FS_MV.into(), src.clone(), dst.clone()]
        }
        StoredEvent::Mkdir { path } => vec![FS_MKDIR.into(), path.clone()],
        StoredEvent::Rmdir { path } => vec![FS_RMDIR.into(), path.clone()],
        StoredEvent::SedDelete { path, from, to } => vec![
            FS_SED_DELETE.into(),
            path.clone(),
            from.to_string(),
            to.to_string(),
        ],
    };
    fields
        .iter()
        .map(|field| escape_field(field))
        .collect::<Vec<_>>()
        .join("\t")
}

fn decode_command(value: &str) -> io::Result<StoredEvent> {
    let raw: Vec<&str> = value.split('\t').collect();
    if raw.is_empty() {
        return Err(invalid("invalid instruction"));
    }
    let fields: Vec<String> = raw[1..]
        .iter()
        .map(|field| unescape_field(field))
        .collect::<io::Result<Vec<_>>>()?;
    match raw[0] {
        FS_REDIRECT if fields.len() == 2 => Ok(StoredEvent::Redirect {
            path: fields[0].clone(),
            content: from_hex(&fields[1])?,
        }),
        FS_REDIRECT_APPEND if fields.len() == 2 => Ok(StoredEvent::RedirectAppend {
            path: fields[0].clone(),
            content: from_hex(&fields[1])?,
        }),
        FS_SED_SUBST if fields.len() == 4 => Ok(StoredEvent::SedSubst {
            path: fields[0].clone(),
            from: fields[1].parse().map_err(|_| invalid("bad edit from"))?,
            to: fields[2].parse().map_err(|_| invalid("bad edit to"))?,
            content: from_hex(&fields[3])?,
        }),
        FS_SED_INSERT if fields.len() == 3 => Ok(StoredEvent::SedInsert {
            path: fields[0].clone(),
            after: fields[1].parse().map_err(|_| invalid("bad insert after"))?,
            content: from_hex(&fields[2])?,
        }),
        FS_RM if fields.len() == 1 => Ok(StoredEvent::Rm {
            path: fields[0].clone(),
        }),
        FS_RM_UNDO if fields.len() == 1 => Ok(StoredEvent::RmUndo {
            path: fields[0].clone(),
        }),
        FS_CP if fields.len() == 2 => Ok(StoredEvent::Cp {
            src: fields[0].clone(),
            dst: fields[1].clone(),
        }),
        FS_MV if fields.len() == 2 => Ok(StoredEvent::Mv {
            src: fields[0].clone(),
            dst: fields[1].clone(),
        }),
        FS_MKDIR if fields.len() == 1 => Ok(StoredEvent::Mkdir {
            path: fields[0].clone(),
        }),
        FS_RMDIR if fields.len() == 1 => Ok(StoredEvent::Rmdir {
            path: fields[0].clone(),
        }),
        FS_SED_DELETE if fields.len() == 3 => Ok(StoredEvent::SedDelete {
            path: fields[0].clone(),
            from: fields[1]
                .parse()
                .map_err(|_| invalid("bad sed_delete from"))?,
            to: fields[2]
                .parse()
                .map_err(|_| invalid("bad sed_delete to"))?,
        }),
        _ => Err(invalid("unknown instruction kind or arity")),
    }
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
        return Err(invalid("invalid hex content"));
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
        _ => Err(invalid("invalid hex digit")),
    }
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;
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
            "reassay-instruction-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&path).unwrap();
        path
    }

    #[test]
    fn canonical_kind_set_is_valid() {
        assert_eq!(KindSet::standard().kinds.len(), 11);
    }

    /// 每个 `Command` 变体的 kind 必须恰好登记一次；漏登记会被拒，重复则是死条目。
    #[test]
    fn every_command_kind_registered_exactly_once() {
        let kinds = KindSet::standard();
        let samples = vec![
            StoredEvent::redirect("a", b"x".to_vec()),
            StoredEvent::sed_subst("a", 1, 1, b"x".to_vec()),
            StoredEvent::sed_insert("a", 0, b"x".to_vec()),
            StoredEvent::append_redirect("a", b"x".to_vec()),
            StoredEvent::rm("a"),
            StoredEvent::rm_undo("a"),
            StoredEvent::cp("a", "b"),
            StoredEvent::mv("a", "b"),
            StoredEvent::mkdir("a"),
            StoredEvent::rmdir("a"),
            StoredEvent::sed_delete("a", 1, 1),
        ];
        assert_eq!(samples.len(), kinds.kinds.len());
        for command in &samples {
            assert_eq!(
                kinds
                    .kinds
                    .iter()
                    .filter(|kind| **kind == command.kind())
                    .count(),
                1,
                "kind {} must be registered once",
                command.kind()
            );
        }
    }

    #[test]
    fn inverse_of_create_is_delete() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let command = StoredEvent::redirect("a/b.txt", b"new".to_vec());
        assert_eq!(
            command.inverse(&workspace).unwrap(),
            StoredEvent::rm("a/b.txt")
        );
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn inverse_of_overwrite_restores_prior_bytes() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("a.bin", &[0, 255, 7]).unwrap();
        let command = StoredEvent::redirect("a.bin", b"new".to_vec());
        assert_eq!(
            command.inverse(&workspace).unwrap(),
            StoredEvent::redirect("a.bin", vec![0, 255, 7])
        );
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn inverse_of_sed_subst_restore_prior_text() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write("file.txt", "a\nb\nc\n").unwrap();
        let command = StoredEvent::sed_subst("file.txt", 2, 2, b"BB\n");
        let inverse = command.inverse(&workspace).unwrap();
        // 行级逆元：只回填被替换的那一行，不存整份文件。
        assert_eq!(inverse, StoredEvent::sed_subst("file.txt", 2, 2, b"b"));
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn edit_splice_replaces_line_range() {
        let prior = b"a\nb\nc\nd\n";
        let next = splice_lines(prior, 2, 3, b"X\nY\n").unwrap();
        assert_eq!(next, b"a\nX\nY\nd\n");
        let inserted = insert_lines(prior, 0, b"HEAD\n").unwrap();
        assert_eq!(inserted, b"HEAD\na\nb\nc\nd\n");
    }

    #[test]
    fn pair_encoding_round_trip_all_variants() {
        let samples: Vec<(StoredEvent, StoredEvent)> = vec![
            (
                StoredEvent::redirect("dir/a\tb.bin", vec![0, 10, 255]),
                StoredEvent::rm("dir/a\tb.bin"),
            ),
            (
                StoredEvent::append_redirect("x.txt", b"tail"),
                StoredEvent::redirect("x.txt", b"base"),
            ),
            (
                StoredEvent::sed_subst("e.txt", 1, 2, b"r"),
                StoredEvent::redirect("e.txt", b"old"),
            ),
            (
                StoredEvent::sed_insert("i.txt", 3, b"ins"),
                StoredEvent::redirect("i.txt", b"old"),
            ),
            (StoredEvent::rm("d.txt"), StoredEvent::rm_undo("d.txt")),
            (StoredEvent::rm_undo("r.txt"), StoredEvent::rm("r.txt")),
            (
                StoredEvent::cp("s.txt", "t.txt"),
                StoredEvent::redirect("t.txt", b"p"),
            ),
            (
                StoredEvent::mv("s.txt", "t.txt"),
                StoredEvent::mv("t.txt", "s.txt"),
            ),
        ];
        for (forward, inverse) in samples {
            let encoded = encode_pair(&forward, &inverse);
            assert_eq!(decode_pair(&encoded).unwrap(), (forward, inverse));
        }
    }

    #[test]
    fn empty_registry_denies_every_command() {
        let kinds = KindSet::empty();
        assert!(kinds
            .admits(&StoredEvent::redirect("a.txt", b"x".to_vec()))
            .is_err());
        assert!(KindSet::standard()
            .admits(&StoredEvent::redirect("a.txt", b"x".to_vec()))
            .is_ok());
        assert!(KindSet::standard()
            .admits(&StoredEvent::sed_subst("a.txt", 1, 1, b"x"))
            .is_ok());
    }
}
