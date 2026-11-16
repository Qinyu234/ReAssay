//! 并发排序：按 τ 与可交换性把原子调用切成可并发的层（ADR-0041 / 0041a / 0042）。
//!
//! 串行按 τ 执行永远正确；本模块只回答「哪几对能交换、哪些层能同时跑」，
//! 判不出来就退回串行。不可逆的调用不进调度（[`0041a`](../../docs/adr/0041a-grammar-vs-atoms.md)）。
//!
//! 可交换性只能**测**出来，不能手写（[`0042`](../../docs/adr/0042-ordering-module-reuse.md)）：
//! 目标路径不相交＝按构造可交换；相交就跑 swap 测试，结果存在本次调用的记忆里。

use crate::fs_workspace::FsWorkspace;
use crate::instruction::StoredEvent;
use std::collections::BTreeMap;
use std::fs;
use std::io;
use std::path::PathBuf;
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

pub type CallId = String;

/// 每一层内的调用可以同时跑；层与层之间按 τ 前进。
pub type Schedule = Vec<Vec<CallId>>;

#[derive(Debug, Clone)]
pub struct AtomCall {
    pub id: CallId,
    /// 声明的瞬时：发出时刻 / guard 启用时刻 / 解除阻塞时刻（0041）。
    pub tau: u64,
    pub forward: StoredEvent,
    /// 必须对着与 swap 测试同一份前像物化（0042）；`None`＝不可逆。
    pub inverse: Option<StoredEvent>,
}

#[derive(Debug)]
pub enum OrderError {
    /// 不可逆的调用不能被调度验证（0041a），必须走危险门。
    Unverifiable {
        call_id: CallId,
        reason: &'static str,
    },
    /// 同一瞬时、不可交换＝真竞态，没有正确的线性化点。
    Conflict { left: CallId, right: CallId },
    /// swap 测试自身跑不起来（不是「不可交换」，那是测试结果）。
    PathBytes(io::Error),
}

impl std::fmt::Display for OrderError {
    fn fmt(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Unverifiable { call_id, reason } => {
                write!(formatter, "unverifiable: {call_id}: {reason}")
            }
            Self::Conflict { left, right } => write!(
                formatter,
                "conflict: {left} and {right} cannot both settle at the same instant"
            ),
            Self::PathBytes(error) => write!(formatter, "order needs path bytes: {error}"),
        }
    }
}

/// 重排只发生在可交换的对上；其余按 τ 保序。
pub fn order(workspace: &FsWorkspace, calls: &[AtomCall]) -> Result<Schedule, OrderError> {
    schedule(workspace, calls).map(|(waves, _)| waves)
}

/// 返回层与被真正跑过的 swap 测试数（后者只给测试看）。
fn schedule(workspace: &FsWorkspace, calls: &[AtomCall]) -> Result<(Schedule, usize), OrderError> {
    for call in calls {
        if call.inverse.is_none() {
            return Err(OrderError::Unverifiable {
                call_id: call.id.clone(),
                reason: "irreversible",
            });
        }
    }

    let mut sorted: Vec<usize> = (0..calls.len()).collect();
    sorted.sort_by_key(|&index| (calls[index].tau, index));

    let mut memo: Vec<(StoredEvent, StoredEvent, bool)> = Vec::new();
    let mut probes = 0usize;
    let mut level = vec![0usize; calls.len()];

    for position in 1..sorted.len() {
        let right = sorted[position];
        for &left in &sorted[..position] {
            if !overlaps(&calls[left].forward, &calls[right].forward) {
                continue;
            }
            let commutes = match lookup(&memo, &calls[left].forward, &calls[right].forward) {
                Some(verdict) => verdict,
                None => {
                    probes += 1;
                    let verdict = probe(workspace, &calls[left], &calls[right])
                        .map_err(OrderError::PathBytes)?;
                    memo.push((
                        calls[left].forward.clone(),
                        calls[right].forward.clone(),
                        verdict,
                    ));
                    verdict
                }
            };
            if commutes {
                continue;
            }
            if calls[left].tau == calls[right].tau {
                return Err(OrderError::Conflict {
                    left: calls[left].id.clone(),
                    right: calls[right].id.clone(),
                });
            }
            level[right] = level[right].max(level[left] + 1);
        }
    }

    let mut waves: Schedule = Vec::new();
    for &index in &sorted {
        while waves.len() <= level[index] {
            waves.push(Vec::new());
        }
        waves[level[index]].push(calls[index].id.clone());
    }
    Ok((waves, probes))
}

fn overlaps(left: &StoredEvent, right: &StoredEvent) -> bool {
    let touched = left.targets();
    right.targets().iter().any(|path| touched.contains(path))
}

fn lookup(
    memo: &[(StoredEvent, StoredEvent, bool)],
    left: &StoredEvent,
    right: &StoredEvent,
) -> Option<bool> {
    memo.iter()
        .find(|(x, y, _)| (x == left && y == right) || (x == right && y == left))
        .map(|(_, _, verdict)| *verdict)
}

/// swap 测试：两个世界各跑一种顺序，终态必须相同；且两种顺序按逆序撤销都要回到前像。
///
/// 只比「撤销回前像」是不够的：前像为空时，两次写同一文件再全删掉也会「回到前像」，
/// 丢失更新就此被漏判。所以先比 `a;b` 与 `b;a` 的终态，再各自撤销。
/// 任何一步报错都判「不可交换」——行级逆元在同路径上会假失败，保守即正确。
fn probe(workspace: &FsWorkspace, left: &AtomCall, right: &AtomCall) -> io::Result<bool> {
    let paths = touched_paths(left, right);
    let left_inverse = left.inverse.as_ref().expect("inverses were checked");
    let right_inverse = right.inverse.as_ref().expect("inverses were checked");

    let (_scratch, world, pre) = seed(workspace, &paths)?;
    if !apply_all(&world, &[&left.forward, &right.forward]) {
        return Ok(false);
    }
    let forward_left_first = world.snapshot()?;
    if !apply_all(&world, &[right_inverse, left_inverse]) {
        return Ok(false);
    }
    let undone_left_first = world.snapshot()?;

    let (_scratch, world, _) = seed(workspace, &paths)?;
    if !apply_all(&world, &[&right.forward, &left.forward]) {
        return Ok(false);
    }
    let forward_right_first = world.snapshot()?;
    if !apply_all(&world, &[left_inverse, right_inverse]) {
        return Ok(false);
    }
    let undone_right_first = world.snapshot()?;

    Ok(forward_left_first == forward_right_first
        && undone_left_first == pre
        && undone_right_first == pre)
}

fn seed(
    workspace: &FsWorkspace,
    paths: &[&str],
) -> io::Result<(Scratch, FsWorkspace, BTreeMap<String, Vec<u8>>)> {
    let scratch = Scratch::create()?;
    let world = scratch.workspace()?;
    let mut pre = BTreeMap::new();
    for path in paths {
        if !workspace.exists_file(path)? {
            continue;
        }
        let bytes = workspace.read_bytes(path)?;
        world.write_bytes(path, &bytes)?;
        pre.insert(path.to_string(), bytes);
    }
    Ok((scratch, world, pre))
}

fn apply_all(world: &FsWorkspace, commands: &[&StoredEvent]) -> bool {
    commands
        .iter()
        .all(|command| apply_in_world(world, command).is_ok())
}

fn touched_paths<'a>(left: &'a AtomCall, right: &'a AtomCall) -> Vec<&'a str> {
    let mut paths: Vec<&str> = Vec::new();
    for command in [
        Some(&left.forward),
        Some(&right.forward),
        left.inverse.as_ref(),
        right.inverse.as_ref(),
    ]
    .into_iter()
    .flatten()
    {
        for path in command.targets() {
            if !paths.contains(&path) {
                paths.push(path);
            }
        }
    }
    paths
}

/// 与 `Engine::apply_command` 同义：有隐藏集时 `rm`＝标记、逆元＝撤标记。
fn apply_in_world(workspace: &FsWorkspace, command: &StoredEvent) -> io::Result<()> {
    match command {
        StoredEvent::Rm { path } => workspace.hide(path),
        StoredEvent::RmUndo { path } => workspace.unhide(path),
        other => other.apply(workspace),
    }
}

/// 一次 swap 测试的临时世界；隐藏集放在世界之外的兄弟目录。
struct Scratch {
    base: PathBuf,
}

static NEXT: AtomicU64 = AtomicU64::new(0);

impl Scratch {
    fn create() -> io::Result<Self> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|elapsed| elapsed.as_nanos())
            .unwrap_or_default();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let base = std::env::temp_dir().join(format!(
            "reassay-order-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&base)?;
        Ok(Self { base })
    }

    fn workspace(&self) -> io::Result<FsWorkspace> {
        let mut workspace = FsWorkspace::open(self.base.join("contents"))?;
        workspace.set_hidden_root(self.base.join("hidden"))?;
        Ok(workspace)
    }
}

impl Drop for Scratch {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.base);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn temp_dir() -> PathBuf {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!(
            "reassay-order-test-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&path).unwrap();
        path
    }

    fn call(id: &str, tau: u64, workspace: &FsWorkspace, forward: StoredEvent) -> AtomCall {
        let inverse = forward.inverse(workspace).unwrap();
        AtomCall {
            id: id.to_string(),
            tau,
            forward,
            inverse: Some(inverse),
        }
    }

    #[test]
    fn green_disjoint_redirects_share_one_wave() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls = vec![
            call(
                "a",
                1,
                &workspace,
                StoredEvent::redirect("a.txt", b"a".to_vec()),
            ),
            call(
                "b",
                2,
                &workspace,
                StoredEvent::redirect("b.txt", b"b".to_vec()),
            ),
        ];
        let (waves, probes) = schedule(&workspace, &calls).unwrap();
        assert_eq!(probes, 0, "disjoint targets need no swap test");
        assert_eq!(waves, vec![vec!["a".to_string(), "b".to_string()]]);
    }

    #[test]
    fn red_overlapping_redirects_keep_tau_order() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls = vec![
            call(
                "a",
                1,
                &workspace,
                StoredEvent::redirect("x.txt", b"one".to_vec()),
            ),
            call(
                "b",
                2,
                &workspace,
                StoredEvent::redirect("x.txt", b"two".to_vec()),
            ),
        ];
        let (waves, probes) = schedule(&workspace, &calls).unwrap();
        assert_eq!(probes, 1);
        assert_eq!(waves, vec![vec!["a".to_string()], vec!["b".to_string()]]);
    }

    #[test]
    fn red_same_instant_overlap_is_a_conflict() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls = vec![
            call(
                "a",
                1,
                &workspace,
                StoredEvent::redirect("x.txt", b"one".to_vec()),
            ),
            call(
                "b",
                1,
                &workspace,
                StoredEvent::redirect("x.txt", b"two".to_vec()),
            ),
        ];
        match schedule(&workspace, &calls) {
            Err(OrderError::Conflict { left, right }) => {
                assert_eq!((left.as_str(), right.as_str()), ("a", "b"));
            }
            other => panic!("expected conflict, got {other:?}"),
        }
    }

    #[test]
    fn red_irreversible_call_never_enters_the_schedule() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls = vec![AtomCall {
            id: "vacuum".to_string(),
            tau: 1,
            forward: StoredEvent::rm("x.txt"),
            inverse: None,
        }];
        match schedule(&workspace, &calls) {
            Err(OrderError::Unverifiable { call_id, reason }) => {
                assert_eq!(call_id, "vacuum");
                assert_eq!(reason, "irreversible");
            }
            other => panic!("expected unverifiable, got {other:?}"),
        }
    }

    #[test]
    fn green_disjoint_line_ranges_of_one_file_commute() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("doc.txt", b"a\nb\nc\n").unwrap();
        let calls = vec![
            call(
                "first",
                1,
                &workspace,
                StoredEvent::sed_subst("doc.txt", 1, 1, b"x\n".to_vec()),
            ),
            call(
                "last",
                2,
                &workspace,
                StoredEvent::sed_subst("doc.txt", 3, 3, b"z\n".to_vec()),
            ),
        ];
        let (waves, probes) = schedule(&workspace, &calls).unwrap();
        assert_eq!(probes, 1);
        assert_eq!(waves, vec![vec!["first".to_string(), "last".to_string()]]);
    }

    #[test]
    fn red_same_line_range_does_not_commute() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("doc.txt", b"a\nb\nc\n").unwrap();
        let calls = vec![
            call(
                "first",
                1,
                &workspace,
                StoredEvent::sed_subst("doc.txt", 2, 2, b"x\n".to_vec()),
            ),
            call(
                "second",
                2,
                &workspace,
                StoredEvent::sed_subst("doc.txt", 2, 2, b"y\n".to_vec()),
            ),
        ];
        let (waves, _) = schedule(&workspace, &calls).unwrap();
        assert_eq!(
            waves,
            vec![vec!["first".to_string()], vec!["second".to_string()]]
        );
    }

    #[test]
    fn red_move_and_write_to_its_destination_do_not_commute() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        workspace.write_bytes("src.txt", b"body").unwrap();
        let calls = vec![
            call("move", 1, &workspace, StoredEvent::mv("src.txt", "dst.txt")),
            call(
                "write",
                2,
                &workspace,
                StoredEvent::redirect("dst.txt", b"new".to_vec()),
            ),
        ];
        let (waves, _) = schedule(&workspace, &calls).unwrap();
        assert_eq!(
            waves,
            vec![vec!["move".to_string()], vec!["write".to_string()]]
        );
    }

    /// 随机小世界：层合法（每一层的每一对都确实可交换，或路径不相交），
    /// 且每个调用恰好出现一次。
    #[test]
    fn fuzz_waves_respect_tau_and_cover_every_call() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let mut seed = 0x2f6e_2b1d_u64;
        let mut random = || {
            seed = seed
                .wrapping_mul(6364136223846793005)
                .wrapping_add(1442695040888963407);
            (seed >> 33) as usize
        };

        for round in 0..24 {
            workspace.write_bytes("doc.txt", b"a\nb\nc\nd\n").unwrap();
            let paths = ["one.txt", "two.txt", "three.txt"];
            let mut calls = Vec::new();
            for index in 0..(2 + random() % 4) {
                let tau = 1 + random() % 3;
                let path = paths[random() % paths.len()];
                calls.push(call(
                    &format!("r{round}-{index}"),
                    tau as u64,
                    &workspace,
                    StoredEvent::redirect(path, vec![b'x' + index as u8]),
                ));
            }
            let (waves, _) = match schedule(&workspace, &calls) {
                Ok(result) => result,
                Err(OrderError::Conflict { .. }) => continue,
                Err(other) => panic!("unexpected order error: {other}"),
            };
            let flat: Vec<&CallId> = waves.iter().flatten().collect();
            assert_eq!(flat.len(), calls.len(), "every call appears once");
            for call in &calls {
                assert_eq!(
                    flat.iter().filter(|id| **id == &call.id).count(),
                    1,
                    "call {} duplicated",
                    call.id
                );
            }
            for wave in &waves {
                for (position, left) in wave.iter().enumerate() {
                    for right in &wave[position + 1..] {
                        let left_call = calls.iter().find(|call| &call.id == left).unwrap();
                        let right_call = calls.iter().find(|call| &call.id == right).unwrap();
                        if overlaps(&left_call.forward, &right_call.forward) {
                            assert!(
                                probe(&workspace, left_call, right_call).unwrap(),
                                "{} and {} share a wave but do not commute",
                                left,
                                right
                            );
                        }
                    }
                }
            }
        }
    }

    /// 公开入口就是 `schedule` 的第一元：重排只发生在可交换的对上。
    #[test]
    fn green_order_returns_the_waves() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls = vec![
            call(
                "a",
                1,
                &workspace,
                StoredEvent::redirect("a.txt", b"a".to_vec()),
            ),
            call(
                "b",
                2,
                &workspace,
                StoredEvent::redirect("b.txt", b"b".to_vec()),
            ),
        ];
        assert_eq!(
            order(&workspace, &calls).unwrap(),
            vec![vec!["a".to_string(), "b".to_string()]]
        );
    }

    /// 三个一模一样的调用：swap 测试只该跑一次，后两对从记忆里取答案。
    #[test]
    fn green_identical_pairs_hit_the_swap_memo() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls: Vec<AtomCall> = (0..3)
            .map(|index| {
                call(
                    &format!("c{index}"),
                    index as u64 + 1,
                    &workspace,
                    StoredEvent::redirect("p.txt", b"a".to_vec()),
                )
            })
            .collect();
        let (waves, probes) = schedule(&workspace, &calls).unwrap();
        assert_eq!(probes, 1, "identical pairs must reuse the first verdict");
        assert_eq!(waves.len(), 1);
    }

    /// 记忆里存的是「可交换」也不能张冠李戴：`a;b` 可交换，`a;c` 不可交换。
    #[test]
    fn red_the_memo_does_not_match_a_different_pair() {
        let dir = temp_dir();
        let workspace = FsWorkspace::open(&dir).unwrap();
        let calls = vec![
            call(
                "a",
                1,
                &workspace,
                StoredEvent::redirect("p.txt", b"a".to_vec()),
            ),
            call(
                "b",
                2,
                &workspace,
                StoredEvent::redirect("p.txt", b"a".to_vec()),
            ),
            call(
                "c",
                3,
                &workspace,
                StoredEvent::redirect("p.txt", b"b".to_vec()),
            ),
        ];
        let (waves, probes) = schedule(&workspace, &calls).unwrap();
        // `b` 与 `a` 的 forward 完全相同，所以 (b,c) 这一对确实该命中记忆；
        // (a,c) 不行——两个 forward 不同，答案也不能张冠李戴。
        assert_eq!(probes, 2, "only the identical pair may be guessed");
        assert_eq!(
            waves,
            vec![
                vec!["a".to_string(), "b".to_string()],
                vec!["c".to_string()]
            ]
        );
    }

    /// 三种拒绝都要能说人话（这些句子会进 denial 流和 stderr）。
    #[test]
    fn red_every_order_error_says_what_happened() {
        let unverifiable = OrderError::Unverifiable {
            call_id: "vacuum".to_string(),
            reason: "irreversible",
        };
        assert_eq!(
            unverifiable.to_string(),
            "unverifiable: vacuum: irreversible"
        );
        let conflict = OrderError::Conflict {
            left: "a".to_string(),
            right: "b".to_string(),
        };
        assert_eq!(
            conflict.to_string(),
            "conflict: a and b cannot both settle at the same instant"
        );
        let world = OrderError::PathBytes(io::Error::new(io::ErrorKind::NotFound, "no root"));
        assert_eq!(world.to_string(), "order needs path bytes: no root");
    }

    /// swap 测试的临时世界要自己清掉：泄漏的目录会一直堆在 %TEMP%。
    #[test]
    fn green_scratch_removes_its_directory() {
        let scratch = Scratch::create().unwrap();
        let base = scratch.base.clone();
        let world = scratch.workspace().unwrap();
        world.write_bytes("a.txt", b"x").unwrap();
        assert!(base.exists());
        drop(world);
        drop(scratch);
        assert!(!base.exists(), "scratch left {base:?} behind");
    }
}
