//! REUSE 旁侧：[`engine.reuse/`](../engine.reuse/)（effect 屏障 / 可逆引擎形态）。
//! 主路径：`execute` / `exec_safe_sql` 经 Kernel `gate_instruction` + Bus（HLC）再入世界（ROADMAP P4）。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::{decode_pair, KindSet, StoredEvent};
use crate::kernel::{Endpoint, Kernel};
#[cfg(test)]
use crate::monitor::DENIAL;
use crate::monitor::{replay_internal_state, EventKind, Monitor, ReplayState, INSTRUCTION};
use crate::objects::ObjectStore;
use crate::permission;
use crate::record::Record;
use crate::sql_exec::ProfileSqlExec;
use crate::sql_subset::SafeSql;
use crate::user::{self, UserId};
use std::io;
use std::path::{Path, PathBuf};

pub struct Engine {
    workspace: FsWorkspace,
    kinds: KindSet,
    monitor: Monitor,
    state_root: PathBuf,
    sql: Option<Box<dyn ProfileSqlExec>>,
    kernel: Kernel,
    /// 唯一权限主体。**由 interface 在每条指令／每次调用时给**；`None` ＝ 没给，
    /// 此时任何执行都拒（不拿环境变量或全局状态补）。
    user: Option<UserId>,
}

impl Engine {
    /// 唯一构造入口：`user_id` 由 interface 在每条指令上给（没有无用户构造）。
    pub fn open_as(root: impl AsRef<Path>, user: UserId) -> io::Result<Self> {
        let workspace = open_workspace(root)?;
        let state = state_root(workspace.root())?;
        ensure_state_outside(workspace.root(), &state)?;
        let monitor = Monitor::open(&state)?;
        let kernel = Kernel::open(&state, "engine");
        Ok(Self {
            workspace,
            kinds: KindSet::standard(),
            monitor,
            state_root: state,
            sql: None,
            kernel,
            user: Some(user),
        })
    }

    /// 挂上 ADR-0027 SQL 事件库（通常为 `reassay-sql::{SqliteStore,PgStore}` 桥）。
    pub fn attach_sql(&mut self, sql: Box<dyn ProfileSqlExec>) {
        self.sql = Some(sql);
    }

    pub fn exec_safe_sql(&mut self, stmt: &SafeSql, project_id: Option<&str>) -> io::Result<u64> {
        self.authorize(user::Action::Write)?;
        self.admit_protected("sql", Endpoint::Sql, "sql/exec", project_id.unwrap_or(""))?;
        match self.sql.as_mut() {
            Some(sql) => sql.exec_safe_sql(stmt, project_id),
            None => Err(io::Error::new(
                io::ErrorKind::Unsupported,
                "no SQL EventStore attached; open user log via reassay-sql",
            )),
        }
    }

    #[cfg(test)]
    pub fn with_kinds(
        workspace: FsWorkspace,
        kinds: KindSet,
        monitor: Monitor,
        state_root: PathBuf,
    ) -> Self {
        let kernel = Kernel::open(&state_root, "engine-test");
        Self {
            workspace,
            kinds,
            monitor,
            state_root,
            sql: None,
            kernel,
            // 测试里显式给一个用户，走与 interface 相同的路径。
            user: Some(UserId::local()),
        }
    }

    /// 换权限主体（同一次进程内演练多个用户；生产入口用 [`Self::open_as`]）。
    pub fn with_user(mut self, user: UserId) -> Self {
        self.user = Some(user);
        self
    }

    /// 模拟「接口没给 user_id」：只给测试用，生产侧没有这条路径。
    #[cfg(test)]
    pub fn without_user(mut self) -> Self {
        self.user = None;
        self
    }

    /// 当前权限主体；没给过就是 `None`。
    pub fn user(&self) -> Option<&UserId> {
        self.user.as_ref()
    }

    /// 唯一权限点。
    ///
    /// `user_id` 由 interface 传入（`open_as`／`with_user`）；没传＝拒绝执行，
    /// 不拿环境变量或进程全局补。判定读 `acl/<user_id>`（权限表＝受保护内容）。
    pub fn authorize(&self, action: user::Action) -> io::Result<()> {
        let Some(user) = self.user.as_ref() else {
            return Err(io::Error::new(
                io::ErrorKind::PermissionDenied,
                format!(
                    "user_id required before {}: the interface must pass one per instruction",
                    action.as_str()
                ),
            ));
        };
        if permission::allows(&self.workspace, user, action)? {
            return Ok(());
        }
        Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            format!(
                "user {} has no {} right: no acl/{} entry (permission table is protected content)",
                user.value(),
                action.as_str(),
                user.value()
            ),
        ))
    }

    /// `acl/` 是保留路径：只有 kernel 能写。
    ///
    /// 否则任何人拿到写权就能给自己加权限（「不可申请」）；这一条先于写权限判定。
    fn refuse_self_grant(&self, path: &str) -> io::Result<()> {
        if !permission::is_reserved(path) {
            return Ok(());
        }
        let kernel = self.user.map(|user| user.is_kernel()).unwrap_or(false);
        if kernel {
            return Ok(());
        }
        Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            format!("acl/ is reserved: {path} can only be written by kernel"),
        ))
    }

    /// kernel 发号：`acl/` 里最大 id ＋ 1，从 `1` 起（`0` 保留给 kernel）。
    ///
    /// 不发号表：号从**现有权限表**推出来，所以「发到哪」永远是 `fold(chain)` 的结果，
    /// 链外没有计数器可漂移。跨进程同时发号要靠授权窗口互斥（见 F19 的 ④）。
    pub fn next_user_id(&self) -> io::Result<u64> {
        let mut max = 0u64;
        for path in self.workspace.list()? {
            let Some(rest) = path.strip_prefix(permission::DIR) else {
                continue;
            };
            let Some(id) = rest
                .trim_start_matches(['/', '\\'])
                .split(['/', '\\'])
                .next()
            else {
                continue;
            };
            if let Ok(id) = id.parse::<u64>() {
                max = max.max(id);
            }
        }
        Ok(max.saturating_add(1))
    }

    /// kernel 发放一个身份：一次普通的受保护写（`acl/<next>`）。
    ///
    /// 分配即授权：写进去的权利立刻生效；撤销＝`undo` 这条写，或 [`Self::revoke`]。
    pub fn grant(&mut self, rights: &[user::Action]) -> io::Result<u64> {
        let Some(user) = self.user else {
            return Err(io::Error::new(
                io::ErrorKind::PermissionDenied,
                "user_id required before grant",
            ));
        };
        if !user.is_kernel() {
            return Err(io::Error::new(
                io::ErrorKind::PermissionDenied,
                format!("only kernel can grant; user {} cannot apply", user.value()),
            ));
        }
        let id = self.next_user_id()?;
        let path = permission::path_of(&UserId::new(id));
        let body: String = rights
            .iter()
            .map(|action| format!("{}\n", action.as_str()))
            .collect();
        self.execute(StoredEvent::redirect(path, body.into_bytes()))?;
        Ok(id)
    }

    /// 把某个身份的权利归零（旧 id 提权后归零＝一次普通的受保护写）。
    pub fn revoke(&mut self, id: u64) -> io::Result<u64> {
        let path = permission::path_of(&UserId::new(id));
        self.execute(StoredEvent::redirect(path, Vec::new()))
    }

    /// 提权：发新号并给权，然后把旧号归零。
    ///
    /// 两条写都是普通 stored event（先发新、后归零），所以「旧 id 立刻归零」在链上
    /// 是一段可重放、可撤销的序列，不是原地改权限。
    pub fn promote(&mut self, from: u64, rights: &[user::Action]) -> io::Result<u64> {
        let id = self.grant(rights)?;
        self.revoke(from)?;
        Ok(id)
    }

    pub fn workspace(&self) -> &FsWorkspace {
        &self.workspace
    }
    pub fn state_dir(&self) -> &Path {
        &self.state_root
    }

    pub fn kernel(&self) -> &Kernel {
        &self.kernel
    }

    pub fn kernel_mut(&mut self) -> &mut Kernel {
        &mut self.kernel
    }

    pub fn records(&self) -> io::Result<Vec<Record>> {
        self.monitor.records()
    }

    pub fn monitor(&self) -> &crate::monitor::Monitor {
        &self.monitor
    }

    /// FS 指令：KindSet 文法门 + Kernel Protected 门 + Bus/HLC，再写世界与 log。
    pub fn execute(&mut self, command: StoredEvent) -> io::Result<u64> {
        // 权限先于一切：user_id 由 interface 在每条指令上给；`acl/` 只许 kernel 写。
        self.authorize(user::Action::Write)?;
        // 权限表的写：先记「开始修改」的时刻，落链时再记「修改完成」——两者之间是授权窗口。
        let begin = permission::is_reserved(command.path()).then(|| self.kernel.hlc.tick());
        if let Err(error) = self.refuse_self_grant(command.path()) {
            return Err(self.deny(command.path(), error));
        }
        self.admit_protected("fs", Endpoint::Fs, "instruction/execute", command.path())?;
        if let Err(error) = self.kinds.admits(&command) {
            return Err(self.deny(command.path(), error));
        }

        let inverse = match command.inverse(&self.workspace) {
            Ok(inverse) => inverse,
            Err(error) => return Err(self.deny(command.path(), error)),
        };
        if let Err(error) = self.apply_command(&command) {
            return Err(self.deny(command.path(), error));
        }
        let executor = self
            .user
            .expect("authorize() above guarantees a user_id")
            .value();
        let finish = self.kernel.hlc.tick();
        match self
            .monitor
            .instruction(executor, &finish, begin.as_ref(), &command, &inverse)
        {
            Ok(seq) => Ok(seq),
            Err(error) => {
                let _ = self.apply_command(&inverse);
                Err(error)
            }
        }
    }

    fn admit_protected(
        &mut self,
        source_id: &str,
        from: Endpoint,
        topic: &str,
        body: &str,
    ) -> io::Result<()> {
        self.kernel.gate_instruction(source_id)?;
        let _ = self
            .kernel
            .bus
            .send(&mut self.kernel.hlc, from, Endpoint::Kernel, topic, body);
        Ok(())
    }

    fn apply_command(&self, command: &StoredEvent) -> io::Result<()> {
        match command {
            // `rm`：只写不可见标记，字节原地不动（O(1)）。
            StoredEvent::Rm { path } => {
                if self.workspace.has_hidden_root() {
                    // 隐藏后仍保留 CAS 绑定，供对象库检索；不删 blob。
                    if let Ok(bytes) = self.workspace.read_bytes(path) {
                        let _ = self.objects().put_and_bind(path, &bytes);
                    }
                    return self.workspace.hide(path);
                }
                let prior = self.workspace.read_bytes(path)?;
                self.retain_object(path, &prior)?;
                self.workspace.remove(path)
            }
            StoredEvent::RmUndo { path } => {
                if self.workspace.has_hidden_root() {
                    if !self.workspace.is_hidden(path) {
                        return Err(io::Error::new(
                            io::ErrorKind::NotFound,
                            "no hidden marker for restore",
                        ));
                    }
                    return self.workspace.unhide(path);
                }
                if self.workspace.exists_file(path)? {
                    return Err(io::Error::new(
                        io::ErrorKind::AlreadyExists,
                        "restore target already present",
                    ));
                }
                let bytes = self.recall_object(path)?.ok_or_else(|| {
                    io::Error::new(io::ErrorKind::NotFound, "no retained bytes for restore")
                })?;
                self.workspace.write_bytes(path, &bytes)?;
                // 复原后仍保留 CAS 绑定（refcount 已在 retain 时 +1）。
                Ok(())
            }
            StoredEvent::Redirect { path, content } => {
                self.workspace.write_bytes(path, content)?;
                self.objects().put_and_bind(path, content)?;
                Ok(())
            }
            other => {
                other.apply(&self.workspace)?;
                self.refresh_objects_after(other)?;
                Ok(())
            }
        }
    }

    fn refresh_objects_after(&self, command: &StoredEvent) -> io::Result<()> {
        match command {
            StoredEvent::Rm { .. } | StoredEvent::RmUndo { .. } | StoredEvent::Redirect { .. } => {
                Ok(())
            }
            StoredEvent::Rmdir { .. } | StoredEvent::Mkdir { .. } => Ok(()),
            StoredEvent::Mv { src, dst } => {
                self.objects().unbind(src)?;
                if let Ok(bytes) = self.workspace.read_bytes(dst) {
                    self.objects().put_and_bind(dst, &bytes)?;
                }
                Ok(())
            }
            StoredEvent::Cp { dst, .. }
            | StoredEvent::RedirectAppend { path: dst, .. }
            | StoredEvent::SedSubst { path: dst, .. }
            | StoredEvent::SedInsert { path: dst, .. }
            | StoredEvent::SedDelete { path: dst, .. }
            | StoredEvent::Restore { path: dst, .. } => {
                if let Ok(bytes) = self.workspace.read_bytes(dst) {
                    self.objects().put_and_bind(dst, &bytes)?;
                }
                Ok(())
            }
        }
    }

    pub fn objects(&self) -> ObjectStore {
        ObjectStore::open(&self.state_root)
    }

    pub fn undo(&mut self, seq: u64) -> io::Result<u64> {
        self.authorize(user::Action::Undo)?;
        let record = self
            .monitor
            .record(seq)?
            .filter(|record| record.kind == INSTRUCTION)
            .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, "instruction seq not found"))?;
        let (_, inverse) = decode_pair(&record.payload)?;
        self.execute(inverse)
    }

    pub fn event(&mut self, kind: EventKind, contract: &str, payload: &str) -> io::Result<u64> {
        let stamp = self.kernel.hlc.tick();
        self.monitor
            .event(kind, contract, &format!("{}\t{}", stamp.wire(), payload))
    }

    /// 拒绝对外调用等写入 denial 流（ADR-0025）；不静默丢弃。
    pub fn record_denial(&mut self, attempt: &str, reason: &str) -> io::Result<u64> {
        let stamp = self.kernel.hlc.tick();
        self.monitor.denial(&stamp, attempt, reason)
    }

    pub fn verify(&self) -> io::Result<ReplayState> {
        replay_internal_state(&self.monitor, &self.workspace)
    }

    #[cfg(test)]
    pub fn denial_count(&self) -> io::Result<u64> {
        Ok(self
            .monitor
            .records()?
            .iter()
            .filter(|record| record.kind == DENIAL)
            .count() as u64)
    }

    fn retain_object(&self, relative: &str, bytes: &[u8]) -> io::Result<()> {
        self.objects().put_and_bind(relative, bytes).map(|_| ())
    }

    fn recall_object(&self, relative: &str) -> io::Result<Option<Vec<u8>>> {
        self.objects().recall_path(relative)
    }

    fn deny(&mut self, attempt: &str, error: io::Error) -> io::Error {
        let stamp = self.kernel.hlc.tick();
        match self.monitor.denial(&stamp, attempt, &error.to_string()) {
            Ok(seq) => io::Error::new(error.kind(), format!("denied at {seq}: {error}")),
            Err(record_error) => record_error,
        }
    }
}

/// 打开世界并挂上隐藏集与**丢弃物**清单；`list`/`read` 等只读入口也须走这里，
/// 否则已 `rm` 的路径仍会被读到、`target/` 会撑爆链。
pub fn open_workspace(root: impl AsRef<Path>) -> io::Result<FsWorkspace> {
    let mut workspace = FsWorkspace::open(root)?;
    let state = state_root(workspace.root())?;
    ensure_state_outside(workspace.root(), &state)?;
    workspace.set_hidden_root(state.join("hidden"))?;
    Ok(workspace)
}

fn ensure_state_outside(root: &Path, state: &Path) -> io::Result<()> {
    if state.starts_with(root) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "state root must be outside the subtree",
        ));
    }
    Ok(())
}

pub fn state_root(root: &Path) -> io::Result<PathBuf> {
    let name = root
        .file_name()
        .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidInput, "workspace root needs a name"))?
        .to_string_lossy();
    Ok(root.with_file_name(format!("{name}.reassay")))
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_dirs() -> (PathBuf, PathBuf) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-engine-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let state = dir.with_file_name(format!(
            "{}-state",
            dir.file_name().unwrap().to_string_lossy()
        ));
        fs::create_dir_all(&dir).unwrap();
        (dir, state)
    }

    fn engine(dir: &Path, state: &Path, kinds: KindSet) -> Engine {
        let workspace = FsWorkspace::open(dir).unwrap();
        let monitor = Monitor::open(state).unwrap();
        Engine::with_kinds(workspace, kinds, monitor, state.to_path_buf())
    }

    /// 接口没给 `user_id` 就不执行：内核不拿环境变量或全局状态补。
    #[test]
    fn red_execute_without_interface_user_is_refused() {
        let (dir, state) = temp_dirs();
        let mut bare = engine(&dir, &state, KindSet::standard()).without_user();
        let refused = bare
            .execute(StoredEvent::redirect("a.txt", b"x".to_vec()))
            .expect_err("no user_id means no execution");
        assert_eq!(refused.kind(), io::ErrorKind::PermissionDenied);
        assert!(refused.to_string().contains("user_id required"));
        fs::remove_dir_all(&dir).unwrap();
        fs::remove_dir_all(&state).unwrap();
    }

    /// 构建产物**不豁免**：`target/` 也是世界的一部分，写入照常入链，
    /// 因为「影响工作区的东西都要能进 log」——排除法会让链与快照对不上。
    #[test]
    fn build_outputs_are_tracked_like_any_other_path() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        engine
            .execute(StoredEvent::redirect("src.txt", b"code".to_vec()))
            .unwrap();
        let seq = engine
            .execute(StoredEvent::redirect("target/app.exe", b"bin".to_vec()))
            .unwrap();
        assert_eq!(engine.workspace().read("target/app.exe").unwrap(), "bin");
        assert_eq!(engine.denial_count().unwrap(), 0);
        // 链能自证：世界与重放一致，且可撤销。
        assert!(engine.verify().unwrap().matched);
        engine.undo(seq).unwrap();
        assert!(!engine.workspace().exists_file("target/app.exe").unwrap());
        assert!(engine.verify().unwrap().matched);

        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn execute_undo_and_replay_are_consistent() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        engine
            .execute(StoredEvent::redirect("f.txt", b"one".to_vec()))
            .unwrap();
        engine
            .event(EventKind::Outbound, "model/2026-07-28", "request")
            .unwrap();
        engine
            .event(EventKind::External, "model/2026-07-28", "reply")
            .unwrap();
        let second = engine
            .execute(StoredEvent::redirect("f.txt", b"two".to_vec()))
            .unwrap();
        let undone = engine.undo(second).unwrap();
        assert!(undone > second);
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "one");
        let state_report = engine.verify().unwrap();
        assert_eq!(state_report.instructions, 3);
        assert_eq!(state_report.external_events, 1);
        assert_eq!(state_report.outbound_events, 1);
        assert_eq!(state_report.denials, 0);
        assert!(state_report.matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn execute_goes_through_kernel_bus_with_hlc() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        assert_eq!(engine.kernel().bus.len(), 0);
        engine
            .execute(StoredEvent::redirect("k.txt", b"gated".to_vec()))
            .unwrap();
        assert!(engine.kernel().bus.len() >= 1);
        let peek = engine.kernel().hlc.peek();
        assert!(!peek.wire().is_empty());
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn undo_of_delete_restores_the_file() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        engine
            .execute(StoredEvent::redirect("a.bin", vec![0, 255, 9]))
            .unwrap();
        let removed = engine.execute(StoredEvent::rm("a.bin")).unwrap();
        assert!(!engine.workspace().exists_file("a.bin").unwrap());
        engine.undo(removed).unwrap();
        assert_eq!(
            engine.workspace().read_bytes("a.bin").unwrap(),
            vec![0, 255, 9]
        );
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn delete_and_restore_round_trip_keeps_bytes() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        engine
            .execute(StoredEvent::redirect("note.txt", b"keep me".to_vec()))
            .unwrap();
        engine.execute(StoredEvent::rm("note.txt")).unwrap();
        assert!(!engine.workspace().exists_file("note.txt").unwrap());
        engine.execute(StoredEvent::rm_undo("note.txt")).unwrap();
        assert_eq!(engine.workspace().read("note.txt").unwrap(), "keep me");
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn edit_insert_append_are_invertible() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        engine
            .execute(StoredEvent::redirect("f.txt", b"a\nb\nc\n".to_vec()))
            .unwrap();
        let edit = engine
            .execute(StoredEvent::sed_subst("f.txt", 2, 2, b"BB\n"))
            .unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nBB\nc\n");
        engine.undo(edit).unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nb\nc\n");
        let append = engine
            .execute(StoredEvent::append_redirect("f.txt", b"d\n"))
            .unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nb\nc\nd\n");
        engine.undo(append).unwrap();
        let insert = engine
            .execute(StoredEvent::sed_insert("f.txt", 0, b"TOP\n"))
            .unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "TOP\na\nb\nc\n");
        engine.undo(insert).unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nb\nc\n");
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn copy_and_move_preserve_world() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        engine
            .execute(StoredEvent::redirect("src.bin", vec![1, 2, 3]))
            .unwrap();
        let copy = engine
            .execute(StoredEvent::cp("src.bin", "dst.bin"))
            .unwrap();
        assert_eq!(
            engine.workspace().read_bytes("dst.bin").unwrap(),
            vec![1, 2, 3]
        );
        engine.undo(copy).unwrap();
        assert!(!engine.workspace().exists_file("dst.bin").unwrap());
        let mv = engine
            .execute(StoredEvent::mv("src.bin", "moved.bin"))
            .unwrap();
        assert!(!engine.workspace().exists_file("src.bin").unwrap());
        assert_eq!(
            engine.workspace().read_bytes("moved.bin").unwrap(),
            vec![1, 2, 3]
        );
        engine.undo(mv).unwrap();
        assert_eq!(
            engine.workspace().read_bytes("src.bin").unwrap(),
            vec![1, 2, 3]
        );
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn unregistered_instruction_is_denied_and_recorded() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::empty());
        assert!(engine
            .execute(StoredEvent::redirect("f.txt", b"x".to_vec()))
            .is_err());
        assert_eq!(engine.denial_count().unwrap(), 1);
        assert!(!engine.workspace().exists_file("f.txt").unwrap());
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn state_root_must_stay_outside_the_subtree() {
        let (dir, _unused_state) = temp_dirs();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let state = state_root(workspace.root()).unwrap();
        assert!(!state.starts_with(workspace.root()));
        assert!(ensure_state_outside(workspace.root(), &workspace.root().join("state")).is_err());
        let engine = Engine::open_as(&dir, crate::user::UserId::local()).unwrap();
        assert!(engine.records().unwrap().is_empty());
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn missing_delete_target_is_denied_not_guessed() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, KindSet::standard());
        assert!(engine.execute(StoredEvent::rm("absent.txt")).is_err());
        assert_eq!(engine.denial_count().unwrap(), 1);
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }
}
