//! FS **图类型状态机** + 受限叶子；写路径实现＝**指令替代**（ADR-0028）。
//! SQL 为另一**子语法**入口（`SafeSql`），不经 `substitute_fs`。

use crate::capability::{self, Capability, Caps};
use crate::engine::Engine;
use crate::instruction::Command;
use crate::langrun::Lang;
use crate::monitor::EventKind;
use std::io;

/// `machine::parse` 接受的表面动词（含别名；`pwd`/`cd` 是解析期指令）。
/// 这是 `complete` 等「哪些行值得交给解释器」判定的唯一来源。
pub const SURFACE_VERBS: &[&str] = &[
    "cat", "ls", "rm", "cp", "mv", "touch", "grep", "glob", "logq", "hsearch", "head", "tail",
    "wc", "diff", "sed", "mkdir", "rmdir", "rustc", "runbin", "python", "python3", "py", "node",
    "sql", "echo", "pwd", "cd",
];

/// `wc` 的计数选择（一次只认一种，未给则全给）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WcMode {
    All,
    Lines,
    Words,
    Bytes,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Cond {
    Exists(String),
    NotExists(String),
}

/// 图 SM 节点：分支（`If`）或受限叶子。写叶子经 [`substitute_fs`] → `Command`。
#[derive(Debug, Clone, PartialEq)]
pub enum Step {
    Write {
        path: String,
        content: String,
    },
    Append {
        path: String,
        content: String,
    },
    /// **无表面动词**：解析期永远不会产生；只为行级 `sed` 逆元保留（可组合）。
    Edit {
        path: String,
        from: u64,
        to: u64,
        content: String,
    },
    /// **无表面动词**：解析期永远不会产生；只为行级删除逆元保留（可组合）。
    Insert {
        path: String,
        after: u64,
        content: String,
    },
    /// `touch`：已存在则 no-op（bash 不截断），不存在才建空文件。
    Touch {
        path: String,
    },
    Delete {
        path: String,
    },
    /// `sed -i`：运行期求值，逐行产生行级指令。
    SedInPlace {
        path: String,
        script: String,
    },
    MakeDir {
        path: String,
    },
    RemoveDir {
        path: String,
    },
    Copy {
        src: String,
        dst: String,
    },
    Move {
        src: String,
        dst: String,
    },
    Read {
        path: String,
    },
    /// `echo` 无重定向：写 stdout（`RunReport.log`），不碰世界。
    Echo {
        text: String,
    },
    List {
        /// `None`＝当前目录（root）；`Some("a/b")`＝`ls a/b`。
        dir: Option<String>,
    },
    /// 当前世界内容搜索（只读）。
    Grep {
        needle: String,
        path_glob: Option<String>,
    },
    /// 当前世界路径 glob（只读）。
    Glob {
        pattern: String,
    },
    /// 问 Kernel log：关键词落在哪条记录（只读；完整 timeline×grep 以后再加）。
    LogQuery {
        needle: String,
        from_seq: Option<u64>,
        to_seq: Option<u64>,
    },
    /// 工作区内 `rustc <src.rs>` → 同目录可执行文件（需 Cap::Rust）。
    Rustc {
        src: String,
    },
    /// 运行工作区内二进制 `runbin <name>`（需 Cap::Rust）。
    RunBin {
        name: String,
    },
    /// `python FILE` / `node FILE`：先静态扫描逃逸 API，干净才 spawn（需 Cap::Exec）。
    RunLang {
        lang: Lang,
        path: String,
    },
    /// SQL **子语法**入口（ADR-0027/0028）；非 FS 指令替代。
    SafeSql {
        stmt: crate::sql_subset::SafeSql,
    },
    /// 该行无法成为指令（未知动词、自由 shell 构造、参数非法）。
    /// 不在解析期否决整份脚本：按 bash 逐行语义，前序步已入链，
    /// 执行到此才停并写 denial（ADR-0016）。
    Unsupported {
        /// 源码 1 起算的行号（只用于报错定位）。
        line: usize,
        command: String,
        reason: String,
    },
    /// `head -n N p` / `tail -n N p`。（只读）
    Head {
        path: String,
        lines: u64,
        tail: bool,
    },
    /// `wc [-l|-w|-c] p`。（只读）
    Wc {
        path: String,
        mode: WcMode,
    },
    /// `diff a b`：逐行找首差，不生成补丁。（只读）
    Diff {
        left: String,
        right: String,
    },
    /// `pwd`：解析期前缀（根为 `.`），只读。
    Pwd {
        dir: String,
    },
    /// 图分支边。
    If {
        cond: Cond,
        then_body: Vec<Step>,
        else_body: Vec<Step>,
    },
}

/// FS 写叶子 → 冻结指令（指令替代）。读/分支/Rust/SQL 返回 `None`。
pub fn substitute_fs(step: &Step) -> Option<Command> {
    match step {
        Step::Write { path, content } => {
            Some(Command::write(path.clone(), content.as_bytes().to_vec()))
        }
        Step::Append { path, content } => {
            Some(Command::append(path.clone(), content.as_bytes().to_vec()))
        }
        Step::Edit {
            path,
            from,
            to,
            content,
        } => Some(Command::edit(
            path.clone(),
            *from,
            *to,
            content.as_bytes().to_vec(),
        )),
        Step::Insert {
            path,
            after,
            content,
        } => Some(Command::insert(
            path.clone(),
            *after,
            content.as_bytes().to_vec(),
        )),
        Step::Delete { path } => Some(Command::delete(path.clone())),
        Step::Touch { path } => Some(Command::write(path.clone(), Vec::new())),
        Step::Copy { src, dst } => Some(Command::copy_path(src.clone(), dst.clone())),
        Step::Move { src, dst } => Some(Command::move_path(src.clone(), dst.clone())),
        Step::SedInPlace { .. } => None,
        Step::MakeDir { path } => Some(Command::make_dir(path.clone())),
        Step::RemoveDir { path } => Some(Command::remove_dir(path.clone())),
        Step::Read { .. }
        | Step::Head { .. }
        | Step::Wc { .. }
        | Step::Diff { .. }
        | Step::Pwd { .. }
        | Step::Echo { .. }
        | Step::List { .. }
        | Step::Grep { .. }
        | Step::Glob { .. }
        | Step::LogQuery { .. }
        | Step::Rustc { .. }
        | Step::RunBin { .. }
        | Step::RunLang { .. }
        | Step::SafeSql { .. }
        | Step::Unsupported { .. }
        | Step::If { .. } => None,
    }
}

fn exec_substituted(
    engine: &mut Engine,
    caps: &Caps,
    index: usize,
    step: &Step,
    effects: &mut Vec<u64>,
) -> Result<u64, (usize, io::Error)> {
    require_fs(caps, index)?;
    let command = substitute_fs(step).ok_or_else(|| {
        (
            index,
            io::Error::new(
                io::ErrorKind::InvalidInput,
                "FS leaf has no instruction substitution",
            ),
        )
    })?;
    let seq = engine.execute(command).map_err(|e| (index, e))?;
    effects.push(seq);
    Ok(seq)
}

/// 步骤 → (bash 动词, 参数串)。plan 表与日志共用同一套词。
pub fn describe(step: &Step) -> (String, String) {
    let pair = |verb: &str, arg: &str| (verb.to_string(), arg.to_string());
    match step {
        Step::Write { path, .. } => pair("echo >", path),
        Step::Append { path, .. } => pair("echo >>", path),
        Step::Edit { path, from, to, .. } => pair("sed -i", &format!("{path}:{from},{to}")),
        Step::Insert { path, after, .. } => pair("sed -i", &format!("{path}:after={after}")),
        Step::Delete { path } => pair("rm", path),
        Step::Touch { path } => pair("touch", path),
        Step::SedInPlace { path, script } => pair("sed -i", &format!("{script} {path}")),
        Step::MakeDir { path } => pair("mkdir", path),
        Step::RemoveDir { path } => pair("rmdir", path),
        Step::Copy { src, dst } => pair("cp", &format!("{src} {dst}")),
        Step::Move { src, dst } => pair("mv", &format!("{src} {dst}")),
        Step::Read { path } => pair("cat", path),
        Step::Head { path, lines, tail } => pair(
            if *tail { "tail" } else { "head" },
            &format!("-n {lines} {path}"),
        ),
        Step::Wc { path, mode } => pair("wc", &format!("{mode:?} {path}")),
        Step::Diff { left, right } => pair("diff", &format!("{left} {right}")),
        Step::Echo { .. } => pair("echo", ""),
        Step::Pwd { dir } => pair("pwd", dir),
        Step::List { dir } => pair("ls", dir.as_deref().unwrap_or("")),
        Step::Grep { needle, path_glob } => pair(
            "grep",
            &format!("{needle} {}", path_glob.as_deref().unwrap_or("")),
        ),
        Step::Glob { pattern } => pair("glob", pattern),
        Step::LogQuery { needle, .. } => pair("logq", needle),
        Step::Rustc { src } => pair("rustc", src),
        Step::RunBin { name } => pair("runbin", name),
        Step::RunLang { lang, path } => pair(lang.as_str(), path),
        Step::SafeSql { stmt } => pair("sql", &crate::sql_subset::render(stmt)),
        Step::Unsupported { command, .. } => pair("?", command),
        Step::If { cond, .. } => pair("if", &cond_label(cond)),
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RunReport {
    pub ok: bool,
    pub stopped_at: Option<usize>,
    pub log: Vec<String>,
}

pub fn parse(script: &str) -> io::Result<Vec<Step>> {
    let lines: Vec<&str> = script.lines().collect();
    let mut cwd = Cwd::default();
    let (steps, end) = parse_block(&lines, 0, false, &mut cwd)?;
    if end != lines.len() {
        return Err(invalid("unexpected trailing end"));
    }
    Ok(steps)
}

fn parse_block(
    lines: &[&str],
    mut index: usize,
    in_if: bool,
    cwd: &mut Cwd,
) -> io::Result<(Vec<Step>, usize)> {
    let mut steps = Vec::new();
    while index < lines.len() {
        let raw = lines[index].trim();
        index += 1;
        if raw.is_empty() || raw.starts_with('#') {
            continue;
        }
        if is_else(raw) || is_fi(raw) {
            if !in_if {
                return Err(invalid("else/fi without if"));
            }
            return Ok((steps, index - 1));
        }
        if let Some(rest) = strip_if(raw) {
            let line = index; // 已 +1，即 1 起算的源码行号
            let cond = reject_free_shell(rest).and_then(|()| parse_cond(rest));
            // 条件非法也要把块结构读完，否则 fi 对不齐；非法条件本身降级成运行期停步。
            let (then_body, after_then) = parse_block(lines, index, true, cwd)?;
            index = after_then;
            if index >= lines.len() {
                return Err(invalid("if missing fi"));
            }
            let marker = lines[index].trim();
            index += 1;
            let else_body = if is_else(marker) {
                let (body, after_else) = parse_block(lines, index, true, cwd)?;
                index = after_else;
                if index >= lines.len() || !is_fi(lines[index].trim()) {
                    return Err(invalid("else missing fi"));
                }
                index += 1;
                body
            } else if is_fi(marker) {
                Vec::new()
            } else {
                return Err(invalid("expected else or fi"));
            };
            match cond {
                Ok(cond) => steps.push(Step::If {
                    cond,
                    then_body,
                    else_body,
                }),
                Err(error) => steps.push(unsupported(line, raw, error)),
            }
            continue;
        }
        // `cd`/`pwd` 在解析期结算：只改路径前缀，不写世界。
        match cwd_directive(raw, cwd) {
            Some(Ok(Some(step))) => {
                steps.push(step);
                continue;
            }
            Some(Ok(None)) => continue,
            Some(Err(error)) => {
                steps.push(unsupported(index, raw, error));
                continue;
            }
            None => {}
        }
        match reject_free_shell(raw).and_then(|()| parse_action(raw)) {
            Ok(step) => steps.push(under_cwd(step, cwd)),
            // 逐行语义：坏行留作运行期停点，不否决整份脚本。
            Err(error) => steps.push(unsupported(index, raw, error)),
        }
    }
    if in_if {
        return Err(invalid("if missing fi"));
    }
    Ok((steps, index))
}

fn unsupported(line: usize, command: &str, error: io::Error) -> Step {
    Step::Unsupported {
        line,
        command: command.to_string(),
        reason: error.to_string(),
    }
}

/// 解析期当前目录：**只影响路径前缀，绝不进世界状态**（`cd` 无逆元可言）。
/// 世界根为 `""`；`/x` 视作世界根下的 `x`。
#[derive(Debug, Default, Clone)]
struct Cwd {
    prefix: String,
}

impl Cwd {
    fn is_root(&self) -> bool {
        self.prefix.is_empty()
    }

    /// 相对路径按当前前缀展开；绝对路径从世界根展开。`..` 到根即止。
    fn resolve(&self, path: &str) -> String {
        if path.starts_with('/') {
            join_paths("", path)
        } else {
            join_paths(&self.prefix, path)
        }
    }

    fn change(&mut self, target: &str) {
        self.prefix = if target.is_empty() {
            String::new()
        } else {
            self.resolve(target)
        };
    }

    fn display(&self) -> &str {
        if self.prefix.is_empty() {
            "."
        } else {
            &self.prefix
        }
    }
}

fn join_paths(prefix: &str, path: &str) -> String {
    let mut stack: Vec<&str> = Vec::new();
    for part in prefix.split('/').chain(path.split('/')) {
        match part {
            "" | "." => {}
            ".." => {
                stack.pop();
            }
            other => stack.push(other),
        }
    }
    stack.join("/")
}

/// `cd` / `pwd`：解析期指令。`None`＝该行不是它们。
fn cwd_directive(raw: &str, cwd: &mut Cwd) -> Option<io::Result<Option<Step>>> {
    if raw == "pwd" {
        return Some(Ok(Some(Step::Pwd {
            dir: cwd.display().to_string(),
        })));
    }
    let rest = if raw == "cd" {
        ""
    } else if let Some(rest) = raw.strip_prefix("cd ") {
        rest
    } else {
        return None;
    };
    let mut fields = rest.split_whitespace();
    let target = fields.next().unwrap_or("");
    if fields.next().is_some() {
        return Some(Err(invalid("cd takes at most one path")));
    }
    cwd.change(target);
    Some(Ok(None))
}

/// 把一步中的路径字段按当前前缀展开。路径在解析期冻结，故 `cd` 之后的
/// 同一条指令仍指向解析时的目录（与 bash 的求值时机一致）。
fn under_cwd(step: Step, cwd: &Cwd) -> Step {
    if cwd.is_root() {
        return step;
    }
    let p = |path: String| cwd.resolve(&path);
    match step {
        Step::Write { path, content } => Step::Write {
            path: p(path),
            content,
        },
        Step::Append { path, content } => Step::Append {
            path: p(path),
            content,
        },
        Step::Edit {
            path,
            from,
            to,
            content,
        } => Step::Edit {
            path: p(path),
            from,
            to,
            content,
        },
        Step::Insert {
            path,
            after,
            content,
        } => Step::Insert {
            path: p(path),
            after,
            content,
        },
        Step::Delete { path } => Step::Delete { path: p(path) },
        Step::Touch { path } => Step::Touch { path: p(path) },
        Step::SedInPlace { path, script } => Step::SedInPlace {
            path: p(path),
            script,
        },
        Step::MakeDir { path } => Step::MakeDir { path: p(path) },
        Step::RemoveDir { path } => Step::RemoveDir { path: p(path) },
        Step::Copy { src, dst } => Step::Copy {
            src: p(src),
            dst: p(dst),
        },
        Step::Move { src, dst } => Step::Move {
            src: p(src),
            dst: p(dst),
        },
        Step::Read { path } => Step::Read { path: p(path) },
        Step::Head { path, lines, tail } => Step::Head {
            path: p(path),
            lines,
            tail,
        },
        Step::Wc { path, mode } => Step::Wc {
            path: p(path),
            mode,
        },
        Step::Diff { left, right } => Step::Diff {
            left: p(left),
            right: p(right),
        },
        Step::List { dir } => {
            let dir = match dir {
                Some(dir) => Some(p(dir)),
                None => Some(cwd.prefix.clone()),
            }
            .filter(|dir| !dir.is_empty());
            Step::List { dir }
        }
        Step::Grep { needle, path_glob } => Step::Grep {
            needle,
            path_glob: Some(match path_glob {
                Some(glob) => p(glob),
                None => format!("{}/**", cwd.prefix),
            })
            .filter(|glob| glob != "/**"),
        },
        Step::Glob { pattern } => Step::Glob { pattern: p(pattern) },
        Step::Rustc { src } => Step::Rustc { src: p(src) },
        Step::RunBin { name } => Step::RunBin { name: p(name) },
        Step::RunLang { lang, path } => Step::RunLang {
            lang,
            path: p(path),
        },
        Step::Echo { .. }
        | Step::Pwd { .. }
        | Step::LogQuery { .. }
        | Step::SafeSql { .. }
        | Step::Unsupported { .. }
        | Step::If { .. } => step,
    }
}

fn strip_if(raw: &str) -> Option<&str> {
    raw.strip_prefix("if ").map(str::trim)
}

fn is_else(raw: &str) -> bool {
    raw == "else"
}

fn is_fi(raw: &str) -> bool {
    matches!(raw, "fi" | "endif")
}

fn parse_cond(text: &str) -> io::Result<Cond> {
    let text = text
        .trim()
        .trim_end_matches("; then")
        .trim_end_matches(";then")
        .trim_end_matches(" then")
        .trim();
    // bash: [ -e path ] / [ -f path ] / [ ! -e path ]
    if let Some(inner) = text.strip_prefix('[').and_then(|s| s.strip_suffix(']')) {
        return parse_test_expr(inner.trim());
    }
    if let Some(rest) = text.strip_prefix("test ") {
        return parse_test_expr(rest.trim());
    }
    // legacy aliases
    if let Some(path) = text.strip_prefix("exists ") {
        return ok_exists(path.trim());
    }
    if let Some(path) = text.strip_prefix("not exists ") {
        return ok_not_exists(path.trim());
    }
    Err(invalid(
        "unknown condition; use [ -e path ] / [ ! -e path ]",
    ))
}

fn parse_test_expr(expr: &str) -> io::Result<Cond> {
    let mut parts = expr.split_whitespace();
    match (parts.next(), parts.next(), parts.next(), parts.next()) {
        (Some("!"), Some("-e") | Some("-f"), Some(path), None) => ok_not_exists(path),
        (Some("-e") | Some("-f"), Some(path), None, None) => ok_exists(path),
        _ => Err(invalid("unsupported test; only -e/-f path")),
    }
}

fn ok_exists(path: &str) -> io::Result<Cond> {
    if path.is_empty() {
        return Err(invalid("exists needs path"));
    }
    Ok(Cond::Exists(path.to_string()))
}

fn ok_not_exists(path: &str) -> io::Result<Cond> {
    if path.is_empty() {
        return Err(invalid("not exists needs path"));
    }
    Ok(Cond::NotExists(path.to_string()))
}

/// 拒绝未拦截的「真 shell」形态：管道、命令替换、链式、多语句等。
fn reject_free_shell(raw: &str) -> io::Result<()> {
    // echo 内容＝源码：允许 ; | 等；仍禁命令替换与 &&/|| 真 shell 链
    if raw.starts_with("echo ") {
        for token in ["$(", "`", "&&", "||"] {
            if raw.contains(token) {
                return Err(invalid(
                    "free-shell construct rejected; intercepted bash only",
                ));
            }
        }
        return Ok(());
    }
    let banned = ["|", "$(", "`", "&&", "||", ">>>"];
    for token in banned {
        if raw.contains(token) {
            return Err(invalid(
                "free-shell construct rejected; intercepted bash only",
            ));
        }
    }
    if raw.contains(';') && !raw.contains('[') {
        return Err(invalid("multi-statement ; rejected"));
    }
    Ok(())
}

fn parse_action(raw: &str) -> io::Result<Step> {
    // echo TEXT > path  /  echo TEXT >> path
    if let Some(step) = parse_echo_redirect(raw)? {
        return Ok(step);
    }
    let mut parts = raw.splitn(2, char::is_whitespace);
    let verb = parts.next().unwrap_or("");
    let arg = parts.next().unwrap_or("").trim();
    match verb {
        // bash surface → own FS
        "cat" => Ok(Step::Read {
            path: one_path(arg, "cat")?,
        }),
        "ls" => Ok(Step::List {
            dir: match arg {
                "" => None,
                _ if arg.starts_with('-') => {
                    return Err(invalid("ls flags are not intercepted yet"))
                }
                _ => Some(one_path(arg, "ls")?),
            },
        }),
        "rm" => Ok(Step::Delete {
            path: one_path(arg, "rm")?,
        }),
        "cp" => {
            let (src, dst) = two_paths(arg, "cp")?;
            Ok(Step::Copy { src, dst })
        }
        "mv" => {
            let (src, dst) = two_paths(arg, "mv")?;
            Ok(Step::Move { src, dst })
        }
        "touch" => Ok(Step::Touch {
            path: one_path(arg, "touch")?,
        }),
        "grep" => {
            let mut fields = arg.split_whitespace();
            let needle = fields
                .next()
                .ok_or_else(|| invalid("grep needs PATTERN [GLOB]"))?
                .to_string();
            let path_glob = fields.next().map(str::to_string);
            if fields.next().is_some() {
                return Err(invalid("grep needs PATTERN [GLOB]"));
            }
            Ok(Step::Grep { needle, path_glob })
        }
        "glob" => Ok(Step::Glob {
            pattern: one_path(arg, "glob")?,
        }),
        // logq / hsearch：现行＝Kernel log 查询（非 timeline×世界 grep）
        "logq" | "hsearch" => {
            let mut fields = arg.split_whitespace();
            let needle = fields
                .next()
                .ok_or_else(|| invalid("logq needs NEEDLE [FROM [TO]]"))?
                .to_string();
            let from_seq = match fields.next() {
                None => None,
                Some(s) => Some(parse_u64(s, "logq from")?),
            };
            let to_seq = match fields.next() {
                None => None,
                Some(s) => Some(parse_u64(s, "logq to")?),
            };
            if fields.next().is_some() {
                return Err(invalid("logq needs NEEDLE [FROM [TO]]"));
            }
            Ok(Step::LogQuery {
                needle,
                from_seq,
                to_seq,
            })
        }
        // reversible extras (no clean bash 1:1；仍拦截自实现)
        "head" | "tail" => {
            let tail = verb == "tail";
            let mut fields = arg.split_whitespace();
            let mut count = 10u64;
            let mut path: Option<String> = None;
            while let Some(field) = fields.next() {
                if field == "-n" {
                    let n = fields
                        .next()
                        .ok_or_else(|| invalid(&format!("{verb} -n needs a number")))?;
                    count = parse_u64(n, &format!("{verb} -n"))?;
                } else if let Some(digits) = field.strip_prefix('-') {
                    count = parse_u64(digits, &format!("{verb} -n"))?;
                } else if path.is_none() {
                    path = Some(field.to_string());
                } else {
                    return Err(invalid(&format!("{verb} needs one path")));
                }
            }
            Ok(Step::Head {
                path: path.ok_or_else(|| invalid(&format!("{verb} needs one path")))?,
                lines: count,
                tail,
            })
        }
        "wc" => {
            let mut fields = arg.split_whitespace();
            let mut mode = WcMode::All;
            let mut path: Option<String> = None;
            while let Some(field) = fields.next() {
                match field {
                    "-l" => mode = WcMode::Lines,
                    "-w" => mode = WcMode::Words,
                    "-c" => mode = WcMode::Bytes,
                    _ if field.starts_with('-') => {
                        return Err(invalid("wc supports only -l/-w/-c"))
                    }
                    _ if path.is_none() => path = Some(field.to_string()),
                    _ => return Err(invalid("wc needs one path")),
                }
            }
            Ok(Step::Wc {
                path: path.ok_or_else(|| invalid("wc needs one path"))?,
                mode,
            })
        }
        "diff" => {
            let (left, right) = two_paths(arg, "diff")?;
            Ok(Step::Diff { left, right })
        }
        "sed" => {
            let rest = arg
                .strip_prefix("-i")
                .ok_or_else(|| invalid("sed needs -i"))?
                .trim();
            let (script, file) = rest
                .rsplit_once(char::is_whitespace)
                .ok_or_else(|| invalid("sed -i needs SCRIPT FILE"))?;
            if script.trim().is_empty() {
                return Err(invalid("sed -i needs SCRIPT FILE"));
            }
            Ok(Step::SedInPlace {
                path: one_path(file.trim(), "sed")?,
                script: script.trim().to_string(),
            })
        }
        "mkdir" => Ok(Step::MakeDir {
            path: one_path(arg, "mkdir")?,
        }),
        "rmdir" => Ok(Step::RemoveDir {
            path: one_path(arg, "rmdir")?,
        }),
        "rustc" => Ok(Step::Rustc {
            src: one_path(arg, "rustc")?,
        }),
        "runbin" => Ok(Step::RunBin {
            name: one_path(arg, "runbin")?,
        }),
        "python" | "python3" | "py" => parse_run_lang(arg, Lang::Python, verb),
        "node" => parse_run_lang(arg, Lang::Node, verb),
        "sql" => {
            if arg.is_empty() {
                return Err(invalid("sql needs a rewind-safe statement"));
            }
            let stmt = crate::sql_subset::parse(arg)?;
            Ok(Step::SafeSql { stmt })
        }
        "git" | "api" => Err(invalid(
            "git/api are not intercepted verbs; use External Adapter dialects later",
        )),
        "bash" | "sh" | "zsh" | "curl" | "wget" | "sudo" | "cargo" => Err(invalid(
            "shell escape rejected; use intercepted bash surface",
        )),
        _ => Err(invalid("unknown intercepted command")),
    }
}

/// 语言动词只收「恰好一个脚本路径」；`-c`/`-m`/`-e` 与多参数都是逃逸形态。
fn parse_run_lang(arg: &str, lang: Lang, verb: &str) -> io::Result<Step> {
    let mut fields = arg.split_whitespace();
    let path = fields.next().unwrap_or("");
    if path.is_empty() || path.starts_with('-') || fields.next().is_some() {
        return Err(invalid(&format!(
            "{verb} needs exactly one script path; {}",
            lang.escape_note()
        )));
    }
    Ok(Step::RunLang {
        lang,
        path: path.to_string(),
    })
}

fn parse_echo_redirect(raw: &str) -> io::Result<Option<Step>> {
    let Some(rest) = raw.strip_prefix("echo") else {
        return Ok(None);
    };
    if !rest.is_empty() && !rest.starts_with(char::is_whitespace) {
        return Ok(None);
    }
    let rest = rest.trim_start();
    // bash：未加引号的 `|` 是管道；加了引号才是字面量。
    if has_unquoted(rest, "|") {
        return Err(invalid("pipes are not intercepted yet"));
    }
    // 只有引号外的 `>` 才是重定向；`echo "a > b"` 是整段文本。
    let Some((index, append)) = unquoted_redirect(rest) else {
        return Ok(Some(Step::Echo {
            text: echo_text(rest),
        }));
    };
    let (content, after) = rest.split_at(index);
    let path = if append { &after[2..] } else { &after[1..] };
    echo_to_step(content, path, append)
}

/// 引号外的最后一个重定向：返回 `(字节下标, 是否 >>)`。`>>` 按整体识别，
/// 不能把第二个 `>` 当成单重定向的切点。
fn unquoted_redirect(text: &str) -> Option<(usize, bool)> {
    let mut found = None;
    let mut quote: Option<char> = None;
    let mut chars = text.char_indices();
    while let Some((index, c)) = chars.next() {
        match quote {
            Some(q) => {
                if c == '\\' && q == '"' {
                    chars.next();
                } else if c == q {
                    quote = None;
                }
            }
            None if c == '\'' || c == '"' => quote = Some(c),
            None if text[index..].starts_with(">>") => {
                found = Some((index, true));
                chars.next();
            }
            None if c == '>' => found = Some((index, false)),
            None => {}
        }
    }
    found
}

fn has_unquoted(text: &str, needle: &str) -> bool {
    unquoted_rfind(text, needle).is_some()
}

/// 引号外最后一次 `needle` 出现的字节下标。
/// 单引号内全部字面；双引号内仅反斜杠转义转义符。
fn unquoted_rfind(text: &str, needle: &str) -> Option<usize> {
    let mut found = None;
    let mut quote: Option<char> = None;
    let mut chars = text.char_indices();
    while let Some((index, c)) = chars.next() {
        match quote {
            Some(q) => {
                if c == '\\' && q == '"' {
                    chars.next();
                } else if c == q {
                    quote = None;
                }
            }
            None if c == '\'' || c == '"' => quote = Some(c),
            None if text[index..].starts_with(needle) => {
                found = Some(index);
                for _ in 1..needle.chars().count() {
                    chars.next();
                }
            }
            None => {}
        }
    }
    found
}

fn echo_to_step(content: &str, path: &str, append: bool) -> io::Result<Option<Step>> {
    let raw_path = path.trim();
    let path = unquote(raw_path);
    let quoted = raw_path != path.as_str();
    if path.is_empty() || (!quoted && path.contains(char::is_whitespace)) {
        return Err(invalid(if append {
            "echo >> needs one path"
        } else {
            "echo > needs one path"
        }));
    }
    let content = echo_text(content);
    if append {
        Ok(Some(Step::Append { path, content }))
    } else {
        Ok(Some(Step::Write { path, content }))
    }
}

/// bash 语义：默认补一个换行；`echo -n` 才不补。
fn echo_text(content: &str) -> String {
    let body = unquote(content.trim());
    let no_newline = body.strip_prefix("-n ").map(str::trim_start).or_else(|| {
        if body.trim() == "-n" {
            Some("")
        } else {
            None
        }
    });
    match no_newline {
        Some(rest) => unescape_echo(rest),
        None => {
            let mut text = unescape_echo(&body);
            text.push('\n');
            text
        }
    }
}

fn unescape_echo(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
            continue;
        }
        match chars.next() {
            Some('n') => out.push('\n'),
            Some('t') => out.push('\t'),
            Some('\\') => out.push('\\'),
            Some(other) => {
                out.push('\\');
                out.push(other);
            }
            None => out.push('\\'),
        }
    }
    out
}

fn unquote(text: &str) -> String {
    if text.len() >= 2 {
        let bytes = text.as_bytes();
        if (bytes[0] == b'"' && bytes[text.len() - 1] == b'"')
            || (bytes[0] == b'\'' && bytes[text.len() - 1] == b'\'')
        {
            return text[1..text.len() - 1].to_string();
        }
    }
    text.to_string()
}

fn one_path(arg: &str, verb: &str) -> io::Result<String> {
    if arg.is_empty() || arg.contains(char::is_whitespace) {
        return Err(invalid(&format!("{verb} needs one path")));
    }
    Ok(arg.to_string())
}

fn two_paths(arg: &str, verb: &str) -> io::Result<(String, String)> {
    let mut fields = arg.split_whitespace();
    let src = fields.next().unwrap_or("");
    let dst = fields.next().unwrap_or("");
    if src.is_empty() || dst.is_empty() || fields.next().is_some() {
        return Err(invalid(&format!("{verb} needs src dst")));
    }
    Ok((src.to_string(), dst.to_string()))
}

fn parse_u64(text: &str, label: &str) -> io::Result<u64> {
    text.parse::<u64>()
        .map_err(|_| invalid(&format!("{label} must be a number")))
}

pub fn run(engine: &mut Engine, caps: &Caps, steps: &[Step]) -> io::Result<RunReport> {
    run_planned(engine, caps, steps).map(|(report, _)| report)
}

/// 同 [`run`]，并把**决策点**（if 走向、sed 命中、grep 命中、读前的世界 hash）
/// 与每步的链 seq 写成 `plan/1` 事件，供时间旅行查表（`crate::plan`）。
pub fn run_planned(
    engine: &mut Engine,
    caps: &Caps,
    steps: &[Step],
) -> io::Result<(RunReport, Vec<crate::plan::StepPlan>)> {
    let mut log = Vec::new();
    let mut plan = Vec::new();
    let mut ordinal = 0u64;
    let outcome = run_steps(engine, caps, steps, &mut log, 0, &mut plan, &mut ordinal);
    match outcome {
        Ok(()) => Ok((
            RunReport {
                ok: true,
                stopped_at: None,
                log,
            },
            plan,
        )),
        Err((index, error)) => {
            log.push(format!("error\t{error}"));
            Ok((
                RunReport {
                    ok: false,
                    stopped_at: Some(index),
                    log,
                },
                plan,
            ))
        }
    }
}

fn run_steps(
    engine: &mut Engine,
    caps: &Caps,
    steps: &[Step],
    log: &mut Vec<String>,
    base: usize,
    plan: &mut Vec<crate::plan::StepPlan>,
    ordinal: &mut u64,
) -> Result<(), (usize, io::Error)> {
    for (offset, step) in steps.iter().enumerate() {
        let index = base + offset;
        *ordinal += 1;
        let path = if base == 0 {
            offset.to_string()
        } else {
            format!("{base}.{offset}")
        };
        let mut effects: Vec<u64> = Vec::new();
        let mut decision = String::from("-");
        // 决策的输入是「执行前的世界」：只读/分支/`sed` 要留下它，写入步不需要。
        let world_before = if matches!(
            step,
            Step::Read { .. }
                | Step::Head { .. }
                | Step::Wc { .. }
                | Step::Diff { .. }
                | Step::List { .. }
                | Step::Grep { .. }
                | Step::Glob { .. }
                | Step::LogQuery { .. }
                | Step::SedInPlace { .. }
                | Step::RunLang { .. }
                | Step::If { .. }
        ) {
            crate::plan::world_hash(engine.workspace()).unwrap_or_else(|_| "-".to_string())
        } else {
            "-".to_string()
        };
        // 先占位再执行：`if` 的子步在递归里追加，父步必须排在前面。
        let (verb, argv) = describe(step);
        let slot = plan.len();
        plan.push(crate::plan::StepPlan {
            ordinal: *ordinal,
            path,
            verb,
            argv,
            world_before,
            decision: String::from("-"),
            effects: Vec::new(),
        });
        match step {
            Step::Write { path, .. } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("write\t{path}\t{seq}"));
            }
            Step::Append { path, .. } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("append\t{path}\t{seq}"));
            }
            Step::Edit { path, from, to, .. } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("edit\t{path}\t{from}\t{to}\t{seq}"));
            }
            Step::Insert { path, after, .. } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("insert\t{path}\t{after}\t{seq}"));
            }
            Step::Delete { path } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("rm\t{path}\t{seq}"));
            }
            Step::Touch { path } => {
                require_fs(caps, index)?;
                if capability::fs_exists(engine, path).map_err(|e| (index, e))? {
                    log.push(format!("touch\t{path}\tnoop"));
                } else {
                    let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                    log.push(format!("touch\t{path}\t{seq}"));
                }
            }
            Step::SedInPlace { path, script } => {
                require_fs(caps, index)?;
                let commands = crate::sedscript::commands(engine.workspace(), path, script)
                    .map_err(|e| (index, e))?;
                let mut lines = Vec::new();
                for command in commands {
                    if let Command::Edit { from, .. } = &command {
                        lines.push(from.to_string());
                    }
                    let seq = engine.execute(command).map_err(|e| (index, e))?;
                    effects.push(seq);
                }
                decision = format!("sed=lines:{}", lines.join(","));
                log.push(format!("sed\t{path}\t{script}"));
            }
            Step::MakeDir { path } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("mkdir\t{path}\t{seq}"));
            }
            Step::RemoveDir { path } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("rmdir\t{path}\t{seq}"));
            }
            Step::Copy { src, dst } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("cp\t{src}\t{dst}\t{seq}"));
            }
            Step::Move { src, dst } => {
                let seq = exec_substituted(engine, caps, index, step, &mut effects)?;
                log.push(format!("mv\t{src}\t{dst}\t{seq}"));
            }
            Step::Read { path } => {
                require_fs(caps, index)?;
                let body = capability::fs_read(engine, path).map_err(|e| (index, e))?;
                log.push(format!("cat\t{path}\t{}", body.replace('\n', "\\n")));
                log_read(engine, path, &body).map_err(|e| (index, e))?;
            }
            Step::Pwd { dir } => {
                log.push(format!("pwd\t{dir}"));
            }
            Step::Echo { text } => {
                log.push(format!("echo\t{}", text.replace('\n', "\\n")));
            }
            Step::Head { path, lines, tail } => {
                require_fs(caps, index)?;
                let body = capability::fs_read(engine, path).map_err(|e| (index, e))?;
                let all: Vec<&str> = body.lines().collect();
                let count = (*lines as usize).min(all.len());
                let picked = if *tail {
                    &all[all.len() - count..]
                } else {
                    &all[..count]
                };
                log.push(format!("{}\t{path}\t{}", if *tail { "tail" } else { "head" }, picked.join("\\n")));
                log_read(engine, &format!("{}:{path}", if *tail { "tail" } else { "head" }), &picked.join("\n"))
                    .map_err(|e| (index, e))?;
            }
            Step::Wc { path, mode } => {
                require_fs(caps, index)?;
                let body = capability::fs_read(engine, path).map_err(|e| (index, e))?;
                let lines = body.lines().count();
                let words = body.split_whitespace().count();
                let bytes = body.len();
                let rendered = match mode {
                    WcMode::All => format!("lines={lines}\twords={words}\tbytes={bytes}"),
                    WcMode::Lines => format!("lines={lines}"),
                    WcMode::Words => format!("words={words}"),
                    WcMode::Bytes => format!("bytes={bytes}"),
                };
                log.push(format!("wc\t{path}\t{rendered}"));
                log_read(engine, &format!("wc:{path}"), &rendered).map_err(|e| (index, e))?;
            }
            Step::Diff { left, right } => {
                require_fs(caps, index)?;
                let a = capability::fs_read(engine, left).map_err(|e| (index, e))?;
                let b = capability::fs_read(engine, right).map_err(|e| (index, e))?;
                log_read(engine, &format!("diff:{left}"), &a).map_err(|e| (index, e))?;
                log_read(engine, &format!("diff:{right}"), &b).map_err(|e| (index, e))?;
                let mut differed = false;
                let al: Vec<&str> = a.lines().collect();
                let bl: Vec<&str> = b.lines().collect();
                for i in 0..al.len().max(bl.len()) {
                    let x = al.get(i).copied().unwrap_or("");
                    let y = bl.get(i).copied().unwrap_or("");
                    if al.get(i) != bl.get(i) {
                        differed = true;
                        log.push(format!("diff\t{left}\t{right}\t{}\t<{x}\t>{y}", i + 1));
                    }
                }
                if !differed {
                    log.push(format!("diff\t{left}\t{right}\tidentical"));
                }
            }
            Step::List { dir } => {
                require_fs(caps, index)?;
                let paths = capability::fs_list_under(engine, dir.as_deref())
                    .map_err(|e| (index, e))?;
                log.push(format!("ls\t{}", paths.join(",")));
                log_read(engine, &format!("ls:{}", dir.as_deref().unwrap_or(".")), &paths.join(","))
                    .map_err(|e| (index, e))?;
            }
            Step::Grep { needle, path_glob } => {
                require_fs(caps, index)?;
                let hits =
                    crate::search::grep_workspace(engine.workspace(), needle, path_glob.as_deref())
                        .map_err(|e| (index, e))?;
                decision = format!("grep=hits:{}", hits.len());
                log_read(engine, &format!("grep:{needle}"), &format!("hits={}", hits.len()))
                    .map_err(|e| (index, e))?;
                if hits.is_empty() {
                    log.push(format!("grep\t{needle}\thits=0"));
                } else {
                    for h in hits {
                        log.push(format!(
                            "grep\t{needle}\t{}\t{}\t{}",
                            h.path,
                            h.line,
                            h.text.replace('\t', "\\t")
                        ));
                    }
                }
            }
            Step::Glob { pattern } => {
                require_fs(caps, index)?;
                let paths = crate::search::glob_workspace(engine.workspace(), pattern)
                    .map_err(|e| (index, e))?;
                log.push(format!("glob\t{pattern}\t{}", paths.join(",")));
                log_read(engine, &format!("glob:{pattern}"), &paths.join(","))
                    .map_err(|e| (index, e))?;
            }
            Step::LogQuery {
                needle,
                from_seq,
                to_seq,
            } => {
                require_fs(caps, index)?;
                let hits = crate::search::log_query_engine(engine, needle, *from_seq, *to_seq)
                    .map_err(|e| (index, e))?;
                if hits.is_empty() {
                    log.push(format!("logq\t{needle}\thits=0"));
                } else {
                    for h in hits {
                        log.push(format!(
                            "logq\t{needle}\tseq={}\t{}\t{}",
                            h.seq, h.kind, h.snippet
                        ));
                    }
                }
            }
            Step::Rustc { src } => {
                require_rust(caps, index)?;
                let out = run_rustc(engine, src).map_err(|e| (index, e))?;
                log.push(format!("rustc\t{src}\t{}", out.replace('\n', "\\n")));
            }
            Step::RunBin { name } => {
                require_rust(caps, index)?;
                let out = run_bin(engine, name).map_err(|e| (index, e))?;
                log.push(format!("runbin\t{name}\t{}", out.replace('\n', "\\n")));
            }
            Step::RunLang { lang, path } => {
                require_exec(caps, index)?;
                // 读不到也要留痕：与 `rm 不存在` 一致，失败尝试必须进 denial 流。
                let source = match capability::fs_read(engine, path) {
                    Ok(source) => source,
                    Err(error) => {
                        let attempt = format!("{} {path}", lang.as_str());
                        let seq = engine
                            .record_denial(&attempt, &error.to_string())
                            .map_err(|e| (index, e))?;
                        decision = format!("denied@{seq}");
                        plan[slot].decision = decision;
                        return Err((index, invalid(&format!("denied at {seq}: {error}"))));
                    }
                };
                if let Some((line, token)) = crate::langrun::scan(*lang, &source) {
                    let attempt = format!("{} {path}", lang.as_str());
                    let reason = format!("script escape API at line {line}: {token}");
                    let seq = engine
                        .record_denial(&attempt, &reason)
                        .map_err(|e| (index, e))?;
                    decision = format!("denied@{seq}");
                    plan[slot].decision = decision;
                    return Err((index, invalid(&format!("denied at {seq}: {reason}"))));
                }
                let (exit, rendered) =
                    run_lang_script(engine, *lang, path).map_err(|e| (index, e))?;
                log.push(format!("run\t{}\t{path}\texit={exit}", lang.as_str()));
                log_read(engine, &format!("run:{}:{path}", lang.as_str()), &rendered)
                    .map_err(|e| (index, e))?;
            }
            Step::SafeSql { stmt } => {
                require_sql(caps, index)?;
                let seq = engine.exec_safe_sql(stmt, None).map_err(|e| (index, e))?;
                effects.push(seq);
                log.push(format!(
                    "sql\t{}\t{}",
                    crate::sql_subset::render(stmt).replace('\n', "\\n"),
                    seq
                ));
            }
            Step::Unsupported {
                line,
                command,
                reason,
            } => {
                let seq = engine
                    .record_denial(command, reason)
                    .map_err(|e| (index, e))?;
                decision = format!("denied@{seq}");
                plan[slot].decision = decision;
                return Err((
                    index,
                    invalid(&format!("line {line}: denied at {seq}: {reason}")),
                ));
            }
            Step::If {
                cond,
                then_body,
                else_body,
            } => {
                let pass = eval_cond(engine, cond).map_err(|e| (index, e))?;
                log.push(format!("if\t{}\t{pass}", cond_label(cond)));
                decision = format!("if={}", if pass { "then" } else { "else" });
                if pass {
                    run_steps(engine, caps, then_body, log, index, plan, ordinal)?;
                } else {
                    run_steps(engine, caps, else_body, log, index, plan, ordinal)?;
                }
            }
        }
        plan[slot].decision = decision;
        plan[slot].effects = effects;
    }
    Ok(())
}

/// 读也入链：`read/1` 只记「读了什么、读到的东西的摘要、多大」，
/// 不复制字节——同一 seq 的世界本身可重建，重复存就是浪费。
fn log_read(engine: &mut Engine, what: &str, rendered: &str) -> io::Result<u64> {
    let digest = crate::sha256::hex(rendered.as_bytes());
    engine.event(
        EventKind::Read,
        crate::plan::READ_CONTRACT,
        &format!("{what}\t{}\t{}", &digest[..16], rendered.len()),
    )
}

fn eval_cond(engine: &Engine, cond: &Cond) -> io::Result<bool> {
    match cond {
        Cond::Exists(path) => capability::fs_exists(engine, path),
        Cond::NotExists(path) => Ok(!capability::fs_exists(engine, path)?),
    }
}

fn cond_label(cond: &Cond) -> String {
    match cond {
        Cond::Exists(path) => format!("[ -e {path} ]"),
        Cond::NotExists(path) => format!("[ ! -e {path} ]"),
    }
}

fn require_fs(caps: &Caps, index: usize) -> Result<(), (usize, io::Error)> {
    if caps.allows(Capability::Fs) {
        Ok(())
    } else {
        Err((
            index,
            io::Error::new(io::ErrorKind::PermissionDenied, "capability fs not open"),
        ))
    }
}

fn require_rust(caps: &Caps, index: usize) -> Result<(), (usize, io::Error)> {
    if caps.allows(Capability::Rust) {
        Ok(())
    } else {
        Err((
            index,
            io::Error::new(io::ErrorKind::PermissionDenied, "capability rust not open"),
        ))
    }
}

fn require_sql(caps: &Caps, index: usize) -> Result<(), (usize, io::Error)> {
    if caps.allows(Capability::Sql) {
        Ok(())
    } else {
        Err((
            index,
            io::Error::new(io::ErrorKind::PermissionDenied, "capability sql not open"),
        ))
    }
}

fn require_exec(caps: &Caps, index: usize) -> Result<(), (usize, io::Error)> {
    if caps.allows(Capability::Exec) {
        Ok(())
    } else {
        Err((
            index,
            io::Error::new(io::ErrorKind::PermissionDenied, "capability exec not open"),
        ))
    }
}

fn run_lang_script(engine: &Engine, lang: Lang, path: &str) -> io::Result<(String, String)> {
    let file = std::path::Path::new(path)
        .file_name()
        .and_then(|name| name.to_str())
        .ok_or_else(|| invalid("script path needs a file name"))?;
    let root = engine.workspace().root();
    let output = std::process::Command::new(lang.interpreter())
        .arg(file)
        .current_dir(root)
        .output()
        .map_err(|error| {
            io::Error::new(
                error.kind(),
                format!(
                    "cannot spawn {}: {error}; is it installed?",
                    lang.interpreter()
                ),
            )
        })?;
    let mut rendered = String::from_utf8_lossy(&output.stdout).into_owned();
    if !output.stderr.is_empty() {
        if !rendered.is_empty() {
            rendered.push('\n');
        }
        rendered.push_str(&String::from_utf8_lossy(&output.stderr));
    }
    let exit = output
        .status
        .code()
        .map(|code| code.to_string())
        .unwrap_or_else(|| output.status.to_string());
    Ok((exit, rendered))
}

fn run_rustc(engine: &Engine, src: &str) -> io::Result<String> {
    validate_workspace_rel(src)?;
    if !src.ends_with(".rs") {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "rustc needs a .rs path",
        ));
    }
    let root = engine.workspace().root();
    let src_path = root.join(src);
    if !src_path.is_file() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("missing source {src}"),
        ));
    }
    let stem = src_path
        .file_stem()
        .and_then(|s| s.to_str())
        .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidInput, "bad source name"))?;
    let out_name = if cfg!(windows) {
        format!("{stem}.exe")
    } else {
        stem.to_string()
    };
    let out_path = root.join(&out_name);
    let output = std::process::Command::new("rustc")
        .arg(&src_path)
        .arg("-O")
        .arg("-o")
        .arg(&out_path)
        .current_dir(root)
        .output()?;
    let mut text = String::from_utf8_lossy(&output.stderr).into_owned();
    if !output.stdout.is_empty() {
        text.push_str(&String::from_utf8_lossy(&output.stdout));
    }
    if !output.status.success() {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("rustc failed: {text}"),
        ));
    }
    // 把产物登记进工作区视图（若尚未被 list 看见，仍在磁盘上）
    Ok(format!("ok out={out_name} {text}"))
}

fn run_bin(engine: &Engine, name: &str) -> io::Result<String> {
    validate_workspace_rel(name)?;
    let root = engine.workspace().root();
    let bin = if cfg!(windows) && !name.ends_with(".exe") {
        root.join(format!("{name}.exe"))
    } else {
        root.join(name)
    };
    if !bin.is_file() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("missing binary {}", bin.display()),
        ));
    }
    let mut child = std::process::Command::new(&bin)
        .current_dir(root)
        .stdout(std::process::Stdio::piped())
        .stderr(std::process::Stdio::piped())
        .spawn()?;
    let deadline = std::time::Instant::now() + std::time::Duration::from_secs(180);
    loop {
        match child.try_wait()? {
            Some(status) => {
                let mut stdout = Vec::new();
                let mut stderr = Vec::new();
                if let Some(mut out) = child.stdout.take() {
                    std::io::Read::read_to_end(&mut out, &mut stdout)?;
                }
                if let Some(mut err) = child.stderr.take() {
                    std::io::Read::read_to_end(&mut err, &mut stderr)?;
                }
                let mut text = String::from_utf8_lossy(&stdout).into_owned();
                if !stderr.is_empty() {
                    if !text.is_empty() {
                        text.push('\n');
                    }
                    text.push_str(&String::from_utf8_lossy(&stderr));
                }
                if !status.success() {
                    return Err(io::Error::new(
                        io::ErrorKind::Other,
                        format!("runbin failed status={status}: {text}"),
                    ));
                }
                return Ok(text);
            }
            None => {
                if std::time::Instant::now() >= deadline {
                    let _ = child.kill();
                    let _ = child.wait();
                    return Err(io::Error::new(
                        io::ErrorKind::TimedOut,
                        "runbin timeout after 180s",
                    ));
                }
                std::thread::sleep(std::time::Duration::from_millis(50));
            }
        }
    }
}

fn validate_workspace_rel(path: &str) -> io::Result<()> {
    if path.is_empty()
        || path.contains("..")
        || path.contains('/')
        || path.contains('\\')
        || path.contains(':')
    {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "rust paths must be a single relative filename under workspace",
        ));
    }
    Ok(())
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::fs_workspace::FsWorkspace;
    use crate::instruction::Registry;
    use crate::monitor::Monitor;
    use std::fs;
    use std::path::{Path, PathBuf};
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    #[test]
    fn green_substitute_fs_write_leaf() {
        let step = Step::Write {
            path: "a.txt".into(),
            content: "hi".into(),
        };
        let cmd = substitute_fs(&step).expect("write substitutes");
        assert_eq!(cmd, Command::write("a.txt", b"hi".as_slice()));
        assert!(substitute_fs(&Step::List { dir: None }).is_none());
        assert!(substitute_fs(&Step::SafeSql {
            stmt: crate::sql_subset::parse(
                "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')"
            )
            .unwrap()
        })
        .is_none());
    }

    fn temp_engine() -> io::Result<(PathBuf, PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-sm-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let name = dir
            .file_name()
            .ok_or_else(|| invalid("temp dir missing file name"))?
            .to_string_lossy();
        let state = dir.with_file_name(format!("{name}-state"));
        fs::create_dir_all(&dir)?;
        let workspace = FsWorkspace::open(&dir)?;
        let monitor = Monitor::open(&state)?;
        Ok((
            dir,
            state.clone(),
            Engine::with_registry(workspace, Registry::standard(), monitor, state),
        ))
    }

    fn cleanup(paths: &[impl AsRef<Path>]) {
        for path in paths {
            let _ = fs::remove_dir_all(path);
        }
    }

    #[test]
    fn green_bash_surface_maps_to_fs() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo hello > a.txt\necho world >> a.txt\ncp a.txt b.txt\ncat b.txt\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok);
        assert_eq!(engine.workspace().read("a.txt")?, "hello\nworld\n");
        assert_eq!(engine.workspace().read("b.txt")?, "hello\nworld\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `cd`/`pwd`/`ls <dir>`：路径在解析期展开，世界状态里没有「当前目录」。
    #[test]
    fn green_cd_pwd_ls_expand_at_parse_time() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let script = "mkdir sub\necho a > sub/a.txt\necho b > b.txt\ncd sub\npwd\nls\nls ..\ncat a.txt\ncd ..\ncat b.txt\n";
        let report = run(&mut engine, &Caps::default_open(), &parse(script)?)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"pwd\tsub".to_string()));
        assert!(report.log.contains(&"ls\tsub/a.txt".to_string()));
        assert!(
            report.log.contains(&"ls\tb.txt,sub/a.txt".to_string()),
            "log={:?}",
            report.log
        );
        assert!(report.log.contains(&"cat\tsub/a.txt\ta\\n".to_string()));
        assert!(report.log.contains(&"cat\tb.txt\tb\\n".to_string()));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `cd` 只改前缀：不产生链记录，也不改世界。
    #[test]
    fn green_cd_leaves_no_chain_record() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(Command::write("sub/a.txt", b"a\n".to_vec()))?;
        let before = engine.workspace().snapshot()?;
        let report = run(&mut engine, &Caps::default_open(), &parse("cd sub\n")?)?;
        assert!(report.ok);
        assert!(report.log.is_empty(), "log={:?}", report.log);
        assert_eq!(engine.workspace().snapshot()?, before);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `head`/`tail`/`wc`/`diff` 只读，默认行数 10（同 bash）。
    #[test]
    fn green_head_tail_wc_diff() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let script = "echo 1 > a.txt\necho 2 >> a.txt\necho 3 >> a.txt\necho x > b.txt\necho 2 >> b.txt\nhead a.txt\nhead -n 1 a.txt\ntail -n 2 a.txt\nwc -l a.txt\nwc a.txt\ndiff a.txt b.txt\n";
        let report = run(&mut engine, &Caps::default_open(), &parse(script)?)?;
        assert!(report.ok, "report={report:?}");
        let log = &report.log;
        assert!(log.contains(&"head\ta.txt\t1\\n2\\n3".to_string()));
        assert!(log.contains(&"head\ta.txt\t1".to_string()));
        assert!(log.contains(&"tail\ta.txt\t2\\n3".to_string()));
        assert!(log.contains(&"wc\ta.txt\tlines=3".to_string()));
        assert!(log.contains(&"wc\ta.txt\tlines=3\twords=3\tbytes=6".to_string()));
        assert!(log.contains(&"diff\ta.txt\tb.txt\t1\t<1\t>x".to_string()));
        assert!(log.contains(&"diff\ta.txt\tb.txt\t3\t<3\t>".to_string()));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `echo` 无重定向 → stdout（log），不写世界。
    #[test]
    fn green_echo_without_redirect_goes_to_stdout() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo hi\necho -n tail\necho \"a | b\"\n")?;
        let report = run(&mut engine, &Caps::with(vec![]), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"echo\thi\\n".to_string()));
        assert!(report.log.contains(&"echo\ttail".to_string()));
        assert!(report.log.contains(&"echo\ta | b\\n".to_string()));
        assert!(!engine.workspace().exists_file("hi")?);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 未加引号的 `|` 是管道：不能把整行吞成 echo 文本。
    #[test]
    fn red_unquoted_pipe_in_echo_is_not_text() -> io::Result<()> {
        assert!(only_unsupported("echo hi | cat a.txt\n"));
        Ok(())
    }

    /// bash 逐行：坏行之前的步已入链，坏行处停下并记 denial（ADR-0016）。
    #[test]
    fn bad_line_stops_there_and_keeps_earlier_steps() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo keep > a.txt\ncurl http://x\necho never > b.txt\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(!report.ok);
        assert_eq!(report.stopped_at, Some(1));
        assert_eq!(engine.workspace().read("a.txt")?, "keep\n");
        assert!(!engine.workspace().exists_file("b.txt")?);
        assert_eq!(engine.denial_count()?, 1);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 未取到的分支里的坏行不算错（bash 同样不会执行到它）。
    #[test]
    fn bad_line_in_untaken_branch_is_not_reached() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("if [ -e no.txt ]; then\ncurl http://x\nfi\necho ok > a.txt\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("a.txt")?, "ok\n");
        assert_eq!(engine.denial_count()?, 0);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 语言运行门：只认 `python FILE` 等窄形态；`-c`/多参数是逃逸，parse 期即软错。
    #[test]
    fn green_parse_python_file_is_run_lang() -> io::Result<()> {
        assert_eq!(
            parse("python main.py\n")?,
            vec![Step::RunLang {
                lang: Lang::Python,
                path: "main.py".into(),
            }]
        );
        assert!(only_unsupported("python -c \"print(1)\"\n"));
        assert!(only_unsupported("python a.py b.py\n"));
        assert!(only_unsupported("node -e \"console.log(1)\"\n"));
        Ok(())
    }

    /// 命中逃逸 API：写 denial、步骤失败；不给解释器任何启动机会。
    #[test]
    fn red_run_lang_escape_scan_denies_before_spawn() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_write(&mut engine, "script.py", "import subprocess\n")?;
        let caps = Caps::with(vec![Capability::Fs, Capability::Exec]);
        let report = run(&mut engine, &caps, &parse("python script.py\n")?)?;
        assert!(!report.ok);
        assert_eq!(report.stopped_at, Some(0));
        assert_eq!(engine.denial_count()?, 1);
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("import subprocess")),
            "log={:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 目标文件不存在：停步报错，不 panic。
    #[test]
    fn red_run_lang_missing_file_stops() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::with(vec![Capability::Fs, Capability::Exec]);
        let report = run(&mut engine, &caps, &parse("python missing.py\n")?)?;
        assert!(!report.ok);
        assert_eq!(report.stopped_at, Some(0));
        assert!(
            report.log.iter().any(|line| line.starts_with("error\t")),
            "log={:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `rm` 之后脚本已不可见：运行门只走 `fs_read`，不从盘上直接读。
    #[test]
    fn red_run_lang_hidden_script_is_unreachable() -> io::Result<()> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-lang-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&dir)?;
        let state = crate::engine::state_root(&dir)?;
        let mut engine = Engine::open(&dir)?;
        let caps = Caps::with(vec![Capability::Fs, Capability::Exec]);
        run(
            &mut engine,
            &caps,
            &parse("echo print(1) > s.py\nrm s.py\n")?,
        )?;
        let report = run(&mut engine, &caps, &parse("python s.py\n")?)?;
        assert!(!report.ok);
        assert!(
            report.log.iter().any(|line| line.contains("not visible")),
            "log={:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// ADR-0017 AB0：就地写 vs 写新删旧——只指认首差，不选优；可 checkpoint→扰动→restore。
    /// 两臂脚本与其它指令同用一道 bash 面（`parse`/`run`），不另设夹具语法（0016）。
    #[test]
    fn ab0_inplace_vs_write_new_delete_old() -> io::Result<()> {
        use crate::checkpoint::{restore, save};
        use crate::trial::{first_difference, snapshot};

        let (left_dir, left_state, mut left) = temp_engine()?;
        let (right_dir, right_state, mut right) = temp_engine()?;
        let caps = Caps::default_open();
        let left_root = left_dir.to_string_lossy().to_string();
        let right_root = right_dir.to_string_lossy().to_string();

        let seed = parse("echo v1 > note.txt\n")?;
        run(&mut left, &caps, &seed)?;
        run(&mut right, &caps, &seed)?;
        assert!(first_difference(&snapshot(&left_root)?, &snapshot(&right_root)?).is_none());

        let left_run = run(&mut left, &caps, &parse("echo v2 > note.txt\n")?)?;
        let right_run = run(
            &mut right,
            &caps,
            &parse("echo v2 > note.new\nrm note.txt\n")?,
        )?;
        assert!(left_run.ok && right_run.ok);

        let diff = first_difference(&snapshot(&left_root)?, &snapshot(&right_root)?)
            .ok_or_else(|| invalid("AB0 arms must differ"))?;
        assert!(
            diff.path == "note.txt" || diff.path == "note.new",
            "unexpected first_difference={}",
            diff.path
        );

        save(&left, "arm-left")?;
        save(&right, "arm-right")?;
        run(&mut left, &caps, &parse("echo noise > noise.txt\n")?)?;
        run(&mut right, &caps, &parse("echo noise > noise.txt\n")?)?;
        restore(&mut left, "arm-left")?;
        restore(&mut right, "arm-right")?;
        assert!(!left.workspace().exists_file("noise.txt")?);
        assert!(!right.workspace().exists_file("noise.txt")?);
        assert_eq!(left.workspace().read("note.txt")?, "v2\n");
        assert_eq!(right.workspace().read("note.new")?, "v2\n");
        assert!(!right.workspace().exists_file("note.txt")?);
        assert!(left.verify()?.matched);
        assert!(right.verify()?.matched);

        cleanup(&[&left_dir, &left_state, &right_dir, &right_state]);
        Ok(())
    }

    /// `rm` 只写不可见标记：文件仍在盘上，但读不到；`undo` 撤销标记。
    /// `mkdir`/`rmdir` 互为逆元。走 `Engine::open`（挂隐藏集）。
    #[test]
    fn green_rm_hides_bytes_and_dirs_round_trip() -> io::Result<()> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-hide-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&dir)?;
        let state = crate::engine::state_root(&dir)?;
        let mut engine = Engine::open(&dir)?;
        let caps = Caps::default_open();

        run(&mut engine, &caps, &parse("echo v1 > a.txt\n")?)?;
        assert!(engine.workspace().exists_file("a.txt")?);

        run(&mut engine, &caps, &parse("rm a.txt\n")?)?;
        // 不可见……
        assert!(!engine.workspace().exists_file("a.txt")?);
        assert!(engine.workspace().read("a.txt").is_err());
        // ……但字节仍在盘上（未复制、未删除）。
        assert!(fs::metadata(dir.join("a.txt")).is_ok());
        assert!(engine.verify()?.matched);

        // 复原：撤标记。
        engine.undo(2)?;
        assert_eq!(engine.workspace().read("a.txt")?, "v1\n");
        assert!(engine.verify()?.matched);

        // 目录往返。
        let seq_mkdir = engine.execute(Command::make_dir("d"))?;
        assert!(engine.workspace().is_dir("d")?);
        engine.undo(seq_mkdir)?;
        assert!(!engine.workspace().is_dir("d")?);
        assert!(engine.verify()?.matched);

        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn green_if_test_fi() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_write(&mut engine, "a.txt", "1")?;
        let steps = parse("if [ -e a.txt ]; then\necho yes > b.txt\nelse\necho no > b.txt\nfi\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok);
        assert_eq!(engine.workspace().read("b.txt")?, "yes\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn green_mkdir_touch_mv_ls() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("mkdir d\ntouch d/a.txt\nmv d/a.txt d/b.txt\nls\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok);
        assert!(engine.workspace().exists_file("d/b.txt")?);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `touch` 已存在＝no-op（不截断、不写链）；不存在才建空文件（可 undo）。
    #[test]
    fn green_touch_preserves_existing_and_creates_missing() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(Command::write("keep.txt", b"old".to_vec()))?;
        let report = run(
            &mut engine,
            &Caps::default_open(),
            &parse("touch keep.txt\ntouch new.txt\n")?,
        )?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("keep.txt")?, "old");
        assert_eq!(engine.workspace().read("new.txt")?, "");
        assert!(report.log.contains(&"touch\tkeep.txt\tnoop".to_string()));
        // no-op 不占 seq：建新文件仍是第 2 条指令。
        assert!(
            report.log.contains(&"touch\tnew.txt\t2".to_string()),
            "log={:?}",
            report.log
        );
        engine.undo(2)?;
        assert!(!engine.workspace().exists_file("new.txt")?);
        assert_eq!(engine.workspace().read("keep.txt")?, "old");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 只有引号外的 `>` 才是重定向；引号内的 `>`/`>>` 是 echo 文本。
    #[test]
    fn green_echo_quoted_redirect_only_splits_unquoted() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo \"a > b\"\necho 'x >> y'\necho a > \"f g.txt\"\n")?;
        assert!(matches!(steps[0], Step::Echo { .. }));
        assert!(matches!(steps[1], Step::Echo { .. }));
        assert!(matches!(
            &steps[2],
            Step::Write { path, content } if path == "f g.txt" && content == "a\n"
        ));
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"echo\ta > b\\n".to_string()));
        assert!(report.log.contains(&"echo\tx >> y\\n".to_string()));
        assert_eq!(engine.workspace().read("f g.txt")?, "a\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// bash 的 `mkdir` 不建父目录；失败要写 denial，而不是静默补 `a`。
    #[test]
    fn red_mkdir_without_parent_fails_and_denies() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let report = run(&mut engine, &Caps::default_open(), &parse("mkdir a/b\n")?)?;
        assert!(!report.ok);
        assert!(!engine.workspace().is_dir("a")?);
        assert_eq!(engine.denial_count()?, 1);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `diff` 的两个操作数都要留 `read/1` 证据。
    #[test]
    fn green_diff_records_both_operands_as_reads() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_write(&mut engine, "a.txt", "a\n")?;
        capability::fs_write(&mut engine, "b.txt", "b\n")?;
        let report = run(
            &mut engine,
            &Caps::default_open(),
            &parse("diff a.txt b.txt\n")?,
        )?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.verify()?.reads, 2);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 表面动词表是唯一来源：每个列出的动词都能被 `parse` 变成非 `Unsupported` 步。
    #[test]
    fn green_surface_verbs_round_trip_parse() -> io::Result<()> {
        let samples: &[(&str, &str)] = &[
            ("cat", "a.txt"),
            ("ls", ""),
            ("rm", "a.txt"),
            ("cp", "a.txt b.txt"),
            ("mv", "a.txt b.txt"),
            ("touch", "a.txt"),
            ("grep", "x"),
            ("glob", "*"),
            ("logq", "x"),
            ("hsearch", "x"),
            ("head", "a.txt"),
            ("tail", "a.txt"),
            ("wc", "a.txt"),
            ("diff", "a.txt b.txt"),
            ("sed", "-i s/a/b/ a.txt"),
            ("mkdir", "a"),
            ("rmdir", "a"),
            ("rustc", "a.rs"),
            ("runbin", "a"),
            ("python", "a.py"),
            ("python3", "a.py"),
            ("py", "a.py"),
            ("node", "a.js"),
            (
                "sql",
                "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')",
            ),
            ("echo", "hi"),
            ("pwd", ""),
            ("cd", "sub"),
        ];
        assert_eq!(samples.len(), SURFACE_VERBS.len());
        for (verb, arg) in samples {
            assert!(SURFACE_VERBS.contains(verb), "missing {verb}");
            let script = if arg.is_empty() {
                format!("{verb}\n")
            } else {
                format!("{verb} {arg}\n")
            };
            let steps = parse(&script)?;
            assert!(
                !matches!(steps.first(), Some(Step::Unsupported { .. })),
                "surface verb rejected: {script}"
            );
        }
        for gone in ["edit", "insert", "restore"] {
            assert!(!SURFACE_VERBS.contains(&gone), "{gone} has no surface verb");
        }
        Ok(())
    }

    /// `Edit`/`Insert` 没有表面动词：只能由行级逆元组合出来。
    #[test]
    fn red_edit_insert_have_no_surface_verb() -> io::Result<()> {
        for script in ["edit a.txt 1 2 x\n", "insert a.txt 1 x\n"] {
            assert!(only_unsupported(script));
            let steps = parse(script)?;
            assert!(!steps
                .iter()
                .any(|step| matches!(step, Step::Edit { .. } | Step::Insert { .. })));
        }
        let steps = parse("echo x > a.txt\nsed -i 1d a.txt\nmkdir d\ntouch d/a\n")?;
        assert!(!steps
            .iter()
            .any(|step| matches!(step, Step::Edit { .. } | Step::Insert { .. })));
        Ok(())
    }

    #[test]
    fn green_if_not_exists_else() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse(
            "if [ ! -e missing.txt ]; then\necho ok > out.txt\nelse\necho bad > out.txt\nfi\n",
        )?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok);
        assert_eq!(engine.workspace().read("out.txt")?, "ok\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn red_fs_cap_closed() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo x > a.txt\n")?;
        let report = run(&mut engine, &Caps::with(vec![]), &steps)?;
        assert!(!report.ok);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 自由 shell 不再在解析期否决整份脚本，但绝不成为可执行步：
    /// 整行降级为 `Unsupported`（`Err` 仅在结构错误如 `if` 不闭合时出现）。
    fn only_unsupported(script: &str) -> bool {
        match parse(script) {
            Err(_) => true,
            Ok(steps) => {
                !steps.is_empty()
                    && steps
                        .iter()
                        .all(|step| matches!(step, Step::Unsupported { .. }))
            }
        }
    }

    #[test]
    fn red_rejects_free_shell_and_escapes() -> io::Result<()> {
        assert!(only_unsupported("cat a.txt | rm b.txt\n"));
        // no-space pipe：仅靠 reject_free_shell 的 `|` 禁令击杀（否则会当成 path `a.txt|b`）
        assert!(only_unsupported("cat a.txt|b\n"));
        assert!(only_unsupported("python -c pass\n"));
        assert!(only_unsupported("python\n"));
        assert!(only_unsupported("curl http://x\n"));
        assert!(only_unsupported("sql select 1\n"));
        assert!(only_unsupported("echo x > a.txt; rm a.txt\n"));
        assert!(only_unsupported("bash -c ls\n"));
        Ok(())
    }

    fn lcg(state: &mut u64) -> u64 {
        *state = state
            .wrapping_mul(6364136223846793005)
            .wrapping_add(1442695040888963407);
        *state >> 33
    }

    /// Fuzz：随机脚本不得 panic；含管道/链式/替换/逃逸动词的必须拒。
    #[test]
    fn fuzz_parse_never_panics_and_kills_free_shell() {
        let verbs = [
            "cat", "rm", "ls", "cp", "mv", "touch", "sed", "python", "curl", "echo",
        ];
        let paths = ["a.txt", "b.txt", "x/y", "p", "z"];
        let mut seed = 0xba51_f022_u64;
        for _ in 0..4000 {
            let v = verbs[(lcg(&mut seed) as usize) % verbs.len()];
            let p = paths[(lcg(&mut seed) as usize) % paths.len()];
            let q = paths[(lcg(&mut seed) as usize) % paths.len()];
            let kind = (lcg(&mut seed) % 7) as u32;
            let script = match kind {
                0 => format!("{v} {p}\n"),
                1 => format!("echo hi > {p}\n"),
                2 => format!("echo hi >> {p}\n"),
                3 => format!("{v} {p} | {v} {q}\n"),
                4 => format!("{v} {p} && {v} {q}\n"),
                5 => format!("if [ -e {p} ]; then\nls\nfi\n"),
                _ => format!("$({v})\n"),
            };
            let parsed = std::panic::catch_unwind(|| parse(&script));
            assert!(parsed.is_ok(), "parse panicked on {script:?}");
            match kind {
                3 | 4 | 6 => assert!(only_unsupported(&script), "free-shell accepted: {script:?}"),
                0 if v == "curl" => {
                    assert!(only_unsupported(&script), "escape accepted: {script:?}");
                }
                _ => {}
            }
        }
    }

    #[test]
    fn green_endif_alias_still_works() -> io::Result<()> {
        let steps = parse("if [ -e missing.txt ]; then\nls\nendif\n")?;
        assert_eq!(steps.len(), 1);
        Ok(())
    }

    #[test]
    fn fuzz_roundtrip_echo_cat_rm() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let mut seed = 0xec40_u64;
        for i in 0..80u64 {
            let name = format!("f{i}.txt");
            let body = format!("b{}", lcg(&mut seed) % 10_000);
            let script = format!("echo {body} > {name}\ncat {name}\nrm {name}\n");
            let steps = parse(&script)?;
            let report = run(&mut engine, &Caps::default_open(), &steps)?;
            assert!(report.ok, "{script}");
            assert!(!engine.workspace().exists_file(&name)?);
        }
        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn green_logq_asks_kernel_log() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo unique-needle-42 > n.txt\nlogq unique-needle-42\n")?;
        assert!(matches!(
            steps.last(),
            Some(Step::LogQuery {
                needle,
                from_seq: None,
                to_seq: None
            }) if needle == "unique-needle-42"
        ));
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok);
        assert!(report.log.iter().any(|line| line.contains("logq")
            && line.contains("unique-needle-42")
            && line.contains("seq=")));
        cleanup(&[&dir, &state]);
        Ok(())
    }
}
