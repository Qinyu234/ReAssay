//! REUSE 旁侧：[`engine.reuse/`](../engine.reuse/)（effect 屏障 / 可逆引擎形态）。
//! 主路径：`execute` / `exec_safe_sql` 经 Kernel `gate_instruction` + Bus（HLC）再入世界（ROADMAP P4）。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::{decode_pair, Command, Registry};
use crate::kernel::{Endpoint, Kernel};
#[cfg(test)]
use crate::monitor::DENIAL;
use crate::monitor::{replay_internal_state, EventKind, Monitor, ReplayState, INSTRUCTION};
use crate::record::Record;
use crate::sql_exec::ProfileSqlExec;
use crate::sql_subset::SafeSql;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

pub struct Engine {
    workspace: FsWorkspace,
    registry: Registry,
    monitor: Monitor,
    state_root: PathBuf,
    sql: Option<Box<dyn ProfileSqlExec>>,
    kernel: Kernel,
}

impl Engine {
    pub fn open(root: impl AsRef<Path>) -> io::Result<Self> {
        let workspace = open_workspace(root)?;
        let state = state_root(workspace.root())?;
        ensure_state_outside(workspace.root(), &state)?;
        let monitor = Monitor::open(&state)?;
        let kernel = Kernel::open(&state, "engine");
        Ok(Self {
            workspace,
            registry: Registry::standard(),
            monitor,
            state_root: state,
            sql: None,
            kernel,
        })
    }

    /// 挂上 ADR-0027 SQL 事件库（通常为 `reassay-sql::{SqliteStore,PgStore}` 桥）。
    pub fn attach_sql(&mut self, sql: Box<dyn ProfileSqlExec>) {
        self.sql = Some(sql);
    }

    pub fn exec_safe_sql(&mut self, stmt: &SafeSql, project_id: Option<&str>) -> io::Result<u64> {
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
    pub fn with_registry(
        workspace: FsWorkspace,
        registry: Registry,
        monitor: Monitor,
        state_root: PathBuf,
    ) -> Self {
        let kernel = Kernel::open(&state_root, "engine-test");
        Self {
            workspace,
            registry,
            monitor,
            state_root,
            sql: None,
            kernel,
        }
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

    /// FS 指令：Registry 文法门 + Kernel Protected 门 + Bus/HLC，再写世界与 log。
    pub fn execute(&mut self, command: Command) -> io::Result<u64> {
        self.admit_protected("fs", Endpoint::Fs, "instruction/execute", command.path())?;
        if let Err(error) = self.registry.admit(&command) {
            return Err(self.deny(command.path(), error));
        }

        let inverse = match command.inverse(&self.workspace) {
            Ok(inverse) => inverse,
            Err(error) => return Err(self.deny(command.path(), error)),
        };
        if let Err(error) = self.apply_command(&command) {
            return Err(self.deny(command.path(), error));
        }
        match self.monitor.instruction(&command, &inverse) {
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

    fn apply_command(&self, command: &Command) -> io::Result<()> {
        match command {
            // `rm`：只写不可见标记，字节原地不动（O(1)）。
            Command::DeletePath { path } => {
                if self.workspace.has_hidden_root() {
                    return self.workspace.hide(path);
                }
                let prior = self.workspace.read_bytes(path)?;
                self.retain_object(path, &prior)?;
                self.workspace.remove(path)
            }
            Command::RestorePath { path } => {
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
                self.release_object(path)
            }
            other => other.apply(&self.workspace),
        }
    }

    pub fn undo(&mut self, seq: u64) -> io::Result<u64> {
        let record = self
            .monitor
            .records()?
            .into_iter()
            .find(|record| record.seq == seq && record.kind == INSTRUCTION)
            .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, "instruction seq not found"))?;
        let (_, inverse) = decode_pair(&record.payload)?;
        self.execute(inverse)
    }

    pub fn event(&mut self, kind: EventKind, contract: &str, payload: &str) -> io::Result<u64> {
        self.monitor.event(kind, contract, payload)
    }

    /// 拒绝对外调用等写入 denial 流（ADR-0025）；不静默丢弃。
    pub fn record_denial(&mut self, attempt: &str, reason: &str) -> io::Result<u64> {
        self.monitor.denial(attempt, reason)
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

    fn object_directory(&self) -> PathBuf {
        self.state_root.join("objects")
    }

    fn object_path(&self, relative: &str) -> PathBuf {
        self.object_directory()
            .join(relative.replace('/', "__").replace('\\', "__"))
    }

    fn retain_object(&self, relative: &str, bytes: &[u8]) -> io::Result<()> {
        let directory = self.object_directory();
        fs::create_dir_all(&directory)?;
        fs::write(self.object_path(relative), bytes)
    }

    fn recall_object(&self, relative: &str) -> io::Result<Option<Vec<u8>>> {
        match fs::read(self.object_path(relative)) {
            Ok(bytes) => Ok(Some(bytes)),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(None),
            Err(error) => Err(error),
        }
    }

    fn release_object(&self, relative: &str) -> io::Result<()> {
        match fs::remove_file(self.object_path(relative)) {
            Ok(()) => Ok(()),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(()),
            Err(error) => Err(error),
        }
    }

    fn deny(&mut self, attempt: &str, error: io::Error) -> io::Error {
        match self.monitor.denial(attempt, &error.to_string()) {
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

    fn engine(dir: &Path, state: &Path, registry: Registry) -> Engine {
        let workspace = FsWorkspace::open(dir).unwrap();
        let monitor = Monitor::open(state).unwrap();
        Engine::with_registry(workspace, registry, monitor, state.to_path_buf())
    }

    /// 构建产物**不豁免**：`target/` 也是世界的一部分，写入照常入链，
    /// 因为「影响工作区的东西都要能进 log」——排除法会让链与快照对不上。
    #[test]
    fn build_outputs_are_tracked_like_any_other_path() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, Registry::standard());
        engine
            .execute(Command::write("src.txt", b"code".to_vec()))
            .unwrap();
        let seq = engine
            .execute(Command::write("target/app.exe", b"bin".to_vec()))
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
        let mut engine = engine(&dir, &state, Registry::standard());
        engine
            .execute(Command::write("f.txt", b"one".to_vec()))
            .unwrap();
        engine
            .event(EventKind::Outbound, "model/2026-07-28", "request")
            .unwrap();
        engine
            .event(EventKind::External, "model/2026-07-28", "reply")
            .unwrap();
        let second = engine
            .execute(Command::write("f.txt", b"two".to_vec()))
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
        let mut engine = engine(&dir, &state, Registry::standard());
        assert_eq!(engine.kernel().bus.len(), 0);
        engine
            .execute(Command::write("k.txt", b"gated".to_vec()))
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
        let mut engine = engine(&dir, &state, Registry::standard());
        engine
            .execute(Command::write("a.bin", vec![0, 255, 9]))
            .unwrap();
        let removed = engine.execute(Command::delete("a.bin")).unwrap();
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
        let mut engine = engine(&dir, &state, Registry::standard());
        engine
            .execute(Command::write("note.txt", b"keep me".to_vec()))
            .unwrap();
        engine.execute(Command::delete("note.txt")).unwrap();
        assert!(!engine.workspace().exists_file("note.txt").unwrap());
        engine.execute(Command::restore_path("note.txt")).unwrap();
        assert_eq!(engine.workspace().read("note.txt").unwrap(), "keep me");
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn edit_insert_append_are_invertible() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, Registry::standard());
        engine
            .execute(Command::write("f.txt", b"a\nb\nc\n".to_vec()))
            .unwrap();
        let edit = engine
            .execute(Command::edit("f.txt", 2, 2, b"BB\n"))
            .unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nBB\nc\n");
        engine.undo(edit).unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nb\nc\n");
        let append = engine.execute(Command::append("f.txt", b"d\n")).unwrap();
        assert_eq!(engine.workspace().read("f.txt").unwrap(), "a\nb\nc\nd\n");
        engine.undo(append).unwrap();
        let insert = engine
            .execute(Command::insert("f.txt", 0, b"TOP\n"))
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
        let mut engine = engine(&dir, &state, Registry::standard());
        engine
            .execute(Command::write("src.bin", vec![1, 2, 3]))
            .unwrap();
        let copy = engine
            .execute(Command::copy_path("src.bin", "dst.bin"))
            .unwrap();
        assert_eq!(
            engine.workspace().read_bytes("dst.bin").unwrap(),
            vec![1, 2, 3]
        );
        engine.undo(copy).unwrap();
        assert!(!engine.workspace().exists_file("dst.bin").unwrap());
        let mv = engine
            .execute(Command::move_path("src.bin", "moved.bin"))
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
        let mut engine = engine(&dir, &state, Registry::empty());
        assert!(engine
            .execute(Command::write("f.txt", b"x".to_vec()))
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
        let engine = Engine::open(&dir).unwrap();
        assert!(engine.records().unwrap().is_empty());
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn missing_delete_target_is_denied_not_guessed() {
        let (dir, state) = temp_dirs();
        let mut engine = engine(&dir, &state, Registry::standard());
        assert!(engine.execute(Command::delete("absent.txt")).is_err());
        assert_eq!(engine.denial_count().unwrap(), 1);
        assert!(engine.verify().unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }
}
