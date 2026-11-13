use crate::fs_workspace::FsWorkspace;
use crate::record::{escape_field, unescape_field};
use std::io;

pub const FS_REDIRECT: &str = "fs.write";
pub const FS_SED_SUBST: &str = "fs.edit";
pub const FS_SED_INSERT: &str = "fs.insert";
pub const FS_REDIRECT_APPEND: &str = "fs.append";
pub const FS_RM: &str = "fs.delete_path";
pub const FS_RM_UNDO: &str = "fs.restore_path";
pub const FS_CP: &str = "fs.copy_path";
pub const FS_MV: &str = "fs.move_path";
pub const FS_MKDIR: &str = "fs.make_dir";
pub const FS_RMDIR: &str = "fs.remove_dir";
pub const FS_SED_DELETE: &str = "fs.delete_lines";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Command {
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
    /// `mkdir`：命名空间变更（S 族）；逆元＝Rmdir。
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
impl Command {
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
                    "restore_path requires the engine object store",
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

fn prior_or_delete(workspace: &FsWorkspace, path: &str) -> io::Result<Command> {
    if workspace.exists_file(path)? {
        let prior = workspace.read_bytes(path)?;
        Ok(Command::Redirect {
            path: path.to_string(),
            content: prior,
        })
    } else {
        Ok(Command::Rm {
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
    Ok(Command::SedSubst {
        path: path.to_string(),
        from,
        to: from + new_count - 1,
        content: old,
    })
}

fn prior_as_write(workspace: &FsWorkspace, path: &str) -> io::Result<Command> {
    let prior = workspace.read_bytes(path)?;
    Ok(Command::Redirect {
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
        Command::Redirect { path, content } => {
            vec![FS_REDIRECT.into(), path.clone(), to_hex(content)]
        }
        Command::RedirectAppend { path, content } => {
            vec![FS_REDIRECT_APPEND.into(), path.clone(), to_hex(content)]
        }
        Command::SedSubst {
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
        Command::SedInsert {
            path,
            after,
            content,
        } => vec![
            FS_SED_INSERT.into(),
            path.clone(),
            after.to_string(),
            to_hex(content),
        ],
        Command::Rm { path } => vec![FS_RM.into(), path.clone()],
        Command::RmUndo { path } => vec![FS_RM_UNDO.into(), path.clone()],
        Command::Cp { src, dst } => {
            vec![FS_CP.into(), src.clone(), dst.clone()]
        }
        Command::Mv { src, dst } => {
            vec![FS_MV.into(), src.clone(), dst.clone()]
        }
        Command::Mkdir { path } => vec![FS_MKDIR.into(), path.clone()],
        Command::Rmdir { path } => vec![FS_RMDIR.into(), path.clone()],
        Command::SedDelete { path, from, to } => vec![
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
        FS_REDIRECT if fields.len() == 2 => Ok(Command::Redirect {
            path: fields[0].clone(),
            content: from_hex(&fields[1])?,
        }),
        FS_REDIRECT_APPEND if fields.len() == 2 => Ok(Command::RedirectAppend {
            path: fields[0].clone(),
            content: from_hex(&fields[1])?,
        }),
        FS_SED_SUBST if fields.len() == 4 => Ok(Command::SedSubst {
            path: fields[0].clone(),
            from: fields[1].parse().map_err(|_| invalid("bad edit from"))?,
            to: fields[2].parse().map_err(|_| invalid("bad edit to"))?,
            content: from_hex(&fields[3])?,
        }),
        FS_SED_INSERT if fields.len() == 3 => Ok(Command::SedInsert {
            path: fields[0].clone(),
            after: fields[1].parse().map_err(|_| invalid("bad insert after"))?,
            content: from_hex(&fields[2])?,
        }),
        FS_RM if fields.len() == 1 => Ok(Command::Rm {
            path: fields[0].clone(),
        }),
        FS_RM_UNDO if fields.len() == 1 => Ok(Command::RmUndo {
            path: fields[0].clone(),
        }),
        FS_CP if fields.len() == 2 => Ok(Command::Cp {
            src: fields[0].clone(),
            dst: fields[1].clone(),
        }),
        FS_MV if fields.len() == 2 => Ok(Command::Mv {
            src: fields[0].clone(),
            dst: fields[1].clone(),
        }),
        FS_MKDIR if fields.len() == 1 => Ok(Command::Mkdir {
            path: fields[0].clone(),
        }),
        FS_RMDIR if fields.len() == 1 => Ok(Command::Rmdir {
            path: fields[0].clone(),
        }),
        FS_SED_DELETE if fields.len() == 3 => Ok(Command::SedDelete {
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
            Command::redirect("a", b"x".to_vec()),
            Command::sed_subst("a", 1, 1, b"x".to_vec()),
            Command::sed_insert("a", 0, b"x".to_vec()),
            Command::append_redirect("a", b"x".to_vec()),
            Command::rm("a"),
            Command::rm_undo("a"),
            Command::cp("a", "b"),
            Command::mv("a", "b"),
            Command::mkdir("a"),
            Command::rmdir("a"),
            Command::sed_delete("a", 1, 1),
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
        let command = Command::redirect("a/b.txt", b"new".to_vec());
        assert_eq!(command.inverse(&workspace).unwrap(), Command::rm("a/b.txt"));
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn inverse_of_overwrite_restores_prior_bytes() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("a.bin", &[0, 255, 7]).unwrap();
        let command = Command::redirect("a.bin", b"new".to_vec());
        assert_eq!(
            command.inverse(&workspace).unwrap(),
            Command::redirect("a.bin", vec![0, 255, 7])
        );
        fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn inverse_of_sed_subst_restore_prior_text() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write("file.txt", "a\nb\nc\n").unwrap();
        let command = Command::sed_subst("file.txt", 2, 2, b"BB\n");
        let inverse = command.inverse(&workspace).unwrap();
        // 行级逆元：只回填被替换的那一行，不存整份文件。
        assert_eq!(inverse, Command::sed_subst("file.txt", 2, 2, b"b"));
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
                Command::redirect("dir/a\tb.bin", vec![0, 10, 255]),
                Command::rm("dir/a\tb.bin"),
            ),
            (
                Command::append_redirect("x.txt", b"tail"),
                Command::redirect("x.txt", b"base"),
            ),
            (
                Command::sed_subst("e.txt", 1, 2, b"r"),
                Command::redirect("e.txt", b"old"),
            ),
            (
                Command::sed_insert("i.txt", 3, b"ins"),
                Command::redirect("i.txt", b"old"),
            ),
            (Command::rm("d.txt"), Command::rm_undo("d.txt")),
            (Command::rm_undo("r.txt"), Command::rm("r.txt")),
            (
                Command::cp("s.txt", "t.txt"),
                Command::redirect("t.txt", b"p"),
            ),
            (Command::mv("s.txt", "t.txt"), Command::mv("t.txt", "s.txt")),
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
            .admit(&Command::redirect("a.txt", b"x".to_vec()))
            .is_err());
        assert!(Registry::standard()
            .admit(&Command::redirect("a.txt", b"x".to_vec()))
            .is_ok());
        assert!(Registry::standard()
            .admit(&Command::sed_subst("a.txt", 1, 1, b"x"))
            .is_ok());
    }
}
