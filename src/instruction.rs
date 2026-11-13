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
            | Self::RemoveDir { path } => path,
            Self::CopyPath { src, .. } | Self::MovePath { src, .. } => src,
        }
    }

    pub fn inverse(&self, workspace: &FsWorkspace) -> io::Result<Self> {
        match self {
            Self::Write { path, .. } => prior_or_delete(workspace, path),
            Self::Edit { path, .. } => prior_as_write(workspace, path),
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

/// 行级逆元：只把被替换的那几行换回去，**不存整份文件**。
/// 行号一律 **1 起算**（与 `sed` 的 `2d` / `1,3p` 一致；`sed` 的 `0` 是特殊地址，
/// 表示"第 0 行之前"，本实现不支持）。
fn edit_inverse(workspace: &FsWorkspace, path: &str, from: u64, to: u64) -> io::Result<Command> {
    let prior = workspace.read_bytes(path)?;
    let text = std::str::from_utf8(&prior)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
    let lines: Vec<&str> = text.split('\n').collect();
    if from == 0 || to < from || to as usize > lines.len() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "edit range out of bounds (lines are 1-based)",
        ));
    }
    let mut inverse = String::new();
    for index in from..=to {
        inverse.push_str(lines[index as usize - 1]);
        inverse.push('\n');
    }
    Ok(Command::Edit {
        path: path.to_string(),
        from,
        to,
        content: inverse.into_bytes(),
    })
}

fn prior_as_write(workspace: &FsWorkspace, path: &str) -> io::Result<Command> {
    let prior = workspace.read_bytes(path)?;
    Ok(Command::Write {
        path: path.to_string(),
        content: prior,
    })
}

pub fn splice_lines(prior: &[u8], from: u64, to: u64, replacement: &[u8]) -> io::Result<Vec<u8>> {
    let text = std::str::from_utf8(prior)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
    let lines: Vec<&str> = text.split('\n').collect();
    if from < 1 || from > to || to as usize > lines.len() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "edit range out of bounds",
        ));
    }
    let replacement_text = std::str::from_utf8(replacement)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
    let mut out = String::new();
    for (i, line) in lines.iter().enumerate() {
        let index = i as u64 + 1;
        if index == from {
            out.push_str(replacement_text);
            if !replacement_text.ends_with('\n') {
                out.push('\n');
            }
        }
        if index < from || index > to {
            out.push_str(line);
            if index < lines.len() as u64 {
                out.push('\n');
            }
        }
    }
    Ok(out.into_bytes())
}

pub fn insert_lines(prior: &[u8], after: u64, insertion: &[u8]) -> io::Result<Vec<u8>> {
    let text = std::str::from_utf8(prior)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "insert needs utf-8 content"))?;
    let lines: Vec<&str> = text.split('\n').collect();
    if after > lines.len() as u64 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "insert anchor out of bounds",
        ));
    }
    let insertion_text = std::str::from_utf8(insertion)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "insert needs utf-8 content"))?;
    let mut out = String::new();
    for (i, line) in lines.iter().enumerate() {
        let index = i as u64;
        if index == after {
            out.push_str(insertion_text);
            if !insertion_text.ends_with('\n') {
                out.push('\n');
            }
        }
        out.push_str(line);
        if i + 1 < lines.len() {
            out.push('\n');
        }
    }
    if after == lines.len() as u64 {
        out.push_str(insertion_text);
        if !insertion_text.ends_with('\n') {
            out.push('\n');
        }
    }
    Ok(out.into_bytes())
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
        prefix: "read",
        tool: "Read",
        permission: Permission::Read,
        capability: "read",
        mutates: false,
    },
    Registration {
        prefix: "write",
        tool: "Write",
        permission: Permission::Write,
        capability: "write",
        mutates: true,
    },
    Registration {
        prefix: "edit",
        tool: "Edit",
        permission: Permission::Write,
        capability: "edit",
        mutates: true,
    },
    Registration {
        prefix: "insert",
        tool: "Insert",
        permission: Permission::Write,
        capability: "insert",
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
        prefix: "delete_path",
        tool: "DeletePath",
        permission: Permission::Write,
        capability: "delete_path",
        mutates: true,
    },
    Registration {
        prefix: "restore_path",
        tool: "RestorePath",
        permission: Permission::Write,
        capability: "restore_path",
        mutates: true,
    },
    Registration {
        prefix: "copy_path",
        tool: "CopyPath",
        permission: Permission::Write,
        capability: "copy_path",
        mutates: true,
    },
    Registration {
        prefix: "move_path",
        tool: "MovePath",
        permission: Permission::Write,
        capability: "move_path",
        mutates: true,
    },
    Registration {
        prefix: "list_dir",
        tool: "ListDir",
        permission: Permission::Read,
        capability: "list_dir",
        mutates: false,
    },
    Registration {
        prefix: "stat_path",
        tool: "StatPath",
        permission: Permission::Read,
        capability: "stat_path",
        mutates: false,
    },
    Registration {
        prefix: "stat_blob",
        tool: "StatBlob",
        permission: Permission::Read,
        capability: "stat_blob",
        mutates: false,
    },
    Registration {
        prefix: "make_dir",
        tool: "MakeDir",
        permission: Permission::Write,
        capability: "make_dir",
        mutates: true,
    },
    Registration {
        prefix: "remove_dir",
        tool: "RemoveDir",
        permission: Permission::Write,
        capability: "remove_dir",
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
        assert_eq!(REGISTERED.len(), 14);
        assert_eq!(Registry::standard().kinds.len(), 10);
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
        assert_eq!(inverse, Command::write("file.txt", b"a\nb\nc\n"));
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
