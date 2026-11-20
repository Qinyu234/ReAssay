//! 预设机制：设计门 → 执行臂 → 干净验收臂。
//!
//! 「干净」是类型保证，不是流程约定：验收臂拿到的 [`VerifyInput`] 里只有判据与
//! 执行前后的链状态，没有脚本、没有执行日志、没有引擎句柄。`judge` 是纯函数，
//! 也就没有机会去读那次运行的细节。
//!
//! 验收结论落 `verify/1`：`{before_seq}/{after_seq}\t{pass|fail}\t{ids}`。
//! payload 只记链的位置、结论与判据编号——脚本原文和执行日志都不进去。

use crate::capability::Caps;
use crate::engine::Engine;
use crate::monitor::EventKind;
use crate::spec::{self, Source};
use crate::user::UserId;
use std::io;

pub const VERIFY_CONTRACT: &str = "verify/1";

/// 某一时刻的链状态。`intact` 是重放自检的结果：世界能不能由链重建。
/// `denials` 是链上 `denial` 的条数——它也是链上的事实，不是执行臂的日志，
/// 所以验收臂看得见它，却仍然看不见执行过程。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChainState {
    pub seq: u64,
    pub hash: String,
    pub intact: bool,
    pub denials: u64,
}

/// 验收判据：需求本身的句子＋它落地时的来源判定。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Criterion {
    pub id: String,
    pub sentence: String,
    pub source: Source,
}

/// 验收臂能看到的全部东西。故意没有脚本、没有执行日志、没有引擎句柄。
///
/// 少一个字段就是少一条泄漏路径：想加「顺便看看日志」的字段时，先想清楚
/// 那还算不算盲验收。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct VerifyInput {
    pub criteria: Vec<Criterion>,
    pub before: ChainState,
    pub after: ChainState,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RunReport {
    pub exec_seq: u64,
    pub verify_seq: u64,
    pub verified: bool,
    pub failures: Vec<String>,
}

/// 装配验收输入：先过落地门（门红就没有可验收的东西），再把每条需求接到它的来源判定上。
///
/// `after` 在**写 `verify/1` 之前**取：验收记录本身若计入链长，「什么都没执行」
/// 就会被自己那条记录掩盖掉。
pub fn verify_input(engine: &Engine, before: ChainState) -> io::Result<VerifyInput> {
    spec::landing_gate(engine)?;

    let specs = spec::specs(engine)?;
    let sources = spec::sources(engine)?;
    let mut criteria = Vec::with_capacity(specs.len());
    for spec in specs {
        let source = *sources.get(&spec.id).ok_or_else(|| {
            io::Error::new(
                io::ErrorKind::InvalidData,
                format!("landing_gate passed but {} has no source decision", spec.id),
            )
        })?;
        criteria.push(Criterion {
            id: spec.id,
            sentence: spec.sentence,
            source,
        });
    }

    let after = chain_state(engine)?;
    Ok(VerifyInput {
        criteria,
        before,
        after,
    })
}

/// 纯判定。只有四件事能让验收失败：
/// 世界重放不回来、判据里还剩 REFER、这次执行没有让链往前走、以及执行里出现过拒绝。
///
/// 注意这里没有 `Engine`：判定不能顺手去查执行日志，否则「干净」就只是口头承诺。
pub fn judge(input: &VerifyInput) -> (bool, Vec<String>) {
    let mut failures = Vec::new();

    if !input.after.intact {
        failures.push("world does not replay".to_string());
    }
    for criterion in &input.criteria {
        if criterion.source == Source::Refer {
            failures.push(format!("{} 仍是 REFER", criterion.id));
        }
    }
    if input.after.seq == input.before.seq {
        failures.push("nothing executed".to_string());
    }
    if input.after.denials > input.before.denials {
        failures.push(format!(
            "execution raised a denial ({})",
            input.after.denials - input.before.denials
        ));
    }

    (failures.is_empty(), failures)
}

/// 跑一次预设：落地门 → 执行 → 验收入链。
///
/// 门先于执行：`landing_gate` 红时脚本一行都没跑，链长不会变。
/// 执行臂自己的过程日志留在链上，但只交给 [`judge`] 判据与链状态。
pub fn run(
    engine: &mut Engine,
    caps: &Caps,
    actor: &UserId,
    script: &str,
) -> io::Result<RunReport> {
    // 权限主体由引擎持有（`mcp::run_script` 会用它过 `authorize`）；接口传来的
    // actor 只用于调用点自证身份，验收记录不抄它——身份已在链上每条记录里。
    let _ = actor;

    spec::landing_gate(engine)?;

    let before = chain_state(engine)?;
    crate::mcp::run_script(engine, caps, script)?;
    // `after` 必须在本函数追加 `verify/1` 之前成形：见 `verify_input` 的说明。
    let input = verify_input(engine, before)?;
    let (verified, failures) = judge(&input);

    let ids: Vec<&str> = input
        .criteria
        .iter()
        .map(|criterion| criterion.id.as_str())
        .collect();
    let outcome = if verified { "pass" } else { "fail" };
    let payload = format!(
        "{}/{}\t{}\t{}",
        input.before.seq,
        input.after.seq,
        outcome,
        ids.join(",")
    );
    let verify_seq = engine.event(EventKind::Decision, VERIFY_CONTRACT, &payload)?;

    Ok(RunReport {
        exec_seq: input.after.seq,
        verify_seq,
        verified,
        failures,
    })
}

/// 当前链尾：空链用 genesis 的 seq=0／零哈希，让「什么都没跑」也能被比较。
fn chain_state(engine: &Engine) -> io::Result<ChainState> {
    let state = engine.verify()?;
    let records = engine.records()?;
    Ok(match records.last() {
        Some(last) => ChainState {
            seq: last.seq,
            hash: last.hash.clone(),
            intact: state.matched,
            denials: state.denials,
        },
        None => ChainState {
            seq: 0,
            hash: crate::record::GENESIS_HASH.to_string(),
            intact: state.matched,
            denials: state.denials,
        },
    })
}
