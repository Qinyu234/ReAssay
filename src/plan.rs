//! **预编译 plan**：脚本 → 指令匹配表（ordinal / path / verb / argv）。
//!
//! 这里只做**语法匹配**：不碰世界、不写链、不带决策点。plan → 原子调用的
//! 归属由 [`PlanMap`] 承接（`call_id` 由分解器配发，执行 seq 只在链里，等
//! 组装时再 join）；真正的分解器以后放到 SQL 侧，链上不存 plan 表。
//!
//! **权威形状＝端口图**（[`PortGraph`]）：触发／结束条件 + 控制流边。
//! 线性 [`Plan`] 是过渡实现，不得反过来说了算（见 `docs/views.md` §4.2）。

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

// —— 端口图（权威形状；不写盘、不碰 Brief D1）——

/// 端口角色：触发＝入口条件；结束＝出口条件（[`contract.md`](../docs/contract.md) §6）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum PortRole {
    Trigger,
    End,
}

impl PortRole {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Trigger => "trigger",
            Self::End => "end",
        }
    }
}

/// 节点上的一个命名端口。
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct PortId {
    pub node_id: String,
    pub role: PortRole,
    pub name: String,
}

impl PortId {
    pub fn trigger(node_id: impl Into<String>, name: impl Into<String>) -> Self {
        Self {
            node_id: node_id.into(),
            role: PortRole::Trigger,
            name: name.into(),
        }
    }

    pub fn end(node_id: impl Into<String>, name: impl Into<String>) -> Self {
        Self {
            node_id: node_id.into(),
            role: PortRole::End,
            name: name.into(),
        }
    }

    pub fn wire(&self) -> String {
        format!("{}/{}:{}", self.node_id, self.role.as_str(), self.name)
    }
}

/// 图节点：黑盒；改哪些 path 与图无关。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PortNode {
    pub id: String,
    /// 过渡：对应线性 [`StepPlan::ordinal`]；纯图节点为 `None`。
    pub step_ordinal: Option<u64>,
    pub label: String,
}

/// 控制流边：上游 **End** 满足 ⇒ 可触发下游 **Trigger**。不传数据。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PortEdge {
    pub from: PortId,
    pub to: PortId,
}

/// 任务／plan 的权威形状：多入多出有向端口图。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PortGraph {
    pub id: String,
    pub nodes: Vec<PortNode>,
    pub edges: Vec<PortEdge>,
    pub entries: Vec<PortId>,
    pub exits: Vec<PortId>,
}

impl PortGraph {
    /// 边必须 End→Trigger；entries 皆 Trigger；exits 皆 End。
    pub fn validate(&self) -> io::Result<()> {
        for edge in &self.edges {
            if edge.from.role != PortRole::End {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    format!("port edge from must be end: {}", edge.from.wire()),
                ));
            }
            if edge.to.role != PortRole::Trigger {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    format!("port edge to must be trigger: {}", edge.to.wire()),
                ));
            }
        }
        for p in &self.entries {
            if p.role != PortRole::Trigger {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    format!("entry must be trigger: {}", p.wire()),
                ));
            }
        }
        for p in &self.exits {
            if p.role != PortRole::End {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    format!("exit must be end: {}", p.wire()),
                ));
            }
        }
        Ok(())
    }
}

/// 从脚本得到端口图（经线性 [`compile`] 过渡投影；不写世界）。
pub fn compile_port_graph(script: &str) -> io::Result<PortGraph> {
    let plan = compile(script)?;
    Ok(port_graph_from_plan(&plan))
}

/// 线性 plan → 端口图（过渡投影）。
///
/// - 每步一个节点；默认端口 `in`（Trigger）／`out`（End）。
/// - `if` 节点额外声明 `then`／`else` 结束端口（Brief 构建态可画）；边仍按 ordinal
///   串成控制流（线性 compile 尚未给两臂打标，完整 then／else 接线后置）。
/// - **不写盘**；Brief D1（推进是否写受保护内容）不在此偷决。
pub fn port_graph_from_plan(plan: &Plan) -> PortGraph {
    let nodes: Vec<PortNode> = plan
        .steps
        .iter()
        .map(|step| PortNode {
            id: format!("n{}", step.ordinal),
            step_ordinal: Some(step.ordinal),
            label: if step.argv.is_empty() {
                step.verb.clone()
            } else {
                format!("{} {}", step.verb, step.argv)
            },
        })
        .collect();

    let mut edges = Vec::new();
    for pair in plan.steps.windows(2) {
        let from = &pair[0];
        let to = &pair[1];
        let from_id = format!("n{}", from.ordinal);
        let to_id = format!("n{}", to.ordinal);
        let end_name = if from.verb == "if" && to.path.starts_with(&format!("{}.", from.path)) {
            "then"
        } else {
            "out"
        };
        edges.push(PortEdge {
            from: PortId::end(from_id, end_name),
            to: PortId::trigger(to_id, "in"),
        });
    }

    let entries = plan
        .steps
        .first()
        .map(|s| vec![PortId::trigger(format!("n{}", s.ordinal), "in")])
        .unwrap_or_default();
    let exits = plan
        .steps
        .last()
        .map(|s| vec![PortId::end(format!("n{}", s.ordinal), "out")])
        .unwrap_or_default();

    PortGraph {
        id: plan.id.clone(),
        nodes,
        edges,
        entries,
        exits,
    }
}

pub fn render_port_graph(graph: &PortGraph) -> String {
    let mut out = format!(
        "port-graph {}\tnodes={}\tedges={}\n",
        graph.id,
        graph.nodes.len(),
        graph.edges.len()
    );
    out.push_str("entries\t");
    out.push_str(
        &graph
            .entries
            .iter()
            .map(PortId::wire)
            .collect::<Vec<_>>()
            .join(","),
    );
    out.push('\n');
    out.push_str("exits\t");
    out.push_str(
        &graph
            .exits
            .iter()
            .map(PortId::wire)
            .collect::<Vec<_>>()
            .join(","),
    );
    out.push('\n');
    for n in &graph.nodes {
        out.push_str(&format!(
            "node\t{}\tord={}\t{}\n",
            n.id,
            n.step_ordinal
                .map(|o| o.to_string())
                .unwrap_or_else(|| "-".into()),
            n.label
        ));
    }
    for e in &graph.edges {
        out.push_str(&format!("edge\t{}\t→\t{}\n", e.from.wire(), e.to.wire()));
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
        let engine = Engine::open_as(&dir, crate::user::UserId::local())?;
        Ok((dir, engine))
    }

    fn cleanup(engine: &Engine, dir: &PathBuf) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    /// 端口图：End→Trigger 边合法；线性脚本成链；不碰世界。
    #[test]
    fn green_port_graph_from_linear_script() -> io::Result<()> {
        let (dir, engine) = temp_engine()?;
        let script = "echo a > f.txt\necho b >> f.txt\n";
        let records_before = engine.records()?.len();
        let graph = compile_port_graph(script)?;
        graph.validate()?;
        assert_eq!(graph.id, plan_id(script));
        assert_eq!(graph.nodes.len(), 2);
        assert_eq!(graph.edges.len(), 1);
        assert_eq!(graph.entries.len(), 1);
        assert_eq!(graph.exits.len(), 1);
        assert_eq!(graph.entries[0].wire(), "n1/trigger:in");
        assert_eq!(graph.exits[0].wire(), "n2/end:out");
        assert_eq!(graph.edges[0].from.wire(), "n1/end:out");
        assert_eq!(graph.edges[0].to.wire(), "n2/trigger:in");
        assert!(engine.workspace().snapshot()?.is_empty());
        assert_eq!(engine.records()?.len(), records_before);
        cleanup(&engine, &dir);
        Ok(())
    }

    /// `if` 后接嵌套步时，过渡边从 if 的 `then` 结束端口出。
    #[test]
    fn green_port_graph_if_uses_then_end_port() -> io::Result<()> {
        let script = "if [ -e f.txt ]; then\nls\nfi\n";
        let graph = compile_port_graph(script)?;
        graph.validate()?;
        assert!(
            graph
                .edges
                .iter()
                .any(|e| e.from.wire() == "n1/end:then" && e.to.wire() == "n2/trigger:in"),
            "edges={:?}",
            graph
                .edges
                .iter()
                .map(|e| format!("{}→{}", e.from.wire(), e.to.wire()))
                .collect::<Vec<_>>()
        );
        Ok(())
    }

    #[test]
    fn red_port_edge_rejects_trigger_as_from() {
        let graph = PortGraph {
            id: "x".into(),
            nodes: vec![],
            edges: vec![PortEdge {
                from: PortId::trigger("a", "in"),
                to: PortId::trigger("b", "in"),
            }],
            entries: vec![],
            exits: vec![],
        };
        assert!(graph.validate().is_err());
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
