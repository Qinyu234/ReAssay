//! **预编译 plan**：脚本 → 指令匹配表（ordinal / path / verb / argv）。
//!
//! 这里只做**语法匹配**：不碰世界、不写链、不带决策点。plan → 原子调用的
//! 归属由 [`PlanMap`] 承接（`call_id` 由分解器配发，执行 seq 只在链里，等
//! 组装时再 join）；真正的分解器以后放到 SQL 侧，链上不存 plan 表。

use crate::machine::{self, Step};
use std::collections::{BTreeMap, BTreeSet};
use std::io;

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
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Plan {
    /// 脚本 sha256 的前 16 位，兼作 plan id。
    pub id: String,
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

/// 一次 plan → 原子调用的归属：`plan_id` 的第 `call_id` 次配发。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PlanCall {
    pub plan_id: String,
    pub call_id: String,
}

/// plan id → 原子调用 id。不存执行 seq：seq 只是执行证据，组装时再 join。
pub trait PlanMap {
    fn record(&mut self, plan_id: &str, call_id: &str) -> io::Result<()>;
    /// 该 plan 的全部调用 id，按配发序（去重）。
    fn calls_of(&self, plan_id: &str) -> io::Result<Vec<String>>;
}

/// 测试与演示用的内存实现。
///
/// 用**集合**而非连续区间：指令可交错、可插入，区间按构造就是错的。
#[derive(Debug, Default, Clone)]
pub struct MemoryPlanMap {
    calls: BTreeMap<String, BTreeSet<String>>,
}

impl MemoryPlanMap {
    pub fn new() -> Self {
        Self::default()
    }
}

impl PlanMap for MemoryPlanMap {
    fn record(&mut self, plan_id: &str, call_id: &str) -> io::Result<()> {
        self.calls
            .entry(plan_id.to_string())
            .or_default()
            .insert(call_id.to_string());
        Ok(())
    }

    fn calls_of(&self, plan_id: &str) -> io::Result<Vec<String>> {
        Ok(self
            .calls
            .get(plan_id)
            .map(|calls| calls.iter().cloned().collect())
            .unwrap_or_default())
    }
}

/// 渲染成人类可读的表（CLI `plan` 用）。
pub fn render(plan: &Plan) -> String {
    let mut out = format!("plan {}\tsteps={}\n", plan.id, plan.steps.len());
    for step in &plan.steps {
        out.push_str(&format!(
            "{}\t{}\t{}\t{}\n",
            step.ordinal, step.path, step.verb, step.argv
        ));
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::capability::Caps;
    use crate::engine::Engine;
    use crate::instruction::StoredEvent;
    use crate::monitor::{self, EventKind};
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
        fs::create_dir_all(&dir)?;
        let engine = Engine::open(&dir)?;
        Ok((dir, engine))
    }

    fn cleanup(engine: &Engine, dir: &PathBuf) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    /// 编译是纯语法：给出 ordinal/path/verb/argv，不碰世界、不写链。
    #[test]
    fn green_compile_maps_steps_and_touches_nothing() -> io::Result<()> {
        let (dir, engine) = temp_engine()?;
        let script = "echo a > f.txt\nif [ -e f.txt ]; then\nls\nfi\n";
        let records_before = engine.records()?.len();

        let plan = compile(script)?;
        assert_eq!(plan.id, plan_id(script));
        let rows: Vec<(u64, &str, &str, &str)> = plan
            .steps
            .iter()
            .map(|step| {
                (
                    step.ordinal,
                    step.path.as_str(),
                    step.verb.as_str(),
                    step.argv.as_str(),
                )
            })
            .collect();
        assert_eq!(
            rows,
            vec![
                (1, "0", "echo >", "f.txt"),
                (2, "1", "if", "[ -e f.txt ]"),
                (3, "1.0", "ls", ""),
            ]
        );
        assert!(engine.workspace().snapshot()?.is_empty());
        assert_eq!(engine.records()?.len(), records_before);
        cleanup(&engine, &dir);
        Ok(())
    }

    /// 执行配发 call id（`plan_id:ordinal`），`MemoryPlanMap` 按 plan 归档。
    #[test]
    fn green_run_planned_yields_calls_and_map_keys_them() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        let script = "echo a > f.txt\necho b >> f.txt\n";
        let plan = compile(script)?;
        let steps = machine::parse(script)?;

        let (report, calls) = machine::run_planned(&mut engine, &caps, &steps, &plan.id)?;
        assert!(report.ok, "report={report:?}");
        let expected = vec![format!("{}:1", plan.id), format!("{}:2", plan.id)];
        assert_eq!(calls, expected);

        let mut map = MemoryPlanMap::new();
        for call in &calls {
            map.record(&plan.id, call)?;
        }
        assert_eq!(map.calls_of(&plan.id)?, expected);
        assert_eq!(map.calls_of("other-plan")?, Vec::<String>::new());
        cleanup(&engine, &dir);
        Ok(())
    }

    /// 调用 id 是**集合**：plan A 的两次调用之间可以插入无关指令。
    #[test]
    fn green_plan_map_survives_interleaved_calls() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        let script = "echo a > a.txt\necho b > b.txt\n";
        let plan = compile(script)?;
        let steps = machine::parse(script)?;
        let (_, calls) = machine::run_planned(&mut engine, &caps, &steps, &plan.id)?;
        assert_eq!(calls.len(), 2);

        let mut map = MemoryPlanMap::new();
        map.record(&plan.id, &calls[0])?;
        // 无关指令：插在两次调用之间，不改变 plan A 的归属。
        engine.execute(StoredEvent::redirect("noise.txt", b"noise\n".to_vec()))?;
        map.record(&plan.id, &calls[1])?;

        assert_eq!(map.calls_of(&plan.id)?, calls);
        assert!(engine.workspace().exists_file("noise.txt")?);
        cleanup(&engine, &dir);
        Ok(())
    }

    /// `if` 只执行一支：未走的分支不配发调用。
    #[test]
    fn green_untaken_branch_has_no_calls() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        let script = "if [ -e missing.txt ]; then\necho yes > y.txt\nelse\necho no > n.txt\nfi\n";
        let plan = compile(script)?;
        let steps = machine::parse(script)?;

        let (report, calls) = machine::run_planned(&mut engine, &caps, &steps, &plan.id)?;
        assert!(report.ok, "report={report:?}");
        assert_eq!(
            calls,
            vec![format!("{}:1", plan.id), format!("{}:2", plan.id)]
        );
        assert!(!engine.workspace().exists_file("y.txt")?);
        assert_eq!(engine.workspace().read("n.txt")?, "no\n");
        cleanup(&engine, &dir);
        Ok(())
    }

    /// 读也入链：`read/1` 记下读了什么（摘要＋长度），不只是留在跑完即丢的 log 里。
    #[test]
    fn green_reads_enter_the_chain() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        assert!(crate::mcp::run_script(&mut engine, &caps, "echo a > f.txt\ncat f.txt\n")?.ok);
        let state = engine.verify()?;
        assert_eq!(state.reads, 1, "state={state:?}");
        assert!(state.matched);
        let reads: Vec<String> = engine
            .records()?
            .into_iter()
            .filter(|record| record.kind == monitor::EVENT)
            .filter_map(|record| monitor::parse_event(&record.payload).ok())
            .filter(|(kind, contract, _)| *kind == EventKind::Read && contract == READ_CONTRACT)
            .map(|(_, _, payload)| payload)
            .collect();
        assert_eq!(reads.len(), 1);
        assert!(reads[0].starts_with("f.txt\t"), "payload={}", reads[0]);
        cleanup(&engine, &dir);
        Ok(())
    }
}
