use crate::fs_workspace::FsWorkspace;
use crate::record::{escape_field, unescape_field};
use std::io;

pub const FS_WRITE: &str = "fs.write";
pub const FS_EDIT: &str = "fs.edit";
pub const FS_INSERT: &str = "fs.insert";
pub const FS_APPEND: &str = "fs.append";
pub const FS_DELETE_PATH: &str = "fs.delete_path";
pub const FS_RESTORE_PATH: &str = "fs.restore_path";
pub const FS_COPY_PATH: &str = "fs.copy_path";
pub const FS_MOVE_PATH: &str = "fs.move_path";
pub const FS_MAKE_DIR: &str = "fs.make_dir";
pub const FS_REMOVE_DIR: &str = "fs.remove_dir";
pub const FS_DELETE_LINES: &str = "fs.delete_lines";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Command {
    Write {
        path: String,
        content: Vec<u8>,
    },
    Edit {
        path: String,
        from: u64,
        to: u64,
        content: Vec<u8>,
    },
    Insert {
        path: String,
        after: u64,
        content: Vec<u8>,
    },
    Append {
        path: String,
        content: Vec<u8>,
    },
    DeletePath {
        path: String,
    },
    RestorePath {
        path: String,
    },
    CopyPath {
        src: String,
        dst: String,
    },
    MovePath {
        src: String,
        dst: String,
    },
    /// `mkdir`：命名空间变更（S 族）；逆元＝RemoveDir。
    MakeDir {
        path: String,
    },
    /// `rmdir`：只删空目录；逆元＝MakeDir。
    RemoveDir {
        path: String,
    },
    /// `sed Nd`：删一段行；逆元＝把那段行写回（行级）。
    DeleteLines {
        path: String,
        from: u64,
        to: u64,
    },
}

#[allow(dead_code)]
impl Command {
    pub fn write(path: impl Into<String>, content: impl Into<Vec<u8>>) -> Self {
        Self::Write {
            path: path.into(),
            content: content.into(),
        }
    }

    pub fn delete(path: impl Into<String>) -> Self {
        Self::DeletePath { path: path.into() }
    }

    pub fn edit(path: impl Into<String>, from: u64, to: u64, content: impl Into<Vec<u8>>) -> Self {
        Self::Edit {
            path: path.into(),
            from,
            to,
            content: content.into(),
        }
    }

    pub fn append(path: impl Into<String>, content: impl Into<Vec<u8>>) -> Self {
        Self::Append {
            path: path.into(),
            content: content.into(),
        }
    }

    pub fn insert(path: impl Into<String>, after: u64, content: impl Into<Vec<u8>>) -> Self {
        Self::Insert {
            path: path.into(),
            after,
            content: content.into(),
        }
    }

    pub fn restore_path(path: impl Into<String>) -> Self {
        Self::RestorePath { path: path.into() }
    }

    pub fn copy_path(src: impl Into<String>, dst: impl Into<String>) -> Self {
        Self::CopyPath {
            src: src.into(),
            dst: dst.into(),
        }
    }

    pub fn move_path(src: impl Into<String>, dst: impl Into<String>) -> Self {
        Self::MovePath {
            src: src.into(),
            dst: dst.into(),
        }
    }

    pub fn make_dir(path: impl Into<String>) -> Self {
        Self::MakeDir { path: path.into() }
    }

    pub fn remove_dir(path: impl Into<String>) -> Self {
        Self::RemoveDir { path: path.into() }
    }

    pub fn delete_lines(path: impl Into<String>, from: u64, to: u64) -> Self {
        Self::DeleteLines {
            path: path.into(),
            from,
            to,
        }
    }

    pub fn kind(&self) -> &'static str {
        match self {
            Self::Write { .. } => FS_WRITE,
            Self::Edit { .. } => FS_EDIT,
            Self::Insert { .. } => FS_INSERT,
            Self::Append { .. } => FS_APPEND,
            Self::DeletePath { .. } => FS_DELETE_PATH,
            Self::RestorePath { .. } => FS_RESTORE_PATH,
            Self::CopyPath { .. } => FS_COPY_PATH,
            Self::MovePath { .. } => FS_MOVE_PATH,
            Self::MakeDir { .. } => FS_MAKE_DIR,
            Self::RemoveDir { .. } => FS_REMOVE_DIR,
            Self::DeleteLines { .. } => FS_DELETE_LINES,
        }
    }

    pub fn path(&self) -> &str {
        match self {
            Self::Write { path, .. }
            | Self::Edit { path, .. }
            | Self::Insert { path, .. }
            | Self::Append { path, .. }
            | Self::DeletePath { path }
            | Self::RestorePath { path }
            | Self::MakeDir { path }
            | Self::RemoveDir { path }
            | Self::DeleteLines { path, .. } => path,
            Self::CopyPath { src, .. } | Self::MovePath { src, .. } => src,
        }
    }

    /// 该指令会触达的全部路径（含 `cp`/`mv` 的目标）。
    pub fn targets(&self) -> Vec<&str> {
        match self {
            Self::CopyPath { src, dst } | Self::MovePath { src, dst } => vec![src, dst],
            other => vec![other.path()],
        }
    }

    pub fn inverse(&self, workspace: &FsWorkspace) -> io::Result<Self> {
        match self {
            Self::Write { path, .. } => prior_or_delete(workspace, path),
            Self::Edit {
                path,
                from,
                to,
                content,
            } => edit_inverse(workspace, path, *from, *to, content),
            Self::Insert { path, .. } => prior_as_write(workspace, path),
            Self::Append { path, .. } => prior_as_write(workspace, path),
            Self::DeletePath { path } => {
                workspace.read_bytes(path)?;
                Ok(Self::RestorePath { path: path.clone() })
            }
            Self::RestorePath { path } => Ok(Self::DeletePath { path: path.clone() }),
            Self::CopyPath { dst, .. } => prior_or_delete(workspace, dst),
            Self::MovePath { src, dst } => Ok(Self::MovePath {
                src: dst.clone(),
                dst: src.clone(),
            }),
            Self::MakeDir { path } => Ok(Self::RemoveDir { path: path.clone() }),
            Self::RemoveDir { path } => Ok(Self::MakeDir { path: path.clone() }),
            Self::DeleteLines { path, from, to } => Ok(Self::Insert {
                path: path.clone(),
                after: from.saturating_sub(1),
                content: Doc::parse(&workspace.read_bytes(path)?)?.range(*from, *to)?,
            }),
        }
    }

    pub fn apply(&self, workspace: &FsWorkspace) -> io::Result<()> {
        match self {
            Self::Write { path, content } => workspace.write_bytes(path, content),
            Self::Append { path, content } => {
                let prior = workspace.read_bytes(path)?;
                let mut next = prior;
                next.extend_from_slice(content);
                workspace.write_bytes(path, &next)
            }
            Self::Edit {
                path,
                from,
                to,
                content,
            } => {
                let prior = workspace.read_bytes(path)?;
                let next = splice_lines(&prior, *from, *to, content)?;
                workspace.write_bytes(path, &next)
            }
            Self::Insert {
                path,
                after,
                content,
            } => {
                let prior = workspace.read_bytes(path)?;
                let next = insert_lines(&prior, *after, content)?;
                workspace.write_bytes(path, &next)
            }
            Self::DeletePath { path } => workspace.remove(path),
            Self::RestorePath { path } => {
                if workspace.exists_file(path)? {
                    return Err(io::Error::new(
                        io::ErrorKind::AlreadyExists,
                        "restore target already present",
                    ));
                }
                Err(io::Error::new(
                    io::ErrorKind::Unsupported,
                    "restore_path requires the engine object store",
                ))
            }
            Self::CopyPath { src, dst } => {
                let bytes = workspace.read_bytes(src)?;
                workspace.write_bytes(dst, &bytes)
            }
            Self::MovePath { src, dst } => workspace.rename_path(src, dst),
            Self::MakeDir { path } => workspace.create_dir(path),
            Self::RemoveDir { path } => workspace.remove_empty_dir(path),
            Self::DeleteLines { path, from, to } => {
                let doc = Doc::parse(&workspace.read_bytes(path)?)?;
                workspace.write_bytes(path, &doc.splice(*from, *to, &[])?.render())
            }
        }
    }
}

fn prior_or_delete(workspace: &FsWorkspace, path: &str) -> io::Result<Command> {
    if workspace.exists_file(path)? {
        let prior = workspace.read_bytes(path)?;
        Ok(Command::Write {
            path: path.to_string(),
            content: prior,
        })
    } else {
        Ok(Command::DeletePath {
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
) -> io::Result<Command> {
    let prior = workspace.read_bytes(path)?;
    let doc = Doc::parse(&prior)?;
    let old = doc.range(from, to)?;
    let new_count = text_lines(content)?.len() as u64;
    Ok(Command::Edit {
        path: path.to_string(),
        from,
        to: from + new_count - 1,
        content: old,
    })
}

fn prior_as_write(workspace: &FsWorkspace, path: &str) -> io::Result<Command> {
    let prior = workspace.read_bytes(path)?;
    Ok(Command::Write {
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

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Permission {
    Read,
    Write,
}

impl Permission {
    pub fn as_str(&self) -> &'static str {
        match self {
            Permission::Read => "read",
            Permission::Write => "write",
        }
    }
}

pub struct Registration {
    pub prefix: &'static str,
    pub tool: &'static str,
    pub permission: Permission,
    pub capability: &'static str,
    pub mutates: bool,
}

pub const REGISTERED: &[Registration] = &[
    Registration {
        prefix: "cat",
        tool: "Read",
        permission: Permission::Read,
        capability: "cat",
        mutates: false,
    },
    Registration {
        prefix: "redirect",
        tool: "Write",
        permission: Permission::Write,
        capability: "redirect",
        mutates: true,
    },
    Registration {
        prefix: "append",
        tool: "Append",
        permission: Permission::Write,
        capability: "append",
        mutates: true,
    },
    Registration {
        prefix: "rm",
        tool: "DeletePath",
        permission: Permission::Write,
        capability: "rm",
        mutates: true,
    },
    Registration {
        prefix: "rm_restore",
        tool: "RestorePath",
        permission: Permission::Write,
        capability: "rm_restore",
        mutates: true,
    },
    Registration {
        prefix: "cp",
        tool: "CopyPath",
        permission: Permission::Write,
        capability: "cp",
        mutates: true,
    },
    Registration {
        prefix: "mv",
        tool: "MovePath",
        permission: Permission::Write,
        capability: "mv",
        mutates: true,
    },
    Registration {
        prefix: "ls",
        tool: "ListDir",
        permission: Permission::Read,
        capability: "ls",
        mutates: false,
    },
    Registration {
        prefix: "stat",
        tool: "StatPath",
        permission: Permission::Read,
        capability: "stat",
        mutates: false,
    },
    Registration {
        prefix: "mkdir",
        tool: "MakeDir",
        permission: Permission::Write,
        capability: "mkdir",
        mutates: true,
    },
    Registration {
        prefix: "sed",
        tool: "SedDelete",
        permission: Permission::Write,
        capability: "sed",
        mutates: true,
    },
    Registration {
        prefix: "rmdir",
        tool: "RemoveDir",
        permission: Permission::Write,
        capability: "rmdir",
        mutates: true,
    },
];

pub fn validate_registry() -> Result<(), &'static str> {
    let mut seen = std::collections::HashSet::new();
    for entry in REGISTERED {
        if !seen.insert(entry.prefix) {
            return Err("duplicate registered prefix");
        }
        let lower = entry.tool.to_ascii_lowercase();
        if entry.capability != entry.prefix && entry.capability != lower.as_str() {
            return Err("capability unrelated to prefix");
        }
    }
    Ok(())
}

pub struct Registry {
    kinds: Vec<&'static str>,
}

impl Registry {
    pub fn standard() -> Self {
        let _ = validate_registry().expect("canonical registry must be valid");
        Self {
            kinds: vec![
                FS_WRITE,
                FS_EDIT,
                FS_INSERT,
                FS_APPEND,
                FS_DELETE_PATH,
                FS_RESTORE_PATH,
                FS_COPY_PATH,
                FS_MOVE_PATH,
                FS_MAKE_DIR,
                FS_REMOVE_DIR,
                FS_DELETE_LINES,
            ],
        }
    }

    #[cfg(test)]
    pub fn empty() -> Self {
        Self { kinds: Vec::new() }
    }

    pub fn admit(&self, command: &Command) -> io::Result<()> {
        if self.kinds.contains(&command.kind()) {
            return Ok(());
        }
        Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            "unregistered instruction",
        ))
    }
}

pub fn encode_pair(forward: &Command, inverse: &Command) -> String {
    format!(
        "{}\u{1f}{}",
        encode_command(forward),
        encode_command(inverse)
    )
}

pub fn decode_pair(value: &str) -> io::Result<(Command, Command)> {
    let parts: Vec<&str> = value.split('\u{1f}').collect();
    if parts.len() != 2 {
        return Err(invalid("invalid instruction pair"));
    }
    Ok((decode_command(parts[0])?, decode_command(parts[1])?))
}

fn encode_command(command: &Command) -> String {
    let fields: Vec<String> = match command {
        Command::Write { path, content } => vec![FS_WRITE.into(), path.clone(), to_hex(content)],
        Command::Append { path, content } => {
            vec![FS_APPEND.into(), path.clone(), to_hex(content)]
        }
        Command::Edit {
            path,
            from,
            to,
            content,
        } => vec![
            FS_EDIT.into(),
            path.clone(),
            from.to_string(),
            to.to_string(),
            to_hex(content),
        ],
        Command::Insert {
            path,
            after,
            content,
        } => vec![
            FS_INSERT.into(),
            path.clone(),
            after.to_string(),
            to_hex(content),
        ],
        Command::DeletePath { path } => vec![FS_DELETE_PATH.into(), path.clone()],
        Command::RestorePath { path } => vec![FS_RESTORE_PATH.into(), path.clone()],
        Command::CopyPath { src, dst } => {
            vec![FS_COPY_PATH.into(), src.clone(), dst.clone()]
        }
        Command::MovePath { src, dst } => {
            vec![FS_MOVE_PATH.into(), src.clone(), dst.clone()]
        }
        Command::MakeDir { path } => vec![FS_MAKE_DIR.into(), path.clone()],
        Command::RemoveDir { path } => vec![FS_REMOVE_DIR.into(), path.clone()],
        Command::DeleteLines { path, from, to } => vec![
            FS_DELETE_LINES.into(),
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

fn decode_command(value: &str) -> io::Result<Command> {
    let raw: Vec<&str> = value.split('\t').collect();
    if raw.is_empty() {
        return Err(invalid("invalid instruction"));
    }
    let fields: Vec<String> = raw[1..]
        .iter()
        .map(|field| unescape_field(field))
        .collect::<io::Result<Vec<_>>>()?;
    match raw[0] {
        FS_WRITE if fields.len() == 2 => Ok(Command::Write {
            path: fields[0].clone(),
            content: from_hex(&fields[1])?,
        }),
        FS_APPEND if fields.len() == 2 => Ok(Command::Append {
            path: fields[0].clone(),
            content: from_hex(&fields[1])?,
        }),
        FS_EDIT if fields.len() == 4 => Ok(Command::Edit {
            path: fields[0].clone(),
            from: fields[1].parse().map_err(|_| invalid("bad edit from"))?,
            to: fields[2].parse().map_err(|_| invalid("bad edit to"))?,
            content: from_hex(&fields[3])?,
        }),
        FS_INSERT if fields.len() == 3 => Ok(Command::Insert {
            path: fields[0].clone(),
            after: fields[1].parse().map_err(|_| invalid("bad insert after"))?,
            content: from_hex(&fields[2])?,
        }),
        FS_DELETE_PATH if fields.len() == 1 => Ok(Command::DeletePath {
            path: fields[0].clone(),
        }),
        FS_RESTORE_PATH if fields.len() == 1 => Ok(Command::RestorePath {
            path: fields[0].clone(),
        }),
        FS_COPY_PATH if fields.len() == 2 => Ok(Command::CopyPath {
            src: fields[0].clone(),
            dst: fields[1].clone(),
        }),
        FS_MOVE_PATH if fields.len() == 2 => Ok(Command::MovePath {
            src: fields[0].clone(),
            dst: fields[1].clone(),
        }),
        FS_MAKE_DIR if fields.len() == 1 => Ok(Command::MakeDir {
            path: fields[0].clone(),
        }),
        FS_REMOVE_DIR if fields.len() == 1 => Ok(Command::RemoveDir {
            path: fields[0].clone(),
        }),
        FS_DELETE_LINES if fields.len() == 3 => Ok(Command::DeleteLines {
            path: fields[0].clone(),
            from: fields[1]
                .parse()
                .map_err(|_| invalid("bad delete_lines from"))?,
            to: fields[2]
                .parse()
                .map_err(|_| invalid("bad delete_lines to"))?,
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
    fn canonical_registry_is_valid() {
        assert!(validate_registry().is_ok());
        assert_eq!(REGISTERED.len(), 12);
        assert_eq!(Registry::standard().kinds.len(), 11);
    }

    /// 每个 `Command` 变体的 kind 必须恰好登记一次；漏登记会被拒，重复则是死条目。
    #[test]
    fn every_command_kind_registered_exactly_once() {
        let registry = Registry::standard();
        let samples = vec![
            Command::write("a", b"x".to_vec()),
            Command::edit("a", 1, 1, b"x".to_vec()),
            Command::insert("a", 0, b"x".to_vec()),
            Command::append("a", b"x".to_vec()),
            Command::delete("a"),
            Command::restore_path("a"),
            Command::copy_path("a", "b"),
            Command::move_path("a", "b"),
            Command::make_dir("a"),
            Command::remove_dir("a"),
            Command::delete_lines("a", 1, 1),
        ];
        assert_eq!(samples.len(), registry.kinds.len());
        for command in &samples {
            assert_eq!(
                registry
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
        let command = Command::write("a/b.txt", b"new".to_vec());
        assert_eq!(
            command.inverse(&workspace).unwrap(),
            Command::delete("a/b.txt")
        );
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn inverse_of_overwrite_restores_prior_bytes() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("a.bin", &[0, 255, 7]).unwrap();
        let command = Command::write("a.bin", b"new".to_vec());
        assert_eq!(
            command.inverse(&workspace).unwrap(),
            Command::write("a.bin", vec![0, 255, 7])
        );
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn inverse_of_edit_restore_prior_text() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write("file.txt", "a\nb\nc\n").unwrap();
        let command = Command::edit("file.txt", 2, 2, b"BB\n");
        let inverse = command.inverse(&workspace).unwrap();
        // 行级逆元：只回填被替换的那一行，不存整份文件。
        assert_eq!(inverse, Command::edit("file.txt", 2, 2, b"b"));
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
        let samples: Vec<(Command, Command)> = vec![
            (
                Command::write("dir/a\tb.bin", vec![0, 10, 255]),
                Command::delete("dir/a\tb.bin"),
            ),
            (
                Command::append("x.txt", b"tail"),
                Command::write("x.txt", b"base"),
            ),
            (
                Command::edit("e.txt", 1, 2, b"r"),
                Command::write("e.txt", b"old"),
            ),
            (
                Command::insert("i.txt", 3, b"ins"),
                Command::write("i.txt", b"old"),
            ),
            (Command::delete("d.txt"), Command::restore_path("d.txt")),
            (Command::restore_path("r.txt"), Command::delete("r.txt")),
            (
                Command::copy_path("s.txt", "t.txt"),
                Command::write("t.txt", b"p"),
            ),
            (
                Command::move_path("s.txt", "t.txt"),
                Command::move_path("t.txt", "s.txt"),
            ),
        ];
        for (forward, inverse) in samples {
            let encoded = encode_pair(&forward, &inverse);
            assert_eq!(decode_pair(&encoded).unwrap(), (forward, inverse));
        }
    }

    #[test]
    fn empty_registry_denies_every_command() {
        let registry = Registry::empty();
        assert!(registry
            .admit(&Command::write("a.txt", b"x".to_vec()))
            .is_err());
        assert!(Registry::standard()
            .admit(&Command::write("a.txt", b"x".to_vec()))
            .is_ok());
        assert!(Registry::standard()
            .admit(&Command::edit("a.txt", 1, 1, b"x"))
            .is_ok());
    }
}
