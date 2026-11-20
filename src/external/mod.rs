//! 外部工具：在世界的副本里跑，只把差异合并成 `fs.*` 指令。
//!
//! 一条外部命令的生命周期：
//!
//! ```text
//! 准入（编译期）→ 复制世界到影子 → 在影子里跑 → 逐文件比对 → 差异落成 fs.* → 丢弃影子
//! ```
//!
//! 影子给的是**可观测差异**，不是写隔离：进程没有牢笼，它照样能写绝对路径、
//! 写世界本身、起子进程。所以这里的承诺只有一条——**看得见的那部分，可逆**。
//!
//! git 自己的库目录在 `<state>/vcs/`（世界外，见 `docs/02b`），工作树指向影子。
//! 因此 `commit` 只动 git 自己的状态，世界的差异仍由工作树比对得出。

pub mod browser;
pub mod cargo;
pub mod curl;
pub mod git;
pub mod go;
pub mod java;
pub mod node;
pub mod python;

pub use browser::{classify_start, needs_network_start, run_start};
pub use cargo::{classify_cargo, needs_network_cargo, run_cargo};
pub use curl::{classify_curl, needs_network_curl, run_curl, target_of};
pub use git::{classify_git, destructive, needs_network, run_git};
pub use go::{classify_go, needs_network_go, run_go};
pub use java::{classify_java, needs_network_java, run_java};
pub use node::{classify_node, needs_network_node, run_node};
pub use python::{classify_python, needs_network_python, run_python};

use crate::engine::Engine;
use crate::fs_workspace::FsWorkspace;
use crate::instruction::StoredEvent;
use crate::surface::Surface;
use std::collections::BTreeMap;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};

/// 已登记的外部工具名。
pub const GIT: &str = "git";
pub const CARGO: &str = "cargo";

/// 一次外部调用的结果。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ToolOutcome {
    /// 合并进链的指令条数。
    pub merged: usize,
    /// 每条合并指令的 seq。
    pub seqs: Vec<u64>,
    /// 进程输出（stdout + stderr），只进运行日志，不进链。
    pub text: String,
    /// 退出码，非零时由调用方决定是否中止脚本。
    pub ok: bool,
    /// 进程退出码原样（供日志）。
    pub exit: String,
}

/// 世界的副本：`work/` 是工作树，`home/` 与 `empty/` 是给 git 用的空目录。
pub struct Shadow {
    root: PathBuf,
}

/// `materialize` 观测：增量同步进 cache 时实际写入的文件数 / 字节。
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub struct MaterializeStats {
    pub cache_files_written: u64,
    pub cache_bytes_written: u64,
    pub work_links: u64,
    pub work_copies: u64,
}

impl Drop for Shadow {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.root);
    }
}

impl Shadow {
    /// 把世界写进影子：先增量同步持久 `cache/`（按内容 hash 跳过未变文件），
    /// 再 hardlink（失败则 copy）到本次 `work/`。见 `docs/02b`。
    pub fn materialize(workspace: &FsWorkspace, parent: &Path) -> io::Result<Self> {
        Self::materialize_with_stats(workspace, parent).map(|(shadow, _)| shadow)
    }

    pub fn materialize_with_stats(
        workspace: &FsWorkspace,
        parent: &Path,
    ) -> io::Result<(Self, MaterializeStats)> {
        static NEXT: AtomicU64 = AtomicU64::new(0);
        let cache = parent.join("cache");
        let stats = sync_cache(workspace, &cache)?;
        let root = parent.join(format!(
            "{}-{}",
            std::process::id(),
            NEXT.fetch_add(1, Ordering::Relaxed)
        ));
        if root.exists() {
            fs::remove_dir_all(&root)?;
        }
        fs::create_dir_all(root.join("work"))?;
        fs::create_dir_all(root.join("home"))?;
        fs::create_dir_all(root.join("empty"))?;
        let shadow = Self { root };
        let mut stats = stats;
        for (path, _) in workspace.snapshot()? {
            let source = cache.join(path.split('/').collect::<PathBuf>());
            let target = shadow.work().join(path.split('/').collect::<PathBuf>());
            if let Some(parent) = target.parent() {
                fs::create_dir_all(parent)?;
            }
            match fs::hard_link(&source, &target) {
                Ok(()) => stats.work_links = stats.work_links.saturating_add(1),
                Err(_) => {
                    fs::copy(&source, &target)?;
                    stats.work_copies = stats.work_copies.saturating_add(1);
                }
            }
        }
        Ok((shadow, stats))
    }

    pub fn work(&self) -> PathBuf {
        self.root.join("work")
    }

    pub fn home(&self) -> PathBuf {
        self.root.join("home")
    }

    pub fn empty(&self) -> PathBuf {
        self.root.join("empty")
    }

    /// 比对影子与真世界，得出要合并的指令。
    ///
    /// `derived` 是这次调用声明的派生面（如 `cargo` 的 `target/`）：那是构建
    /// 产物的落点，**不是被保护的部分**，不合并、不入链。
    ///
    /// 新增或改字节 → `fs.redirect`（逆元＝真世界前像）；
    /// 影子删掉而世界还在 → `fs.rm`（只写不可见标记，可复原）。
    /// 目录不在世界模型里，所以空目录的变化自然不出现。
    pub fn merge(
        &self,
        workspace: &FsWorkspace,
        surface: &Surface,
    ) -> io::Result<Vec<StoredEvent>> {
        let world = workspace.snapshot()?;
        let shadow = snapshot_dir(&self.work())?;
        let mut out = Vec::new();
        for (path, bytes) in &shadow {
            if !surface.protects(path) {
                continue;
            }
            match world.get(path) {
                Some(old) if old == bytes => {}
                Some(_) => out.push(StoredEvent::redirect(path.clone(), bytes.clone())),
                None => {
                    // 世界里有这个路径但被 `rm` 藏过：先复原，否则写进去仍然不可见。
                    if workspace.is_hidden(path) {
                        out.push(StoredEvent::rm_undo(path.clone()));
                    }
                    out.push(StoredEvent::redirect(path.clone(), bytes.clone()));
                }
            }
        }
        for path in world.keys() {
            if !shadow.contains_key(path) && !workspace.is_hidden(path) && surface.protects(path) {
                out.push(StoredEvent::rm(path.clone()));
            }
        }
        Ok(out)
    }
}

/// `cd` 的前缀只能是世界内的相对路径。
fn validate_cwd(cwd: &str) -> io::Result<()> {
    if cwd.is_empty() {
        return Ok(());
    }
    for segment in cwd.split('/') {
        if segment.is_empty() || segment == "." || segment == ".." || segment.starts_with('.') {
            return Err(reject("git must run inside the world"));
        }
    }
    Ok(())
}

/// 将世界增量同步到持久 cache：同 sha256 则跳过写入。
fn sync_cache(workspace: &FsWorkspace, cache: &Path) -> io::Result<MaterializeStats> {
    fs::create_dir_all(cache)?;
    let world = workspace.snapshot()?;
    let mut stats = MaterializeStats::default();
    let mut keep = std::collections::BTreeSet::new();
    for (path, bytes) in &world {
        keep.insert(path.clone());
        let target = cache.join(path.split('/').collect::<PathBuf>());
        let same = match fs::read(&target) {
            Ok(existing) => existing == *bytes,
            Err(_) => false,
        };
        if same {
            continue;
        }
        if let Some(parent) = target.parent() {
            fs::create_dir_all(parent)?;
        }
        fs::write(&target, bytes)?;
        stats.cache_files_written = stats.cache_files_written.saturating_add(1);
        stats.cache_bytes_written = stats.cache_bytes_written.saturating_add(bytes.len() as u64);
    }
    prune_cache(cache, cache, &keep)?;
    Ok(stats)
}

fn prune_cache(
    base: &Path,
    dir: &Path,
    keep: &std::collections::BTreeSet<String>,
) -> io::Result<()> {
    if !dir.is_dir() {
        return Ok(());
    }
    for entry in fs::read_dir(dir)? {
        let entry = entry?;
        let path = entry.path();
        let meta = entry.metadata()?;
        if meta.is_dir() {
            prune_cache(base, &path, keep)?;
            if fs::read_dir(&path)?.next().is_none() {
                let _ = fs::remove_dir(&path);
            }
            continue;
        }
        let rel = path
            .strip_prefix(base)
            .unwrap_or(&path)
            .to_string_lossy()
            .replace('\\', "/");
        if !keep.contains(&rel) {
            let _ = fs::remove_file(&path);
        }
    }
    Ok(())
}

/// 影子工作树 → `相对路径 → 字节`。跳过符号链接，与世界的 `list()` 一致。
fn snapshot_dir(dir: &Path) -> io::Result<BTreeMap<String, Vec<u8>>> {
    let mut out = BTreeMap::new();
    collect(dir, dir, &mut out)?;
    Ok(out)
}

fn collect(base: &Path, dir: &Path, out: &mut BTreeMap<String, Vec<u8>>) -> io::Result<()> {
    for entry in fs::read_dir(dir)? {
        let entry = entry?;
        let path = entry.path();
        let metadata = fs::symlink_metadata(&path)?;
        if metadata.file_type().is_symlink() {
            continue;
        }
        if metadata.is_dir() {
            collect(base, &path, out)?;
            continue;
        }
        let relative = path
            .strip_prefix(base)
            .map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "shadow path escaped"))
            .map(|p| p.to_string_lossy().replace('\\', "/"))?;
        out.insert(relative, fs::read(&path)?);
    }
    Ok(())
}

fn reject(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message.to_string())
}

/// 路径是否落在声明的派生面里。声明面里的东西不是被保护的部分。
/// Windows 的 `\\?\` 前缀 git 不认（`fatal: not a git repository`）。
/// `state_dir()` 是规范化过的路径，交给 git 之前要还原成普通形态。
pub(super) fn plain(path: &Path) -> String {
    let text = path.display().to_string();
    match text.strip_prefix(r"\\?\") {
        Some(stripped) => stripped.to_string(),
        None => text,
    }
}

/// 程序从哪儿来：影子里的产物，还是宿主上的名字/绝对路径。
pub enum Target<'a> {
    /// 影子工作树里的文件（刚编译出来的产物）。
    InShadow(String),
    /// 宿主上的程序：PATH 上的名字（`rustc`、`node`），或解析出来的绝对路径
    /// （uv 管的解释器不在 PATH 上，这是常态而不是异常）。
    OnPath(&'a str),
}

/// 在影子里跑一个程序，然后把差异合并进链。
///
/// 和 git / cargo 同一条路：外部进程不直接写世界，写的是副本；合并时才落成 `fs.*`。
pub struct Program<'a> {
    pub target: Target<'a>,
    pub args: Vec<String>,
    /// 影子内的工作目录前缀（空＝影子根）。
    pub cwd: String,
    /// 这次调用声明的派生面；`&[]` 表示产物算世界内容。
    pub derived: &'a [&'a str],
    /// 这一门工具要求的固定环境变量（可复现、别读宿主状态）。
    pub env: Vec<(String, String)>,
    /// 这些变量的值改成影子的 `home/`：缓存、user-site、配置都从这里派生，
    /// 免得写进真实 `%APPDATA%` 之后「同样的世界产出不同的字节」。
    pub home_env: &'a [&'a str],
    /// 非零退出是否只记账、不中止（脚本运行＝true，编译器＝false）。
    pub tolerate_failure: bool,
    /// 跑的时候把依赖树接到影子里的 `node_modules`（见 [`deps_dir`]）。
    ///
    /// 依赖树是**工具链缓存**，不是世界内容：它由清单（`package.json` + lockfile）
    /// 唯一确定，能重建。所以它不进链，也不必进世界——和 `cargo` 的 registry 同一档。
    pub deps: bool,
}

/// 程序跑了、但自己退出非零。和「门口拒了」不是一回事：这里放行了，是它自己
/// 决定不干（比如 agent 按路径名拒密文）。denial 流只记后者。
#[derive(Debug)]
pub struct ToolFailed {
    pub exit: String,
    pub text: String,
}

impl std::fmt::Display for ToolFailed {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "exit {}: {}", self.exit, self.text.trim())
    }
}

impl std::error::Error for ToolFailed {}

/// 这条错误是不是「进程跑了但退出非零」（而不是没起来、或合并失败）。
pub fn ran_and_failed(error: &io::Error) -> bool {
    error
        .get_ref()
        .map(|inner| inner.downcast_ref::<ToolFailed>().is_some())
        .unwrap_or(false)
}

pub fn run_in_shadow(engine: &mut Engine, program: Program<'_>) -> io::Result<ToolOutcome> {
    validate_cwd(&program.cwd)?;
    let state = engine.state_dir().to_path_buf();
    let shadow = Shadow::materialize(engine.workspace(), &state.join("shadow"))?;
    let surface = Surface::load(&state)?.with_derived(program.derived);
    // 依赖树在跑的时候才接到影子里：接的是 junction（`collect` 跳过链接），所以
    // 合并时它既不是新增也不是删除——它根本不是世界内容。
    let link = if program.deps {
        link_deps(&shadow, &state)?
    } else {
        None
    };
    let exe = match &program.target {
        Target::InShadow(name) => in_shadow_bin(&shadow, name),
        Target::OnPath(name) => PathBuf::from(name),
    };
    // 世界只存 (path, bytes)，不存 mode；Linux 跑影子里的产物前补可执行位。
    if matches!(program.target, Target::InShadow(_)) {
        ensure_executable(&exe)?;
    }
    let mut command = std::process::Command::new(&exe);
    command.args(&program.args);
    let work = shadow
        .work()
        .join(program.cwd.split('/').collect::<PathBuf>());
    command
        .current_dir(if work.is_dir() {
            work
        } else {
            shadow.work().to_path_buf()
        })
        .env("HOME", shadow.home())
        .env("XDG_CONFIG_HOME", shadow.home())
        .env("TMP", shadow.home())
        .env("TEMP", shadow.home());
    for name in program.home_env {
        command.env(name, shadow.home());
    }
    for (name, value) in &program.env {
        command.env(name, value);
    }
    let output = command.output().map_err(|error| {
        io::Error::new(
            error.kind(),
            format!("cannot spawn {}: {error}", exe.display()),
        )
    })?;
    // 先拆链接再合并：链接本身不该出现在差分里（`collect` 也会跳过它）。
    if let Some(link) = link {
        unlink_deps(&link);
    }
    // 先合并再报错：进程可能已经写了一半，那半也要进链。
    let commands = shadow.merge(engine.workspace(), &surface)?;
    let mut seqs = Vec::with_capacity(commands.len());
    for command in commands {
        seqs.push(engine.execute(command)?);
    }
    let tool_name = match &program.target {
        Target::InShadow(name) => name.as_str(),
        Target::OnPath(name) => name,
    };
    let _ = crate::tool_map::record(engine.state_dir(), tool_name, &program.args, &seqs);
    let mut text = String::from_utf8_lossy(&output.stdout).into_owned();
    if !output.stderr.is_empty() {
        if !text.is_empty() && !text.ends_with('\n') {
            text.push('\n');
        }
        text.push_str(&String::from_utf8_lossy(&output.stderr));
    }
    // bash 语义：命令失败不中止脚本，只记退出码。编译类由调用方自行判 ok。
    let exit = output
        .status
        .code()
        .map(|code| code.to_string())
        .unwrap_or_else(|| output.status.to_string());
    let ok = output.status.success();
    if !ok && !program.tolerate_failure {
        // 进程**跑了**、自己退出非零：这是工具的行为，不是门口的拒绝。
        // 调用方要把这两件事分开记账——只有门口拒的才进 `denial` 流。
        return Err(io::Error::new(
            io::ErrorKind::Other,
            ToolFailed {
                exit,
                text: text.clone(),
            },
        ));
    }
    Ok(ToolOutcome {
        merged: seqs.len(),
        seqs,
        text,
        ok,
        exit,
    })
}

/// 工具链缓存的落点：`<state>/deps`。和日志、对象库同一个 state 目录，但在世界的
/// 外面——它记的是「装过什么」，世界记的是「写了什么」。
pub fn deps_dir(state: &Path) -> PathBuf {
    state.join("deps")
}

/// 把依赖树接到影子里：`<shadow>/work/node_modules` → `<state>/deps/node_modules`。
///
/// 返回 `None` 有两种情况，都不用报错：世界自己带了 `node_modules`（那是它的内容，
/// 不抢），或者链接建不出来（那就当没有依赖树，命令自己会失败）。
fn link_deps(shadow: &Shadow, state: &Path) -> io::Result<Option<PathBuf>> {
    let target = deps_dir(state).join("node_modules");
    fs::create_dir_all(&target)?;
    let link = shadow.work().join("node_modules");
    if fs::symlink_metadata(&link).is_ok() {
        return Ok(None);
    }
    make_junction(&link, &target)?;
    Ok(Some(link))
}

#[cfg(windows)]
fn make_junction(link: &Path, target: &Path) -> io::Result<()> {
    // junction 不需要签发符号链接的特权，普通用户也能建——这是选它而不是
    // `symlink_dir` 的唯一理由。输出吞掉：`mklink` 会往 stdout 打一行，
    // 混进命令自己的输出里就成了噪音。
    let status = std::process::Command::new("cmd")
        .args(["/c", "mklink", "/J"])
        .arg(link)
        .arg(target)
        .stdout(std::process::Stdio::null())
        .stderr(std::process::Stdio::null())
        .status()?;
    if status.success() {
        Ok(())
    } else {
        Err(reject("cannot link the dependency tree into the shadow"))
    }
}

#[cfg(not(windows))]
fn make_junction(link: &Path, target: &Path) -> io::Result<()> {
    std::os::unix::fs::symlink(target, link)
}

/// 拆链接：`remove_dir` 只摘掉 junction 本身，不碰缓存里的东西。
/// 用 `remove_dir_all` 会跟着链接把依赖树删掉——那是缓存，不该被一次运行清空。
fn unlink_deps(link: &Path) {
    let _ = fs::remove_dir(link);
}

fn in_shadow_bin(shadow: &Shadow, name: &str) -> PathBuf {
    let direct = shadow.work().join(name.split('/').collect::<PathBuf>());
    if direct.is_file() {
        return direct;
    }
    if cfg!(windows) && !name.ends_with(".exe") {
        let exe = shadow
            .work()
            .join(format!("{name}.exe").split('/').collect::<PathBuf>());
        if exe.is_file() {
            return exe;
        }
    }
    direct
}

/// 补齐 Unix 执行位。不进链、不进世界模型——只服务影子里的 `Command::new`。
fn ensure_executable(path: &Path) -> io::Result<()> {
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        if !path.is_file() {
            return Ok(());
        }
        let meta = fs::metadata(path)?;
        let mut perms = meta.permissions();
        let mode = perms.mode();
        if mode & 0o111 == 0 {
            perms.set_mode(mode | 0o111);
            fs::set_permissions(path, perms)?;
        }
    }
    #[cfg(not(unix))]
    {
        let _ = path;
    }
    Ok(())
}
