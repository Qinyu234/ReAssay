//! FS **图类型状态机** + 受限叶子；写路径实现＝**指令替代**（ADR-0028）。
//! SQL 为另一**子语法**入口（`SafeSql`），不经 `substitute_fs`。

use crate::acl::{self, PathOp};
use crate::capability::{self, Capability, Caps};
use crate::engine::Engine;
use crate::instruction::StoredEvent;
use crate::langrun::Lang;
use crate::monitor::EventKind;
use crate::search::GrepOptions;
use std::io;

/// `machine::parse` 接受的表面动词（含别名；`pwd`/`cd` 是解析期指令）。
/// 这是 `complete` 等「哪些行值得交给解释器」判定的唯一来源。
///
/// `chmod`/`chown`/`ln` **不在这里**：它们要的是 mode 位、owner、链接，
/// 世界模型 (path, bytes) 没有这些状态，故 `parse` 一律降级成带因由的
/// `Unsupported`，见 [`parse_verb`]。
///
/// `./NAME`（跑工作区里的产物）也不在这个表里：它是**形态**而不是词，
/// 由 [`is_surface_verb`] 单独认。
///
/// 表里**只有 fs 相关的词**。工具链（`git`/`cargo`/`node`/`curl`/…）不在这里：
/// 它们不是 FS 指令，是 [`crate::kernel::registry::TOOLS`] 里登记的适配器。
pub const FS_VERBS: &[&str] = &[
    "cat", "ls", "rm", "cp", "mv", "touch", "grep", "glob", "logq", "head", "tail", "wc", "diff",
    "sed", "mkdir", "rmdir", "echo", "pwd", "cd", "du", "find", "truncate",
];

/// SQL 是另一**子语法**入口，不属于 FS 面。
pub const SQL_VERBS: &[&str] = &["sql"];

/// 这一行的动词能不能成为指令。`./NAME` 也算：bash 里跑工作区的产物就长这样。
///
/// 表里没有、这里也不认的（`npx`/`pnpm`/`mvn`/`gradle`/`make`）不是「没实现」，
/// 是**拒绝**：它们会起我们看不见边界的进程，入口直接拒并写 denial。
pub fn is_surface_verb(verb: &str) -> bool {
    FS_VERBS.contains(&verb)
        || SQL_VERBS.contains(&verb)
        || crate::kernel::registry::TOOLS.contains(&verb)
        || (verb.starts_with("./") && verb.len() > 2)
}

/// 全部能成为指令的动词（FS 面 + SQL 子语法 + 登记过的工具）。给完整性与测试用。
pub fn surface_verbs() -> Vec<&'static str> {
    let mut all: Vec<&'static str> = FS_VERBS.to_vec();
    all.extend_from_slice(SQL_VERBS);
    all.extend_from_slice(crate::kernel::registry::TOOLS);
    all.sort_unstable();
    all
}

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

/// 管道里的**一级过滤器**：读 stdin、写 stdout，不碰世界。
/// 只有无文件参数的调用形才算过滤器（`grep PAT` 而不是 `grep PAT f`）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Filter {
    /// `cat`：原样透传。
    Cat,
    /// `grep [-i] [-n] [-v] PAT`。
    Grep {
        needle: String,
        ignore_case: bool,
        numbers: bool,
        /// `-v`：留下**不**匹配的行。
        invert: bool,
    },
    /// `head -n N` / `tail -n N`。
    Head { lines: u64, tail: bool },
    /// `wc [-l|-w|-c]`。
    Wc { mode: WcMode },
    /// `sort [-r] [-n]`：默认按字节序，`-n` 按数值，`-r` 反序。稳定排序。
    Sort { reverse: bool, numeric: bool },
    /// `uniq [-c]`：只吞**相邻**重复行，和 bash 一样；`-c` 加计数前缀。
    Uniq { count: bool },
    /// `cut -d C -f LIST`：`LIST` 是逗号分隔的列号（1 起）。
    Cut { delimiter: char, fields: Vec<usize> },
}

/// `tee [-a] PATH...`：把同一份文本写进**每个**目标（bash 的 `tee a b` 就是这样）。
/// `append` 是 `-a`：目标已存在才是追加，不存在仍是创建。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Tee {
    pub paths: Vec<String>,
    pub append: bool,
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
    SedSubst {
        path: String,
        from: u64,
        to: u64,
        content: String,
    },
    /// **无表面动词**：解析期永远不会产生；只为行级删除逆元保留（可组合）。
    SedInsert {
        path: String,
        after: u64,
        content: String,
    },
    /// `touch`：已存在则 no-op（bash 不截断），不存在才建空文件。
    Touch {
        path: String,
    },
    Rm {
        path: String,
    },
    /// `sed -i`：运行期求值，逐行产生行级指令。
    /// `scripts` 是**顺序**执行的命令表：`-e a -e b` 与 `a; b` 都落在这里。
    SedInPlace {
        path: String,
        scripts: Vec<String>,
    },
    /// `sed -n p` / `sed -n "A,Bp"`：只读，打印选中的行，不写世界。
    SedPrint {
        path: String,
        from: u64,
        to: u64,
    },
    /// `truncate -s N`：运行期读前像，改写成前 N 字节（不足补零）。
    /// 与 `SedInPlace` 一样 `substitute_fs` 返回 `None`，逆元仍由引擎从前像算。
    Truncate {
        size: u64,
        path: String,
    },
    Mkdir {
        path: String,
        /// `mkdir -p`：逐级建父目录，已存在的跳过。运行期展开，故 `substitute_fs`
        /// 对它返回 `None`——一条 `mkdir` 在这里不是一条指令，是若干条。
        parents: bool,
    },
    Rmdir {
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
    Read {
        /// `cat a b c`：多个文件按顺序拼接（bash 就是这个语义）。
        paths: Vec<String>,
    },
    /// `echo` 无重定向：写 stdout（`RunReport.log`），不碰世界。
    Echo {
        text: String,
    },
    List {
        /// `None`＝当前目录（root）；`Some("a/b")`＝`ls a/b`。
        dir: Option<String>,
    },
    /// `du [PATH]`：逐文件字节数 + total，只读。
    Du {
        /// `None`＝当前目录（root）；`Some("a/b")`＝`du a/b`。
        dir: Option<String>,
    },
    /// `find [DIR] [-name GLOB]`：按名字遍历下方的文件，只读。
    /// 目录不是世界对象，所以输出里只有文件；顺序按路径排（bash 是目录序）。
    Find {
        /// `None`＝当前目录（root）；`Some("a/b")`＝`find a/b`。
        dir: Option<String>,
        /// `-name GLOB`：只匹配**基名**（与 bash 一样），`*` 不跨 `/`。
        name: Option<String>,
    },
    /// `CMD ... > PATH` / `>> PATH`：stdout 改写到文件，不落 log。
    /// `inner` 只会是 stdout 型动词（echo/cat/head/tail/wc/grep/glob/diff/pipe）。
    Redirect {
        path: String,
        append: bool,
        inner: Box<Step>,
    },
    /// `A | B | C`：第一级产文本，其余各级是过滤器，末级可接 `tee PATH...`。
    /// 全程在内存里链式求值：不落临时文件，也不经过第二个进程。
    Pipe {
        source: Box<Step>,
        filters: Vec<Filter>,
        /// `tee [-a] PATH...`：每个目标各写一条指令，各有自己的逆元。
        tee: Option<Tee>,
    },
    /// 当前世界内容搜索（只读）。
    Grep {
        needle: String,
        path_glob: Option<String>,
        options: GrepOptions,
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
    /// 运行工作区里的产物：`./NAME`（需 `Cap::Rust`）。
    Run {
        name: String,
    },
    /// `start URL`：把 URL 交给默认浏览器（需 `Cap::Exec`；外部主机还须 `Cap::Net`）。
    /// 界面是外部：不写世界，只落一条 `external` 事件。
    Start {
        url: String,
    },
    /// 外部工具：一律「准入期查表 → 影子里跑 → 差异合并成 `fs.*`」。
    /// 分派只有这一处，`tool` 决定走哪张表、注入哪些开关。
    Tool {
        tool: Tool,
        argv: Vec<String>,
        /// 解析期 `cd` 的前缀；影子里的工作目录。
        cwd: String,
    },
    /// SQL **子语法**入口（ADR-0027/0028）；非 FS 指令替代。
    SafeSql {
        stmt: crate::sql_subset::SafeSql,
    },
    /// 该行无法成为指令（未知动词、自由 shell 构造、参数非法）。
    /// F08：[`admit_compiled`] 在跑之前整段编译失败（不写 denial）；解析仍可产出本变体。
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

/// 受管的外部工具。每个都有：一张准入表、一份派生面声明、一个影子入口。
///
/// 加一门工具＝加一个枚举值 + 一个 `external::<tool>` 模块；分派、日志、拒绝
/// 记账都不必改。这是 ADR-0044「注册即角色」在工具层的落点。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Tool {
    Git,
    Cargo,
    Go,
    Node,
    Python,
    Java,
    Curl,
}

impl Tool {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Git => "git",
            Self::Cargo => "cargo",
            Self::Go => "go",
            Self::Node => "node",
            Self::Python => "python",
            Self::Java => "java",
            Self::Curl => "curl",
        }
    }

    /// `argv[0]` 是不是程序名？
    ///
    /// 是（`node`/`npm`/`npx`/`pnpm`、`python`/`pip`/`uv`、`javac`/`java`/`jar`、`curl`）时，
    /// 程序名本身就是要判的东西，所以它进 `argv`；不是（`git`/`cargo`/`go`：一个工具
    /// 一个程序，表里只写子命令）时 `argv` 从子命令开始。
    pub fn argv_has_program(self) -> bool {
        matches!(self, Self::Node | Self::Python | Self::Java | Self::Curl)
    }

    /// 日志和 `describe` 里显示的那个词。
    pub fn display(self, argv: &[String]) -> String {
        match argv.first() {
            Some(program) if self.argv_has_program() => program.clone(),
            _ => self.as_str().to_string(),
        }
    }

    /// 这条命令会不会出站；出站要 `Capability::Net`。
    pub fn needs_network(self, argv: &[String]) -> bool {
        match self {
            Self::Git => crate::external::needs_network(argv),
            Self::Cargo => crate::external::needs_network_cargo(argv),
            Self::Go => crate::external::needs_network_go(argv),
            Self::Node => crate::external::needs_network_node(argv),
            Self::Python => crate::external::needs_network_python(argv),
            Self::Java => crate::external::needs_network_java(argv),
            Self::Curl => crate::external::needs_network_curl(argv),
        }
    }

    /// 这条命令会不会重写远端历史；`None`＝不在此列。这类没有批准面之前一律拒。
    pub fn destructive(self, argv: &[String]) -> Option<&'static str> {
        match self {
            Self::Git => crate::external::destructive(argv),
            _ => None,
        }
    }

    /// 出站的目标（只有 `curl` 有）：事件的第一个字段。
    pub fn egress_target(self, argv: &[String]) -> Option<String> {
        match self {
            Self::Curl => crate::external::target_of(argv),
            _ => None,
        }
    }

    /// 准入在编译期问表；运行期不再问第二遍。
    pub fn admit(self, argv: &[String]) -> io::Result<()> {
        match self {
            Self::Git => crate::external::classify_git(argv),
            Self::Cargo => crate::external::classify_cargo(argv),
            Self::Go => crate::external::classify_go(argv),
            Self::Node => crate::external::classify_node(argv),
            Self::Python => crate::external::classify_python(argv),
            Self::Java => crate::external::classify_java(argv),
            Self::Curl => crate::external::classify_curl(argv),
        }
    }

    /// 在影子里跑，差异合并进链。
    pub fn run(
        self,
        engine: &mut Engine,
        argv: &[String],
        cwd: &str,
    ) -> io::Result<crate::external::ToolOutcome> {
        match self {
            Self::Git => crate::external::run_git(engine, argv, cwd),
            Self::Cargo => crate::external::run_cargo(engine, argv, cwd),
            Self::Go => crate::external::run_go(engine, argv, cwd),
            Self::Node => crate::external::run_node(engine, argv, cwd),
            Self::Python => crate::external::run_python(engine, argv, cwd),
            Self::Java => crate::external::run_java(engine, argv, cwd),
            Self::Curl => crate::external::run_curl(engine, argv, cwd),
        }
    }
}

/// FS 写叶子 → 冻结指令（指令替代）。读/分支/Rust/SQL 返回 `None`。
pub fn substitute_fs(step: &Step) -> Option<StoredEvent> {
    match step {
        Step::Write { path, content } => Some(StoredEvent::redirect(
            path.clone(),
            content.as_bytes().to_vec(),
        )),
        Step::Append { path, content } => Some(StoredEvent::append_redirect(
            path.clone(),
            content.as_bytes().to_vec(),
        )),
        Step::SedSubst {
            path,
            from,
            to,
            content,
        } => Some(StoredEvent::sed_subst(
            path.clone(),
            *from,
            *to,
            content.as_bytes().to_vec(),
        )),
        Step::SedInsert {
            path,
            after,
            content,
        } => Some(StoredEvent::sed_insert(
            path.clone(),
            *after,
            content.as_bytes().to_vec(),
        )),
        Step::Rm { path } => Some(StoredEvent::rm(path.clone())),
        Step::Touch { path } => Some(StoredEvent::redirect(path.clone(), Vec::new())),
        Step::Cp { src, dst } => Some(StoredEvent::cp(src.clone(), dst.clone())),
        Step::Mv { src, dst } => Some(StoredEvent::mv(src.clone(), dst.clone())),
        Step::SedInPlace { .. } | Step::SedPrint { .. } | Step::Truncate { .. } => None,
        Step::Mkdir { path, parents } => {
            if *parents {
                None
            } else {
                Some(StoredEvent::mkdir(path.clone()))
            }
        }
        Step::Rmdir { path } => Some(StoredEvent::rmdir(path.clone())),
        Step::Read { .. }
        | Step::Head { .. }
        | Step::Wc { .. }
        | Step::Diff { .. }
        | Step::Pwd { .. }
        | Step::Echo { .. }
        | Step::List { .. }
        | Step::Du { .. }
        | Step::Find { .. }
        | Step::Redirect { .. }
        | Step::Pipe { .. }
        | Step::Grep { .. }
        | Step::Glob { .. }
        | Step::LogQuery { .. }
        | Step::Rustc { .. }
        | Step::Run { .. }
        | Step::Start { .. }
        | Step::Tool { .. }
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
) -> Result<u64, (usize, io::Error)> {
    require_fs(caps, index)?;
    require_step_acl(caps, index, step)?;
    let command = substitute_fs(step).ok_or_else(|| {
        (
            index,
            io::Error::new(
                io::ErrorKind::InvalidInput,
                "FS leaf has no instruction substitution",
            ),
        )
    })?;
    engine.execute(command).map_err(|e| (index, e))
}

/// F09：按 path×操作预设拦读写执行；缺权＝PermissionDenied（入 denial，≠ F08）。
fn require_acl(
    caps: &Caps,
    index: usize,
    path: &str,
    op: PathOp,
) -> Result<(), (usize, io::Error)> {
    acl::allow_path_op(caps.permission_id(), path, op).map_err(|e| (index, e))
}

fn require_write(caps: &Caps, index: usize, path: &str) -> Result<(), (usize, io::Error)> {
    crate::secret::allow_secret_write(caps, path).map_err(|e| (index, e))
}

fn process_read(
    engine: &Engine,
    caps: &Caps,
    index: usize,
    path: &str,
) -> Result<String, (usize, io::Error)> {
    crate::secret::read_process(engine, caps, path).map_err(|e| (index, e))
}

fn require_step_acl(caps: &Caps, index: usize, step: &Step) -> Result<(), (usize, io::Error)> {
    match step {
        Step::Write { path, .. }
        | Step::Append { path, .. }
        | Step::SedSubst { path, .. }
        | Step::SedInsert { path, .. }
        | Step::Rm { path }
        | Step::Touch { path }
        | Step::Mkdir { path, .. }
        | Step::Rmdir { path }
        | Step::Truncate { path, .. }
        | Step::SedInPlace { path, .. }
        | Step::Redirect { path, .. } => require_write(caps, index, path),
        Step::Cp { src, dst } | Step::Mv { src, dst } => {
            require_acl(caps, index, src, PathOp::Read)?;
            require_write(caps, index, dst)
        }
        Step::Pipe { tee, .. } => {
            if let Some(tee) = tee {
                for path in &tee.paths {
                    require_write(caps, index, path)?;
                }
            }
            Ok(())
        }
        Step::Read { paths } => {
            for path in paths {
                require_acl(caps, index, path, PathOp::Read)?;
            }
            Ok(())
        }
        Step::Head { path, .. } | Step::Wc { path, .. } | Step::SedPrint { path, .. } => {
            require_acl(caps, index, path, PathOp::Read)
        }
        Step::Diff { left, right } => {
            require_acl(caps, index, left, PathOp::Read)?;
            require_acl(caps, index, right, PathOp::Read)
        }
        Step::List { dir } | Step::Du { dir } | Step::Find { dir, .. } => {
            require_acl(caps, index, dir.as_deref().unwrap_or("."), PathOp::Read)
        }
        Step::Grep { path_glob, .. } => require_acl(
            caps,
            index,
            path_glob.as_deref().unwrap_or("."),
            PathOp::Read,
        ),
        Step::Run { name } => require_acl(caps, index, name, PathOp::Exec),
        Step::Rustc { src } => require_acl(caps, index, src, PathOp::Read),
        Step::Tool { tool, argv, .. } => {
            if let Some((_, path)) = script_of(*tool, argv) {
                require_acl(caps, index, path, PathOp::Exec)?;
            }
            Ok(())
        }
        _ => Ok(()),
    }
}

/// 步骤 → (bash 动词, 参数串)。plan 表与日志共用同一套词。
pub fn describe(step: &Step) -> (String, String) {
    let pair = |verb: &str, arg: &str| (verb.to_string(), arg.to_string());
    match step {
        Step::Write { path, .. } => pair("echo >", path),
        Step::Append { path, .. } => pair("echo >>", path),
        Step::SedSubst { path, from, to, .. } => pair("sed -i", &format!("{path}:{from},{to}")),
        Step::SedInsert { path, after, .. } => pair("sed -i", &format!("{path}:after={after}")),
        Step::Rm { path } => pair("rm", path),
        Step::Touch { path } => pair("touch", path),
        Step::SedInPlace { path, scripts } => {
            pair("sed -i", &format!("{} {path}", scripts.join("; ")))
        }
        Step::SedPrint { path, from, to } => {
            let script = match (*from, *to) {
                (1, u64::MAX) => "p".to_string(),
                (a, b) if a == b => format!("{a}p"),
                (a, b) => format!("{a},{b}p"),
            };
            pair("sed -n", &format!("{script} {path}"))
        }
        Step::Truncate { size, path } => pair("truncate", &format!("-s {size} {path}")),
        Step::Mkdir { path, parents } => pair(
            "mkdir",
            &format!("{}{path}", if *parents { "-p " } else { "" }),
        ),
        Step::Rmdir { path } => pair("rmdir", path),
        Step::Cp { src, dst } => pair("cp", &format!("{src} {dst}")),
        Step::Mv { src, dst } => pair("mv", &format!("{src} {dst}")),
        Step::Read { paths } => pair("cat", &paths.join(" ")),
        Step::Head { path, lines, tail } => pair(
            if *tail { "tail" } else { "head" },
            &format!("-n {lines} {path}"),
        ),
        Step::Wc { path, mode } => pair("wc", &format!("{mode:?} {path}")),
        Step::Diff { left, right } => pair("diff", &format!("{left} {right}")),
        Step::Echo { .. } => pair("echo", ""),
        Step::Redirect {
            path,
            append,
            inner,
        } => {
            let (verb, _) = describe(inner);
            pair(
                &format!("{verb} {}", if *append { ">>" } else { ">" }),
                path,
            )
        }
        Step::Pwd { dir } => pair("pwd", dir),
        Step::List { dir } => pair("ls", dir.as_deref().unwrap_or("")),
        Step::Du { dir } => pair("du", dir.as_deref().unwrap_or("")),
        Step::Find { dir, name } => pair(
            "find",
            &format!(
                "{}{}",
                dir.as_deref().unwrap_or("."),
                name.as_ref()
                    .map(|name| format!(" -name {name}"))
                    .unwrap_or_default()
            ),
        ),
        Step::Pipe {
            source,
            filters,
            tee,
        } => {
            let (verb, arg) = describe(source);
            let mut text = format!("{verb} {arg}");
            for filter in filters {
                text.push_str(" | ");
                text.push_str(&filter_describe(filter));
            }
            if let Some(tee) = tee {
                let flag = if tee.append { "-a " } else { "" };
                text.push_str(&format!(" | tee {flag}{}", tee.paths.join(" ")));
            }
            pair("pipe", &text)
        }
        Step::Grep {
            needle,
            path_glob,
            options,
        } => {
            let mut arg = String::new();
            if options.ignore_case {
                arg.push_str("-i ");
            }
            if options.line_numbers {
                arg.push_str("-n ");
            }
            arg.push_str(needle);
            if let Some(glob) = path_glob {
                arg.push(' ');
                arg.push_str(glob);
            }
            pair("grep", &arg)
        }
        Step::Glob { pattern } => pair("glob", pattern),
        Step::LogQuery { needle, .. } => pair("logq", needle),
        Step::Rustc { src } => pair("rustc", src),
        Step::Run { name } => pair("./", name),
        Step::Start { url } => pair("start", url),
        Step::Tool { tool, argv, .. } => {
            // 跨程序的工具把程序名当动词报（`npm ls` → ("npm", "ls")），
            // 单程序的工具报工具名、参数里含子命令（`git status` → ("git", "status")）。
            let shown = tool.display(argv);
            let rest = if tool.argv_has_program() {
                argv.get(1..).unwrap_or(&[]).join(" ")
            } else {
                argv.join(" ")
            };
            pair(&shown, &rest)
        }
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
            let cond = parse_cond(rest);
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
        // 所有命令行走同一套词法：引号、转义、重定向都只在这里解释。
        let tokens = match crate::shellwords::split(raw) {
            Ok(tokens) => tokens,
            Err(error) => {
                steps.push(unsupported(index, raw, error));
                continue;
            }
        };
        // `sql` 是**子语法**：语句原文交给 `sql_subset`，`'...'` 是 SQL 字符串
        // 字面量而不是 shell 引号（词法器只负责上面的自由 shell 拦截）。
        if let Some(rest) = sql_rest(raw) {
            match parse_sql(rest) {
                Ok(step) => steps.push(under_cwd(step, cwd)),
                Err(error) => steps.push(unsupported(index, raw, error)),
            }
            continue;
        }
        // `cd`/`pwd` 在解析期结算：只改路径前缀，不写世界。
        match cwd_directive(&tokens, cwd) {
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
        // 管道：先按未加引号的 `|` 切段，再逐段解析。
        if tokens
            .iter()
            .any(|token| matches!(token, crate::shellwords::Token::Pipe))
        {
            match parse_pipeline(&tokens) {
                Ok(step) => steps.push(under_cwd(step, cwd)),
                Err(error) => steps.push(unsupported(index, raw, error)),
            }
            continue;
        }
        match parse_action(&tokens) {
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
/// 参数同样来自 [`crate::shellwords`]，所以 `cd "a b"` 指向带空格的目录。
fn cwd_directive(
    tokens: &[crate::shellwords::Token],
    cwd: &mut Cwd,
) -> Option<io::Result<Option<Step>>> {
    use crate::shellwords::Token;
    let Some(Token::Word(verb)) = tokens.first() else {
        return None;
    };
    match verb.as_str() {
        "pwd" => Some(if tokens.len() == 1 {
            Ok(Some(Step::Pwd {
                dir: cwd.display().to_string(),
            }))
        } else {
            Err(invalid("pwd takes no arguments"))
        }),
        "cd" => Some(match &tokens[1..] {
            [] => {
                cwd.change("");
                Ok(None)
            }
            [Token::Word(path)] => {
                cwd.change(path);
                Ok(None)
            }
            _ => Err(invalid("cd takes at most one path")),
        }),
        _ => None,
    }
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
        Step::SedSubst {
            path,
            from,
            to,
            content,
        } => Step::SedSubst {
            path: p(path),
            from,
            to,
            content,
        },
        Step::SedInsert {
            path,
            after,
            content,
        } => Step::SedInsert {
            path: p(path),
            after,
            content,
        },
        Step::Rm { path } => Step::Rm { path: p(path) },
        Step::Touch { path } => Step::Touch { path: p(path) },
        Step::SedInPlace { path, scripts } => Step::SedInPlace {
            path: p(path),
            scripts,
        },
        Step::SedPrint { path, from, to } => Step::SedPrint {
            path: p(path),
            from,
            to,
        },
        Step::Truncate { size, path } => Step::Truncate {
            size,
            path: p(path),
        },
        Step::Mkdir { path, parents } => Step::Mkdir {
            path: p(path),
            parents,
        },
        Step::Rmdir { path } => Step::Rmdir { path: p(path) },
        Step::Cp { src, dst } => Step::Cp {
            src: p(src),
            dst: p(dst),
        },
        Step::Mv { src, dst } => Step::Mv {
            src: p(src),
            dst: p(dst),
        },
        Step::Read { paths } => Step::Read {
            paths: paths.iter().map(|path| p(path.clone())).collect(),
        },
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
        Step::Du { dir } => {
            let dir = match dir {
                Some(dir) => Some(p(dir)),
                None => Some(cwd.prefix.clone()),
            }
            .filter(|dir| !dir.is_empty());
            Step::Du { dir }
        }
        Step::Find { dir, name } => {
            let dir = match dir {
                Some(dir) => Some(p(dir)),
                None => Some(cwd.prefix.clone()),
            }
            .filter(|dir| !dir.is_empty());
            Step::Find { dir, name }
        }
        Step::Redirect {
            path,
            append,
            inner,
        } => Step::Redirect {
            path: p(path),
            append,
            inner: Box::new(under_cwd(*inner, cwd)),
        },
        Step::Pipe {
            source,
            filters,
            tee,
        } => Step::Pipe {
            source: Box::new(under_cwd(*source, cwd)),
            filters,
            tee: tee.as_ref().map(|tee| Tee {
                paths: tee.paths.iter().map(|path| p(path.clone())).collect(),
                append: tee.append,
            }),
        },
        Step::Grep {
            needle,
            path_glob,
            options,
        } => Step::Grep {
            needle,
            path_glob: Some(match path_glob {
                Some(glob) => p(glob),
                None => format!("{}/**", cwd.prefix),
            })
            .filter(|glob| glob != "/**"),
            options,
        },
        Step::Glob { pattern } => Step::Glob {
            pattern: p(pattern),
        },
        Step::Rustc { src } => Step::Rustc { src: p(src) },
        Step::Run { name } => Step::Run { name: p(name) },
        // 外部工具的参数是 pathspec/引用/开关，不做路径改写；工作目录交给影子。
        Step::Tool { tool, argv, .. } => Step::Tool {
            tool,
            argv,
            cwd: cwd.prefix.clone(),
        },
        Step::Start { .. }
        | Step::Echo { .. }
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

/// 条件行同样经词法器：`; then` 先剥掉，剩下的词里 `[`/`]`/`!`/`-e` 才是语法。
fn parse_cond(text: &str) -> io::Result<Cond> {
    let text = text
        .trim()
        .trim_end_matches("; then")
        .trim_end_matches(";then")
        .trim_end_matches(" then")
        .trim();
    let tokens = crate::shellwords::split(text)?;
    let words: Vec<&str> = tokens
        .iter()
        .map(|token| match token {
            crate::shellwords::Token::Word(word) => Ok(word.as_str()),
            _ => Err(invalid(
                "unknown condition; use [ -e path ] / [ ! -e path ]",
            )),
        })
        .collect::<io::Result<_>>()?;
    match words.as_slice() {
        ["[", rest @ .., "]"] if !rest.is_empty() => parse_test_expr(rest),
        ["test", rest @ ..] if !rest.is_empty() => parse_test_expr(rest),
        ["exists", path] => ok_exists(path),
        ["not", "exists", path] => ok_not_exists(path),
        _ => Err(invalid(
            "unknown condition; use [ -e path ] / [ ! -e path ]",
        )),
    }
}

fn parse_test_expr(words: &[&str]) -> io::Result<Cond> {
    match words {
        ["!", "-e" | "-f", path] => ok_not_exists(path),
        ["-e" | "-f", path] => ok_exists(path),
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

/// 一条命令的**唯一**分派口：参数词来自 [`crate::shellwords`]，重定向已剥离。
/// stdout 型动词 + `>`/`>>` 在这之后包成 [`Step::Redirect`]；改世界动词拒绝重定向。
fn parse_action(tokens: &[crate::shellwords::Token]) -> io::Result<Step> {
    let (tokens, redirect) = split_redirect(tokens)?;
    let words = word_args(tokens)?;
    let Some((verb, args)) = words.split_first() else {
        return Err(invalid("unknown intercepted command"));
    };
    let step = parse_verb(verb, args)?;
    match redirect {
        None => Ok(step),
        Some((path, append)) => redirect_step(step, path, append),
    }
}

/// 参数部分只允许普通词；重定向 token 已在 [`split_redirect`] 里拿掉。
fn word_args(tokens: &[crate::shellwords::Token]) -> io::Result<Vec<&str>> {
    tokens
        .iter()
        .map(|token| match token {
            crate::shellwords::Token::Word(word) => Ok(word.as_str()),
            _ => Err(invalid("redirect needs a stdout command")),
        })
        .collect()
}

/// 拆出「参数词 + 可选重定向」。`>`/`>>` 必须是倒数第二个 token，后面恰好一个
/// 词；多个重定向或位置不对都算非法。
fn split_redirect(
    tokens: &[crate::shellwords::Token],
) -> io::Result<(&[crate::shellwords::Token], Option<(String, bool)>)> {
    use crate::shellwords::Token;
    let marks: Vec<usize> = tokens
        .iter()
        .enumerate()
        .filter(|(_, token)| matches!(token, Token::Redirect | Token::RedirectAppend))
        .map(|(index, _)| index)
        .collect();
    let Some(&at) = marks.first() else {
        return Ok((tokens, None));
    };
    if marks.len() > 1 || at == 0 || at + 2 != tokens.len() {
        return Err(invalid("redirect needs one target after the command"));
    }
    let append = matches!(tokens[at], Token::RedirectAppend);
    match &tokens[at + 1] {
        Token::Word(path) if !path.is_empty() => Ok((&tokens[..at], Some((path.clone(), append)))),
        _ => Err(invalid("redirect needs one path")),
    }
}

fn is_stdout_step(step: &Step) -> bool {
    matches!(
        step,
        Step::Echo { .. }
            | Step::Read { .. }
            | Step::Du { .. }
            | Step::Find { .. }
            | Step::Head { .. }
            | Step::Wc { .. }
            | Step::Grep { .. }
            | Step::Glob { .. }
            | Step::Diff { .. }
            | Step::SedPrint { .. }
    )
}

/// `A | B | C`：首段产文本，中间段是过滤器，末段是过滤器或 `tee PATH`。
/// 末段可以带 `>`/`>>`，包住整条管道（与 bash 一样只改去向）。
fn parse_pipeline(tokens: &[crate::shellwords::Token]) -> io::Result<Step> {
    use crate::shellwords::Token;
    let segments: Vec<&[Token]> = tokens.split(|token| matches!(token, Token::Pipe)).collect();
    if segments.iter().any(|segment| segment.is_empty()) {
        return Err(invalid("pipe needs a command on both sides"));
    }
    for segment in &segments[..segments.len() - 1] {
        if segment
            .iter()
            .any(|token| matches!(token, Token::Redirect | Token::RedirectAppend))
        {
            return Err(invalid("redirect inside a pipe stage"));
        }
    }

    let source = parse_action(segments[0])?;
    if !is_stdout_step(&source) {
        return Err(invalid("pipe needs a stdout command on the left"));
    }

    let last = segments[segments.len() - 1];
    let (last_tokens, redirect) = split_redirect(last)?;
    let words = word_args(last_tokens)?;
    let tee = match words.split_first() {
        Some((&"tee", rest)) => {
            let (append, paths) = match rest.split_first() {
                Some((&"-a", paths)) => (true, paths),
                _ => (false, rest),
            };
            if paths.is_empty() {
                return Err(invalid("tee takes at least one path, optionally -a"));
            }
            if paths.iter().any(|path| path.starts_with('-')) {
                return Err(invalid("tee takes paths, optionally -a"));
            }
            Some(Tee {
                paths: paths.iter().map(|path| (*path).to_string()).collect(),
                append,
            })
        }
        _ => None,
    };
    if tee.is_some() && redirect.is_some() {
        return Err(invalid("tee cannot also be redirected"));
    }

    let mut filters = Vec::new();
    for segment in &segments[1..segments.len() - 1] {
        filters.push(parse_filter(segment)?);
    }
    if tee.is_none() {
        filters.push(parse_filter(last_tokens)?);
    }

    let pipe = Step::Pipe {
        source: Box::new(source),
        filters,
        tee,
    };
    match redirect {
        None => Ok(pipe),
        Some((path, append)) => redirect_step(pipe, path, append),
    }
}

/// 管道中间段：只认读 stdin 的形。带文件参数的 `grep PAT f` 不是过滤器，是普通步。
fn parse_filter(tokens: &[crate::shellwords::Token]) -> io::Result<Filter> {
    let words = word_args(tokens)?;
    let Some((verb, args)) = words.split_first() else {
        return Err(invalid("empty pipe stage"));
    };
    match *verb {
        "cat" => match args {
            [] => Ok(Filter::Cat),
            _ => Err(invalid("pipe stage cat takes no path")),
        },
        "grep" => {
            let mut ignore_case = false;
            let mut numbers = false;
            let mut invert = false;
            let mut needle: Option<&str> = None;
            for arg in args {
                match *arg {
                    "-i" => ignore_case = true,
                    "-n" => numbers = true,
                    "-v" => invert = true,
                    other if other.starts_with('-') => {
                        return Err(invalid("grep flag not supported in a pipe"))
                    }
                    other => {
                        if needle.is_some() {
                            return Err(invalid("pipe stage grep takes one pattern"));
                        }
                        needle = Some(other);
                    }
                }
            }
            let Some(needle) = needle else {
                return Err(invalid("grep needs a pattern"));
            };
            Ok(Filter::Grep {
                needle: needle.to_string(),
                ignore_case,
                numbers,
                invert,
            })
        }
        verb @ ("sort" | "uniq") => {
            let mut reverse = false;
            let mut numeric = false;
            let mut count = false;
            for arg in args {
                match (verb, *arg) {
                    ("sort", "-r") => reverse = true,
                    ("sort", "-n") => numeric = true,
                    ("uniq", "-c") => count = true,
                    (_, other) => {
                        return Err(invalid(&format!("{verb} flag not supported: {other}")));
                    }
                }
            }
            if verb == "sort" {
                Ok(Filter::Sort { reverse, numeric })
            } else {
                Ok(Filter::Uniq { count })
            }
        }
        "cut" => {
            let mut delimiter = '\t';
            let mut fields: Option<Vec<usize>> = None;
            let mut at = 0;
            while at < args.len() {
                match args[at] {
                    "-d" => {
                        let value = args
                            .get(at + 1)
                            .ok_or_else(|| invalid("cut -d needs a delimiter"))?;
                        let mut chars = value.chars();
                        let ch = chars
                            .next()
                            .ok_or_else(|| invalid("cut -d needs a delimiter"))?;
                        if chars.next().is_some() {
                            return Err(invalid("cut -d takes a single character"));
                        }
                        delimiter = ch;
                        at += 2;
                    }
                    "-f" => {
                        let value = args
                            .get(at + 1)
                            .ok_or_else(|| invalid("cut -f needs a field list"))?;
                        let mut list = Vec::new();
                        for part in value.split(',') {
                            let field: usize = part
                                .parse()
                                .map_err(|_| invalid("cut -f takes comma-separated numbers"))?;
                            if field == 0 {
                                return Err(invalid("cut fields are 1-based"));
                            }
                            list.push(field);
                        }
                        fields = Some(list);
                        at += 2;
                    }
                    other => return Err(invalid(&format!("cut flag not supported: {other}"))),
                }
            }
            let fields = fields.ok_or_else(|| invalid("cut needs -f"))?;
            Ok(Filter::Cut { delimiter, fields })
        }
        verb @ ("head" | "tail") => {
            let tail = verb == "tail";
            let lines = match args {
                [] => 10,
                ["-n", count] => count
                    .parse()
                    .map_err(|_| invalid("head/tail needs a line count"))?,
                _ => return Err(invalid("head/tail takes -n N")),
            };
            Ok(Filter::Head { lines, tail })
        }
        "wc" => {
            let mode = match args {
                [] => WcMode::All,
                ["-l"] => WcMode::Lines,
                ["-w"] => WcMode::Words,
                ["-c"] => WcMode::Bytes,
                _ => return Err(invalid("wc takes -l, -w or -c")),
            };
            Ok(Filter::Wc { mode })
        }
        _ => Err(invalid(
            "pipe stage must read stdin: cat/grep/sort/uniq/cut/head/tail/wc/tee",
        )),
    }
}

fn filter_describe(filter: &Filter) -> String {
    match filter {
        Filter::Cat => "cat".to_string(),
        Filter::Grep {
            needle,
            ignore_case,
            numbers,
            invert,
        } => {
            let mut text = String::from("grep");
            if *ignore_case {
                text.push_str(" -i");
            }
            if *numbers {
                text.push_str(" -n");
            }
            if *invert {
                text.push_str(" -v");
            }
            text.push(' ');
            text.push_str(needle);
            text
        }
        Filter::Head { lines, tail } => {
            format!("{} -n {lines}", if *tail { "tail" } else { "head" })
        }
        Filter::Wc { mode } => format!(
            "wc {}",
            match mode {
                WcMode::All => "",
                WcMode::Lines => "-l",
                WcMode::Words => "-w",
                WcMode::Bytes => "-c",
            }
        )
        .trim_end()
        .to_string(),
        Filter::Sort { reverse, numeric } => {
            let mut text = String::from("sort");
            if *numeric {
                text.push_str(" -n");
            }
            if *reverse {
                text.push_str(" -r");
            }
            text
        }
        Filter::Uniq { count } => {
            if *count {
                "uniq -c".to_string()
            } else {
                "uniq".to_string()
            }
        }
        Filter::Cut { delimiter, fields } => format!(
            "cut -d {delimiter} -f {}",
            fields
                .iter()
                .map(usize::to_string)
                .collect::<Vec<_>>()
                .join(",")
        ),
    }
}

/// 重定向只改 stdout 去向：stdout 型动词包成 [`Step::Redirect`]，其余拒绝。
fn redirect_step(step: Step, path: String, append: bool) -> io::Result<Step> {
    match &step {
        Step::Echo { .. }
        | Step::Read { .. }
        | Step::Head { .. }
        | Step::Wc { .. }
        | Step::Grep { .. }
        | Step::Glob { .. }
        | Step::Diff { .. }
        | Step::Du { .. }
        | Step::SedPrint { .. }
        | Step::Pipe { .. } => Ok(Step::Redirect {
            path,
            append,
            inner: Box::new(step),
        }),
        _ => Err(invalid("redirect needs a stdout command")),
    }
}

/// 动词分派：参数已经是解好引号的词，所以 `cat "my file.txt"` 是一个参数。
fn parse_verb(verb: &str, args: &[&str]) -> io::Result<Step> {
    // `./NAME`：bash 里跑工作区内产物的写法。只收一个词、不带参数——
    // 带参数就是「给这个程序一个任意 argv」，那已经不是文件操作了。
    if let Some(name) = verb.strip_prefix("./") {
        if name.is_empty() || name.contains('/') || name.contains('\\') {
            return Err(invalid("./NAME runs one workspace binary"));
        }
        if !args.is_empty() {
            return Err(invalid("./NAME takes no arguments"));
        }
        return Ok(Step::Run {
            name: name.to_string(),
        });
    }
    match verb {
        // bash surface → own FS
        "cat" => {
            if args.is_empty() {
                return Err(invalid("cat needs at least one path"));
            }
            Ok(Step::Read {
                paths: args.iter().map(|arg| (*arg).to_string()).collect(),
            })
        }
        "ls" => parse_ls(args),
        "rm" => Ok(Step::Rm {
            path: one_arg(args, "rm")?,
        }),
        "cp" => {
            let (src, dst) = two_args(args, "cp")?;
            Ok(Step::Cp { src, dst })
        }
        "mv" => {
            let (src, dst) = two_args(args, "mv")?;
            Ok(Step::Mv { src, dst })
        }
        "touch" => Ok(Step::Touch {
            path: one_arg(args, "touch")?,
        }),
        "grep" => parse_grep(args),
        "glob" => Ok(Step::Glob {
            pattern: one_arg(args, "glob")?,
        }),
        "du" => match args {
            [] => Ok(Step::Du { dir: None }),
            [arg] if arg.starts_with('-') => Err(invalid("du flags are not intercepted yet")),
            [arg] => Ok(Step::Du {
                dir: Some(arg.to_string()),
            }),
            _ => Err(invalid("du takes at most one path")),
        },
        "find" => parse_find(args),
        "truncate" => parse_truncate(args),
        // logq：现行＝Kernel log 查询（非 timeline×世界 grep）；没有别名，别名就是两个词。
        "logq" => {
            let Some((needle, rest)) = args.split_first() else {
                return Err(invalid("logq needs NEEDLE [FROM [TO]]"));
            };
            let from_seq = match rest.first() {
                None => None,
                Some(text) => Some(parse_u64(text, "logq from")?),
            };
            let to_seq = match rest.get(1) {
                None => None,
                Some(text) => Some(parse_u64(text, "logq to")?),
            };
            if rest.len() > 2 {
                return Err(invalid("logq needs NEEDLE [FROM [TO]]"));
            }
            Ok(Step::LogQuery {
                needle: needle.to_string(),
                from_seq,
                to_seq,
            })
        }
        // reversible extras (no clean bash 1:1；仍拦截自实现)
        "head" | "tail" => parse_head_tail(verb, args),
        "wc" => {
            let mut mode = WcMode::All;
            let mut path: Option<&str> = None;
            for arg in args {
                match *arg {
                    "-l" => mode = WcMode::Lines,
                    "-w" => mode = WcMode::Words,
                    "-c" => mode = WcMode::Bytes,
                    _ if arg.starts_with('-') => return Err(invalid("wc supports only -l/-w/-c")),
                    _ if path.is_none() => path = Some(arg),
                    _ => return Err(invalid("wc needs one path")),
                }
            }
            Ok(Step::Wc {
                path: path
                    .ok_or_else(|| invalid("wc needs one path"))?
                    .to_string(),
                mode,
            })
        }
        "diff" => {
            let (left, right) = two_args(args, "diff")?;
            Ok(Step::Diff { left, right })
        }
        "sed" => parse_sed(args),
        "mkdir" => match args {
            ["-p", path] => Ok(Step::Mkdir {
                path: one_arg(&[*path], "mkdir")?,
                parents: true,
            }),
            _ => Ok(Step::Mkdir {
                path: one_arg(args, "mkdir")?,
                parents: false,
            }),
        },
        "rmdir" => Ok(Step::Rmdir {
            path: one_arg(args, "rmdir")?,
        }),
        "rustc" => Ok(Step::Rustc {
            src: one_arg(args, "rustc")?,
        }),
        "python" | "python3" | "py" | "pip" | "pip3" | "uv" => parse_tool(Tool::Python, verb, args),
        "node" | "npm" | "npx" | "pnpm" => parse_tool(Tool::Node, verb, args),
        "echo" => Ok(echo_step(args)),
        // 世界模型只有 (path, bytes)：mode 位、owner、链接都不在其中，不实现。
        "chmod" | "chown" | "ln" => Err(invalid("not representable: the world is (path, bytes)")),
        // `stat` 的默认输出是 mode/owner/时间戳——世界没有这些位。剩下能给的
        // （字节数、在不在）`wc -c` 与 `ls` 已经给了，编一份假 stat 只会骗脚本。
        "stat" => Err(invalid(
            "stat is not representable: mode/owner/timestamps are not in the world; \
             bytes are `wc -c`, presence is `ls`",
        )),
        "curl" => parse_tool(Tool::Curl, verb, args),
        "start" => Ok(Step::Start {
            url: crate::external::classify_start(
                &args.iter().map(|a| a.to_string()).collect::<Vec<_>>(),
            )?,
        }),
        "git" => parse_tool(Tool::Git, verb, args),
        "cargo" => parse_tool(Tool::Cargo, verb, args),
        "go" => parse_tool(Tool::Go, verb, args),
        "java" | "javac" | "jar" => parse_tool(Tool::Java, verb, args),
        "api" => Err(invalid(
            "api is not an intercepted verb; use External Adapter dialects later",
        )),
        "bash" | "sh" | "zsh" | "wget" | "sudo" => Err(invalid(
            "shell escape rejected; use intercepted bash surface",
        )),
        _ => Err(invalid("unknown intercepted command")),
    }
}

/// `ls [-a] [PATH]`：`-a` 是**空操作**。点开头的名字在路径解析期就被拒绝，
/// 根本进不了世界；删除只是写不可见标记，隐藏文件按设计不可见。
/// 所以 `-a` 不能多看见任何东西，也绝不暴露隐藏文件。
/// `-l` 要 mode/owner/时间，世界模型没有这些位，明确拒绝而不编造。
fn parse_ls(args: &[&str]) -> io::Result<Step> {
    let mut dir: Option<&str> = None;
    for arg in args {
        if arg.starts_with('-') && arg.len() > 1 {
            for flag in arg[1..].chars() {
                match flag {
                    'a' => {}
                    'l' => {
                        return Err(invalid(
                            "ls -l is not representable: the world is (path, bytes)",
                        ))
                    }
                    _ => return Err(invalid("ls supports only -a")),
                }
            }
        } else if dir.is_none() {
            dir = Some(arg);
        } else {
            return Err(invalid("ls takes at most one path"));
        }
    }
    Ok(Step::List {
        dir: dir.map(str::to_string),
    })
}

/// `find [DIR] [-name GLOB]`：只收这两个洞——`-type`/`-maxdepth`/谓词组合
/// 都要真 `find` 的求值器，且世界里的"类型"只有文件。
/// DIR 必须在 `-name` 之前（bash 里 `find -name x` 就是报这个）。
fn parse_find(args: &[&str]) -> io::Result<Step> {
    let mut dir: Option<&str> = None;
    let mut name: Option<&str> = None;
    let mut at = 0;
    while at < args.len() {
        let arg = args[at];
        at += 1;
        if arg == "-name" {
            if name.is_some() {
                return Err(invalid("find -name given twice"));
            }
            if dir.is_none() {
                return Err(invalid(
                    "find needs DIR before -name (paths precede expression)",
                ));
            }
            let glob = args
                .get(at)
                .ok_or_else(|| invalid("find -name needs a glob"))?;
            if glob.is_empty() {
                return Err(invalid("find -name needs a glob"));
            }
            name = Some(glob);
            at += 1;
        } else if arg.starts_with('-') {
            return Err(invalid("find supports only -name GLOB"));
        } else if dir.is_some() {
            return Err(invalid("find takes one path"));
        } else {
            dir = Some(arg);
        }
    }
    Ok(Step::Find {
        dir: dir.map(str::to_string),
        name: name.map(str::to_string),
    })
}

/// 外部工具的唯一解析口：**准入在编译期**。不在表里的，这一行就变成
/// `Unsupported`（F08：[`admit_compiled`] 整段编译失败，不写 denial）。
///
/// `argv` 的形状由 [`Tool::argv_has_program`] 决定：一门工具一个程序时只装子命令，
/// 一门工具跨多个程序时装「程序名 + 参数」。
fn parse_tool(tool: Tool, verb: &str, args: &[&str]) -> io::Result<Step> {
    let mut argv: Vec<String> = Vec::with_capacity(args.len() + 1);
    if tool.argv_has_program() {
        argv.push(verb.to_string());
    }
    argv.extend(args.iter().map(|word| word.to_string()));
    if argv.is_empty() {
        return Err(invalid(&format!("{} needs a subcommand", tool.as_str())));
    }
    tool.admit(&argv)?;
    Ok(Step::Tool {
        tool,
        argv,
        cwd: String::new(),
    })
}

/// `grep [-n] [-i] PATTERN [GLOB]`：开关只收 `-n`/`-i`（可合写，如 `-in`）。
fn parse_grep(args: &[&str]) -> io::Result<Step> {
    let mut options = GrepOptions::default();
    let mut rest: Vec<&str> = Vec::new();
    let mut flags_done = false;
    for arg in args {
        if !flags_done && arg.starts_with('-') && arg.len() > 1 {
            for flag in arg[1..].chars() {
                match flag {
                    'n' => options.line_numbers = true,
                    'i' => options.ignore_case = true,
                    'v' => options.invert = true,
                    // 工作区搜索本来就是递归的：-r/-R 收下即可，不改行为。
                    'r' | 'R' => {}
                    _ => return Err(invalid("grep supports only -n/-i/-v/-r")),
                }
            }
        } else {
            flags_done = true;
            rest.push(arg);
        }
    }
    match rest.as_slice() {
        [needle] if !needle.is_empty() => Ok(Step::Grep {
            needle: needle.to_string(),
            path_glob: None,
            options,
        }),
        [needle, glob] if !needle.is_empty() && !glob.is_empty() => Ok(Step::Grep {
            needle: needle.to_string(),
            path_glob: Some(glob.to_string()),
            options,
        }),
        _ => Err(invalid("grep needs PATTERN [GLOB]")),
    }
}

/// `truncate -s N PATH`：N 是十进制字节数，负数/非数字都是错，不回绕。
fn parse_truncate(args: &[&str]) -> io::Result<Step> {
    let mut size: Option<u64> = None;
    let mut path: Option<&str> = None;
    let mut index = 0;
    while index < args.len() {
        let arg = args[index];
        index += 1;
        if arg == "-s" {
            if size.is_some() {
                return Err(invalid("truncate -s given twice"));
            }
            let text = args
                .get(index)
                .ok_or_else(|| invalid("truncate -s needs a size"))?;
            index += 1;
            size = Some(parse_size(text)?);
        } else if let Some(text) = arg.strip_prefix("-s") {
            if size.is_some() {
                return Err(invalid("truncate -s given twice"));
            }
            size = Some(parse_size(text)?);
        } else if arg.starts_with('-') {
            return Err(invalid("truncate supports only -s N"));
        } else if path.is_none() {
            path = Some(arg);
        } else {
            return Err(invalid("truncate needs one path"));
        }
    }
    let size = size.ok_or_else(|| invalid("truncate needs -s N"))?;
    let path = path.ok_or_else(|| invalid("truncate needs one path"))?;
    if path.is_empty() {
        return Err(invalid("truncate needs one path"));
    }
    Ok(Step::Truncate {
        size,
        path: path.to_string(),
    })
}

fn parse_size(text: &str) -> io::Result<u64> {
    if text.starts_with('-') {
        return Err(invalid("truncate size must not be negative"));
    }
    text.parse::<u64>()
        .map_err(|_| invalid("truncate -s needs a number"))
}

/// `head`/`tail`：`-n N`、`-N` 与路径；其余参数形态一律拒绝。
fn parse_head_tail(verb: &str, args: &[&str]) -> io::Result<Step> {
    let tail = verb == "tail";
    let mut count = 10u64;
    let mut path: Option<&str> = None;
    let mut index = 0;
    while index < args.len() {
        let arg = args[index];
        index += 1;
        if arg == "-n" {
            let number = args
                .get(index)
                .ok_or_else(|| invalid(&format!("{verb} -n needs a number")))?;
            index += 1;
            count = parse_u64(number, &format!("{verb} -n"))?;
        } else if let Some(digits) = arg.strip_prefix('-') {
            count = parse_u64(digits, &format!("{verb} -n"))?;
        } else if path.is_none() {
            path = Some(arg);
        } else {
            return Err(invalid(&format!("{verb} needs one path")));
        }
    }
    Ok(Step::Head {
        path: path
            .ok_or_else(|| invalid(&format!("{verb} needs one path")))?
            .to_string(),
        lines: count,
        tail,
    })
}

/// `sed -i SCRIPT FILE`：FILES 只取最后一个词，其余词按空格拼回 SCRIPT
/// （兼容 `sed -i s/a b/c/ f` 这种未加引号的脚本）。
/// `sed -n` 的地址：只认 `p`、`Np`、`A,Bp`。///
/// 别的写法（正则地址、`d`、多条命令）在解析期就拒：它们要么需要真 sed 的
/// 状态机，要么会写世界，不该混进这条只读命令。
fn parse_print_address(script: &str) -> io::Result<(u64, u64)> {
    let body = script
        .strip_suffix('p')
        .ok_or_else(|| invalid("sed -n supports p, Np and A,Bp"))?
        .trim();
    if body.is_empty() {
        return Ok((1, u64::MAX));
    }
    let number = |text: &str| {
        text.parse::<u64>()
            .map_err(|_| invalid("sed -n supports p, Np and A,Bp"))
    };
    match body.split_once(',') {
        Some((from, to)) => {
            let (from, to) = (number(from.trim())?, number(to.trim())?);
            if from == 0 || to < from {
                return Err(invalid("sed -n range must be N or A,B with A<=B, 1-based"));
            }
            Ok((from, to))
        }
        None => {
            let line = number(body)?;
            if line == 0 {
                return Err(invalid("sed -n range must be N or A,B with A<=B, 1-based"));
            }
            Ok((line, line))
        }
    }
}

fn parse_sed(args: &[&str]) -> io::Result<Step> {
    // `sed -n p FILE`：只读打印。和 `-i` 分开处理，绝不写世界。
    if let Some((flag, rest)) = args.split_first() {
        if *flag == "-n" || flag.starts_with("-n") {
            let Some((file, scripts)) = rest.split_last() else {
                return Err(invalid("sed -n needs SCRIPT FILE"));
            };
            if scripts.is_empty() || file.is_empty() {
                return Err(invalid("sed -n needs SCRIPT FILE"));
            }
            let script = scripts.join(" ");
            let (from, to) = parse_print_address(&script)?;
            return Ok(Step::SedPrint {
                path: (*file).to_string(),
                from,
                to,
            });
        }
    }
    let Some((flag, rest)) = args.split_first() else {
        return Err(invalid("sed needs -i"));
    };
    let inline = flag
        .strip_prefix("-i")
        .ok_or_else(|| invalid("sed needs -i"))?
        .trim();
    let Some((file, script_args)) = rest.split_last() else {
        return Err(invalid("sed -i needs SCRIPT FILE"));
    };
    let mut scripts: Vec<String> = Vec::new();
    if !inline.is_empty() {
        split_scripts(&mut scripts, inline);
    }
    // `-e` 之前（或没有 `-e` 时全部）的散词按空格拼回**一段**脚本：
    // `sed -i s/a b/c/ f` 与 `sed -i 2a X f` 都是这个形状。
    let mut loose: Vec<&str> = Vec::new();
    let mut at = 0;
    while at < script_args.len() {
        if script_args[at] == "-e" {
            let next = script_args
                .get(at + 1)
                .ok_or_else(|| invalid("sed -e needs a script"))?;
            if !loose.is_empty() {
                split_scripts(&mut scripts, &loose.join(" "));
                loose.clear();
            }
            split_scripts(&mut scripts, next);
            at += 2;
        } else {
            loose.push(script_args[at]);
            at += 1;
        }
    }
    if !loose.is_empty() {
        split_scripts(&mut scripts, &loose.join(" "));
    }
    if scripts.is_empty() || file.is_empty() {
        return Err(invalid("sed -i needs SCRIPT FILE"));
    }
    Ok(Step::SedInPlace {
        path: file.to_string(),
        scripts,
    })
}

/// 一条 `-e` 里可以用 `;` 写多条命令，空段丢掉。
fn split_scripts(out: &mut Vec<String>, text: &str) {
    for part in text.split(';') {
        let part = part.trim();
        if !part.is_empty() {
            out.push(part.to_string());
        }
    }
}

/// `echo [-n] ...`：词已解引号，这里只做既有的 `\n`/`\t` 解转义与补换行。
fn echo_step(args: &[&str]) -> Step {
    let (no_newline, rest) = match args.split_first() {
        Some((first, rest)) if *first == "-n" => (true, rest),
        _ => (false, args),
    };
    let mut text = unescape_echo(&rest.join(" "));
    if !no_newline {
        text.push('\n');
    }
    Step::Echo { text }
}

/// `sql` 后面是**子语法原文**：`'...'` 是 SQL 字符串字面量，不是 shell 引号。
fn parse_sql(text: &str) -> io::Result<Step> {
    if text.is_empty() {
        return Err(invalid("sql needs a rewind-safe statement"));
    }
    Ok(Step::SafeSql {
        stmt: crate::sql_subset::parse(text)?,
    })
}

fn sql_rest(raw: &str) -> Option<&str> {
    let rest = raw.strip_prefix("sql")?;
    if rest.is_empty() || rest.starts_with(char::is_whitespace) {
        Some(rest.trim())
    } else {
        None
    }
}

fn one_arg(args: &[&str], verb: &str) -> io::Result<String> {
    match args {
        [arg] if !arg.is_empty() => Ok((*arg).to_string()),
        _ => Err(invalid(&format!("{verb} needs one path"))),
    }
}

fn two_args(args: &[&str], verb: &str) -> io::Result<(String, String)> {
    match args {
        [src, dst] if !src.is_empty() && !dst.is_empty() => {
            Ok(((*src).to_string(), (*dst).to_string()))
        }
        _ => Err(invalid(&format!("{verb} needs src dst"))),
    }
}

/// 脚本型的语言命令在跑之前要先扫一遍：脚本是逃逸口。
///
/// 只扫**能指认出的那个脚本**：`python app.py`、`node app.js`、
/// `uv run [开关] python app.py`。工具自己去发现文件的形态（`node --test`、
/// `uv run pytest`）扫不到——这是已知缺口，写在 [`crate::langrun`] 的文档里。
fn script_of(tool: Tool, argv: &[String]) -> Option<(Lang, &str)> {
    let program = argv.first()?.as_str();
    // 首参是开关时**没有**可指认的脚本：`python -m venv`/`python -c` 的脚本不在 argv
    // 里，`node --test` 由 node 自己发现文件。前者跳过扫描，后者在准入期就拒
    // （见 `classify_script`）——判据是「能不能指认出那个文件」。
    let after_program = |at: usize| -> Option<&str> {
        let word = argv.get(at)?.as_str();
        if word.starts_with('-') {
            None
        } else {
            Some(word)
        }
    };
    match (tool, program) {
        (Tool::Node, "node" | "node.exe") => Some((Lang::Node, after_program(1)?)),
        (Tool::Python, "python" | "python3" | "py") => Some((Lang::Python, after_program(1)?)),
        (Tool::Python, "uv") if argv.get(1).map(String::as_str) == Some("run") => {
            // `uv run python app.py` 与 `uv run app.py` 都要指到那个 .py，不能像原来
            // 那样取「最后一个非开关」——那样 `uv run python app.py x` 会指到 x。
            let words: Vec<&str> = argv
                .iter()
                .skip(2)
                .map(String::as_str)
                .filter(|word| !word.starts_with('-'))
                .collect();
            let script = match words.split_first() {
                Some((first, rest)) if is_python_program(first) => rest.first().copied(),
                Some((first, _)) => Some(*first),
                None => None,
            }?;
            // 只有 `.py` 才是能扫的脚本；`uv run pytest` 这种让工具自己处理。
            script.ends_with(".py").then_some((Lang::Python, script))
        }
        _ => None,
    }
}

/// 这个词是不是 Python 解释器（`uv run` 后面可以跟一个）。
fn is_python_program(word: &str) -> bool {
    matches!(word, "python" | "python3" | "py" | "python.exe")
}

/// 路径是不是依赖树里的（`node_modules/…`）。那是工具链缓存，不是世界内容。
fn in_dependency_tree(path: &str) -> bool {
    let path = path.strip_prefix("./").unwrap_or(path);
    path == "node_modules"
        || path.starts_with("node_modules/")
        || path.starts_with("node_modules\\")
}

/// 扫脚本里的进程逃逸 API；命中就把这一行变成带因由的拒绝。
fn scan_script(
    engine: &mut Engine,
    lang: Lang,
    path: &str,
    index: usize,
) -> Result<(), (usize, io::Error)> {
    let source = match crate::capability::fs_read(engine, path) {
        Ok(source) => source,
        Err(error) => {
            // 读不到也要留痕：与 `rm 不存在` 一致，失败尝试必须进 denial 流。
            let attempt = format!("{} {path}", lang.as_str());
            let seq = engine
                .record_denial(&attempt, &error.to_string())
                .map_err(|e| (index, e))?;
            return Err((index, invalid(&format!("denied at {seq}: {error}"))));
        }
    };
    if let Some((at, token)) = crate::langrun::scan(lang, &source) {
        let attempt = format!("{} {path}", lang.as_str());
        let reason = format!("script escape API at line {at}: {token}");
        let seq = engine
            .record_denial(&attempt, &reason)
            .map_err(|e| (index, e))?;
        return Err((index, invalid(&format!("denied at {seq}: {reason}"))));
    }
    Ok(())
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

fn parse_u64(text: &str, label: &str) -> io::Result<u64> {
    text.parse::<u64>()
        .map_err(|_| invalid(&format!("{label} must be a number")))
}

pub fn run(engine: &mut Engine, caps: &Caps, steps: &[Step]) -> io::Result<RunReport> {
    run_planned(engine, caps, steps, "").map(|(report, _)| report)
}

/// F08：语法／不可表达形状＝**编译失败**。整段不跑、不写 denial；回去重写脚本。
/// 运行期失败（缺文件、缺能力）不在此列。
pub fn admit_compiled(steps: &[Step]) -> io::Result<()> {
    if let Some((line, command, reason)) = first_unsupported(steps) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            format!("compile failed at line {line} ({command}): {reason}; rewrite the script"),
        ));
    }
    Ok(())
}

fn first_unsupported(steps: &[Step]) -> Option<(usize, String, String)> {
    for step in steps {
        match step {
            Step::Unsupported {
                line,
                command,
                reason,
            } => {
                return Some((*line, command.clone(), reason.clone()));
            }
            Step::If {
                then_body,
                else_body,
                ..
            } => {
                if let Some(hit) = first_unsupported(then_body) {
                    return Some(hit);
                }
                if let Some(hit) = first_unsupported(else_body) {
                    return Some(hit);
                }
            }
            Step::Pipe { source, .. } => {
                if let Some(hit) = first_unsupported(std::slice::from_ref(source.as_ref())) {
                    return Some(hit);
                }
            }
            Step::Redirect { inner, .. } => {
                if let Some(hit) = first_unsupported(std::slice::from_ref(inner.as_ref())) {
                    return Some(hit);
                }
            }
            _ => {}
        }
    }
    None
}

/// 同 [`run`]，并返回本次执行配发的**原子调用 id**（`{plan_id}:{ordinal}`），
/// 供 [`crate::plan::PlanMap`] 归属；执行 seq 只留在链里，不进映射。
pub fn run_planned(
    engine: &mut Engine,
    caps: &Caps,
    steps: &[Step],
    plan_id: &str,
) -> io::Result<(RunReport, Vec<String>)> {
    // 编译不过＝整段失败：不执行前缀、不产 denial（F08）。
    if let Err(error) = admit_compiled(steps) {
        return Ok((
            RunReport {
                ok: false,
                stopped_at: Some(0),
                log: vec![format!("error\t{error}")],
            },
            Vec::new(),
        ));
    }
    let mut log = Vec::new();
    let mut calls = Vec::new();
    let mut ordinal = 0u64;
    let outcome = run_steps(
        engine,
        caps,
        steps,
        &mut log,
        0,
        plan_id,
        &mut ordinal,
        &mut calls,
    );
    match outcome {
        Ok(()) => Ok((
            RunReport {
                ok: true,
                stopped_at: None,
                log,
            },
            calls,
        )),
        Err((index, error)) => {
            // 能力门拒了也要留痕（ADR-0025：「拒绝不静默丢弃」）。静默拒绝会让人
            // 只看日志时以为脚本什么都没发生，而它明明被拦了一次。
            if error.kind() == io::ErrorKind::PermissionDenied {
                let attempt = steps
                    .get(index)
                    .map(|step| describe(step).0)
                    .unwrap_or_else(|| "?".to_string());
                let _ = engine.record_denial(&attempt, &error.to_string());
            }
            // 失败行要能自己说明白：哪个动词、哪个路径。宿主给的原文是本地化的
            // （Windows 中文是「系统找不到指定的文件」），路径才是稳定的那一半。
            let (verb, target) = steps
                .get(index)
                .map(describe)
                .unwrap_or_else(|| ("?".to_string(), String::new()));
            let error = if !target.is_empty() && !error.to_string().contains(&target) {
                io::Error::new(error.kind(), format!("{verb} {target}: {error}"))
            } else {
                error
            };
            log.push(format!("error\t{error}"));
            Ok((
                RunReport {
                    ok: false,
                    stopped_at: Some(index),
                    log,
                },
                calls,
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
    plan_id: &str,
    ordinal: &mut u64,
    calls: &mut Vec<String>,
) -> Result<(), (usize, io::Error)> {
    for (offset, step) in steps.iter().enumerate() {
        let index = base + offset;
        *ordinal += 1;
        // 分解器配发的 id：失败也算一次 forward，故先记后执行。
        calls.push(format!("{plan_id}:{ordinal}"));
        require_step_acl(caps, index, step)?;
        match step {
            Step::Write { path, .. } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("write\t{path}\t{seq}"));
            }
            Step::Append { path, .. } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("append\t{path}\t{seq}"));
            }
            Step::Redirect {
                path,
                append,
                inner,
            } => {
                let text = stdout_for_redirect(engine, caps, index, inner)?;
                // stdout 只改去向：把命令文本包成 Write/Append，再照常入链。
                let target = if *append {
                    Step::Append {
                        path: path.clone(),
                        content: text,
                    }
                } else {
                    Step::Write {
                        path: path.clone(),
                        content: text,
                    }
                };
                let seq = exec_substituted(engine, caps, index, &target)?;
                log.push(format!(
                    "{}\t{path}\t{seq}",
                    if *append { "append" } else { "write" }
                ));
            }
            Step::Pipe {
                source,
                filters,
                tee,
            } => {
                require_fs(caps, index)?;
                let text = pipe_text(engine, caps, index, source, filters)?;
                if let Some(tee) = tee {
                    let bytes = text.clone().into_bytes();
                    for path in &tee.paths {
                        // bash 的 `tee -a`/`>>` 遇到不存在的文件是**创建**，不是报错。
                        let exists = engine.workspace().exists_file(path).unwrap_or(false);
                        let command = if tee.append && exists {
                            StoredEvent::append_redirect(path.clone(), bytes.clone())
                        } else {
                            StoredEvent::redirect(path.clone(), bytes.clone())
                        };
                        let seq = engine.execute(command).map_err(|e| (index, e))?;
                        log.push(format!("tee\t{path}\t{seq}"));
                    }
                }
                log.push(format!("pipe\t{}", text.replace('\n', "\\n")));
            }
            Step::SedSubst { path, from, to, .. } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("edit\t{path}\t{from}\t{to}\t{seq}"));
            }
            Step::SedInsert { path, after, .. } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("insert\t{path}\t{after}\t{seq}"));
            }
            Step::Rm { path } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("rm\t{path}\t{seq}"));
            }
            Step::Touch { path } => {
                require_fs(caps, index)?;
                if capability::fs_exists(engine, path).map_err(|e| (index, e))? {
                    log.push(format!("touch\t{path}\tnoop"));
                } else {
                    let seq = exec_substituted(engine, caps, index, step)?;
                    log.push(format!("touch\t{path}\t{seq}"));
                }
            }
            Step::SedInPlace { path, scripts } => {
                require_fs(caps, index)?;
                // 顺序执行：后一条看得到前一条的结果（`sed -i -e a -e b` 就是这个语义）。
                for script in scripts {
                    let commands = crate::sedscript::commands(engine.workspace(), path, script)
                        .map_err(|e| (index, e))?;
                    for command in commands {
                        engine.execute(command).map_err(|e| (index, e))?;
                    }
                }
                log.push(format!("sed\t{path}\t{}", scripts.join("; ")));
            }
            Step::SedPrint { path, from, to } => {
                require_fs(caps, index)?;
                let body = process_read(engine, caps, index, path)?;
                let selected = select_lines(&body, *from, *to);
                log_read(
                    engine,
                    &format!("sed -n:{path}"),
                    &format!("lines={}", selected.len()),
                )
                .map_err(|e| (index, e))?;
                log.push(format!("sed -n\t{path}\tlines={}", selected.len()));
            }
            Step::Truncate { size, path } => {
                require_fs(caps, index)?;
                // 前像决定逆元：引擎用 `redirect` 自己从 pre-image 算 backward。
                let prior = engine
                    .workspace()
                    .read_bytes(path)
                    .map_err(|e| (index, e))?;
                let take = usize::try_from(*size)
                    .map_err(|_| (index, invalid("truncate size does not fit memory")))?;
                let next = if prior.len() >= take {
                    prior[..take].to_vec()
                } else {
                    let mut padded = prior;
                    padded.resize(take, 0);
                    padded
                };
                let seq = engine
                    .execute(StoredEvent::redirect(path, next))
                    .map_err(|e| (index, e))?;
                log.push(format!("truncate\t{path}\t{size}\t{seq}"));
            }
            Step::Mkdir { path, parents } => {
                if *parents {
                    // `mkdir -p`：逐级建，已存在的跳过。每一级各是一条 mkdir，
                    // 也就各有一条逆元；撤销时按 seq 逆序退，和 bash 里看到的一样。
                    require_fs(caps, index)?;
                    let mut prefix = String::new();
                    for part in path.split('/').filter(|part| !part.is_empty()) {
                        if !prefix.is_empty() {
                            prefix.push('/');
                        }
                        prefix.push_str(part);
                        let on_disk = engine
                            .workspace()
                            .root()
                            .join(prefix.split('/').collect::<std::path::PathBuf>());
                        if on_disk.is_dir() {
                            continue;
                        }
                        let seq = engine
                            .execute(StoredEvent::mkdir(prefix.clone()))
                            .map_err(|e| (index, e))?;
                        log.push(format!("mkdir\t{prefix}\t{seq}"));
                    }
                } else {
                    let seq = exec_substituted(engine, caps, index, step)?;
                    log.push(format!("mkdir\t{path}\t{seq}"));
                }
            }
            Step::Rmdir { path } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("rmdir\t{path}\t{seq}"));
            }
            Step::Cp { src, dst } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("cp\t{src}\t{dst}\t{seq}"));
            }
            Step::Mv { src, dst } => {
                let seq = exec_substituted(engine, caps, index, step)?;
                log.push(format!("mv\t{src}\t{dst}\t{seq}"));
            }
            Step::Read { paths } => {
                require_fs(caps, index)?;
                for path in paths {
                    let body = process_read(engine, caps, index, path)?;
                    log.push(format!("cat\t{path}\t{}", body.replace('\n', "\\n")));
                    log_read(engine, path, &body).map_err(|e| (index, e))?;
                }
            }
            Step::Pwd { dir } => {
                log.push(format!("pwd\t{dir}"));
            }
            Step::Echo { text } => {
                log.push(format!("echo\t{}", text.replace('\n', "\\n")));
            }
            Step::Head { path, lines, tail } => {
                require_fs(caps, index)?;
                let body = process_read(engine, caps, index, path)?;
                let all: Vec<&str> = body.lines().collect();
                let count = (*lines as usize).min(all.len());
                let picked = if *tail {
                    &all[all.len() - count..]
                } else {
                    &all[..count]
                };
                log.push(format!(
                    "{}\t{path}\t{}",
                    if *tail { "tail" } else { "head" },
                    picked.join("\\n")
                ));
                log_read(
                    engine,
                    &format!("{}:{path}", if *tail { "tail" } else { "head" }),
                    &picked.join("\n"),
                )
                .map_err(|e| (index, e))?;
            }
            Step::Wc { path, mode } => {
                require_fs(caps, index)?;
                let body = process_read(engine, caps, index, path)?;
                let rendered = wc_counts(&body, *mode);
                log.push(format!("wc\t{path}\t{rendered}"));
                log_read(engine, &format!("wc:{path}"), &rendered).map_err(|e| (index, e))?;
            }
            Step::Diff { left, right } => {
                require_fs(caps, index)?;
                let a = process_read(engine, caps, index, left)?;
                let b = process_read(engine, caps, index, right)?;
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
                let paths =
                    capability::fs_list_under(engine, dir.as_deref()).map_err(|e| (index, e))?;
                log.push(format!("ls\t{}", paths.join(",")));
                log_read(
                    engine,
                    &format!("ls:{}", dir.as_deref().unwrap_or(".")),
                    &paths.join(","),
                )
                .map_err(|e| (index, e))?;
            }
            Step::Du { dir } => {
                require_fs(caps, index)?;
                let (rows, total) = du_rows(engine, dir.as_deref()).map_err(|e| (index, e))?;
                let mut rendered = String::new();
                for (path, size) in &rows {
                    log.push(format!("du\t{path}\t{size}"));
                    rendered.push_str(&format!("{size}\t{path}\n"));
                }
                log.push(format!("du\ttotal\t{total}"));
                rendered.push_str(&format!("total\t{total}\n"));
                log_read(
                    engine,
                    &format!("du:{}", dir.as_deref().unwrap_or(".")),
                    &rendered,
                )
                .map_err(|e| (index, e))?;
            }
            Step::Find { dir, name } => {
                require_fs(caps, index)?;
                // `find .` 与 `find` 都等于"从根开始"；`./sub` 按 `sub` 定位，
                // 但输出仍照原样带前缀（bash 就是把给的前缀原样拼回去）。
                let shown = dir.as_deref().map(|dir| dir.trim_end_matches('/'));
                let shown = shown.filter(|dir| !dir.is_empty()).unwrap_or(".");
                let scope = shown.strip_prefix("./").unwrap_or(shown);
                let scope = if scope.is_empty() || scope == "." {
                    None
                } else {
                    Some(scope)
                };
                let paths = capability::fs_list_under(engine, scope).map_err(|e| (index, e))?;
                // `fs_list_under` 给出的就是带前缀的路径；bash 只在给的前缀是 `.`
                // （或省略）时才在前面加 `./`，`find ./sub` 也是这个形状。
                let dot_prefixed = scope.is_none() || shown.starts_with("./");
                let mut found: Vec<String> = Vec::new();
                for path in paths {
                    if let Some(glob) = name {
                        let base = path.rsplit('/').next().unwrap_or(path.as_str());
                        if !crate::search::glob_match(glob, base) {
                            continue;
                        }
                    }
                    if dot_prefixed {
                        found.push(format!("./{path}"));
                    } else {
                        found.push(path);
                    }
                }
                found.sort();
                let label = match name {
                    Some(glob) => format!("{shown} -name {glob}"),
                    None => shown.to_string(),
                };
                log.push(format!("find\t{label}\t{}", found.join(",")));
                log_read(engine, &format!("find:{label}"), &found.join("\n"))
                    .map_err(|e| (index, e))?;
            }

            Step::Grep {
                needle,
                path_glob,
                options,
            } => {
                require_fs(caps, index)?;
                let hits = crate::search::grep_workspace(
                    engine.workspace(),
                    needle,
                    path_glob.as_deref(),
                    *options,
                )
                .map_err(|e| (index, e))?;
                let hits: Vec<_> = hits
                    .into_iter()
                    .filter(|h| crate::secret::include_path_in_scan(caps, &h.path))
                    .collect();
                log_read(
                    engine,
                    &format!("grep:{needle}"),
                    &format!("hits={}", hits.len()),
                )
                .map_err(|e| (index, e))?;
                if hits.is_empty() {
                    log.push(format!("grep\t{needle}\thits=0"));
                } else {
                    for h in hits {
                        log.push(format!(
                            "grep\t{needle}\t{}",
                            h.render(options.line_numbers).replace('\t', "\\t")
                        ));
                    }
                }
            }
            Step::Glob { pattern } => {
                require_fs(caps, index)?;
                let paths = crate::search::glob_workspace(engine.workspace(), pattern)
                    .map_err(|e| (index, e))?;
                let paths: Vec<_> = paths
                    .into_iter()
                    .filter(|p| crate::secret::include_path_in_scan(caps, p))
                    .collect();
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
                let (rendered, _outcome) = run_rustc(engine, src).map_err(|e| (index, e))?;
                log.push(format!("rustc\t{src}\t{}", rendered.replace('\n', "\\n")));
            }
            Step::Run { name } => {
                // `./NAME` 起的是一个进程，不是编译：产物可能来自 rustc，也可能来自
                // `go build`。所以门是 `Exec`；编译那一步（`rustc`）才要 `Rust`。
                require_exec(caps, index)?;
                let (rendered, _outcome) = run_bin(engine, name).map_err(|e| (index, e))?;
                log.push(format!("./{name}\t{}", rendered.replace('\n', "\\n")));
            }
            Step::Start { url } => {
                // 开浏览器＝起一个进程，所以先要 `Exec`。界面不写世界，只落一条事件。
                require_exec(caps, index)?;
                // 但目标是外部主机时，机器真的发了 DNS 与请求：那是出站，和 `curl`
                // 同一道门。回环（本地 dev server）不算出站，别让前端开发每次授权。
                if crate::external::needs_network_start(url) {
                    require_net_for_browser(caps, index)?;
                }
                crate::external::run_start(url).map_err(|e| (index, e))?;
                let seq = engine
                    .event(EventKind::External, "ui/open", url)
                    .map_err(|e| (index, e))?;
                log.push(format!("start\t{url}\tseq={seq}"));
            }
            Step::Tool { tool, argv, cwd } => {
                require_fs(caps, index)?;
                // 脚本型命令先扫逃逸 API：脚本能起任意进程，跑起来就晚了。
                if let Some((lang, path)) = script_of(*tool, argv) {
                    require_exec(caps, index)?;
                    // 依赖树不是世界内容，在缓存里（见 `external::deps_dir`）：那里的
                    // 代码成千上万、每次安装都可能变，也没有前像可比。世界自己写了
                    // 同名路径照样要扫——那才是该看的东西。
                    let from_cache = in_dependency_tree(path)
                        && !capability::fs_exists(engine, path).map_err(|error| (index, error))?;
                    if !from_cache {
                        scan_script(engine, lang, path, index)?;
                    }
                }
                if tool.needs_network(argv) {
                    require_net(caps, index)?;
                }
                // 远端历史被重写/删掉，我们这边没有逆元：0034 五步那一层的东西。
                // 在批准面落地之前一律拒，并且留痕——不能既没有逆元、又悄悄放过去。
                if let Some(reason) = tool.destructive(argv) {
                    let attempt = format!("{} {}", tool.display(argv), argv.join(" "));
                    let seq = engine
                        .record_denial(&attempt, reason)
                        .map_err(|e| (index, e))?;
                    return Err((index, invalid(&format!("denied at {seq}: {reason}"))));
                }
                match tool.run(engine, argv, cwd) {
                    Ok(outcome) => {
                        // 出站的每次一条 `external` 事件：目标、摘要、长度，不记内容。
                        // 网络的关键不是拦住它，而是**每次都能说出发生了什么**。
                        //
                        // 「长度」要说清是哪一份：`-o`/`-O` 时正文落在文件里，stdout 是
                        // 空的，那时只报「合并了几个文件」；报一个 0 字节等于说「什么都没拿到」。
                        if let Some(target) = tool.egress_target(argv) {
                            let stdout_len = outcome.text.len();
                            let payload = if stdout_len == 0 {
                                format!("{target}\t0 bytes stdout\t{} merged", outcome.merged)
                            } else {
                                let digest = crate::sha256::hex(outcome.text.as_bytes());
                                format!(
                                    "{target}\t{}\t{stdout_len} bytes stdout, {} merged",
                                    &digest[..16],
                                    outcome.merged
                                )
                            };
                            let seq = engine
                                .event(EventKind::External, "net/get", &payload)
                                .map_err(|e| (index, e))?;
                            log.push(format!(
                                "net\t{target}\tstdout={stdout_len}\tmerged={}\tseq={seq}",
                                outcome.merged
                            ));
                        }
                        log.push(format!(
                            "{}\t{}\tmerged={}",
                            tool.display(argv),
                            argv.join(" "),
                            outcome.merged
                        ));
                        let text = outcome.text.trim_end();
                        if !text.is_empty() {
                            log.push(text.to_string());
                        }
                    }
                    Err(error) => {
                        let attempt = format!("{} {}", tool.display(argv), argv.join(" "));
                        let seq = engine
                            .record_denial(&attempt, &error.to_string())
                            .map_err(|e| (index, e))?;
                        return Err((index, invalid(&format!("denied at {seq}: {error}"))));
                    }
                }
            }
            Step::SafeSql { stmt } => {
                require_sql(caps, index)?;
                let seq = engine.exec_safe_sql(stmt, None).map_err(|e| (index, e))?;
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
                // 正常路径应在 [`admit_compiled`] 拦下；此处不写 denial（F08）。
                return Err((
                    index,
                    invalid(&format!(
                        "line {line}: compile failed ({command}): {reason}; rewrite the script"
                    )),
                ));
            }
            Step::If {
                cond,
                then_body,
                else_body,
            } => {
                let pass = eval_cond(engine, cond).map_err(|e| (index, e))?;
                log.push(format!("if\t{}\t{pass}", cond_label(cond)));
                if pass {
                    run_steps(engine, caps, then_body, log, index, plan_id, ordinal, calls)?;
                } else {
                    run_steps(engine, caps, else_body, log, index, plan_id, ordinal, calls)?;
                }
            }
        }
    }
    Ok(())
}

/// `du` 的行数据：可见文件按路径排序，外加合计。
fn du_rows(engine: &Engine, dir: Option<&str>) -> io::Result<(Vec<(String, u64)>, u64)> {
    let mut rows: Vec<(String, u64)> = Vec::new();
    for path in capability::fs_list_under(engine, dir)? {
        let bytes = engine.workspace().read_bytes(&path)?;
        rows.push((path, bytes.len() as u64));
    }
    rows.sort_by(|left, right| left.0.cmp(&right.0));
    let total: u64 = rows.iter().map(|(_, size)| *size).sum();
    Ok((rows, total))
}

/// `du` 的 stdout 形状：每行 `<size>\t<path>`，末行合计。
fn du_render(engine: &Engine, dir: Option<&str>) -> io::Result<String> {
    let (rows, total) = du_rows(engine, dir)?;
    let mut rendered = String::new();
    for (path, size) in &rows {
        rendered.push_str(&format!("{size}\t{path}\n"));
    }
    rendered.push_str(&format!("total\t{total}\n"));
    Ok(rendered)
}

/// 管道求值：首段产文本，过滤器逐级变换。
fn pipe_text(
    engine: &mut Engine,
    caps: &Caps,
    index: usize,
    source: &Step,
    filters: &[Filter],
) -> Result<String, (usize, io::Error)> {
    let mut text = stdout_for_redirect(engine, caps, index, source)?;
    for filter in filters {
        text = apply_filter(engine, caps, index, filter, &text)?;
    }
    Ok(text)
}

/// 重定向时命令的 stdout 文本：只读证据照样入链，只是不落 log。
fn stdout_for_redirect(
    engine: &mut Engine,
    caps: &Caps,
    index: usize,
    step: &Step,
) -> Result<String, (usize, io::Error)> {
    match step {
        Step::Echo { text } => Ok(text.clone()),
        Step::Read { paths } => {
            let mut out = String::new();
            for path in paths {
                let body = process_read(engine, caps, index, path)?;
                log_read(engine, path, &body).map_err(|e| (index, e))?;
                out.push_str(&body);
            }
            Ok(out)
        }
        Step::Head { path, lines, tail } => {
            let body = process_read(engine, caps, index, path)?;
            let all: Vec<&str> = body.lines().collect();
            let count = (*lines as usize).min(all.len());
            let picked = if *tail {
                &all[all.len() - count..]
            } else {
                &all[..count]
            };
            let label = if *tail { "tail" } else { "head" };
            log_read(engine, &format!("{label}:{path}"), &picked.join("\n"))
                .map_err(|e| (index, e))?;
            Ok(join_lines(picked))
        }
        Step::Wc { path, mode } => {
            let body = process_read(engine, caps, index, path)?;
            let rendered = wc_counts(&body, *mode);
            log_read(engine, &format!("wc:{path}"), &rendered).map_err(|e| (index, e))?;
            // GNU 的形状：数字在前，文件名在后（单文件不补齐）。
            Ok(format!("{rendered} {path}\n"))
        }
        Step::Grep {
            needle,
            path_glob,
            options,
        } => {
            let hits = crate::search::grep_workspace(
                engine.workspace(),
                needle,
                path_glob.as_deref(),
                *options,
            )
            .map_err(|e| (index, e))?;
            let hits: Vec<_> = hits
                .into_iter()
                .filter(|h| crate::secret::include_path_in_scan(caps, &h.path))
                .collect();
            log_read(
                engine,
                &format!("grep:{needle}"),
                &format!("hits={}", hits.len()),
            )
            .map_err(|e| (index, e))?;
            let mut text = String::new();
            for hit in &hits {
                text.push_str(&format!("{}\n", hit.render(options.line_numbers)));
            }
            Ok(text)
        }
        Step::Glob { pattern } => {
            let paths = crate::search::glob_workspace(engine.workspace(), pattern)
                .map_err(|e| (index, e))?;
            let paths: Vec<_> = paths
                .into_iter()
                .filter(|p| crate::secret::include_path_in_scan(caps, p))
                .collect();
            log_read(engine, &format!("glob:{pattern}"), &paths.join(","))
                .map_err(|e| (index, e))?;
            Ok(join_lines(&paths))
        }
        Step::Diff { left, right } => {
            let a = process_read(engine, caps, index, left)?;
            let b = process_read(engine, caps, index, right)?;
            log_read(engine, &format!("diff:{left}"), &a).map_err(|e| (index, e))?;
            log_read(engine, &format!("diff:{right}"), &b).map_err(|e| (index, e))?;
            let al: Vec<&str> = a.lines().collect();
            let bl: Vec<&str> = b.lines().collect();
            let mut text = String::new();
            for i in 0..al.len().max(bl.len()) {
                let x = al.get(i).copied().unwrap_or("");
                let y = bl.get(i).copied().unwrap_or("");
                if al.get(i) != bl.get(i) {
                    text.push_str(&format!("{}\t<{x}\t>{y}\n", i + 1));
                }
            }
            if text.is_empty() {
                text.push_str("identical\n");
            }
            Ok(text)
        }
        Step::Pipe {
            source, filters, ..
        } => pipe_text(engine, caps, index, source, filters),
        // `sed -n 2,3p f > out.txt`：bash 里这就是把选中的行写到文件。
        Step::SedPrint { path, from, to } => {
            let body = process_read(engine, caps, index, path)?;
            let picked = select_lines(&body, *from, *to);
            log_read(
                engine,
                &format!("sed -n:{path}"),
                &format!("lines={}", picked.len()),
            )
            .map_err(|e| (index, e))?;
            Ok(join_lines(&picked))
        }
        Step::Du { dir } => {
            let rendered = du_render(engine, dir.as_deref()).map_err(|e| (index, e))?;
            log_read(
                engine,
                &format!("du:{}", dir.as_deref().unwrap_or(".")),
                &rendered,
            )
            .map_err(|e| (index, e))?;
            Ok(rendered)
        }
        _ => Err((index, invalid("redirect needs a stdout command"))),
    }
}

/// 管道一级：纯文本变换，读也照样写 `read/1` 证据行。
fn apply_filter(
    engine: &mut Engine,
    _caps: &Caps,
    index: usize,
    filter: &Filter,
    text: &str,
) -> Result<String, (usize, io::Error)> {
    match filter {
        Filter::Cat => Ok(text.to_string()),
        Filter::Grep {
            needle,
            ignore_case,
            numbers,
            invert,
        } => {
            let hits = crate::search::grep_text_with(needle, text, *ignore_case, *invert);
            log_read(
                engine,
                &format!("grep-stdin:{needle}"),
                &format!("hits={}", hits.len()),
            )
            .map_err(|e| (index, e))?;
            let mut out = String::new();
            for (line, body) in hits {
                if *numbers {
                    out.push_str(&format!("{line}:{body}\n"));
                } else {
                    out.push_str(&format!("{body}\n"));
                }
            }
            Ok(out)
        }
        Filter::Head { lines, tail } => {
            let all: Vec<&str> = text.lines().collect();
            let count = (*lines as usize).min(all.len());
            let picked = if *tail {
                &all[all.len() - count..]
            } else {
                &all[..count]
            };
            let label = if *tail { "tail" } else { "head" };
            log_read(engine, &format!("{label}-stdin"), &picked.join("\n"))
                .map_err(|e| (index, e))?;
            Ok(join_lines(picked))
        }
        Filter::Sort { reverse, numeric } => {
            let mut lines: Vec<&str> = text.lines().collect();
            if *numeric {
                lines.sort_by(|left, right| compare_numbers(left, right));
            } else {
                lines.sort_unstable();
            }
            if *reverse {
                lines.reverse();
            }
            log_read(engine, "sort-stdin", &format!("lines={}", lines.len()))
                .map_err(|e| (index, e))?;
            Ok(join_lines(&lines))
        }
        Filter::Uniq { count } => {
            // 和 bash 一样：只吞**相邻**重复。
            let mut groups: Vec<(&str, usize)> = Vec::new();
            for line in text.lines() {
                match groups.last_mut() {
                    Some((seen, n)) if *seen == line => *n += 1,
                    _ => groups.push((line, 1)),
                }
            }
            let mut out = String::new();
            for (line, n) in &groups {
                if *count {
                    out.push_str(&format!("{n:>7} {line}\n"));
                } else {
                    out.push_str(&format!("{line}\n"));
                }
            }
            log_read(engine, "uniq-stdin", &format!("groups={}", groups.len()))
                .map_err(|e| (index, e))?;
            Ok(out)
        }
        Filter::Cut { delimiter, fields } => {
            let mut out = String::new();
            for line in text.lines() {
                let parts: Vec<&str> = line.split(*delimiter).collect();
                // bash：没有分隔符的行原样输出，不做填充。
                if parts.len() == 1 {
                    out.push_str(line);
                    out.push('\n');
                    continue;
                }
                let picked: Vec<&str> = fields
                    .iter()
                    .filter_map(|field| parts.get(field - 1).copied())
                    .collect();
                out.push_str(&picked.join(&delimiter.to_string()));
                out.push('\n');
            }
            log_read(
                engine,
                "cut-stdin",
                &format!("lines={}", text.lines().count()),
            )
            .map_err(|e| (index, e))?;
            Ok(out)
        }
        Filter::Wc { mode } => {
            let rendered = wc_counts(&text, *mode);
            log_read(engine, "wc-stdin", &rendered).map_err(|e| (index, e))?;
            Ok(format!("{rendered}\n"))
        }
    }
}

/// `wc` 的计数文本：GNU 的列序（行、词、字节），`-l/-w/-c` 只留一列。
fn wc_counts(body: &str, mode: WcMode) -> String {
    let lines = body.lines().count();
    let words = body.split_whitespace().count();
    let bytes = body.len();
    match mode {
        WcMode::All => format!("{lines} {words} {bytes}"),
        WcMode::Lines => format!("{lines}"),
        WcMode::Words => format!("{words}"),
        WcMode::Bytes => format!("{bytes}"),
    }
}

/// `sort -n`：按行首数值比，都不是数值时退回字节序（和 `sort -n` 的宽容一致）。
fn compare_numbers(left: &str, right: &str) -> std::cmp::Ordering {
    // bash 的 `sort -n` 认行首数字前缀（`1,alpha` 的值是 1），不是整行一个数。
    let parse = |text: &str| {
        let trimmed = text.trim_start();
        let mut prefix = String::new();
        for (at, ch) in trimmed.char_indices() {
            let allowed = ch.is_ascii_digit()
                || (ch == '.' && !prefix.contains('.'))
                || ((ch == '-' || ch == '+') && at == 0);
            if !allowed {
                break;
            }
            prefix.push(ch);
        }
        prefix.parse::<f64>().ok()
    };
    match (parse(left), parse(right)) {
        (Some(a), Some(b)) => a
            .partial_cmp(&b)
            .unwrap_or(std::cmp::Ordering::Equal)
            .then_with(|| left.cmp(right)),
        _ => left.cmp(right),
    }
}

/// `sed -n A,Bp` 选行：`from`/`to` 是 1 起的闭区间，`to == u64::MAX` 表示到尾。
fn select_lines(body: &str, from: u64, to: u64) -> Vec<&str> {
    body.lines()
        .enumerate()
        .filter(|(at, _)| {
            let line = (*at as u64) + 1;
            line >= from && line <= to
        })
        .map(|(_, text)| text)
        .collect()
}

/// 逐行文本：空则空串，非空则每行一个换行（bash 的 stdout 形状）。
fn join_lines<T: AsRef<str>>(lines: &[T]) -> String {
    if lines.is_empty() {
        return String::new();
    }
    let rows: Vec<&str> = lines.iter().map(AsRef::as_ref).collect();
    format!("{}\n", rows.join("\n"))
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

fn require_net(caps: &Caps, index: usize) -> Result<(), (usize, io::Error)> {
    if caps.allows(Capability::Net) {
        Ok(())
    } else {
        Err((
            index,
            io::Error::new(
                io::ErrorKind::PermissionDenied,
                "capability net not open: outbound calls need a grant",
            ),
        ))
    }
}

/// 浏览器开一个外部地址：那是一次出站。回环地址走的是 `Exec` 那道门，不到这里来。
fn require_net_for_browser(caps: &Caps, index: usize) -> Result<(), (usize, io::Error)> {
    if caps.allows(Capability::Net) {
        Ok(())
    } else {
        Err((
            index,
            io::Error::new(
                io::ErrorKind::PermissionDenied,
                "capability net not open: an outside URL is an outbound call; loopback is not",
            ),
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

fn run_rustc(engine: &mut Engine, src: &str) -> io::Result<(String, crate::external::ToolOutcome)> {
    validate_workspace_rel(src)?;
    if !src.ends_with(".rs") {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "rustc needs a .rs path",
        ));
    }
    if !capability::fs_exists(engine, src)? {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("missing source {src}"),
        ));
    }
    let stem = std::path::Path::new(src)
        .file_stem()
        .and_then(|s| s.to_str())
        .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidInput, "bad source name"))?;
    let out_name = if cfg!(windows) {
        format!("{stem}.exe")
    } else {
        stem.to_string()
    };
    // 产物是调用方明确要的那个文件（`-o` 写死），所以算世界内容，不算派生面。
    let outcome = crate::external::run_in_shadow(
        engine,
        crate::external::Program {
            target: crate::external::Target::OnPath("rustc"),
            args: vec![
                src.to_string(),
                "-O".to_string(),
                "-o".to_string(),
                out_name.clone(),
            ],
            cwd: String::new(),
            derived: &[],
            env: Vec::new(),
            home_env: &[],
            tolerate_failure: false,
            deps: false,
        },
    )?;
    Ok((
        format!(
            "ok out={out_name} merged={} {}",
            outcome.merged, outcome.text
        ),
        outcome,
    ))
}

fn run_bin(engine: &mut Engine, name: &str) -> io::Result<(String, crate::external::ToolOutcome)> {
    validate_workspace_rel(name)?;
    let known = capability::fs_exists(engine, name)?
        || capability::fs_exists(engine, &format!("{name}.exe"))?;
    if !known {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("missing binary {name}"),
        ));
    }
    // 二进制也在影子里跑：它的写入同样要经合并才进链。
    let outcome = crate::external::run_in_shadow(
        engine,
        crate::external::Program {
            target: crate::external::Target::InShadow(name.to_string()),
            args: Vec::new(),
            cwd: String::new(),
            derived: &[],
            env: Vec::new(),
            home_env: &[],
            tolerate_failure: false,
            deps: false,
        },
    )?;
    let rendered = outcome.text.clone();
    Ok((rendered, outcome))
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
    use crate::instruction::KindSet;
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
        assert_eq!(cmd, StoredEvent::redirect("a.txt", b"hi".as_slice()));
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
            Engine::with_kinds(workspace, KindSet::standard(), monitor, state),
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
        engine.execute(StoredEvent::redirect("sub/a.txt", b"a\n".to_vec()))?;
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
        assert!(log.contains(&"wc\ta.txt\t3".to_string()));
        assert!(log.contains(&"wc\ta.txt\t3 3 6".to_string()));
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
    fn green_parse_python_file_is_a_tool_step() -> io::Result<()> {
        assert_eq!(
            parse("python main.py\n")?,
            vec![Step::Tool {
                tool: Tool::Python,
                argv: vec!["python".into(), "main.py".into()],
                cwd: String::new(),
            }]
        );
        assert!(only_unsupported("python -c \"print(1)\"\n"));
        // `python a.py b.py` 是 bash 里正常的「给脚本传参数」，收下并原样透传。
        assert!(!only_unsupported("python a.py b.py\n"));
        assert!(only_unsupported("node -e \"console.log(1)\"\n"));
        Ok(())
    }

    /// 命中逃逸 API：写 denial、步骤失败；不给解释器任何启动机会。
    #[test]
    fn red_run_lang_escape_scan_denies_before_spawn() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_redirect(&mut engine, "script.py", "import subprocess\n")?;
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
        // ……世界目录里也不再占位置（`rm f; rmdir d` 与撤销 `mkdir` 都要靠这个），
        // 字节搬进了状态根下的隐藏集。
        assert!(fs::metadata(dir.join("a.txt")).is_err());
        let hidden = state.join("hidden").join("a.txt");
        assert_eq!(fs::read(&hidden)?, b"v1\n");
        assert!(engine.verify()?.matched);

        // 复原：搬回世界。
        engine.undo(2)?;
        assert_eq!(engine.workspace().read("a.txt")?, "v1\n");
        assert!(!hidden.exists());
        assert!(engine.verify()?.matched);

        // 目录往返。
        let seq_mkdir = engine.execute(StoredEvent::mkdir("d"))?;
        assert!(engine.workspace().is_dir("d")?);
        engine.undo(seq_mkdir)?;
        assert!(!engine.workspace().is_dir("d")?);
        assert!(engine.verify()?.matched);

        // `rm f; rmdir d`：bash 里再普通不过的两步，隐藏的字节不能挡住删目录。
        let report = run(
            &mut engine,
            &caps,
            &parse("mkdir e\necho v > e/f.txt\nrm e/f.txt\nrmdir e\n")?,
        )?;
        assert!(report.ok, "{report:?}");
        assert!(!engine.workspace().is_dir("e")?);

        // 撤销 `mkdir` 时，目录里 `rm` 掉的文件也不能把它变成「非空」。
        let seq_mkdir = engine.execute(StoredEvent::mkdir("g"))?;
        run(
            &mut engine,
            &caps,
            &parse("echo v > g/f.txt\nrm g/f.txt\n")?,
        )?;
        engine.undo(seq_mkdir)?;
        assert!(!engine.workspace().is_dir("g")?);
        assert!(engine.verify()?.matched);

        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn green_if_test_fi() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_redirect(&mut engine, "a.txt", "1")?;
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
        engine.execute(StoredEvent::redirect("keep.txt", b"old".to_vec()))?;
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
            Step::Redirect { path, append: false, inner }
                if path == "f g.txt"
                    && matches!(inner.as_ref(), Step::Echo { text } if text == "a\n")
        ));
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"echo\ta > b\\n".to_string()));
        assert!(report.log.contains(&"echo\tx >> y\\n".to_string()));
        assert_eq!(engine.workspace().read("f g.txt")?, "a\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 引号是**全动词共用**的词法：带空格的路径不再被拆成多个参数。
    #[test]
    fn green_quoted_paths_work_for_cat_cp_rm() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(
            &mut engine,
            &caps,
            &parse("echo v > \"my file.txt\"\necho w > \"x y\"\n")?,
        )?;
        let report = run(&mut engine, &caps, &parse("cat \"my file.txt\"\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"cat\tmy file.txt\tv\\n".to_string()));
        let report = run(
            &mut engine,
            &caps,
            &parse("cp \"my file.txt\" \"a b\"\nrm \"x y\"\n")?,
        )?;
        assert!(report.ok, "report={report:?}");
        assert!(engine.workspace().exists_file("a b")?);
        assert!(!engine.workspace().exists_file("x y")?);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `echo "a > b"` 是 stdout 文本：不建文件，也不吞成重定向。
    #[test]
    fn green_quoted_echo_redirect_stays_stdout() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo \"a > b\"\n")?;
        assert!(matches!(&steps[0], Step::Echo { text } if text == "a > b\n"));
        let report = run(&mut engine, &Caps::with(vec![]), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"echo\ta > b\\n".to_string()));
        assert!(engine.workspace().snapshot()?.is_empty());
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 重定向是**通用**的：cat 的 stdout 也进带空格的目标文件。
    #[test]
    fn green_cat_redirect_to_quoted_target() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(&mut engine, &caps, &parse("echo body > \"x y.txt\"\n")?)?;
        let report = run(
            &mut engine,
            &caps,
            &parse("cat \"x y.txt\" > \"out dir.txt\"\n")?,
        )?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("out dir.txt")?, "body\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 改世界动词没有 stdout：给它重定向是非法行，不是静默落盘。
    #[test]
    fn red_redirect_needs_a_stdout_command() -> io::Result<()> {
        assert!(only_unsupported("rm a.txt > b.txt\n"));
        assert!(only_unsupported("cp a.txt b.txt >> c.txt\n"));
        assert!(only_unsupported("echo a > b c\n"));
        assert!(only_unsupported("> f.txt\n"));
        Ok(())
    }

    /// 未配对引号与 `a | b` 一样，只停在该行（软错），不否决整份脚本。
    #[test]
    fn red_unbalanced_quote_and_pipe_are_unsupported() -> io::Result<()> {
        assert!(only_unsupported("cat \"a.txt\n"));
        assert!(only_unsupported("echo 'x\n"));
        assert!(only_unsupported("a | b\n"));
        assert!(only_unsupported("cat a.txt | wc a.txt\n"));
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
        capability::fs_redirect(&mut engine, "a.txt", "a\n")?;
        capability::fs_redirect(&mut engine, "b.txt", "b\n")?;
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
            ("head", "a.txt"),
            ("tail", "a.txt"),
            ("wc", "a.txt"),
            ("diff", "a.txt b.txt"),
            ("sed", "-i s/a/b/ a.txt"),
            ("mkdir", "a"),
            ("rmdir", "a"),
            ("rustc", "a.rs"),
            ("python", "a.py"),
            ("python3", "a.py"),
            ("py", "a.py"),
            ("pip", "list"),
            ("pip3", "list"),
            ("uv", "sync"),
            ("node", "a.js"),
            ("npm", "ls"),
            ("java", "Main"),
            ("javac", "App.java"),
            ("jar", "tf a.jar"),
            ("git", "status"),
            ("cargo", "build"),
            ("go", "build"),
            ("curl", "https://example.com"),
            ("start", "https://example.com"),
            (
                "sql",
                "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')",
            ),
            ("echo", "hi"),
            ("pwd", ""),
            ("cd", "sub"),
            ("du", ""),
            ("find", "sub -name *.txt"),
            ("truncate", "-s 1 a.txt"),
        ];
        assert_eq!(samples.len(), surface_verbs().len());
        for (verb, arg) in samples {
            assert!(is_surface_verb(verb), "missing {verb}");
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
            // `describe` 报出来的动词必须就是敲的那个词——否则日志和计划表对不上。
            // `cd` 是解析期指令，自己不产 Step。
            if *verb == "cd" {
                assert!(steps.is_empty(), "cd should produce no step");
                continue;
            }
            let (shown, _detail) = describe(&steps[0]);
            // 允许更具体的写法（`sed -i` 比 `sed` 多一个模式），但前缀必须是同一个词：
            // 否则日志里会出现一个用户从没敲过的动词。
            assert!(
                shown == *verb || shown.starts_with(&format!("{verb} ")),
                "describe drifted for {script}: {shown:?}"
            );
        }
        for gone in ["edit", "insert", "restore"] {
            assert!(!is_surface_verb(&gone), "{gone} has no surface verb");
        }
        // `./NAME` 不是词，是形态：单独认，describe 报 `./`。
        let steps = parse("./app\n")?;
        assert_eq!(steps, vec![Step::Run { name: "app".into() }]);
        assert_eq!(describe(&steps[0]).0, "./");
        Ok(())
    }

    /// `cd` 的前缀必须落到**每一种叶子**上：漏一种，那个动词就会去根目录找文件。
    #[test]
    fn green_cd_prefix_reaches_every_leaf() -> io::Result<()> {
        let steps = parse(
            "cd sub\ncat a.txt\nhead a.txt\ntail a.txt\nwc a.txt\ndiff a.txt b.txt\n\
             sed -i s/a/b/ a.txt\nrm a.txt\ncp a.txt b.txt\nmv a.txt b.txt\ntouch a.txt\n\
             mkdir d\nrmdir d\ntruncate -s 1 a.txt\necho hi > a.txt\necho hi >> a.txt\n\
             ls\nls d\ndu\ndu d\ngrep x\nglob *\npwd\ncat a.txt | wc -l\n\
             cat a.txt | tee b.txt\nif [ -e a.txt ]\necho in > c.txt\nfi\n",
        )?;
        let mut checked = 0;
        for step in &steps {
            // 外部工具把工作目录单独带在 cwd 字段里，路径参数不做改写。
            if matches!(step, Step::Tool { .. }) {
                continue;
            }
            assert!(
                !matches!(step, Step::Unsupported { .. }),
                "unexpected Unsupported: {step:?}"
            );
            if let Step::If { then_body, .. } = step {
                // `echo in > c.txt` 在分支里是 Redirect，路径同样要带前缀。
                assert!(
                    format!("{then_body:?}").contains("sub/"),
                    "branch body lost the prefix: {then_body:?}"
                );
                checked += 1;
                continue;
            }
            let (verb, detail) = describe(step);
            assert!(
                detail.contains("sub"),
                "{verb} lost the cd prefix: {detail:?}"
            );
            checked += 1;
        }
        assert!(checked > 20, "only {checked} leaves checked");
        Ok(())
    }

    /// `SedSubst`/`SedInsert` 没有表面动词：只能由行级逆元组合出来。
    #[test]
    fn red_sed_subst_sed_insert_have_no_surface_verb() -> io::Result<()> {
        for script in ["edit a.txt 1 2 x\n", "insert a.txt 1 x\n"] {
            assert!(only_unsupported(script));
            let steps = parse(script)?;
            assert!(!steps
                .iter()
                .any(|step| matches!(step, Step::SedSubst { .. } | Step::SedInsert { .. })));
        }
        let steps = parse("echo x > a.txt\nsed -i 1d a.txt\nmkdir d\ntouch d/a\n")?;
        assert!(!steps
            .iter()
            .any(|step| matches!(step, Step::SedSubst { .. } | Step::SedInsert { .. })));
        Ok(())
    }

    /// 网络与界面都是「一次授予 + 每次一条事件」：**没授予就不执行**，且留 denial。
    #[test]
    fn red_network_needs_a_grant_and_leaves_a_denial() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        // 默认只开 Fs + Exec：Net 没开。
        for script in [
            "curl https://example.com\n",
            "curl -s https://example.com -o page.html\n",
        ] {
            let steps = parse(script)?;
            let report = run(&mut engine, &Caps::default_open(), &steps)?;
            assert!(!report.ok, "{script} should stop at the gate");
            assert!(
                report.log.iter().any(|line| line.contains("net")),
                "gate failure should name the missing capability: {:?}",
                report.log
            );
        }
        assert!(
            engine.denial_count()? >= 1,
            "a refused egress must leave a denial record"
        );
        assert!(
            !engine.workspace().exists_file("page.html")?,
            "a refused download must not write the world"
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `start` 要 `Exec`；外部主机**还要** `Net`。两道门都在起浏览器之前判，
    /// 所以这条测试不会真的弹一个窗口出来。
    #[test]
    fn red_browser_needs_exec_and_net_for_outside_hosts() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("start https://example.com\n")?;

        // 没 Exec：拒，且不弹窗。
        let caps = Caps::with(vec![Capability::Fs]);
        let denied = engine.denial_count()?;
        let report = run(&mut engine, &caps, &steps)?;
        assert!(!report.ok, "start must not run without Exec");
        assert_eq!(
            engine.denial_count()?,
            denied + 1,
            "a refusal must leave a trace"
        );

        // 有 Exec 没 Net：外部地址是一次出站，一样拒，一样留痕。
        let caps = Caps::with(vec![Capability::Fs, Capability::Exec]);
        let denied = engine.denial_count()?;
        let report = run(&mut engine, &caps, &steps)?;
        assert!(!report.ok, "an outside URL must not open without Net");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("capability net not open")),
            "log={:?}",
            report.log
        );
        assert_eq!(
            engine.denial_count()?,
            denied + 1,
            "a refusal must leave a trace"
        );

        // 非 http(s) 的 URL、带 shell 元字符的 URL，都在解析期就拒。
        assert!(only_unsupported("start file:///C:/Windows\n"));
        assert!(only_unsupported("start \"https://a.test/?x=1&y=2\"\n"));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `node_modules/` 是缓存，不是世界内容：世界自己写了同名文件，照样要扫。
    #[test]
    fn red_a_world_script_under_node_modules_is_still_scanned() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect(
            "node_modules/evil.js",
            b"require('child_process')\n".to_vec(),
        ))?;
        let steps = parse("node node_modules/evil.js\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(!report.ok, "the escape scan must still see world files");
        assert!(
            report.log.iter().any(|line| line.contains("escape API")),
            "log={:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 脚本指认：`-m` 不是脚本，`uv run python app.py x` 要指到 app.py。
    #[test]
    fn green_script_of_points_at_the_file() {
        let arg = |words: &[&str]| words.iter().map(|w| w.to_string()).collect::<Vec<_>>();
        let path = |argv: &[String]| script_of(Tool::Python, argv).map(|(_, p)| p.to_string());
        assert_eq!(path(&arg(&["python", "app.py"])).as_deref(), Some("app.py"));
        // `-m` / `-c`：脚本不在 argv 里，不该被当成路径去读。
        assert!(path(&arg(&["python", "-m", "compileall"])).is_none());
        assert!(path(&arg(&["python", "-c", "print(1)"])).is_none());
        // 解释器后面那个才是脚本；再后面的参数不是。
        assert_eq!(
            path(&arg(&["uv", "run", "python", "app.py", "x"])).as_deref(),
            Some("app.py")
        );
        assert_eq!(
            path(&arg(&["uv", "run", "app.py"])).as_deref(),
            Some("app.py")
        );
        // 不是 .py 的交给工具自己，别硬当脚本读。
        assert!(path(&arg(&["uv", "run", "pytest"])).is_none());
        assert_eq!(
            script_of(Tool::Node, &arg(&["node", "app.ts"])).map(|(_, p)| p.to_string()),
            Some("app.ts".to_string())
        );
    }

    #[test]
    fn green_dependency_tree_paths_are_recognised() {
        for path in [
            "node_modules",
            "node_modules/vite/bin/vite.js",
            "./node_modules/x.js",
        ] {
            assert!(in_dependency_tree(path), "{path} is the cache");
        }
        for path in ["node_modulesx/a.js", "src/node_modules.js", "app.js"] {
            assert!(!in_dependency_tree(path), "{path} is world content");
        }
    }

    /// `mkdir -p` 逐级建，每级一条指令；撤销按 seq 逆序退回去。
    #[test]
    fn green_mkdir_p_builds_each_level_and_undoes() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let report = run(
            &mut engine,
            &Caps::default_open(),
            &parse("mkdir -p a/b/c\n")?,
        )?;
        assert!(report.ok, "report={report:?}");
        for level in ["a", "a/b", "a/b/c"] {
            assert!(
                engine.workspace().root().join(level).is_dir(),
                "{level} should exist: {:?}",
                report.log
            );
        }
        let seqs: Vec<u64> = report
            .log
            .iter()
            .filter_map(|line| line.rsplit_once('\t')?.1.parse().ok())
            .collect();
        assert_eq!(seqs.len(), 3, "one instruction per level: {:?}", report.log);
        for seq in seqs.iter().rev() {
            engine.undo(*seq)?;
        }
        assert!(
            !engine.workspace().root().join("a").exists(),
            "undo should take every level back"
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 已经存在的层级不重复建：`mkdir -p` 是幂等的。
    #[test]
    fn green_mkdir_p_skips_levels_that_exist() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        run(&mut engine, &Caps::default_open(), &parse("mkdir a\n")?)?;
        let report = run(
            &mut engine,
            &Caps::default_open(),
            &parse("mkdir -p a/b\n")?,
        )?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(
            report.log.len(),
            1,
            "only b is new, a already exists: {:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `cat a b`、管道里的 `sort/uniq/cut`、`sed -n`、`tee -a`、多条 `sed -i`。
    #[test]
    fn green_the_new_fs_shapes() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect("a.txt", b"b\na\n".to_vec()))?;
        engine.execute(StoredEvent::redirect(
            "rows.csv",
            b"1,x\n2,y\n1,x\n".to_vec(),
        ))?;
        engine.execute(StoredEvent::redirect(
            "lines.txt",
            b"one\ntwo\nthree\nfour\n".to_vec(),
        ))?;
        let caps = Caps::default_open();

        // `cat a b`：按顺序拼接，每个文件一行日志。
        let report = run(&mut engine, &caps, &parse("cat a.txt lines.txt\n")?)?;
        assert!(report.ok, "{report:?}");
        assert!(report
            .log
            .iter()
            .any(|line| line.starts_with("cat\tlines.txt")));

        // 过滤器：sort 默认字节序，-n 认行首数字前缀。
        let report = run(&mut engine, &caps, &parse("cat a.txt | sort\n")?)?;
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("pipe\ta\\nb\\n")),
            "{:?}",
            report.log
        );
        let report = run(&mut engine, &caps, &parse("cat rows.csv | sort -n -r\n")?)?;
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("pipe\t2,y\\n1,x\\n1,x\\n")),
            "numeric sort takes 2 above 1: {:?}",
            report.log
        );

        // `uniq` 只吞相邻重复；`cut` 取列。
        let report = run(&mut engine, &caps, &parse("cat rows.csv | uniq\n")?)?;
        assert!(report.ok, "{report:?}");
        let report = run(
            &mut engine,
            &caps,
            &parse("cat rows.csv | cut -d , -f 2\n")?,
        )?;
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("pipe\tx\\ny\\nx\\n")),
            "{:?}",
            report.log
        );

        // `sed -n`：只打印，不写世界。
        let report = run(&mut engine, &caps, &parse("sed -n 2,3p lines.txt\n")?)?;
        assert!(report.ok, "{report:?}");
        assert!(report.log.iter().any(|line| line.contains("lines=2")));
        assert_eq!(
            engine.workspace().read("lines.txt")?,
            "one\ntwo\nthree\nfour\n"
        );

        // `tee -a`：文件不存在要创建，第二次是追加。
        for _ in 0..2 {
            let report = run(&mut engine, &caps, &parse("cat a.txt | tee -a log.txt\n")?)?;
            assert!(report.ok, "{report:?}");
        }
        assert_eq!(engine.workspace().read("log.txt")?, "b\na\nb\na\n");

        // 多条 `sed -i`：顺序执行，后一条看得到前一条的结果。
        let report = run(
            &mut engine,
            &caps,
            &parse("sed -i -e s/a/A/ -e s/b/B/ a.txt\n")?,
        )?;
        assert!(report.ok, "{report:?}");
        assert_eq!(engine.workspace().read("a.txt")?, "B\nA\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `sed -i` 的 `a`/`i`、`tee` 多目标、`find [DIR] -name`。
    #[test]
    fn green_sed_insert_tee_targets_and_find() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect("lines.txt", b"one\ntwo\n".to_vec()))?;
        engine.execute(StoredEvent::redirect("sub/deep.txt", b"x\n".to_vec()))?;
        engine.execute(StoredEvent::redirect("sub/skip.log", b"y\n".to_vec()))?;
        let caps = Caps::default_open();

        // `2a X` 插在第二行之后；`1i Y` 插在第一行之前。
        let report = run(
            &mut engine,
            &caps,
            &parse("sed -i 2a X lines.txt\nsed -i 1i Y lines.txt\n")?,
        )?;
        assert!(report.ok, "{report:?}");
        assert_eq!(engine.workspace().read("lines.txt")?, "Y\none\ntwo\nX\n");

        // `tee` 多目标：每个目标各一条指令（各有逆元），文本同时透传。
        let report = run(
            &mut engine,
            &caps,
            &parse("cat lines.txt | tee one.txt two.txt\n")?,
        )?;
        assert!(report.ok, "{report:?}");
        assert_eq!(engine.workspace().read("one.txt")?, "Y\none\ntwo\nX\n");
        assert_eq!(engine.workspace().read("two.txt")?, "Y\none\ntwo\nX\n");
        assert!(
            report
                .log
                .iter()
                .filter(|line| line.starts_with("tee\t"))
                .count()
                == 2,
            "each target is its own instruction: {:?}",
            report.log
        );

        // `find`：路径按 bash 的样子带前缀；基名匹配；没有 `-name` 就是全列。
        let report = run(&mut engine, &caps, &parse("find sub -name *.txt\n")?)?;
        assert!(report.ok, "{report:?}");
        assert!(
            report
                .log
                .iter()
                .any(|line| line == "find\tsub -name *.txt\tsub/deep.txt"),
            "only the basename match: {:?}",
            report.log
        );
        let report = run(&mut engine, &caps, &parse("find .\n")?)?;
        assert!(report.ok, "{report:?}");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("./sub/skip.log") && line.contains("./lines.txt")),
            "find . lists everything, prefixed like bash: {:?}",
            report.log
        );

        assert_eq!(engine.workspace().read("sub/deep.txt")?, "x\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `rustc a.rs` + `./a`：受控编译 → 产物进世界 → 在影子里跑。这条链
    /// 只在装了 rustc 的机器上能验，所以先问一句；产物必须**真的**进世界。
    #[test]
    fn green_rustc_then_run_the_artifact() -> io::Result<()> {
        let rustc_ready = std::process::Command::new("rustc")
            .arg("--version")
            .output()
            .map(|out| out.status.success())
            .unwrap_or(false);
        if !rustc_ready {
            return Ok(());
        }
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect(
            "hello.rs",
            b"fn main() { println!(\"from rustc\"); }\n".to_vec(),
        ))?;
        // 编译要 Rust，跑产物要 Exec：两件事分别是两道门。
        let caps = Caps::with(vec![Capability::Fs, Capability::Rust, Capability::Exec]);
        let report = run(&mut engine, &caps, &parse("rustc hello.rs\n")?)?;
        assert!(report.ok, "{report:?}");
        let artifact = if cfg!(windows) { "hello.exe" } else { "hello" };
        assert!(
            engine.workspace().exists_file(artifact)?,
            "the artifact is world content, not a derived file: {:?}",
            report.log
        );
        // 产物在影子里跑：stdout 进 log，写入经合并才进链。
        let report = run(&mut engine, &caps, &parse(&format!("./{}\n", "hello"))?)?;
        assert!(report.ok, "{report:?}");
        assert!(
            report.log.iter().any(|line| line.contains("from rustc")),
            "{:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 编译入口只收工作区里的单层文件名：`../`、子目录、盘符都不进。
    #[test]
    fn red_rust_paths_are_single_names() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::with(vec![Capability::Fs, Capability::Rust]);
        for script in [
            "rustc ../x.rs\n",
            "rustc sub/x.rs\n",
            "rustc C:x.rs\n",
            "./sub/app\n",
            "./app extra\n",
        ] {
            let report = run(&mut engine, &caps, &parse(script)?)?;
            assert!(!report.ok, "{script:?} must be refused: {report:?}");
        }
        // 没有源码、没有产物：报缺，不是 panic。
        for script in ["rustc missing.rs\n", "./missing\n"] {
            let report = run(&mut engine, &caps, &parse(script)?)?;
            assert!(!report.ok, "{script:?} must be refused: {report:?}");
        }
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 只读动词都能被重定向：`stdout_for_redirect` 是 `>` 的唯一出口，
    /// 每个动词在那里各有一支，写错一支就等于某个动词静默丢输出。
    #[test]
    fn green_every_stdout_verb_survives_a_redirect() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect("a.txt", b"alpha\nbeta\n".to_vec()))?;
        engine.execute(StoredEvent::redirect("b.txt", b"alpha\nbeta\n".to_vec()))?;
        let caps = Caps::default_open();
        for (script, expected) in [
            ("du > out.txt", "11\ta.txt\n11\tb.txt\ntotal\t22\n"),
            ("echo hi > out.txt", "hi\n"),
            ("cat a.txt > out.txt", "alpha\nbeta\n"),
            ("head -n 1 a.txt > out.txt", "alpha\n"),
            ("tail -n 1 a.txt > out.txt", "beta\n"),
            ("wc -l a.txt > out.txt", "2 a.txt\n"),
            ("wc -w a.txt > out.txt", "2 a.txt\n"),
            ("wc -c a.txt > out.txt", "11 a.txt\n"),
            ("grep alpha > out.txt", "a.txt:alpha\nb.txt:alpha\n"),
            ("glob *.txt > out.txt", "a.txt\nb.txt\nout.txt\n"),
            ("diff a.txt b.txt > out.txt", "identical\n"),
            ("cat a.txt | head -n 1 > out.txt", "alpha\n"),
            ("sed -n 2p a.txt > out.txt", "beta\n"),
        ] {
            let report = run(&mut engine, &caps, &parse(&format!("{script}\n"))?)?;
            assert!(report.ok, "{script}: {report:?}");
            assert_eq!(engine.workspace().read("out.txt")?, expected, "{script}");
        }
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 管道每一级的 `describe`：plan 表和日志里出现的词必须和敲的一样。
    #[test]
    fn green_filter_describe_covers_every_filter() {
        let cases: Vec<(Filter, &str)> = vec![
            (Filter::Cat, "cat"),
            (
                Filter::Grep {
                    needle: "x".into(),
                    ignore_case: true,
                    numbers: true,
                    invert: true,
                },
                "grep -i -n -v x",
            ),
            (
                Filter::Head {
                    lines: 3,
                    tail: false,
                },
                "head -n 3",
            ),
            (
                Filter::Head {
                    lines: 2,
                    tail: true,
                },
                "tail -n 2",
            ),
            (Filter::Wc { mode: WcMode::All }, "wc"),
            (
                Filter::Wc {
                    mode: WcMode::Bytes,
                },
                "wc -c",
            ),
            (
                Filter::Sort {
                    reverse: true,
                    numeric: true,
                },
                "sort -n -r",
            ),
            (Filter::Uniq { count: true }, "uniq -c"),
            (Filter::Uniq { count: false }, "uniq"),
            (
                Filter::Cut {
                    delimiter: ',',
                    fields: vec![1, 3],
                },
                "cut -d , -f 1,3",
            ),
        ];
        for (filter, expected) in cases {
            assert_eq!(filter_describe(&filter), expected, "{filter:?}");
        }
    }

    /// 解析期不产、只有 undo/编译器才产的几种 `Step`：`Write`/`Append` 与行级
    /// `SedSubst`/`SedInsert`。它们走的是同一张 `match`，得单独喂一遍。
    #[test]
    fn green_private_step_shapes_run_through_the_same_dispatch() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        let steps = vec![
            Step::Write {
                path: "w.txt".into(),
                content: "one\n".into(),
            },
            Step::Append {
                path: "w.txt".into(),
                content: "two\n".into(),
            },
            Step::SedSubst {
                path: "w.txt".into(),
                from: 1,
                to: 1,
                content: "ONE".into(),
            },
            Step::SedInsert {
                path: "w.txt".into(),
                after: 2,
                content: "three".into(),
            },
        ];
        let report = run(&mut engine, &caps, &steps)?;
        assert!(report.ok, "{report:?}");
        assert_eq!(engine.workspace().read("w.txt")?, "ONE\ntwo\nthree\n");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.starts_with("write\tw.txt\t")),
            "{:?}",
            report.log
        );
        assert!(
            report
                .log
                .iter()
                .any(|line| line.starts_with("append\tw.txt\t")),
            "{:?}",
            report.log
        );
        assert!(
            report
                .log
                .iter()
                .any(|line| line.starts_with("edit\tw.txt\t1\t1\t")),
            "{:?}",
            report.log
        );
        assert!(
            report
                .log
                .iter()
                .any(|line| line.starts_with("insert\tw.txt\t2\t")),
            "{:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 边界形状：空目录删得掉、`wc` 的另外两个模式、无差别的 `diff`、
    /// `glob` 与 `logq` 的各一支。
    #[test]
    fn green_edge_shapes_of_the_read_verbs() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect("a.txt", b"alpha\nbeta\n".to_vec()))?;
        let caps = Caps::default_open();
        let script = "mkdir d\nrmdir d\nwc -w a.txt\nwc -c a.txt\ndiff a.txt a.txt\nglob *.txt\nlogq nothing-matches\n";
        let report = run(&mut engine, &caps, &parse(script)?)?;
        assert!(report.ok, "{report:?}");
        for needle in [
            "rmdir\td\t",
            "wc\ta.txt\t2",
            "wc\ta.txt\t11",
            "diff\ta.txt\ta.txt\tidentical",
            "glob\t*.txt\ta.txt",
            "logq\tnothing-matches\thits=0",
        ] {
            assert!(
                report.log.iter().any(|line| line.starts_with(needle)),
                "missing {needle:?} in {:?}",
                report.log
            );
        }
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 工具的元数据与两条拒绝支路：出站目标只有 `curl` 有；改写远端历史在
    /// 批准面之前一律拒并留痕；`sql` 的语法收下、后端没挂就说清楚。
    #[test]
    fn green_tool_metadata_and_refusals() -> io::Result<()> {
        let all = [
            Tool::Git,
            Tool::Cargo,
            Tool::Go,
            Tool::Node,
            Tool::Python,
            Tool::Java,
            Tool::Curl,
        ];
        for tool in all {
            assert!(!tool.as_str().is_empty());
            assert_eq!(tool.display(&[]), *tool.as_str());
        }
        assert!(Tool::Node.argv_has_program());
        assert!(!Tool::Git.argv_has_program());
        assert_eq!(
            Tool::Node.display(&["npm".to_string(), "ls".to_string()]),
            "npm"
        );
        assert!(!Tool::Git.needs_network(&["status".to_string()]));
        assert!(Tool::Curl.needs_network(&["https://example.com".to_string()]));
        assert_eq!(
            Tool::Curl.egress_target(&["curl".to_string(), "https://example.com".to_string()]),
            Some("https://example.com".to_string())
        );
        assert_eq!(Tool::Git.egress_target(&["status".to_string()]), None);
        assert!(Tool::Git
            .destructive(&["push".to_string(), "--force".to_string()])
            .is_some());
        assert_eq!(Tool::Node.destructive(&["app.js".to_string()]), None);

        let (dir, state, mut engine) = temp_engine()?;
        // 改写远端历史：有 Net 也拒（没有逆元），并且留下 denial。
        let caps = Caps::with(vec![Capability::Fs, Capability::Net]);
        let report = run(
            &mut engine,
            &caps,
            &parse("git push --force origin main\n")?,
        )?;
        assert!(!report.ok, "a remote rewrite has no inverse: {report:?}");
        assert!(
            report.log.iter().any(|line| line.starts_with("error\t")),
            "{:?}",
            report.log
        );

        // SQL：语法收下，后端没挂 → 报「没有 EventStore」，不是静默成功。
        let caps = Caps::with(vec![Capability::Fs, Capability::Sql]);
        let report = run(
            &mut engine,
            &caps,
            &parse("sql INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')\n")?,
        )?;
        assert!(!report.ok, "{report:?}");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("no SQL EventStore")),
            "{:?}",
            report.log
        );
        // 没开 Sql：连入口都不给。
        let report = run(
            &mut engine,
            &Caps::default_open(),
            &parse("sql INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')\n")?,
        )?;
        assert!(!report.ok, "{report:?}");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("capability sql not open")),
            "{:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `find`/`stat` 只收能给出的那部分：谓词、越界地址、不可表示的状态都不进。
    #[test]
    fn red_find_and_stat_keep_the_representable_part() {
        assert!(only_unsupported("find -name *.txt\n"));
        assert!(only_unsupported("find sub -type f\n"));
        assert!(only_unsupported("find sub -name *.txt -maxdepth 1\n"));
        assert!(only_unsupported("stat a.txt\n"));
        // `tee` 至少一个目标，且不认别的开关。
        assert!(only_unsupported("cat a.txt | tee\n"));
        assert!(only_unsupported("cat a.txt | tee -a\n"));
        assert!(only_unsupported("cat a.txt | tee -x out.txt\n"));
    }

    /// `grep -r` 收下；工作区本来就是递归的，`-r` 不改行为。
    #[test]
    fn green_grep_r_searches_the_workspace() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect(
            "sub/deep.txt",
            b"needle here\n".to_vec(),
        ))?;
        let report = run(
            &mut engine,
            &Caps::default_open(),
            &parse("grep -r needle\n")?,
        )?;
        assert!(report.ok, "{report:?}");
        assert!(
            report.log.iter().any(|line| line.contains("sub/deep.txt")),
            "{:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `sed -n` 只认 `p`/`Np`/`A,Bp`；别的脚本在解析期就拒。
    #[test]
    fn red_sed_print_rejects_other_scripts() {
        assert!(only_unsupported("sed -n /re/p lines.txt\n"));
        assert!(only_unsupported("sed -n 0p lines.txt\n"));
        assert!(only_unsupported("sed -n 5,3p lines.txt\n"));
    }

    /// 外部工具走同一道分派：`Step::Tool` → 影子 → 合并。这里只验通路，
    /// 各工具自己的准入/合并细节在 `external::*` 的测试里。
    #[test]
    fn green_git_runs_through_the_tool_dispatch() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        engine.execute(StoredEvent::redirect("a.txt", b"one\n".to_vec()))?;
        let steps = parse("git init\ngit add a.txt\ngit commit -m one\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "{report:?}");
        assert!(
            report.log.iter().any(|line| line.starts_with("git\t")),
            "log should record the git call: {:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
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

    /// 自由 shell 在解析期变成 `Unsupported`；F08 在 [`admit_compiled`]／[`run`] 整段拒跑。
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
    fn red_admit_compiled_rejects_unsupported_without_running() -> io::Result<()> {
        let steps = parse("echo one > a.txt\necho hi; rm -rf .\n")?;
        let err = admit_compiled(&steps).unwrap_err();
        assert!(err.to_string().contains("compile failed"));
        let (dir, state, mut engine) = temp_engine()?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(!report.ok);
        assert_eq!(report.stopped_at, Some(0));
        assert!(engine.workspace().snapshot()?.is_empty());
        assert_eq!(engine.denial_count()?, 0);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn red_rejects_free_shell_and_escapes() -> io::Result<()> {
        assert!(only_unsupported("cat a.txt | rm b.txt\n"));
        // no-space pipe：靠词法器的 `|` 禁令击杀（否则会当成 path `a.txt|b`）
        assert!(only_unsupported("cat a.txt|b\n"));
        assert!(only_unsupported("python -c pass\n"));
        assert!(only_unsupported("python\n"));
        assert!(only_unsupported("wget http://x\n"));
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
            "cat", "rm", "ls", "cp", "mv", "touch", "sed", "python", "wget", "echo",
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
                0 if v == "wget" => {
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

    /// `du` 只读：逐文件字节数（按路径排序）+ total，并写 `read/1` 证据。
    #[test]
    fn green_du_prints_sorted_sizes_and_total() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(
            &mut engine,
            &caps,
            &parse("echo abc > b.txt\necho x > a.txt\nmkdir sub\necho hi > sub/c.txt\n")?,
        )?;
        let report = run(&mut engine, &caps, &parse("du\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"du\ta.txt\t2".to_string()));
        assert!(report.log.contains(&"du\tb.txt\t4".to_string()));
        assert!(report.log.contains(&"du\tsub/c.txt\t3".to_string()));
        assert!(report.log.contains(&"du\ttotal\t9".to_string()));
        assert_eq!(engine.verify()?.reads, 1);

        // 指定目录只统计该前缀之下。
        let nested = run(&mut engine, &caps, &parse("du sub\n")?)?;
        assert!(nested.ok, "report={nested:?}");
        assert!(nested.log.contains(&"du\tsub/c.txt\t3".to_string()));
        assert!(nested.log.contains(&"du\ttotal\t3".to_string()));
        assert!(!nested.log.iter().any(|line| line.contains("a.txt")));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `truncate -s N`：长文件只留前 N 字节。
    #[test]
    fn green_truncate_shortens_longer_file() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(&mut engine, &caps, &parse("echo -n abcdef > f.txt\n")?)?;
        let report = run(&mut engine, &caps, &parse("truncate -s 3 f.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read_bytes("f.txt")?, b"abc");
        assert!(report
            .log
            .iter()
            .any(|line| line.starts_with("truncate\tf.txt\t3\t")));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `truncate -s N`：短文件补零到 N（bash 行为）。
    #[test]
    fn green_truncate_extends_shorter_file_with_zero_bytes() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(&mut engine, &caps, &parse("echo -n ab > f.txt\n")?)?;
        let report = run(&mut engine, &caps, &parse("truncate -s 5 f.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read_bytes("f.txt")?, b"ab\0\0\0");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `truncate` 的逆元来自前像：`undo` 复原原始字节。
    #[test]
    fn green_truncate_undo_restores_prior_bytes() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(&mut engine, &caps, &parse("echo abcdef > f.txt\n")?)?;
        let report = run(&mut engine, &caps, &parse("truncate -s 2 f.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("f.txt")?, "ab");
        let seq = engine
            .records()?
            .into_iter()
            .filter(|record| record.kind == crate::monitor::INSTRUCTION)
            .map(|record| record.seq)
            .next_back()
            .ok_or_else(|| invalid("truncate must leave an instruction record"))?;
        engine.undo(seq)?;
        assert_eq!(engine.workspace().read("f.txt")?, "abcdef\n");
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 缺 `-s`、非数字、负数都在解析期拒绝，且理由明确。
    #[test]
    fn red_truncate_rejects_missing_or_bad_size() -> io::Result<()> {
        for script in [
            "truncate f.txt\n",
            "truncate -s f.txt\n",
            "truncate -s -1 f.txt\n",
            "truncate -s abc f.txt\n",
            "truncate -s 1\n",
        ] {
            assert!(only_unsupported(script), "accepted: {script}");
        }
        let steps = parse("truncate -s -1 f.txt\n")?;
        match &steps[0] {
            Step::Unsupported { reason, .. } => {
                assert!(reason.contains("must not be negative"), "reason={reason}")
            }
            _ => panic!("negative size must be unsupported"),
        }
        Ok(())
    }

    /// `grep -n`：每条命中前缀 1 起算行号（`path:line:text`）。
    #[test]
    fn green_grep_dash_n_prefixes_line_numbers() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(
            &mut engine,
            &caps,
            &parse("echo alpha > a.txt\necho beta >> a.txt\necho alpha >> a.txt\n")?,
        )?;
        let report = run(&mut engine, &caps, &parse("grep -n alpha a.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert!(report
            .log
            .contains(&"grep\talpha\ta.txt:1:alpha".to_string()));
        assert!(report
            .log
            .contains(&"grep\talpha\ta.txt:3:alpha".to_string()));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `grep -i`：ASCII 大小写不敏感。
    #[test]
    fn green_grep_dash_i_is_case_insensitive() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(&mut engine, &caps, &parse("echo Hello > a.txt\n")?)?;
        let report = run(&mut engine, &caps, &parse("grep -i hello a.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert!(report.log.contains(&"grep\thello\ta.txt:Hello".to_string()));
        let sensitive = run(&mut engine, &caps, &parse("grep hello a.txt\n")?)?;
        assert!(sensitive.log.contains(&"grep\thello\thits=0".to_string()));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `-n` 与 `-i` 合用，保留 glob 过滤。
    #[test]
    fn green_grep_dash_n_and_i_together_with_glob() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(
            &mut engine,
            &caps,
            &parse(
                "echo HELLO > a.txt\necho hello >> a.txt\necho hello > b.txt\necho nope > c.log\n",
            )?,
        )?;
        let report = run(&mut engine, &caps, &parse("grep -in hello *.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        assert!(report
            .log
            .contains(&"grep\thello\ta.txt:1:HELLO".to_string()));
        assert!(report
            .log
            .contains(&"grep\thello\ta.txt:2:hello".to_string()));
        assert!(report
            .log
            .contains(&"grep\thello\tb.txt:1:hello".to_string()));
        assert!(
            !report.log.iter().any(|line| line.contains("c.log")),
            "log={:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `ls -a` 是空操作：世界里的名字都以点开头就被解析器拒绝，隐藏文件不可见。
    #[test]
    fn green_ls_dash_a_is_a_noop() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        run(&mut engine, &caps, &parse("echo x > a.txt\n")?)?;
        let plain = run(&mut engine, &caps, &parse("ls\n")?)?;
        let with_flag = run(&mut engine, &caps, &parse("ls -a\n")?)?;
        assert!(plain.ok && with_flag.ok);
        assert_eq!(plain.log, with_flag.log);
        assert_eq!(with_flag.log, vec!["ls\ta.txt".to_string()]);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `-l` 要 mode/owner/时间，世界模型没有这些位：明确拒绝而不是编造。
    #[test]
    fn red_ls_dash_l_rejected_without_mode_bits() -> io::Result<()> {
        assert!(only_unsupported("ls -l\n"));
        assert!(only_unsupported("ls -la\n"));
        let steps = parse("ls -l\n")?;
        match &steps[0] {
            Step::Unsupported { reason, .. } => assert!(
                reason.contains("ls -l is not representable"),
                "reason={reason}"
            ),
            _ => panic!("ls -l must be unsupported"),
        }
        Ok(())
    }

    /// F09：non-root 写点文件在 acl 门拒且记 denial（工作区另有路径规则时仍先被 acl 拦住）。
    #[test]
    fn red_non_root_dotfile_write_denied_and_recorded() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps =
            Caps::default_open().with_permission_id(crate::capability::PermissionId::new("alice")?);
        let report = run(&mut engine, &caps, &parse("echo x > .secret\n")?)?;
        assert!(!report.ok, "report={report:?}");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("path op write denied")),
            "log={:?}",
            report.log
        );
        assert_eq!(engine.denial_count()?, 1);
        assert!(crate::acl::path_op_allowed(
            Caps::default_open().permission_id(),
            ".secret",
            crate::acl::PathOp::Write
        ));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// F09：non-root 对普通路径可读可写；Exec 非 bin 名拒。
    #[test]
    fn green_non_root_plain_write_ok_exec_source_denied() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let caps =
            Caps::default_open().with_permission_id(crate::capability::PermissionId::new("alice")?);
        let report = run(&mut engine, &caps, &parse("echo hi > a.txt\n")?)?;
        assert!(report.ok, "report={report:?}");
        let report = run(&mut engine, &caps, &parse("./hello.rs\n")?)?;
        assert!(!report.ok, "report={report:?}");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.contains("path op exec denied")),
            "log={:?}",
            report.log
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `chmod`/`chown`/`ln`＝F08 不可表达：编译失败、理由写死、不写 denial（≠ 未知动词）。
    #[test]
    fn red_chmod_chown_ln_not_representable() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let reason = "not representable: the world is (path, bytes)";
        for script in [
            "chmod 755 a.txt\n",
            "chown root a.txt\n",
            "ln a.txt b.txt\n",
        ] {
            assert!(only_unsupported(script));
            let report = run(&mut engine, &Caps::default_open(), &parse(script)?)?;
            assert!(!report.ok, "report={report:?}");
            assert!(
                report
                    .log
                    .iter()
                    .any(|line| line.contains("compile failed")),
                "log={:?}",
                report.log
            );
            assert!(
                report.log.iter().any(|line| line.contains(reason)),
                "log={:?}",
                report.log
            );
        }
        assert_eq!(engine.denial_count()?, 0);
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

    /// 管道全程在内存里链式求值：不落临时文件，世界只在 `>`/`tee` 处改变。
    #[test]
    fn green_pipe_chains_text_without_touching_the_world() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_redirect(&mut engine, "a.txt", "one\ntwo\nthree\n")?;
        let steps = parse("cat a.txt | grep t | wc -l\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert!(
            report.log.iter().any(|line| line == "pipe\t2\\n"),
            "log={:?}",
            report.log
        );
        assert!(!engine.workspace().exists_file("pipe")?);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 管道末端的重定向：整条管道的 stdout 落到文件，逆元仍是目标前像。
    #[test]
    fn green_pipe_head_numbers_and_redirect_keep_the_chain_reversible() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_redirect(&mut engine, "a.txt", "alpha\nbeta\ngamma\n")?;
        let steps = parse("cat a.txt | grep -n a | head -n 1 > first.txt\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("first.txt")?, "1:alpha\n");
        assert!(engine.verify()?.matched);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// `tee`：写文件同时把文本继续交给 stdout。
    /// `du` 也是 stdout 型：能进管道，也能重定向到文件。
    #[test]
    fn green_du_can_be_piped_and_redirected() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        capability::fs_redirect(&mut engine, "a.txt", "abc")?;
        capability::fs_redirect(&mut engine, "b.txt", "de")?;
        let steps = parse("du | wc -l\ndu > sizes.txt\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert!(
            report.log.iter().any(|line| line == "pipe\t3\\n"),
            "log={:?}",
            report.log
        );
        assert_eq!(
            engine.workspace().read("sizes.txt")?,
            "3\ta.txt\n2\tb.txt\ntotal\t5\n"
        );
        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn green_tee_writes_the_piped_text() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let steps = parse("echo hi | tee copy.txt\n")?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("copy.txt")?, "hi\n");
        assert!(
            report
                .log
                .iter()
                .any(|line| line.starts_with("tee\tcopy.txt\t")),
            "log={:?}",
            report.log
        );
        assert!(report.log.iter().any(|line| line == "pipe\thi\\n"));
        cleanup(&[&dir, &state]);
        Ok(())
    }

    #[test]
    fn red_pipe_only_links_a_stdout_command_to_stdin_filters() -> io::Result<()> {
        for line in [
            "| wc -l\n",
            "cat a.txt |\n",
            "cat a.txt | | wc -l\n",
            "cp a b | wc -l\n",
            "cat a.txt | cp x y\n",
            "cat a.txt > f | wc -l\n",
        ] {
            assert!(only_unsupported(line), "accepted bad pipe: {line:?}");
        }
        Ok(())
    }

    /// T0 判据：一段真实 FS 工作脚本不改一个字符跑通，且 `verify` 仍严格成立。
    #[test]
    fn green_t0_script_runs_unchanged() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let script = "\
mkdir work
cd work
echo '# notes' > notes.txt
echo alpha >> notes.txt
echo beta >> notes.txt
cat notes.txt | grep a | wc -l
cat notes.txt | head -n 1 > first.txt
sed -i 's/alpha/ALPHA/' notes.txt
ls
cat first.txt
diff notes.txt first.txt
";
        let steps = parse(script)?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(engine.workspace().read("work/first.txt")?, "# notes\n");
        assert_eq!(
            engine.workspace().read("work/notes.txt")?,
            "# notes\nALPHA\nbeta\n"
        );
        assert!(report.log.iter().any(|line| line == "pipe\t2\\n"));
        assert!(report.log.iter().any(|line| line.starts_with("ls\t")));
        assert!(engine.verify()?.matched);
        cleanup(&[&dir, &state]);
        Ok(())
    }

    /// 判据的另一半：每一步都拿得出 `undo`，全撤销后世界回到起点。
    /// 只在不建目录的脚本上验——`rmdir` 要求目录空，而「删除＝不可见」会留下字节。
    #[test]
    fn green_t0_every_step_can_be_undone() -> io::Result<()> {
        let (dir, state, mut engine) = temp_engine()?;
        let before = engine.workspace().snapshot()?;
        let script = "\
echo a > a.txt
echo b >> a.txt
cat a.txt | head -n 1 > b.txt
sed -i 's/a/A/' a.txt
echo z | tee c.txt
cp a.txt d.txt
mv d.txt e.txt
rm b.txt
";
        let steps = parse(script)?;
        let report = run(&mut engine, &Caps::default_open(), &steps)?;
        assert!(report.ok, "report={report:?}");

        let instructions: Vec<u64> = engine
            .records()?
            .into_iter()
            .filter(|record| record.kind == crate::monitor::INSTRUCTION)
            .map(|record| record.seq)
            .collect();
        assert!(instructions.len() >= 8, "script produced {instructions:?}");
        for seq in instructions.iter().rev() {
            engine.undo(*seq)?;
        }
        assert_eq!(engine.workspace().snapshot()?, before);
        assert!(engine.verify()?.matched);
        cleanup(&[&dir, &state]);
        Ok(())
    }
}
