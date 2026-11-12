//! 账户 / 工作区 / session 模拟（运行期 `user/accounts/`）。

use crate::capability::{Caps, Capability, PermissionId};
use crate::engine::Engine;
use crate::kernel::{
    assert_instruction_rebuild, assert_restore_fails_after_tamper, copy_workspace_at,
    pre_substitute, tamper_instruction, AuthParams, Kernel, Lang, TamperSide,
};
use crate::machine;
use crate::message::{self, Role};
use crate::monitor::{EventKind, INSTRUCTION};
use crate::user_layout::UserRoot;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

const ACCOUNTS: &str = "accounts";

/// Project Euler #6 期望差（1..=100）。
pub const EULER6_ANSWER: &str = "25164150";

#[derive(Debug, Clone)]
pub struct Account {
    pub id: String,
    pub root: PathBuf,
}

impl Account {
    /// `user/accounts/<id>/` + profile + projects。
    pub fn create(user_tree: &UserRoot, account_id: &str) -> io::Result<Self> {
        validate_id(account_id)?;
        let root = user_tree.root().join(ACCOUNTS).join(account_id);
        fs::create_dir_all(root.join("profile"))?;
        fs::create_dir_all(root.join("projects"))?;
        fs::write(
            root.join("profile").join("account.json"),
            format!(
                "{{\n  \"id\": \"{}\",\n  \"version\": 1\n}}\n",
                escape(account_id)
            ),
        )?;
        Ok(Self {
            id: account_id.to_string(),
            root,
        })
    }

    pub fn open(user_tree: &UserRoot, account_id: &str) -> io::Result<Self> {
        validate_id(account_id)?;
        let root = user_tree.root().join(ACCOUNTS).join(account_id);
        if !root.is_dir() {
            return Err(io::Error::new(io::ErrorKind::NotFound, "account missing"));
        }
        Ok(Self {
            id: account_id.to_string(),
            root,
        })
    }

    pub fn ensure_workspace(&self, name: &str) -> io::Result<PathBuf> {
        validate_id(name)?;
        let dir = self.root.join("projects").join(name);
        fs::create_dir_all(&dir)?;
        Ok(dir)
    }

    pub fn workspace_path(&self, name: &str) -> PathBuf {
        self.root.join("projects").join(name)
    }
}

/// 打开工作区 Engine + 旁路 Kernel（log 在 `name.reassay`）。
pub fn open_workspace(
    account: &Account,
    workspace: &str,
    node_id: &str,
) -> io::Result<(Engine, Kernel)> {
    let ws = account.ensure_workspace(workspace)?;
    let engine = Engine::open(&ws)?;
    let kernel = Kernel::open(engine.state_dir(), node_id);
    Ok((engine, kernel))
}

/// 创建 session 对话（System 元块）。
pub fn create_session(
    engine: &mut Engine,
    dialogue: &str,
    permission_id: &PermissionId,
) -> io::Result<u64> {
    message::validate_dialogue(dialogue)?;
    let meta = format!("session\nworkspace\n{}\n", permission_id.wire());
    let block = message::append_block(engine, dialogue, Role::System, &meta)?;
    Ok(block.seq)
}

pub fn default_caps() -> Caps {
    Caps::complete_open()
}

pub fn local_auth(scope: &str) -> io::Result<AuthParams> {
    Ok(AuthParams::new(
        PermissionId::new("local")?,
        vec![Capability::Fs, Capability::Rust, Capability::Sql],
        scope,
    ))
}

const EULER6_SRC: &str = r#"fn main() {
    let n: u64 = 100;
    let sum: u64 = n * (n + 1) / 2;
    let sum_sq: u64 = n * (n + 1) * (2 * n + 1) / 6;
    println!("{}", sum * sum - sum_sq);
}
"#;

/// 账户 → Euler_6 → session → compiler.rust 预替换 → FS/rustc/runbin → 校验输出。
pub fn run_euler6_e2e(
    user_tree: &UserRoot,
    account_id: &str,
) -> io::Result<String> {
    let account = Account::create(user_tree, account_id)?;
    let (mut engine, mut kernel) = open_workspace(&account, "Euler_6", "euler6-node")?;
    let pid = PermissionId::new("local")?;
    let _ = create_session(&mut engine, "main", &pid)?;

    let caps = default_caps();
    kernel.admit(&caps, &local_auth("/")?)?;
    kernel.gate_instruction("compiler.rust")?;

    let pre = pre_substitute(Lang::Rust, "euler6.rs", EULER6_SRC, true, &[])?;
    let report = machine::run(&mut engine, &caps, &pre.steps)?;
    if !report.ok {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("euler6 steps failed: {:?}", report.log),
        ));
    }

    let out = report
        .log
        .iter()
        .find_map(|line| line.strip_prefix("runbin\teuler6\t"))
        .unwrap_or("")
        .trim()
        .to_string();
    if !out.contains(EULER6_ANSWER) {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("euler6 unexpected output: {out:?}"),
        ));
    }

    let _ = kernel.emit_event(
        "emitter",
        EventKind::External,
        "euler6/done",
        &format!("answer={out}"),
    )?;
    let _ = message::append_block(
        &mut engine,
        "main",
        Role::Assistant,
        &format!("Euler6 answer={out}\n"),
    )?;

    Ok(out)
}

/// Euler6 后 Kernel 基础验收：重构 / 篡改失败 / 时间点复制。
pub fn accept_kernel_foundations(
    engine: &Engine,
    copy_dest: &Path,
) -> io::Result<()> {
    // 1) forward/backward 指令级重构
    assert_instruction_rebuild(engine.state_dir(), engine.workspace())?;

    // 3) 拉取首条 instruction 时间点复制工作区
    let first_seq = engine
        .records()?
        .into_iter()
        .find(|r| r.kind == INSTRUCTION)
        .map(|r| r.seq)
        .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, "no instruction"))?;
    let n = copy_workspace_at(engine.state_dir(), Some(first_seq), copy_dest)?;
    if n == 0 {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            "copy_workspace_at produced empty tree",
        ));
    }

    // 2) 篡改 forward / backward 后复原必须失败（各测一次，用独立副本）
    for side in [TamperSide::Forward, TamperSide::Backward] {
        let stamp = match side {
            TamperSide::Forward => "fwd",
            TamperSide::Backward => "bwd",
        };
        let clone_state = engine.state_dir().with_file_name(format!(
            "{}-{}",
            engine
                .state_dir()
                .file_name()
                .and_then(|s| s.to_str())
                .unwrap_or("state"),
            stamp
        ));
        copy_dir_recursive(engine.state_dir(), &clone_state)?;
        tamper_instruction(&clone_state, first_seq, side)?;
        assert_restore_fails_after_tamper(&clone_state, engine.workspace())?;
        let _ = fs::remove_dir_all(&clone_state);
    }
    Ok(())
}

fn copy_dir_recursive(src: &Path, dst: &Path) -> io::Result<()> {
    fs::create_dir_all(dst)?;
    for entry in fs::read_dir(src)? {
        let entry = entry?;
        let ty = entry.file_type()?;
        let to = dst.join(entry.file_name());
        if ty.is_dir() {
            copy_dir_recursive(&entry.path(), &to)?;
        } else if ty.is_file() {
            fs::copy(entry.path(), to)?;
        }
    }
    Ok(())
}

fn validate_id(id: &str) -> io::Result<()> {
    if id.is_empty() || id.len() > 64 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "id length 1..=64",
        ));
    }
    if !id
        .chars()
        .all(|c| c.is_ascii_alphanumeric() || c == '_' || c == '-' || c == '.')
    {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "bad id charset",
        ));
    }
    Ok(())
}

fn escape(s: &str) -> String {
    s.replace('\\', "\\\\").replace('"', "\\\"")
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    fn temp_user() -> (PathBuf, UserRoot) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let root = std::env::temp_dir().join(format!("reassay-acc-{nanos}-{seq}"));
        let user = UserRoot::open(&root).unwrap();
        (root, user)
    }

    #[test]
    fn green_account_workspace_session() {
        let (root, user) = temp_user();
        let acc = Account::create(&user, "alice").unwrap();
        let (mut engine, kernel) = open_workspace(&acc, "Euler_6", "n0").unwrap();
        assert!(kernel.registry().get("compiler.rust").is_some());
        let pid = PermissionId::new("local").unwrap();
        let seq = create_session(&mut engine, "main", &pid).unwrap();
        assert_eq!(seq, 1);
        let _ = fs::remove_dir_all(root);
    }

    #[test]
    fn green_euler6_e2e_via_kernel() {
        let (root, user) = temp_user();
        let out = run_euler6_e2e(&user, "demo").unwrap();
        assert!(out.contains(EULER6_ANSWER));
        let _ = fs::remove_dir_all(root);
    }

    #[test]
    fn green_euler6_then_kernel_acceptance() {
        let (root, user) = temp_user();
        let account = Account::create(&user, "acc_accept").unwrap();
        let (mut engine, kernel) = open_workspace(&account, "Euler_6", "n-accept").unwrap();
        let pid = PermissionId::new("local").unwrap();
        create_session(&mut engine, "main", &pid).unwrap();
        let caps = default_caps();
        kernel.admit(&caps, &local_auth("/").unwrap()).unwrap();
        kernel.gate_instruction("compiler.rust").unwrap();
        let pre = pre_substitute(Lang::Rust, "euler6.rs", EULER6_SRC, true, &[]).unwrap();
        let report = machine::run(&mut engine, &caps, &pre.steps).unwrap();
        assert!(report.ok);
        let copy_dest = root.join("euler6-at-t0");
        accept_kernel_foundations(&engine, &copy_dest).unwrap();
        assert!(copy_dest.read_dir().unwrap().next().is_some());
        let _ = fs::remove_dir_all(root);
    }

    static NEXT: AtomicU64 = AtomicU64::new(0);
}
