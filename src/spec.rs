//! 设计规格：项目自己的 FRETish 需求，以及每条需求的 build／reuse 判定。
//!
//! 与 `requirement.rs` 的区别是**归属**：那里是仓库自己的九列表，改一行要重新编译；
//! 这里是项目在运行期写进来的句子，走同一个 `parse_sentence` 文法，但不查仓库词汇表
//! ——那些词属于项目，不属于本仓。
//!
//! 两类记录都是 `decision` 事件：设计不改世界，只留下「决定了什么」。
//! - `spec/1`   ：`{id}\t{sentence}`，一条需求一句，编号 `S01` 起；
//! - `source/1` ：`{spec_id}\t{BUILD|REFER|REUSE}\t{note}`，同一需求可多次判定，后写覆盖。

use crate::engine::Engine;
use crate::monitor::{parse_event, EventKind};
use crate::record::Record;
use crate::requirement::{parse_sentence, VAGUE};
use crate::user::UserId;
use std::collections::BTreeMap;
use std::io;

pub const SPEC_CONTRACT: &str = "spec/1";
pub const SOURCE_CONTRACT: &str = "source/1";

/// 设计期的来源判定。`Refer` 是合法答案（照它的形状写），但落地前必须收敛成
/// `Build` 或 `Reuse`——否则执行臂不知道该自己写还是直接依赖。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Source {
    Build,
    Refer,
    Reuse,
}

impl Source {
    pub fn label(self) -> &'static str {
        match self {
            Self::Build => "BUILD",
            Self::Refer => "REFER",
            Self::Reuse => "REUSE",
        }
    }

    /// 只认大写标签：`source/1` 的 payload 是机器可 diff 的，大小写变体只会制造噪声。
    pub fn parse(text: &str) -> Option<Self> {
        match text.trim() {
            "BUILD" => Some(Self::Build),
            "REFER" => Some(Self::Refer),
            "REUSE" => Some(Self::Reuse),
            _ => None,
        }
    }
}

/// 一条项目需求。`sentence` 是校验通过后的原句（已 trim），不存解析出的四段：
/// 四段随时可以拿句子重算，存下来反而多一份会漂移的副本。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Spec {
    pub id: String,
    pub sentence: String,
}

/// 写入一条设计需求。
///
/// 演员必须是**非 kernel**。这不是权限检查，而是来源检查：设计判定需要一个人／
/// 一个被授予的身份来回答「这是我们要的吗」；kernel 是执行体，没有设计声音。
/// 拒绝 kernel 保证每条 `spec/1` 背后都有一个人类（或代表人类的身份）。
pub fn add(engine: &mut Engine, actor: &UserId, sentence: &str) -> io::Result<Spec> {
    if actor.is_kernel() {
        return Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            "kernel has no design voice: write specs as a project user",
        ));
    }

    // 与仓库自己的需求用同一套文法：范围／条件／组件／行为，恰好一个 shall，以句号结尾。
    let parsed = parse_sentence(sentence)
        .map_err(|error| io::Error::new(io::ErrorKind::InvalidInput, error))?;
    let sentence = parsed.sentence;
    // payload 用制表符分栏：句子里的制表符／换行会让日后折叠读出多一列。
    // 在这里拒掉，而不是写进一条永远读不回来的记录。
    if sentence.contains(['\t', '\n', '\r']) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "spec sentence must be a single line without tabs",
        ));
    }

    // 文法通过不等于写清楚了：`shall` 还在、但句中混进 `should`／`尽量` 的，仍是没写成需求。
    let lowered = sentence.to_lowercase();
    for vague in VAGUE {
        if lowered.contains(vague) {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                format!("vague modal {vague:?} in spec {sentence:?}: rewrite it as shall"),
            ));
        }
    }

    // 重复不是更保险：同一句话写两次会让「哪条才是需求」变成两票对一票。
    let existing = specs(engine)?;
    if existing
        .iter()
        .any(|spec| spec.sentence.to_lowercase() == lowered)
    {
        return Err(io::Error::new(
            io::ErrorKind::AlreadyExists,
            format!("duplicate spec: {sentence:?} is already recorded"),
        ));
    }

    let next = existing
        .iter()
        .filter_map(|spec| spec.id.strip_prefix('S')?.parse::<u64>().ok())
        .max()
        .unwrap_or(0)
        .saturating_add(1);
    let id = format!("S{next:02}");

    engine.event(
        EventKind::Decision,
        SPEC_CONTRACT,
        &format!("{id}\t{sentence}"),
    )?;
    Ok(Spec { id, sentence })
}

/// 按 seq 顺序读回全部 `spec/1`。句子是链上事实，不是内存里的当前值。
pub fn specs(engine: &Engine) -> io::Result<Vec<Spec>> {
    fold_specs(&engine.records()?)
}

fn fold_specs(records: &[Record]) -> io::Result<Vec<Spec>> {
    let mut out = Vec::new();
    for record in records {
        let Ok((kind, contract, payload)) = parse_event(&record.payload) else {
            continue;
        };
        if kind != EventKind::Decision || contract != SPEC_CONTRACT {
            continue;
        }
        let fields: Vec<&str> = payload.split('\t').collect();
        if fields.len() != 2 || fields[0].trim().is_empty() || fields[1].trim().is_empty() {
            return Err(invalid_data(format!(
                "seq {}: malformed spec/1 payload {payload:?}",
                record.seq
            )));
        }
        out.push(Spec {
            id: fields[0].to_string(),
            sentence: fields[1].to_string(),
        });
    }
    Ok(out)
}

/// 写下（或改判）一条来源判定。判定是追加，不覆盖旧记录：改判可重放、可对比。
pub fn decide(
    engine: &mut Engine,
    actor: &UserId,
    spec_id: &str,
    source: Source,
    note: &str,
) -> io::Result<()> {
    // 判定记录走引擎现有的 `decision` 通道；演员参数留给接口层表明是谁在判，
    // 但 payload 不存 actor——身份属于链上每条记录的元信息，不该在 body 里再抄一份。
    let _ = actor;

    if !specs(engine)?.iter().any(|spec| spec.id == spec_id) {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("no spec {spec_id}: decide only what was written"),
        ));
    }
    let note = note.trim();
    if note.is_empty() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            format!("source decision for {spec_id} needs a non-empty note"),
        ));
    }
    if note.contains(['\t', '\n', '\r']) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            format!("source decision for {spec_id} needs a single-line note without tabs"),
        ));
    }
    engine.event(
        EventKind::Decision,
        SOURCE_CONTRACT,
        &format!("{spec_id}\t{}\t{note}", source.label()),
    )?;
    Ok(())
}

/// 每条需求**最新**的一次判定。设计期允许 REFER，落地期不允许；两者读的是同一张表。
pub fn sources(engine: &Engine) -> io::Result<BTreeMap<String, Source>> {
    fold_sources(&engine.records()?)
}

fn fold_sources(records: &[Record]) -> io::Result<BTreeMap<String, Source>> {
    let mut out = BTreeMap::new();
    for record in records {
        let Ok((kind, contract, payload)) = parse_event(&record.payload) else {
            continue;
        };
        if kind != EventKind::Decision || contract != SOURCE_CONTRACT {
            continue;
        }
        let fields: Vec<&str> = payload.split('\t').collect();
        if fields.len() != 3 || fields[0].trim().is_empty() {
            return Err(invalid_data(format!(
                "seq {}: malformed source/1 payload {payload:?}",
                record.seq
            )));
        }
        let source = Source::parse(fields[1]).ok_or_else(|| {
            invalid_data(format!(
                "seq {}: unknown source {:?} (BUILD/REFER/REUSE only)",
                record.seq, fields[1]
            ))
        })?;
        // 后写覆盖：同一需求的改判在链上是先后两条，折叠取最后一条。
        out.insert(fields[0].to_string(), source);
    }
    Ok(out)
}

/// 设计门：每条需求都回答过 BUILD／REFER／REUSE。
///
/// 一次报出全部缺判定的 ID，而不是遇到第一条就停：设计者要的是一张待办清单。
pub fn design_gate(engine: &Engine) -> io::Result<()> {
    let specs = specs(engine)?;
    if specs.is_empty() {
        return Err(gate_error("design_gate", "no design"));
    }
    let decided = sources(engine)?;
    let missing: Vec<String> = specs
        .iter()
        .filter(|spec| !decided.contains_key(&spec.id))
        .map(|spec| spec.id.clone())
        .collect();
    if missing.is_empty() {
        Ok(())
    } else {
        Err(gate_error("design_gate", &missing.join(", ")))
    }
}

/// 落地门：每条需求只剩 BUILD 或 REUSE。REFER 在这里必须已经收敛。
///
/// 执行臂启动前调用；门红就等于脚本一行都没跑（见 `brief::run`）。
pub fn landing_gate(engine: &Engine) -> io::Result<()> {
    let specs = specs(engine)?;
    if specs.is_empty() {
        return Err(gate_error("landing_gate", "no design"));
    }
    let decided = sources(engine)?;
    let offending: Vec<String> = specs
        .iter()
        .filter(|spec| {
            !matches!(
                decided.get(&spec.id),
                Some(Source::Build) | Some(Source::Reuse)
            )
        })
        .map(|spec| spec.id.clone())
        .collect();
    if offending.is_empty() {
        Ok(())
    } else {
        Err(gate_error("landing_gate", &offending.join(", ")))
    }
}

/// 门的错误消息统一成 `{gate}: {ids}`：机器可以按冒号前那段认出是哪道门。
fn gate_error(gate: &str, detail: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, format!("{gate}: {detail}"))
}

fn invalid_data(message: String) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}
