use crate::fs_workspace::FsWorkspace;
use crate::instruction::{decode_pair, encode_pair, StoredEvent};
use crate::kernel::hlc::HlcStamp;
use crate::record::{escape_field, unescape_field, Record, RecordStore};
use std::collections::BTreeMap;
use std::io;
use std::path::Path;

pub const INSTRUCTION: &str = "instruction";
pub const EVENT: &str = "event";
pub const DENIAL: &str = "denial";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum EventKind {
    External,
    Outbound,
    /// plan 行：决策点的持久化（见 `crate::plan`）。不影响世界。
    Decision,
    /// 读行：`read/1`，记录读到了什么（摘要＋长度），不改世界。
    Read,
}

impl EventKind {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::External => "external",
            Self::Outbound => "outbound",
            Self::Decision => "decision",
            Self::Read => "read",
        }
    }

    pub fn parse(value: &str) -> io::Result<Self> {
        match value {
            "external" => Ok(Self::External),
            "outbound" => Ok(Self::Outbound),
            "decision" => Ok(Self::Decision),
            "read" => Ok(Self::Read),
            _ => Err(invalid("unknown event kind")),
        }
    }
}

pub struct Monitor {
    store: RecordStore,
}

impl Monitor {
    pub fn open(root: impl AsRef<Path>) -> io::Result<Self> {
        Ok(Self {
            store: RecordStore::open(root)?,
        })
    }

    /// 落一条指令记录：HLC 戳、执行者 `user_id`、正逆对一起入链。
    ///
    /// `finish` 是落链时刻；`begin` 只有权限表（`acl/*`）的写才给——它是「开始修改」
    /// 的时刻，两者之间就是授权窗口。
    pub fn instruction(
        &mut self,
        user_id: u64,
        finish: &HlcStamp,
        begin: Option<&HlcStamp>,
        forward: &StoredEvent,
        inverse: &StoredEvent,
    ) -> io::Result<u64> {
        let begin = begin
            .map(|stamp| format!("\tt0={}", stamp.wire()))
            .unwrap_or_default();
        self.store.append(
            INSTRUCTION,
            &format!(
                "{}{}\tu{}\u{1f}{}",
                finish.wire(),
                begin,
                user_id,
                encode_pair(forward, inverse)
            ),
        )
    }

    pub fn event(&mut self, kind: EventKind, contract: &str, payload: &str) -> io::Result<u64> {
        self.store.append(
            EVENT,
            &format!(
                "{}\t{}\t{}",
                kind.as_str(),
                escape_field(contract),
                escape_field(payload)
            ),
        )
    }

    pub fn denial(&mut self, stamp: &HlcStamp, attempt: &str, reason: &str) -> io::Result<u64> {
        self.store.append(
            DENIAL,
            &format!(
                "{}\t{}\t{}",
                stamp.wire(),
                escape_field(attempt),
                escape_field(reason)
            ),
        )
    }

    pub fn records(&self) -> io::Result<Vec<Record>> {
        self.store.read_all()
    }

    /// 单条记录（`undo` 用）：不解析整条链。
    pub fn record(&self, seq: u64) -> io::Result<Option<Record>> {
        self.store.record(seq)
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReplayState {
    pub instructions: u64,
    pub external_events: u64,
    pub outbound_events: u64,
    pub denials: u64,
    /// plan 决策行数（只为计数；不参与世界重建）。
    pub decisions: u64,
    /// 读行数（只为计数；不参与世界重建）。
    pub reads: u64,
    pub matched: bool,
}

pub fn replay_internal_state(
    monitor: &Monitor,
    workspace: &FsWorkspace,
) -> io::Result<ReplayState> {
    let (state, world) = replay_path_bytes(monitor, None)?;
    let mut state = state;
    state.matched = world == workspace.snapshot()?;
    Ok(state)
}

/// 仅按 instruction forward 重建世界（可选截断到 `through_seq`，含该 seq）。
pub fn reconstruct_path_bytes_through(
    monitor: &Monitor,
    through_seq: Option<u64>,
) -> io::Result<BTreeMap<String, Vec<u8>>> {
    let (_, world) = replay_path_bytes(monitor, through_seq)?;
    Ok(world)
}

/// 回放并校验每条 inverse∘forward；不与工作区比对。
fn replay_path_bytes(
    monitor: &Monitor,
    through_seq: Option<u64>,
) -> io::Result<(ReplayState, BTreeMap<String, Vec<u8>>)> {
    let mut state = ReplayState {
        instructions: 0,
        external_events: 0,
        outbound_events: 0,
        denials: 0,
        decisions: 0,
        reads: 0,
        matched: false,
    };
    let mut world: BTreeMap<String, Vec<u8>> = BTreeMap::new();
    let mut tombstones: BTreeMap<String, Vec<u8>> = BTreeMap::new();
    for record in monitor.records()? {
        if through_seq.is_some_and(|limit| record.seq > limit) {
            break;
        }
        match record.kind.as_str() {
            INSTRUCTION => {
                let (forward, inverse) = decode_pair(&record.payload)?;
                // 只比这条指令碰得到的路径：全量克隆整个世界是 O(世界大小)，
                // 4000 步链上光复制就占了大头。判据不变——逆元必须把每条被碰
                // 的路径恢复成前像。
                let touched = touched_paths(&forward, &inverse);
                let before = snapshot_of(&world, &touched);
                apply_in_memory(&mut world, &mut tombstones, &forward)?;
                apply_in_memory(&mut world, &mut tombstones, &inverse)?;
                if snapshot_of(&world, &touched) != before {
                    return Err(invalid("inverse does not restore prior state"));
                }
                // 再跑一遍 forward：撤销时墓碑（`rm` 的字节）也被搬回去了，
                // 后面若还有 `RmUndo`，它要看见的正是「只跑过 forward」的状态。
                apply_in_memory(&mut world, &mut tombstones, &forward)?;
                state.instructions += 1;
            }
            EVENT => match parse_event(&record.payload)?.0 {
                EventKind::External => state.external_events += 1,
                EventKind::Outbound => state.outbound_events += 1,
                EventKind::Decision => state.decisions += 1,
                EventKind::Read => state.reads += 1,
            },
            DENIAL => state.denials += 1,
            _ => return Err(invalid("unknown record kind")),
        }
    }
    Ok((state, world))
}

/// `forward`/`inverse` 会碰到的全部路径（去重、保序）。
fn touched_paths(forward: &StoredEvent, inverse: &StoredEvent) -> Vec<String> {
    let mut paths: Vec<String> = Vec::new();
    for command in [forward, inverse] {
        for path in command.targets() {
            if !paths.iter().any(|seen| seen == path) {
                paths.push(path.to_string());
            }
        }
    }
    paths
}

/// 只取这些路径的当前字节（`None`＝不存在）。复制量是世界里的**被碰路径**，
/// 不再是整个世界。
fn snapshot_of(world: &BTreeMap<String, Vec<u8>>, paths: &[String]) -> Vec<Option<Vec<u8>>> {
    paths.iter().map(|path| world.get(path).cloned()).collect()
}

/// 指令可见世界 ⊆ 工作区快照（允许 rustc 产物等 log 外文件）。
pub fn instruction_path_bytes_subset_of(
    world: &BTreeMap<String, Vec<u8>>,
    workspace: &FsWorkspace,
) -> io::Result<bool> {
    let snap = workspace.snapshot()?;
    for (path, bytes) in world {
        match snap.get(path) {
            Some(have) if have == bytes => {}
            _ => return Ok(false),
        }
    }
    Ok(true)
}

pub fn parse_event(value: &str) -> io::Result<(EventKind, String, String)> {
    let fields: Vec<&str> = value.splitn(3, '\t').collect();
    if fields.len() != 3 {
        return Err(invalid("invalid event record"));
    }
    let payload = unescape_field(fields[2])?;
    // Payload 的形状是 `<hlc>\t<body>`；HLC 是记录元信息，不混进 body。
    let payload = match payload.split_once('\t') {
        Some((stamp, body)) if stamp.starts_with("hlc=") => body.to_string(),
        _ => payload,
    };
    Ok((
        EventKind::parse(fields[0])?,
        unescape_field(fields[1])?,
        payload,
    ))
}

/// 仅应用 forward（历史搜索等只读回放；不做 inverse 自检）。
pub fn apply_forward_only(
    world: &mut BTreeMap<String, Vec<u8>>,
    tombstones: &mut BTreeMap<String, Vec<u8>>,
    command: &StoredEvent,
) -> io::Result<()> {
    apply_in_memory(world, tombstones, command)
}

fn apply_in_memory(
    world: &mut BTreeMap<String, Vec<u8>>,
    tombstones: &mut BTreeMap<String, Vec<u8>>,
    command: &StoredEvent,
) -> io::Result<()> {
    match command {
        StoredEvent::Redirect { path, content } => {
            world.insert(path.clone(), content.clone());
            Ok(())
        }
        StoredEvent::RedirectAppend { path, content } => {
            let prior = world
                .get(path)
                .ok_or_else(|| invalid("append target absent in replay"))?;
            let mut next = prior.clone();
            next.extend_from_slice(content);
            world.insert(path.clone(), next);
            Ok(())
        }
        StoredEvent::SedSubst {
            path,
            from,
            to,
            content,
        } => {
            let prior = world
                .get(path)
                .ok_or_else(|| invalid("edit target absent in replay"))?;
            let next = crate::instruction::splice_lines(prior, *from, *to, content)?;
            world.insert(path.clone(), next);
            Ok(())
        }
        StoredEvent::SedInsert {
            path,
            after,
            content,
        } => {
            let prior = world
                .get(path)
                .ok_or_else(|| invalid("insert target absent in replay"))?;
            let next = crate::instruction::insert_lines(prior, *after, content)?;
            world.insert(path.clone(), next);
            Ok(())
        }
        StoredEvent::Rm { path } => {
            let bytes = world
                .remove(path)
                .ok_or_else(|| invalid("delete target absent in replay"))?;
            tombstones.insert(path.clone(), bytes);
            Ok(())
        }
        StoredEvent::RmUndo { path } => {
            let bytes = tombstones
                .remove(path)
                .ok_or_else(|| invalid("restore target not tombstoned in replay"))?;
            world.insert(path.clone(), bytes);
            Ok(())
        }
        StoredEvent::Cp { src, dst } => {
            let bytes = world
                .get(src)
                .ok_or_else(|| invalid("copy source absent in replay"))?
                .clone();
            world.insert(dst.clone(), bytes);
            Ok(())
        }
        StoredEvent::Mv { src, dst } => {
            let bytes = world
                .remove(src)
                .ok_or_else(|| invalid("move source absent in replay"))?;
            world.insert(dst.clone(), bytes);
            Ok(())
        }
        // 目录不属世界（世界＝(相对路径, 字节) 的文件集合）；`rmdir` 只删空目录，
        // 故两者在重放中是空操作，forward∘inverse 仍为恒等。
        StoredEvent::Mkdir { .. } | StoredEvent::Rmdir { .. } => Ok(()),
        StoredEvent::SedDelete { path, from, to } => {
            let doc =
                crate::instruction::Doc::parse(&world.get(path).cloned().unwrap_or_default())?;
            let next = doc.splice(*from, *to, &[])?.render();
            world.insert(path.clone(), next);
            Ok(())
        }
        StoredEvent::Restore {
            path,
            pre,
            post,
            anchor,
            hint,
        } => {
            let prior = world.get(path).cloned().unwrap_or_default();
            let next = crate::instruction::restore_bytes(&prior, pre, post, anchor, *hint)?;
            world.insert(path.clone(), next);
            Ok(())
        }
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

    fn temp_dirs() -> (PathBuf, PathBuf) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-monitor-{}-{}-{}",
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

    #[test]
    fn replay_detects_unrecorded_mutation() {
        let (dir, state) = temp_dirs();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let mut monitor = Monitor::open(&state).unwrap();
        let command = StoredEvent::redirect("a.txt", b"one".to_vec());
        let inverse = command.inverse(&workspace).unwrap();
        command.apply(&workspace).unwrap();
        monitor
            .instruction(
                crate::user::UserId::KERNEL,
                &crate::kernel::hlc::HlcHub::new("t").tick(),
                None,
                &command,
                &inverse,
            )
            .unwrap();
        assert!(replay_internal_state(&monitor, &workspace).unwrap().matched);
        workspace.write("a.txt", "tampered").unwrap();
        assert!(!replay_internal_state(&monitor, &workspace).unwrap().matched);
        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    /// F04：外部观察只入链。回放消费同一条摘要，不得把它当指令重跑副作用。
    #[test]
    fn green_observation_replays_without_side_effects() {
        let (dir, state) = temp_dirs();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let mut monitor = Monitor::open(&state).unwrap();

        let before = workspace.snapshot().unwrap();
        monitor
            .event(EventKind::External, "probe/1", "side-effect.txt")
            .unwrap();
        assert_eq!(workspace.snapshot().unwrap(), before);

        let command = StoredEvent::redirect("a.txt", b"one".to_vec());
        let inverse = command.inverse(&workspace).unwrap();
        command.apply(&workspace).unwrap();
        monitor
            .instruction(
                crate::user::UserId::KERNEL,
                &crate::kernel::hlc::HlcHub::new("t").tick(),
                None,
                &command,
                &inverse,
            )
            .unwrap();

        let replayed = replay_internal_state(&monitor, &workspace).unwrap();
        assert!(replayed.matched);
        assert_eq!(replayed.instructions, 1);
        assert_eq!(replayed.external_events, 1);

        let world = reconstruct_path_bytes_through(&monitor, None).unwrap();
        assert_eq!(world.get("a.txt"), Some(&b"one".to_vec()));
        assert!(!world.contains_key("side-effect.txt"));

        fs::remove_dir_all(dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }

    #[test]
    fn event_envelope_keeps_contract_version() {
        let (_dir, state) = temp_dirs();
        let mut monitor = Monitor::open(&state).unwrap();
        monitor
            .event(
                EventKind::External,
                "model/2026-07-28",
                "reply\nwith tab\there",
            )
            .unwrap();
        let record = monitor.records().unwrap().pop().unwrap();
        let (kind, contract, payload) = parse_event(&record.payload).unwrap();
        assert_eq!(kind, EventKind::External);
        assert_eq!(contract, "model/2026-07-28");
        assert_eq!(payload, "reply\nwith tab\there");
        fs::remove_dir_all(_dir).unwrap();
        fs::remove_dir_all(state).unwrap();
    }
}
