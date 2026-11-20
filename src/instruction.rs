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
pub const FS_SED_RESTORE: &str = "fs.sed_restore";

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
    /// **内容锚定**的行块还原——行级编辑的逆元（[R31]）。
    ///
    /// `post` 是「现在应当长成什么样」的锚，`pre` 是「要还原成什么样」；
    /// `post` 为空表示纯插入，此时 `anchor` 给出「插在这一行之后」（空＝文件最前）。
    /// `hint` 只是生成时那块所在的行号（1 起算），**只用于在多个相同块之间挑**
    /// 一个，永远不单独当作地址——所以它落不到别人的行上。
    Restore {
        path: String,
        pre: Vec<u8>,
        post: Vec<u8>,
        anchor: Vec<u8>,
        hint: u64,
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
            Self::Restore { .. } => FS_SED_RESTORE,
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
            | Self::SedDelete { path, .. }
            | Self::Restore { path, .. } => path,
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
            } => restore_after_edit(workspace, path, *from, *to, content),
            Self::SedInsert {
                path,
                after,
                content,
            } => restore_after_insert(workspace, path, *after, content),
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
            Self::SedDelete { path, from, to } => restore_after_delete(workspace, path, *from, *to),
            Self::Restore {
                path,
                pre,
                post,
                anchor,
                hint,
            } => restore_of_restore(workspace, path, pre, post, anchor, *hint),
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
            Self::Restore {
                path,
                pre,
                post,
                anchor,
                hint,
            } => {
                let prior = workspace.read_bytes(path)?;
                let doc = Doc::parse(&prior)?;
                let next = restore_block(&doc, pre, post, anchor, *hint)?;
                workspace.write_bytes(path, &next.render())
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

/// 行级逆元：被替换的那几行，加上「替换后长什么样」的锚。
///
/// 旧写法把逆元写成 `SedSubst { from, to: from + n - 1 }`——**按行号**寻址。
/// 中间插入或删除过行之后，这个行号指向的就是别人的行，撤销会静默改错地方（W10）。
/// 现在逆元按内容寻址，行号只当多个相同块之间的提示。
fn restore_after_edit(
    workspace: &FsWorkspace,
    path: &str,
    from: u64,
    to: u64,
    content: &[u8],
) -> io::Result<StoredEvent> {
    let prior = workspace.read_bytes(path)?;
    let doc = Doc::parse(&prior)?;
    let old = doc.range(from, to)?;
    Ok(StoredEvent::Restore {
        path: path.to_string(),
        pre: encode_block(&text_lines(&old)?),
        post: encode_block(&text_lines(content)?),
        anchor: Vec::new(),
        hint: from,
    })
}

/// `sed Nd` 的逆元：删掉的那几行 + 「它的前一行」当插入锚。
fn restore_after_delete(
    workspace: &FsWorkspace,
    path: &str,
    from: u64,
    to: u64,
) -> io::Result<StoredEvent> {
    let prior = workspace.read_bytes(path)?;
    let doc = Doc::parse(&prior)?;
    let removed = doc.range(from, to)?;
    let anchor = encode_anchor(if from <= 1 {
        None
    } else {
        Some(doc.lines[from as usize - 2].as_str())
    });
    Ok(StoredEvent::Restore {
        path: path.to_string(),
        pre: encode_block(&text_lines(&removed)?),
        post: Vec::new(),
        anchor,
        hint: from,
    })
}

/// `sed Na` / `Ni` 的逆元：把插进去的那几行**删掉**——`post` 就是它们。
///
/// 旧写法直接退回整份前像（`Redirect`），撤销一次插入会把之后的所有改动一起抹掉。
fn restore_after_insert(
    workspace: &FsWorkspace,
    path: &str,
    after: u64,
    content: &[u8],
) -> io::Result<StoredEvent> {
    // 读一次，确保这条指令确实作用在一个存在且是文本的文件上。
    let prior = workspace.read_bytes(path)?;
    Doc::parse(&prior)?;
    Ok(StoredEvent::Restore {
        path: path.to_string(),
        pre: Vec::new(),
        post: encode_block(&text_lines(content)?),
        anchor: Vec::new(),
        hint: after + 1,
    })
}

/// 撤销一条 `Restore`：把 `pre` 与 `post` 对调，锚点按**现在**的位置重算。
fn restore_of_restore(
    workspace: &FsWorkspace,
    path: &str,
    pre: &[u8],
    post: &[u8],
    anchor: &[u8],
    hint: u64,
) -> io::Result<StoredEvent> {
    let prior = workspace.read_bytes(path)?;
    let doc = Doc::parse(&prior)?;
    let at = locate_block(&doc, post, anchor, hint)?;
    let hint = at as u64 + 1;
    Ok(if post.is_empty() {
        // 这条 Restore 是「插入」：撤销它就是删掉插进去的块。
        StoredEvent::Restore {
            path: path.to_string(),
            pre: Vec::new(),
            post: pre.to_vec(),
            anchor: Vec::new(),
            hint,
        }
    } else if pre.is_empty() {
        // 这条 Restore 是「删除」：撤销它要把块插回去，锚＝现在的前一行。
        StoredEvent::Restore {
            path: path.to_string(),
            pre: post.to_vec(),
            post: Vec::new(),
            anchor: encode_anchor(if at == 0 {
                None
            } else {
                Some(doc.lines[at - 1].as_str())
            }),
            hint,
        }
    } else {
        // 这条 Restore 是「替换」：撤销它就是把两块再对调。
        StoredEvent::Restore {
            path: path.to_string(),
            pre: post.to_vec(),
            post: pre.to_vec(),
            anchor: Vec::new(),
            hint,
        }
    })
}

/// 行块编码：每行后跟一个 `\n`；**空字节＝零行**（所以「一个空行」＝`"\n"`，
/// 和「没有行」分得开——`text_lines` 做不到这一点）。
pub fn encode_block(lines: &[String]) -> Vec<u8> {
    let mut out = String::new();
    for line in lines {
        out.push_str(line);
        out.push('\n');
    }
    out.into_bytes()
}

pub fn decode_block(bytes: &[u8]) -> io::Result<Vec<String>> {
    if bytes.is_empty() {
        return Ok(Vec::new());
    }
    let text = std::str::from_utf8(bytes)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
    let mut lines: Vec<String> = text.split('\n').map(str::to_string).collect();
    if lines.pop().map(|tail| !tail.is_empty()).unwrap_or(true) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "line block must end with a newline",
        ));
    }
    Ok(lines)
}

/// 锚只在纯插入时有意义：一行内容，`None`＝文件最前。
///
/// 空字节表示「没有锚」，所以**一个空行**必须和它分得开——前缀 `\x01` 表示
/// 「有锚，后面是这一行」。否则「前一行是空行」的删除会被当成「插到文件最前」。
fn encode_anchor(line: Option<&str>) -> Vec<u8> {
    match line {
        None => Vec::new(),
        Some(text) => {
            let mut out = Vec::with_capacity(text.len() + 1);
            out.push(1);
            out.extend_from_slice(text.as_bytes());
            out
        }
    }
}

fn decode_anchor(bytes: &[u8]) -> io::Result<Option<String>> {
    let Some((&flag, rest)) = bytes.split_first() else {
        return Ok(None);
    };
    if flag != 1 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "bad anchor marker",
        ));
    }
    let text = std::str::from_utf8(rest)
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "edit needs utf-8 content"))?;
    if text.contains('\n') {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "an anchor is one line",
        ));
    }
    Ok(Some(text.to_string()))
}

/// 这块现在在哪（0 起的行索引）。找到唯一一处才用；多处相同块交给 `hint`
/// 挑，`hint` 也对不上就拒——**不猜**。
fn locate_block(doc: &Doc, post: &[u8], anchor: &[u8], hint: u64) -> io::Result<usize> {
    let post_lines = decode_block(post)?;
    if !post_lines.is_empty() {
        let mut starts: Vec<usize> = Vec::new();
        if doc.lines.len() >= post_lines.len() {
            for start in 0..=doc.lines.len() - post_lines.len() {
                if doc.lines[start..start + post_lines.len()] == post_lines[..] {
                    starts.push(start);
                }
            }
        }
        return pick_unique(
            starts,
            hint,
            "the lines this instruction replaced are gone from the file",
        );
    }
    match decode_anchor(anchor)? {
        None => Ok(0),
        Some(line) => {
            let mut starts: Vec<usize> = doc
                .lines
                .iter()
                .enumerate()
                .filter(|(_, text)| **text == line)
                .map(|(index, _)| index + 1)
                .collect();
            starts.retain(|start| *start <= doc.lines.len());
            pick_unique(
                starts,
                hint,
                "the line this instruction hung on is gone from the file",
            )
        }
    }
}

fn pick_unique(mut starts: Vec<usize>, hint: u64, missing: &str) -> io::Result<usize> {
    starts.dedup();
    match starts.len() {
        0 => Err(io::Error::new(io::ErrorKind::NotFound, missing)),
        1 => Ok(starts[0]),
        _ => {
            let hinted = hint.saturating_sub(1) as usize;
            if starts.contains(&hinted) {
                Ok(hinted)
            } else {
                Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    "ambiguous anchor: the same lines occur more than once",
                ))
            }
        }
    }
}

/// 把 `post` 那几行换成 `pre`（`post` 为空＝在锚点后插入 `pre`）。
fn restore_block(doc: &Doc, pre: &[u8], post: &[u8], anchor: &[u8], hint: u64) -> io::Result<Doc> {
    let at = locate_block(doc, post, anchor, hint)?;
    let pre_lines = decode_block(pre)?;
    let post_len = decode_block(post)?.len();
    if post_len == 0 {
        doc.insert(at as u64, &pre_lines)
    } else {
        doc.splice(at as u64 + 1, (at + post_len) as u64, &pre_lines)
    }
}

/// `Restore` 在字节层面的一次应用；重放（`monitor`）也用这一份，免得两处语义分家。
pub fn restore_bytes(
    prior: &[u8],
    pre: &[u8],
    post: &[u8],
    anchor: &[u8],
    hint: u64,
) -> io::Result<Vec<u8>> {
    let doc = Doc::parse(prior)?;
    Ok(restore_block(&doc, pre, post, anchor, hint)?.render())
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
                FS_SED_RESTORE,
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

/// 带执行者的指令记录：`u<user_id>` ＋ 正逆对（无 HLC 时的形状；引擎会再加戳）。
///
/// `user_id` 由 interface 逐条传入，**入链**——所以「谁执行的」是事实，不是判定时的临时量。
pub fn encode_instruction(user_id: u64, forward: &StoredEvent, inverse: &StoredEvent) -> String {
    format!("u{user_id}\u{1f}{}", encode_pair(forward, inverse))
}

/// 正逆对在记录里用 `\x1f` 分隔；前面可能还有 HLC 戳、`t0=`、`u<id>` 一段。
///
/// 新记录是 `…\tu<id>\x1f forward \x1f inverse`（两个分隔符），老记录只有
/// `forward \x1f inverse`（一个分隔符）。按分隔符个数区分，不猜。
fn pair_body(value: &str) -> &str {
    match value.matches('\u{1f}').count() {
        1 => value,
        2 => value
            .split_once('\u{1f}')
            .map(|(_, rest)| rest)
            .unwrap_or(value),
        _ => value,
    }
}

/// 记录里的执行者；没有 `u<id>` 字段（老记录）返回 `None`。
pub fn decode_user(value: &str) -> Option<u64> {
    for field in value.split('\t') {
        let first = field.split('\u{1f}').next().unwrap_or(field);
        if let Some(rest) = first.strip_prefix('u') {
            if let Ok(id) = rest.parse::<u64>() {
                return Some(id);
            }
        }
    }
    None
}

/// 解码正逆对：`[hlc] [t0=…] u<id> \x1f forward \x1f inverse`；老格式兼容。
pub fn decode_pair(value: &str) -> io::Result<(StoredEvent, StoredEvent)> {
    let body = pair_body(value);
    let (forward, inverse) = body
        .split_once('\u{1f}')
        .ok_or_else(|| invalid("invalid instruction pair"))?;
    Ok((decode_command(forward)?, decode_command(inverse)?))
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
        StoredEvent::Restore {
            path,
            pre,
            post,
            anchor,
            hint,
        } => vec![
            FS_SED_RESTORE.into(),
            path.clone(),
            to_hex(pre),
            to_hex(post),
            to_hex(anchor),
            hint.to_string(),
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
        FS_SED_RESTORE if fields.len() == 5 => Ok(StoredEvent::Restore {
            path: fields[0].clone(),
            pre: from_hex(&fields[1])?,
            post: from_hex(&fields[2])?,
            anchor: from_hex(&fields[3])?,
            hint: fields[4]
                .parse()
                .map_err(|_| invalid("bad sed_restore hint"))?,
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
        assert_eq!(KindSet::standard().kinds.len(), 12);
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
            StoredEvent::Restore {
                path: "a".into(),
                pre: b"x\n".to_vec(),
                post: b"y\n".to_vec(),
                anchor: Vec::new(),
                hint: 1,
            },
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
        // 逆元是**内容锚定**的块：把 "BB" 换回 "b"，行号只当提示（[R31]）。
        assert_eq!(
            inverse,
            StoredEvent::Restore {
                path: "file.txt".into(),
                pre: b"b\n".to_vec(),
                post: b"BB\n".to_vec(),
                anchor: Vec::new(),
                hint: 2,
            }
        );
        fs::remove_dir_all(dir).unwrap();
    }

    /// 逆元的逆元必须回到原状，而且**不按行号落**：中间插过行也照样对得上。
    #[test]
    fn green_restore_finds_its_block_after_lines_moved() {
        let prior = b"a\nb\nc\n";
        let doc = Doc::parse(prior).unwrap();
        let edited = doc.splice(2, 2, &["X".to_string()]).unwrap();
        // 中间插入一行，块的位置从 2 挪到 3。
        let shifted = edited.insert(1, &["N".to_string()]).unwrap();
        let next = restore_bytes(
            &shifted.render(),
            b"b\n",
            b"X\n",
            &[],
            2, // 旧行号：如果按它落，会改掉 "N"
        )
        .unwrap();
        assert_eq!(next, b"a\nN\nb\nc\n");
    }

    /// 锚点找不到就拒——绝不落到相近的行上。
    #[test]
    fn red_restore_refuses_when_the_block_is_gone() {
        let prior = b"a\nb\nc\n";
        let refused = restore_bytes(prior, b"b\n", b"ZZZ\n", &[], 2);
        assert_eq!(refused.unwrap_err().kind(), io::ErrorKind::NotFound);
    }

    /// 前一行是空行时，插入点必须落在它**之后**，不能当成「文件最前」。
    #[test]
    fn green_anchor_after_an_empty_line_is_not_the_file_start() {
        let prior = b"\nb\nc\n";
        let deleted = Doc::parse(prior).unwrap().splice(2, 2, &[]).unwrap();
        assert_eq!(deleted.render(), b"\nc\n");
        let restored =
            restore_bytes(&deleted.render(), b"b\n", b"", &encode_anchor(Some("")), 2).unwrap();
        assert_eq!(restored, b"\nb\nc\n");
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
