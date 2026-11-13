//! **预编译 plan**：脚本 → 步骤表；决策点在首次执行时钉死入链。
//!
//! 动机：写指令在 `execute` 时就冻结成 `Command`，所以**回放链**是确定的；
//! 但 `if` 走哪边、`sed` 命中哪几行、`grep` 命中多少，原先只落在跑完即丢的
//! `RunReport.log` 里——**回放脚本**就不确定了。plan 把那些决策写进 Monitor，
//! 之后时间旅行只做「查表 + 重放 instruction」，不再求值一次。
//!
//! 两阶段：
//! 1. [`compile`]：纯语法，不碰世界。给出 ordinal / 路径 / 动词 / 参数。
//! 2. [`record_step`]：执行时补齐 `world_before` / `decision` / `effects`。
//!
//! `world_at` 用 `effects` 的最后一个 seq 反查世界——即「第 k 步之后的世界」，
//! 全程不重跑脚本。

use crate::engine::Engine;
use crate::fs_workspace::FsWorkspace;
use crate::machine::{self, Step};
use crate::monitor::{self, EventKind};
use std::io;

/// event contract：`plan/1`。改字段顺序就要改这个版本号。
pub const CONTRACT: &str = "plan/1";

/// 读事件的 contract（`crate::machine::log_read` 写入）。
pub const READ_CONTRACT: &str = "read/1";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StepPlan {
    /// 执行序（1 起算）；嵌套在 `if` 里的步按实际执行顺序编号。
    pub ordinal: u64,
    /// 嵌套路径，如 `3.1`（第 3 步的 then 体第 1 步）。
    pub path: String,
    pub verb: String,
    pub argv: String,
    /// 决策的输入：执行前的世界 hash（只对只读/分支/`sed` 记）。
    pub world_before: String,
    /// 决策结果：`if=then` / `sed=lines:2,5` / `grep=hits:3` / `-`。
    pub decision: String,
    /// 这一步产生的链 seq（`sed Nc` 一步会展开成多条）。
    pub effects: Vec<u64>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Plan {
    /// 脚本 sha256 的前 16 位，兼作 plan id。
    pub id: String,
    /// 首次执行**前**的世界 hash。重放前先比对；不符即过期 plan。
    pub world_sha: String,
    pub steps: Vec<StepPlan>,
}

/// 阶段一：编译。递归展开 `if`（两臂都编，执行时二选一）。
pub fn compile(script: &str) -> io::Result<Plan> {
    let steps = machine::parse(script)?;
    let mut out = Vec::new();
    let mut ordinal = 0;
    compile_block(&steps, "", &mut ordinal, &mut out);
    Ok(Plan {
        id: plan_id(script),
        world_sha: "-".into(),
        steps: out,
    })
}

fn compile_block(steps: &[Step], prefix: &str, ordinal: &mut u64, out: &mut Vec<StepPlan>) {
    for (offset, step) in steps.iter().enumerate() {
        *ordinal += 1;
        let path = if prefix.is_empty() {
            format!("{offset}")
        } else {
            format!("{prefix}.{offset}")
        };
        let (verb, argv) = machine::describe(step);
        out.push(StepPlan {
            ordinal: *ordinal,
            path: path.clone(),
            verb,
            argv,
            world_before: "-".into(),
            decision: "-".into(),
            effects: Vec::new(),
        });
        if let Step::If {
            then_body,
            else_body,
            ..
        } = step
        {
            compile_block(then_body, &path, ordinal, out);
            compile_block(else_body, &path, ordinal, out);
        }
    }
}

pub fn plan_id(script: &str) -> String {
    crate::sha256::hex(script.as_bytes())[..16].to_string()
}

/// 世界 hash：路径与字节的确定性摘要，供 `world_before` 用。
pub fn world_hash(workspace: &FsWorkspace) -> io::Result<String> {
    let mut buf = Vec::new();
    for (path, bytes) in workspace.snapshot()? {
        buf.extend_from_slice(path.as_bytes());
        buf.push(0);
        buf.extend_from_slice(&(bytes.len() as u64).to_le_bytes());
        buf.extend_from_slice(&bytes);
    }
    Ok(crate::sha256::hex(&buf)[..16].to_string())
}

pub fn record_header(engine: &mut Engine, plan: &Plan) -> io::Result<u64> {
    let world_sha = world_hash(engine.workspace())?;
    engine.event(
        EventKind::Decision,
        CONTRACT,
        &format!("header\t{}\t{}\t{}", plan.id, plan.steps.len(), world_sha),
    )
}

/// 这个 plan 还能不能在当前世界上重放：比对 plan 起点世界 hash。
/// `false`＝世界已不是它被编译时的样子；不要重放，重新编译。
pub fn applicable(engine: &Engine, plan: &Plan) -> io::Result<bool> {
    if plan.world_sha == "-" {
        return Ok(false);
    }
    Ok(world_hash(engine.workspace())? == plan.world_sha)
}

pub fn record_step(engine: &mut Engine, step: &StepPlan) -> io::Result<u64> {
    let effects = step
        .effects
        .iter()
        .map(u64::to_string)
        .collect::<Vec<_>>()
        .join(",");
    engine.event(
        EventKind::Decision,
        CONTRACT,
        &format!(
            "step\t{}\t{}\t{}\t{}\t{}\t{}\t{}",
            step.ordinal,
            step.path,
            step.verb,
            step.argv,
            step.world_before,
            step.decision,
            effects
        ),
    )
}

/// 读出链里最后一个 plan（`header` 之后到结尾）。
pub fn load(engine: &Engine) -> io::Result<Option<Plan>> {
    let mut plan: Option<Plan> = None;
    for record in engine.records()? {
        if record.kind != monitor::EVENT {
            continue;
        }
        let (kind, contract, payload) = monitor::parse_event(&record.payload)?;
        if kind != EventKind::Decision || contract != CONTRACT {
            continue;
        }
        let fields: Vec<&str> = payload.split('\t').collect();
        match fields.first().copied() {
            Some("header") if fields.len() >= 3 => {
                plan = Some(Plan {
                    id: fields[1].to_string(),
                    // 旧记录（3 字段）没有起点 hash，按「不可重放」处理。
                    world_sha: fields.get(3).unwrap_or(&"-").to_string(),
                    steps: Vec::new(),
                });
            }
            Some("step") if fields.len() == 8 => {
                let Some(plan) = plan.as_mut() else {
                    continue;
                };
                plan.steps.push(StepPlan {
                    ordinal: fields[1].parse().map_err(|_| bad("ordinal"))?,
                    path: fields[2].to_string(),
                    verb: fields[3].to_string(),
                    argv: fields[4].to_string(),
                    world_before: fields[5].to_string(),
                    decision: fields[6].to_string(),
                    effects: if fields[7].is_empty() {
                        Vec::new()
                    } else {
                        fields[7]
                            .split(',')
                            .map(|seq| seq.parse::<u64>().map_err(|_| bad("seq")))
                            .collect::<io::Result<Vec<_>>>()?
                    },
                });
            }
            _ => {}
        }
    }
    Ok(plan)
}

/// 时间旅行：**不重跑脚本**，把世界重建到第 `ordinal` 步之后。
/// 第 `ordinal` 步没有写效果时，退到它之前最后一条 instruction。
pub fn world_at(
    engine: &Engine,
    plan: &Plan,
    ordinal: u64,
) -> io::Result<Option<std::collections::BTreeMap<String, Vec<u8>>>> {
    let mut through: Option<u64> = None;
    let mut seen = false;
    for step in &plan.steps {
        if let Some(seq) = step.effects.last() {
            if step.ordinal <= ordinal {
                through = Some(*seq);
            }
        }
        if step.ordinal == ordinal {
            seen = true;
            break;
        }
    }
    if !seen {
        return Ok(None);
    }
    let Some(through) = through else {
        return Ok(Some(Default::default()));
    };
    monitor::reconstruct_world_through(engine.monitor(), Some(through)).map(Some)
}

/// 渲染成人类可读的表（CLI `plan` 用）。
pub fn render(plan: &Plan) -> String {
    let mut out = format!(
        "plan {}\tsteps={}\tworld={}\n",
        plan.id,
        plan.steps.len(),
        plan.world_sha
    );
    for step in &plan.steps {
        out.push_str(&format!(
            "{}\t{}\t{}\t{}\t{}\t{}\n",
            step.ordinal,
            step.path,
            step.verb,
            step.argv,
            step.world_before,
            step.decision
        ));
    }
    out
}

fn bad(what: &'static str) -> io::Error {
    io::Error::new(
        io::ErrorKind::InvalidData,
        format!("plan: bad {what} field"),
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::engine::Engine;
    use crate::mcp;
    use std::fs;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> io::Result<(PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-plan-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let name = dir
            .file_name()
            .ok_or_else(|| bad("temp dir"))?
            .to_string_lossy();
        let state = dir.with_file_name(format!("{name}-state"));
        fs::create_dir_all(&dir)?;
        let engine = Engine::open(&dir)?;
        let _ = state;
        Ok((dir, engine))
    }

    fn cleanup(engine: &Engine, dir: &PathBuf) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    /// 编译是纯语法：不碰世界，也不写链。
    #[test]
    fn green_compile_is_pure() -> io::Result<()> {
        let plan = compile("echo a > f.txt\nif [ -e f.txt ]; then\nls\nfi\n")?;
        assert_eq!(plan.steps.len(), 3);
        assert_eq!(plan.steps[0].verb, "echo >");
        assert_eq!(plan.steps[0].argv, "f.txt");
        assert_eq!(plan.steps[1].verb, "if");
        assert_eq!(plan.steps[2].verb, "ls");
        assert!(plan.steps.iter().all(|s| s.world_before == "-"));
        Ok(())
    }

    /// 执行后决策点落在链里：if 走向、grep 命中数、链 seq 都可查表。
    #[test]
    fn green_decisions_are_persisted_and_world_is_looked_up() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = crate::capability::Caps::default_open();
        let script =
            "echo a > f.txt\nif [ -e f.txt ]; then\necho b >> f.txt\nfi\ngrep b f.txt\n";
        let report = mcp::run_script(&mut engine, &caps, script)?;
        assert!(report.ok, "report={report:?}");

        let plan = load(&engine)?.ok_or_else(|| bad("plan"))?;
        assert_eq!(plan.id, plan_id(script));
        assert_eq!(plan.steps.len(), 4);

        let if_step = &plan.steps[1];
        assert_eq!(if_step.decision, "if=then");
        assert_ne!(if_step.world_before, "-");

        let grep_step = &plan.steps[3];
        assert_eq!(grep_step.decision, "grep=hits:1");
        assert!(grep_step.effects.is_empty());

        // 时间旅行＝查表，不重跑脚本。
        let after_append = world_at(&engine, &plan, 3)?.ok_or_else(|| bad("world"))?;
        assert_eq!(
            after_append.get("f.txt").map(|b| b.as_slice()),
            Some(b"a\nb\n".as_slice())
        );
        let after_write = world_at(&engine, &plan, 1)?.ok_or_else(|| bad("world"))?;
        assert_eq!(
            after_write.get("f.txt").map(|b| b.as_slice()),
            Some(b"a\n".as_slice())
        );
        cleanup(&engine, &dir);
        Ok(())
    }

    /// `sed` 一步会展开成多条链记录：都要进 `effects`，且决策记下命中行。
    #[test]
    fn green_sed_effects_are_all_recorded() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = crate::capability::Caps::default_open();
        let script = "echo a > f.txt\necho b >> f.txt\nsed -i s/a/X/ f.txt\n";
        assert!(mcp::run_script(&mut engine, &caps, script)?.ok);
        let plan = load(&engine)?.ok_or_else(|| bad("plan"))?;
        let sed = &plan.steps[2];
        assert_eq!(sed.verb, "sed -i");
        assert_eq!(sed.effects.len(), 1);
        assert_eq!(sed.decision, "sed=lines:1");
        cleanup(&engine, &dir);
        Ok(())
    }

    /// 读也入链：`read/1` 记下读了什么（摘要＋长度），不只是留在跑完即丢的 log 里。
    #[test]
    fn green_reads_enter_the_chain() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = crate::capability::Caps::default_open();
        assert!(mcp::run_script(&mut engine, &caps, "echo a > f.txt\ncat f.txt\n")?.ok);
        let state = engine.verify()?;
        assert_eq!(state.reads, 1, "state={state:?}");
        assert!(state.matched);
        let reads: Vec<String> = engine
            .records()?
            .into_iter()
            .filter(|record| record.kind == monitor::EVENT)
            .filter_map(|record| monitor::parse_event(&record.payload).ok())
            .filter(|(kind, contract, _)| {
                *kind == EventKind::Read && contract == crate::plan::READ_CONTRACT
            })
            .map(|(_, _, payload)| payload)
            .collect();
        assert_eq!(reads.len(), 1);
        assert!(reads[0].starts_with("f.txt\t"), "payload={}", reads[0]);
        cleanup(&engine, &dir);
        Ok(())
    }

    /// plan 携带「起点世界 hash」：世界回到起点才可重放，否则算过期。
    #[test]
    fn plan_goes_stale_when_the_world_moves() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = crate::capability::Caps::default_open();
        assert!(mcp::run_script(&mut engine, &caps, "echo a > f.txt\n")?.ok);
        let plan = load(&engine)?.ok_or_else(|| bad("plan"))?;
        assert_ne!(plan.world_sha, "-");
        // 刚跑完，世界已经变了：这个 plan 不能拿来重放。
        assert!(!applicable(&engine, &plan)?);
        // `rm` 只写不可见标记，世界回到起点 → 又可以重放。
        engine.execute(crate::instruction::Command::delete("f.txt"))?;
        assert!(applicable(&engine, &plan)?);
        cleanup(&engine, &dir);
        Ok(())
    }
}

