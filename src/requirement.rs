//! FRET 流程的落地：**需求 → 歧义分析 → 语义 → 可追踪 → 验证 → 一致性**。
//!
//! | FRET 阶段 | 本仓产物 | 机器判据 |
//! |---|---|---|
//! | 引导（elicitation） | [`features.md`](../docs/requirements/features.md) 一句一条 | 解析成 范围/条件/组件/行为 四段（`FRET-001`） |
//! | 歧义分析（ambiguity） | [`vocabulary.md`](../docs/requirements/vocabulary.md) | 每个实词都在表里（`FRET-003`）、无含糊情态（`FRET-002`） |
//! | 语义（semantics） | [`semantics.md`](../docs/requirements/semantics.md) | 由 [`render_semantics`] 导出，与文件逐字节相同 |
//! | 可追踪（traceability） | 九列表的 Feature／代码／见证 | 页存在、符号存在、测试含 `#[test]` |
//! | 验证（V&V） | `监视` → 本模块的监视器；`测试` → 见证测试 | 一对一；监视器在真实会话上非空跑 |
//! | 一致性（analysis） | [`contradictions`] | 同条件同行为反向、或整句重复（`FRET-010`/`FRET-011`） |
//!
//! 边界（不做的部分）：不生成 past-time LTL 的完整翻译（响应式本就没有纯过去时等价式），
//! 不接 Kind2 之类的模型检查器。这里的形式化＝固定句式＋导出的时序形状＋**可执行**的监视器；
//! 三者之间靠测试咬合，不靠人读。

use crate::engine::Engine;
use crate::instruction::{decode_pair, decode_user, StoredEvent};
use crate::monitor::{parse_event, EventKind, DENIAL, EVENT, INSTRUCTION};
use crate::permission::is_reserved;
use crate::projection::Projection;
use crate::record::{verify_chain, Record};
use std::fmt;
use std::io;
use std::sync::OnceLock;

pub const REQUIREMENTS: &str = include_str!(concat!(
    env!("CARGO_MANIFEST_DIR"),
    "/docs/requirements/features.md"
));
pub const PROJECT: &str = include_str!(concat!(
    env!("CARGO_MANIFEST_DIR"),
    "/docs/requirements/project.md"
));
pub const VOCABULARY: &str = include_str!(concat!(
    env!("CARGO_MANIFEST_DIR"),
    "/docs/requirements/vocabulary.md"
));

/// 句式里的结构词：不要求进词汇表。
const STRUCTURAL: &[&str] = &[
    "a", "an", "the", "is", "are", "be", "been", "being", "its", "it", "that", "this", "these",
    "those", "when", "while", "where", "if", "then", "than", "shall", "not", "no", "and", "or",
    "of", "to", "in", "at", "by", "on", "for", "from", "with", "without", "into", "as", "through",
    "against", "over", "under", "before", "after", "per", "one", "two", "must", "can", "will",
    "same",
];

/// 含糊情态：说不清「必须到什么程度」，就是还没写成需求。
pub const VAGUE: &[&str] = &[
    "should", "may", "might", "could", "尽量", "大致", "通常", "大概", "等等",
];

/// 需求分层：R 表说运行时，P 表说产物与流程。两表走同一个解析器，但只有 R 行进监视器。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Tier {
    Feature,
    Project,
}

impl Tier {
    /// 该层需求所在的文档名，用于解析错误与清单表头。
    fn file(self) -> &'static str {
        match self {
            Self::Feature => "features.md",
            Self::Project => "project.md",
        }
    }

    /// 该层需求行的前缀，解析时据此挑行。
    fn prefix(self) -> &'static str {
        match self {
            Self::Feature => "| R",
            Self::Project => "| P",
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Feature => "feature",
            Self::Project => "project",
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Scope {
    When,
    While,
    Where,
    If,
}

impl Scope {
    fn parse(word: &str) -> Option<Self> {
        match word {
            "When" => Some(Self::When),
            "While" => Some(Self::While),
            "Where" => Some(Self::Where),
            "If" => Some(Self::If),
            _ => None,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::When => "When",
            Self::While => "While",
            Self::Where => "Where",
            Self::If => "If",
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Component {
    Kernel,
    Interface,
    Project,
}

impl Component {
    fn parse(word: &str) -> Option<Self> {
        match word {
            "kernel" => Some(Self::Kernel),
            "interface" => Some(Self::Interface),
            "project" => Some(Self::Project),
            _ => None,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Kernel => "kernel",
            Self::Interface => "interface",
            Self::Project => "project",
        }
    }
}

/// 时序：`响应` 是「条件之后最终发生」，`不变式` 是「条件期间始终成立」。
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub enum Timing {
    Response,
    Invariant,
}

impl Timing {
    fn parse(text: &str) -> Option<Self> {
        match text {
            "响应" => Some(Self::Response),
            "不变式" => Some(Self::Invariant),
            _ => None,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Response => "响应",
            Self::Invariant => "不变式",
        }
    }
}

/// 验证方式。`监视` 的执行体在本模块；`测试` 的执行体是 `见证` 列那份测试。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Method {
    Monitor,
    Test,
}

impl Method {
    fn parse(text: &str) -> Option<Self> {
        match text {
            "监视" => Some(Self::Monitor),
            "测试" => Some(Self::Test),
            _ => None,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Monitor => "监视",
            Self::Test => "测试",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Requirement {
    pub id: String,
    pub line: usize,
    pub tier: Tier,
    pub sentence: String,
    pub scope: Scope,
    pub condition: String,
    pub component: Component,
    pub behavior: String,
    pub negated: bool,
    pub timing: Timing,
    pub method: Method,
    pub feature: String,
    pub code: String,
    pub witness: String,
}

/// 词汇表的一行。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Term {
    pub word: String,
    pub kind: String,
    pub observable: String,
    pub variants: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Diagnostic {
    pub code: &'static str,
    pub id: String,
    pub message: String,
}

impl fmt::Display for Diagnostic {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{} {}：{}", self.code, self.id, self.message)
    }
}

#[derive(Debug, Clone, Default)]
pub struct Set {
    pub requirements: Vec<Requirement>,
    pub project: Vec<Requirement>,
    pub terms: Vec<Term>,
}

impl Set {
    pub fn get(&self, id: &str) -> Option<&Requirement> {
        self.requirements
            .iter()
            .chain(self.project.iter())
            .find(|req| req.id == id)
    }

    /// R＋P 的总条数。
    fn len(&self) -> usize {
        self.requirements.len() + self.project.len()
    }

    /// 词形归一后的查表。
    pub fn term(&self, word: &str) -> Option<&Term> {
        let word = word.to_lowercase();
        self.terms
            .iter()
            .find(|term| term.variants.iter().any(|variant| *variant == word))
    }
}

fn cached() -> &'static Result<Set, String> {
    static SET: OnceLock<Result<Set, String>> = OnceLock::new();
    SET.get_or_init(|| {
        let terms = parse_vocabulary(VOCABULARY)?;
        let requirements = parse_requirements(REQUIREMENTS, Tier::Feature)?;
        let project = parse_requirements(PROJECT, Tier::Project)?;
        Ok(Set {
            requirements,
            project,
            terms,
        })
    })
}

/// 读入并解析内建的九列表与词汇表；任何一个字解析不出都是错误（fail-closed）。
pub fn load() -> Result<&'static Set, String> {
    match cached() {
        Ok(set) => Ok(set),
        Err(error) => Err(error.clone()),
    }
}

/// 按 `|` 切格，但 `\|` 是格内内容（词汇表用它在 markdown 表格里写管道符）。
fn cells_of(line: &str) -> Vec<String> {
    let mut cells = Vec::new();
    let mut cell = String::new();
    let mut escaped = false;
    for ch in line.trim().chars() {
        if escaped {
            if ch != '|' {
                cell.push('\\');
            }
            cell.push(ch);
            escaped = false;
        } else if ch == '\\' {
            escaped = true;
        } else if ch == '|' {
            cells.push(cell.trim().to_string());
            cell.clear();
        } else {
            cell.push(ch);
        }
    }
    if escaped {
        cell.push('\\');
    }
    cells.push(cell.trim().to_string());
    cells
}

fn parse_vocabulary(text: &str) -> Result<Vec<Term>, String> {
    let mut out = Vec::new();
    for (index, raw) in text.lines().enumerate() {
        let trimmed = raw.trim();
        if !trimmed.starts_with("| ") || trimmed.starts_with("| 词") {
            continue;
        }
        let cells = cells_of(trimmed);
        if cells.len() != 5 {
            return Err(format!(
                "vocabulary.md 第 {} 行有 {} 格（应为 3 列）：{trimmed}",
                index + 1,
                cells.len().saturating_sub(2)
            ));
        }
        let variants: Vec<String> = cells[1]
            .split('/')
            .map(|word| word.trim().to_lowercase())
            .filter(|word| !word.is_empty())
            .collect();
        if variants.is_empty() {
            return Err(format!("vocabulary.md 第 {} 行没有词", index + 1));
        }
        if cells[3].is_empty() {
            return Err(format!(
                "vocabulary.md 第 {} 行（{}）没有可观察落点",
                index + 1,
                cells[1]
            ));
        }
        out.push(Term {
            word: variants[0].clone(),
            kind: cells[2].clone(),
            observable: cells[3].clone(),
            variants,
        });
    }
    if out.is_empty() {
        return Err("vocabulary.md 里没有表".into());
    }
    Ok(out)
}

/// 解析一张九列表。两层的表格式相同，靠 `tier` 选行、报错时点出所在文件。
fn parse_requirements(text: &str, tier: Tier) -> Result<Vec<Requirement>, String> {
    let file = tier.file();
    let mut out = Vec::new();
    for (index, raw) in text.lines().enumerate() {
        let trimmed = raw.trim();
        if !trimmed.starts_with(tier.prefix()) {
            continue;
        }
        let cells = cells_of(trimmed);
        if cells.len() != 11 {
            return Err(format!(
                "{file} 第 {} 行有 {} 格（应为 9 列）：{trimmed}",
                index + 1,
                cells.len().saturating_sub(2)
            ));
        }
        let mut requirement = parse_sentence(&cells[2]).map_err(|error| {
            format!(
                "{file} 第 {} 行（{}）句式不对：{error}",
                index + 1,
                cells[1]
            )
        })?;
        requirement.id = cells[1].clone();
        requirement.line = index + 1;
        requirement.tier = tier;
        requirement.timing = Timing::parse(&cells[5]).ok_or_else(|| {
            format!(
                "{file} 第 {} 行（{}）时序列必须是 响应／不变式：{:?}",
                index + 1,
                cells[1],
                cells[5]
            )
        })?;
        requirement.method = Method::parse(&cells[6]).ok_or_else(|| {
            format!(
                "{file} 第 {} 行（{}）V&V 列必须是 监视／测试：{:?}",
                index + 1,
                cells[1],
                cells[6]
            )
        })?;
        requirement.feature = cells[7].clone();
        requirement.code = cells[8].clone();
        requirement.witness = cells[9].clone();
        if cells[3] != requirement.component.label() {
            return Err(format!(
                "{file} 第 {} 行（{}）组件列写的是 {:?}，句式里是 {:?}",
                index + 1,
                cells[1],
                cells[3],
                requirement.component.label()
            ));
        }
        if cells[4] != requirement.scope.label() {
            return Err(format!(
                "{file} 第 {} 行（{}）范围列写的是 {:?}，句式里是 {:?}",
                index + 1,
                cells[1],
                cells[4],
                requirement.scope.label()
            ));
        }
        out.push(requirement);
    }
    if out.is_empty() {
        return Err(format!("{file} 里没有需求行"));
    }
    Ok(out)
}

/// 一句 FRETish 拆成四段：`<范围> <条件>, the <组件> shall <行为>.`
///
/// 公开：项目自己的需求（`spec.rs`）走同一套文法，但不查仓库的词汇表——
/// 那些词属于项目，不属于本仓。
pub fn parse_sentence(text: &str) -> Result<Requirement, String> {
    let sentence = text.trim().to_string();
    if !sentence.ends_with('.') {
        return Err(format!("必须以句号结尾：{sentence}"));
    }
    let body = sentence.trim_end_matches('.').to_string();
    if body.matches(" shall ").count() != 1 {
        return Err(format!("必须且只能有一个 shall：{sentence}"));
    }
    let (scope_word, rest) = body
        .split_once(' ')
        .ok_or_else(|| format!("没有范围词：{sentence}"))?;
    let scope = Scope::parse(scope_word)
        .ok_or_else(|| format!("范围词只能是 When／While／Where／If，实际是 {scope_word:?}"))?;
    let (condition, tail) = rest
        .split_once(", the ")
        .ok_or_else(|| format!("缺少 \", the <组件>\"：{sentence}"))?;
    if condition.trim().is_empty() {
        return Err(format!("条件是空的：{sentence}"));
    }
    let (component_word, after) = tail
        .split_once(" shall ")
        .ok_or_else(|| format!("缺少 \"shall\"：{sentence}"))?;
    let component = Component::parse(component_word.trim()).ok_or_else(|| {
        format!("组件只能是 kernel／interface／project，实际是 {component_word:?}")
    })?;
    let behavior = after.trim().to_string();
    if behavior.is_empty() {
        return Err(format!("行为是空的：{sentence}"));
    }
    let (negated, behavior) = match behavior.strip_prefix("not ") {
        Some(rest) => (true, rest.to_string()),
        None => (false, behavior),
    };
    if behavior.is_empty() {
        return Err(format!("否定后面没有行为：{sentence}"));
    }
    Ok(Requirement {
        id: String::new(),
        line: 0,
        tier: Tier::Feature,
        sentence,
        scope,
        condition: condition.trim().to_string(),
        component,
        behavior,
        negated,
        timing: Timing::Invariant,
        method: Method::Test,
        feature: String::new(),
        code: String::new(),
        witness: String::new(),
    })
}

fn words_of(text: &str) -> Vec<String> {
    text.split(|c: char| !(c.is_alphanumeric() || c == '-' || c == '_'))
        .filter(|word| !word.is_empty())
        .map(|word| word.to_lowercase())
        .collect()
}

fn content_words(text: &str) -> Vec<String> {
    let mut out: Vec<String> = Vec::new();
    for word in words_of(text) {
        if STRUCTURAL.contains(&word.as_str()) {
            continue;
        }
        if !out.contains(&word) {
            out.push(word);
        }
    }
    out
}

/// 一个需求用到的词，按出现顺序、去重；未声明的词保持原样（供诊断）。
pub fn terms_used(set: &Set, requirement: &Requirement) -> Vec<String> {
    let mut out = Vec::new();
    for word in content_words(&requirement.condition)
        .into_iter()
        .chain(content_words(&requirement.behavior))
    {
        let canonical = match set.term(&word) {
            Some(term) => term.word.clone(),
            None => word,
        };
        if !out.contains(&canonical) {
            out.push(canonical);
        }
    }
    out
}

/// 歧义分析与句式与列的一致性检查。
pub fn lint(set: &Set) -> Vec<Diagnostic> {
    let mut out = Vec::new();
    let mut declare = |code: &'static str, id: &str, message: String| {
        out.push(Diagnostic {
            code,
            id: id.to_string(),
            message,
        })
    };

    for requirement in set.requirements.iter().chain(set.project.iter()) {
        let lowered = requirement.sentence.to_lowercase();
        for vague in VAGUE {
            if lowered.contains(vague) {
                declare(
                    "FRET-002",
                    &requirement.id,
                    format!("含糊情态 {vague:?}：{lowered}"),
                );
            }
        }

        for word in content_words(&requirement.condition)
            .into_iter()
            .chain(content_words(&requirement.behavior))
        {
            if set.term(&word).is_none() {
                declare(
                    "FRET-003",
                    &requirement.id,
                    format!("未声明词 {word:?}：先在 vocabulary.md 里给它一个可观察落点"),
                );
            }
        }

        if requirement.timing == Timing::Response {
            let head = content_words(&requirement.behavior)
                .into_iter()
                .next()
                .unwrap_or_default();
            match set.term(&head) {
                Some(term) if term.kind == "动作" => {}
                Some(term) => declare(
                    "FRET-007",
                    &requirement.id,
                    format!(
                        "响应式的行为头词 {head:?} 是{}，不是动作：响应必须是一个会发生的事",
                        term.kind
                    ),
                ),
                None => {}
            }
        }
    }

    let mut monitored = 0usize;
    for requirement in set.requirements.iter().chain(set.project.iter()) {
        match requirement.method {
            Method::Monitor => {
                monitored += 1;
                if monitors()
                    .iter()
                    .all(|monitor| monitor.id != requirement.id)
                {
                    declare(
                        "FRET-008",
                        &requirement.id,
                        "V&V 写了监视，但没有监视器".into(),
                    );
                }
            }
            Method::Test => {
                if monitors()
                    .iter()
                    .any(|monitor| monitor.id == requirement.id)
                {
                    declare(
                        "FRET-008",
                        &requirement.id,
                        "V&V 写了测试，却有监视器（两处执行体）".into(),
                    );
                }
            }
        }
    }
    if monitored == 0 {
        declare(
            "FRET-008",
            "全部",
            "没有任何监视需求：V&V 退化成只有测试".into(),
        );
    }

    // 矛盾/重复按层判：R 与 P 可以谈同一个东西而不算互相矛盾。
    out.extend(contradictions(&set.requirements));
    out.extend(contradictions(&set.project));
    out
}

fn polarity(requirement: &Requirement) -> String {
    format!(
        "{}|{}",
        content_words(&requirement.condition).join(","),
        content_words(&requirement.behavior).join(",")
    )
}

/// 一致性：同条件同行为但极性相反＝矛盾；同条件同行为同极性＝重复。
pub fn contradictions(requirements: &[Requirement]) -> Vec<Diagnostic> {
    let mut out = Vec::new();
    for (index, left) in requirements.iter().enumerate() {
        for right in requirements.iter().skip(index + 1) {
            if polarity(left) != polarity(right) {
                continue;
            }
            let code = if left.negated == right.negated {
                "FRET-011"
            } else {
                "FRET-010"
            };
            let message = if code == "FRET-010" {
                format!("与 {} 矛盾：同条件同行为，一个否定一个肯定", right.id)
            } else {
                format!("与 {} 重复：同条件同行为同极性", right.id)
            };
            out.push(Diagnostic {
                code,
                id: left.id.clone(),
                message,
            });
        }
    }
    out
}

/// 语义导出：`semantics.md` 的内容由这里生成，测试逐字节比对。
pub fn render_semantics(set: &Set) -> String {
    let mut out = String::new();
    out.push_str("# 语义（导出物）\n\n");
    out.push_str("**不要手改。** 这份文件由 `src/requirement.rs::render_semantics` 生成：\n\n");
    out.push_str(
        "```text\ncargo run --quiet -- req semantics > docs/requirements/semantics.md\n```\n\n",
    );
    out.push_str("`tests/requirements_fret.rs` 逐字节比对——改了句式不重新导出，门就是红的。\n\n");
    out.push_str("记号：`G` 全时（always）、`F` 将来某时（eventually）、`H` 过去全时（always in the past）、\n");
    out.push_str("`→` 蕴含。尖括号里是需求原句的短语，不是原子命题：每个词的可观察落点见\n");
    out.push_str(
        "[`vocabulary.md`](vocabulary.md)，`监视` 的执行体是 `src/requirement.rs` 里的同名函数。\n",
    );
    for requirement in &set.requirements {
        render_block(&mut out, set, requirement);
    }
    out.push_str("\n## 项目层（P 表）\n");
    for requirement in &set.project {
        render_block(&mut out, set, requirement);
    }
    out
}

/// 单条需求的语义块；R 表与 P 表用同一种排版。
fn render_block(out: &mut String, set: &Set, requirement: &Requirement) {
    out.push_str(&format!(
        "\n## {} · {} · {}\n\n",
        requirement.id,
        requirement.timing.label(),
        requirement.method.label()
    ));
    out.push_str(&format!("- 句式：{}\n", requirement.sentence));
    out.push_str(&format!(
        "- 组件：{} · 范围：{}\n",
        requirement.component.label(),
        requirement.scope.label()
    ));
    let terms: Vec<String> = terms_used(set, requirement)
        .into_iter()
        .map(|word| match set.term(&word) {
            Some(term) => format!("{}（{}：{}）", term.word, term.kind, term.observable),
            None => format!("{word}（未声明）"),
        })
        .collect();
    out.push_str(&format!("- 谓词：{}\n", terms.join("；")));
    out.push_str(&format!("- 未来时：`{}`\n", semantics(requirement).0));
    match semantics(requirement).1 {
        Some(past) => out.push_str(&format!("- 过去时：`{past}`\n")),
        None => out.push_str("- 过去时：—（响应式没有纯过去时等价式）\n"),
    }
    let executor = match requirement.method {
        Method::Monitor => format!("src/requirement.rs::{}", requirement.id.to_lowercase()),
        Method::Test => requirement.witness.clone(),
    };
    out.push_str(&format!("- 执行：{executor}\n"));
}

/// 时序形状：返回（未来时、过去时）。过去时对响应式为 `None`——不编一个等价式。
pub fn semantics(requirement: &Requirement) -> (String, Option<String>) {
    let condition = &requirement.condition;
    let behavior = if requirement.negated {
        format!("¬「{}」", requirement.behavior)
    } else {
        format!("「{}」", requirement.behavior)
    };
    match requirement.timing {
        Timing::Invariant => (
            format!("G (「{condition}」→ {behavior})"),
            Some(format!("H (「{condition}」→ {behavior})")),
        ),
        Timing::Response => (format!("G (「{condition}」→ F {behavior})"), None),
    }
}

/// 单句形式化：FRET 的 `formalize` 对应物。给 agent 在**写进表之前**先问一句的机会。
///
/// 时序（响应／不变式）不写在句子里，所以两种形状都给出来——这正是 FRET 同时导出
/// `ft-inf`／`ft-fin`／`pt` 的原因：让读者自己确认哪一种才是他要的。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Formalization {
    pub scope: String,
    pub condition: String,
    pub component: String,
    pub behavior: String,
    pub negated: bool,
    pub terms: Vec<String>,
    pub undeclared: Vec<String>,
    pub invariant: String,
    pub response: String,
    pub past: String,
}

pub fn formalize(set: &Set, sentence: &str) -> Result<Formalization, String> {
    let requirement = parse_sentence(sentence)?;
    let terms = terms_used(set, &requirement);
    let undeclared: Vec<String> = terms
        .iter()
        .filter(|word| set.term(word).is_none())
        .cloned()
        .collect();
    let behavior = if requirement.negated {
        format!("¬「{}」", requirement.behavior)
    } else {
        format!("「{}」", requirement.behavior)
    };
    let condition = &requirement.condition;
    Ok(Formalization {
        scope: requirement.scope.label().to_string(),
        condition: condition.clone(),
        component: requirement.component.label().to_string(),
        behavior: requirement.behavior.clone(),
        negated: requirement.negated,
        terms,
        undeclared,
        invariant: format!("G (「{condition}」→ {behavior})"),
        response: format!("G (「{condition}」→ F {behavior})"),
        past: format!("H (「{condition}」→ {behavior})"),
    })
}

// ------------------------------------------------------------------ 需求台账
//
// FRET 的产物是「需求 + 形式化 + 判定」。前两者在文档里，判定只能来自**跑一次**。
// 台账把三者钉在链上：`requirement/1` 记集合与 digest，`requirement-check/1` 记一次
// 判定的逐条结果。两者都是 `decision` 事件——不碰世界，只是关于世界的决定。

pub const REQUIREMENT_CONTRACT: &str = "requirement/1";
pub const CHECK_CONTRACT: &str = "requirement-check/1";

/// 台账自检的 ID：它判台账本身，所以不进台账里记的那份判定。
pub const META_MONITOR: &str = "R20";

/// 需求集合的指纹：任一行任一列变了，digest 就变。
pub fn set_digest(set: &Set) -> String {
    let mut canonical = String::new();
    for requirement in set.requirements.iter().chain(set.project.iter()) {
        canonical.push_str(&format!(
            "{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\n",
            requirement.tier.label(),
            requirement.id,
            requirement.sentence,
            requirement.component.label(),
            requirement.scope.label(),
            requirement.timing.label(),
            requirement.method.label(),
            requirement.feature,
            requirement.code,
            requirement.witness
        ));
    }
    crate::sha256::hex(canonical.as_bytes())
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RecordedRequirements {
    pub seq: u64,
    pub digest: String,
    pub count: usize,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RecordedCheck {
    pub seq: u64,
    pub digest: String,
    pub pass: usize,
    pub fail: usize,
    pub skip: usize,
    pub failed: Vec<String>,
    pub skipped: Vec<String>,
}

/// 把当前需求集合记进链：`requirement/1` = `digest \t count \t ids`。
pub fn record_requirements(engine: &mut Engine, set: &Set) -> io::Result<u64> {
    let ids: Vec<&str> = set
        .requirements
        .iter()
        .chain(set.project.iter())
        .map(|requirement| requirement.id.as_str())
        .collect();
    let payload = format!("{}\t{}\t{}", set_digest(set), set.len(), ids.join(","));
    engine.event(EventKind::Decision, REQUIREMENT_CONTRACT, &payload)
}

/// 记一次检查：`digest \t pass \t fail \t skip \t pass_ids \t fail_ids \t skip_ids`。
///
/// `skip` 单独列出来，而不是并进 pass：没触发过的需求不算验证过。
pub fn record_check(engine: &mut Engine, set: &Set, readings: &[Reading]) -> io::Result<u64> {
    let (mut pass, mut fail, mut skip) = (Vec::new(), Vec::new(), Vec::new());
    for reading in readings {
        if reading.id == META_MONITOR {
            continue;
        }
        match reading.verdict {
            Verdict::Pass(_) => pass.push(reading.id),
            Verdict::Fail(_) => fail.push(reading.id),
            Verdict::Skip(_) => skip.push(reading.id),
        }
    }
    let payload = format!(
        "{}\t{}\t{}\t{}\t{}\t{}\t{}",
        set_digest(set),
        pass.len(),
        fail.len(),
        skip.len(),
        pass.join(","),
        fail.join(","),
        skip.join(",")
    );
    engine.event(EventKind::Decision, CHECK_CONTRACT, &payload)
}

fn ledger(engine: &Engine) -> io::Result<(Vec<RecordedRequirements>, Vec<RecordedCheck>)> {
    Ok(ledger_of(&engine.records()?))
}

fn ledger_of(records: &[Record]) -> (Vec<RecordedRequirements>, Vec<RecordedCheck>) {
    let mut requirements = Vec::new();
    let mut checks = Vec::new();
    for record in records {
        if record.kind != EVENT {
            continue;
        }
        let Ok((kind, contract, payload)) = parse_event(&record.payload) else {
            continue;
        };
        if kind != EventKind::Decision {
            continue;
        }
        let fields: Vec<&str> = payload.split('\t').collect();
        match contract.as_str() {
            REQUIREMENT_CONTRACT if fields.len() == 3 => {
                if let Ok(count) = fields[1].parse::<usize>() {
                    requirements.push(RecordedRequirements {
                        seq: record.seq,
                        digest: fields[0].to_string(),
                        count,
                    });
                }
            }
            CHECK_CONTRACT if fields.len() == 7 => {
                let numbers: Option<Vec<usize>> = fields[1..4]
                    .iter()
                    .map(|field| field.parse::<usize>().ok())
                    .collect();
                if let Some(numbers) = numbers {
                    checks.push(RecordedCheck {
                        seq: record.seq,
                        digest: fields[0].to_string(),
                        pass: numbers[0],
                        fail: numbers[1],
                        skip: numbers[2],
                        failed: split_ids(fields[5]),
                        skipped: split_ids(fields[6]),
                    });
                }
            }
            _ => {}
        }
    }
    (requirements, checks)
}

/// 台账现状：记的是哪一版、检没检、过没过。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Status {
    pub digest: String,
    pub count: usize,
    pub recorded_at: Option<u64>,
    pub checked_at: Option<u64>,
    pub stale: bool,
    pub passing: bool,
    pub passed: usize,
    pub failed: Vec<String>,
    pub skipped: Vec<String>,
}

pub fn status(engine: &Engine, set: &Set) -> io::Result<Status> {
    let (requirements, checks) = ledger(engine)?;
    let digest = set_digest(set);
    let recorded = requirements.iter().max_by_key(|entry| entry.seq);
    let floor = recorded.map(|entry| entry.seq).unwrap_or(0);
    let latest = checks
        .iter()
        .filter(|check| check.seq > floor && check.digest == digest)
        .max_by_key(|check| check.seq);
    let stale = recorded.is_none_or(|entry| entry.digest != digest);
    Ok(Status {
        digest,
        count: set.len(),
        recorded_at: recorded.map(|entry| entry.seq),
        checked_at: latest.map(|check| check.seq),
        stale,
        passing: latest.is_some_and(|check| check.fail == 0 && check.skip == 0),
        passed: latest.map(|check| check.pass).unwrap_or(0),
        failed: latest.map(|check| check.failed.clone()).unwrap_or_default(),
        skipped: latest
            .map(|check| check.skipped.clone())
            .unwrap_or_default(),
    })
}

fn split_ids(field: &str) -> Vec<String> {
    field
        .split(',')
        .map(str::trim)
        .filter(|id| !id.is_empty())
        .map(str::to_string)
        .collect()
}

/// 一次真实会话里观察到的全部东西。监视器只看这里，不再自己读盘。
#[derive(Debug, Clone)]
pub struct Evidence {
    pub records: Vec<Record>,
    pub verified: bool,
    pub projection_folds: bool,
    pub projection_writes: usize,
    pub read_events: usize,
    pub read_appends: usize,
    pub requirement_events: Vec<RecordedRequirements>,
    pub check_events: Vec<RecordedCheck>,
}

/// 采证：读链、重放、折叠投影（只读），并确认这些读没有往链上追加。
pub fn collect(engine: &Engine) -> io::Result<Evidence> {
    let records = engine.records()?;
    let verified = engine.verify()?.matched;

    let projection = Projection::fold(engine);
    let projection_folds = projection.is_ok();
    let after_fold = engine.records()?.len();
    let projection_writes = after_fold.saturating_sub(records.len());

    let read_events = records
        .iter()
        .filter(|record| record.kind == EVENT)
        .filter_map(|record| parse_event(&record.payload).ok())
        .filter(|(kind, contract, _)| *kind == EventKind::Read && contract == "read/1")
        .count();

    let before_reads = engine.records()?.len();
    let _ = engine.monitor().records()?;
    if let Some(last) = engine.records()?.last() {
        let _ = engine.monitor().record(last.seq)?;
    }
    let read_appends = engine.records()?.len().saturating_sub(before_reads);
    let (requirement_events, check_events) = ledger_of(&records);

    Ok(Evidence {
        records,
        verified,
        projection_folds,
        projection_writes,
        read_events,
        read_appends,
        requirement_events,
        check_events,
    })
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Verdict {
    Pass(String),
    Fail(String),
    Skip(String),
}

impl Verdict {
    fn pass(text: impl Into<String>) -> Self {
        Self::Pass(text.into())
    }

    fn fail(text: impl Into<String>) -> Self {
        Self::Fail(text.into())
    }

    fn skip(text: impl Into<String>) -> Self {
        Self::Skip(text.into())
    }

    pub fn label(&self) -> &'static str {
        match self {
            Self::Pass(_) => "pass",
            Self::Fail(_) => "fail",
            Self::Skip(_) => "skip",
        }
    }

    pub fn text(&self) -> &str {
        match self {
            Self::Pass(text) | Self::Fail(text) | Self::Skip(text) => text,
        }
    }
}

pub struct Monitor {
    pub id: &'static str,
    /// 这个监视器读的词汇表词条；测试要求它们真的出现在需求句子里。
    pub observes: &'static [&'static str],
    pub check: fn(&Evidence) -> Verdict,
}

pub struct Reading {
    pub id: &'static str,
    pub verdict: Verdict,
}

struct Step {
    seq: u64,
    payload: String,
    forward: StoredEvent,
    inverse: StoredEvent,
}

fn steps(records: &[Record]) -> Vec<Step> {
    records
        .iter()
        .filter(|record| record.kind == INSTRUCTION)
        .filter_map(|record| {
            decode_pair(&record.payload)
                .ok()
                .map(|(forward, inverse)| Step {
                    seq: record.seq,
                    payload: record.payload.clone(),
                    forward,
                    inverse,
                })
        })
        .collect()
}

fn read_payloads(records: &[Record]) -> Vec<String> {
    records
        .iter()
        .filter(|record| record.kind == EVENT)
        .filter_map(|record| parse_event(&record.payload).ok())
        .filter(|(kind, contract, _)| *kind == EventKind::Read && contract == "read/1")
        .map(|(_, _, payload)| payload)
        .collect()
}

fn r01(evidence: &Evidence) -> Verdict {
    if evidence.records.is_empty() {
        return Verdict::skip("链是空的：没有 append 过记录");
    }
    let report = verify_chain(&evidence.records);
    if report.ok {
        Verdict::pass(format!(
            "{} 条记录：seq 连续、prev_hash 链接、内容重哈希全对",
            report.length
        ))
    } else {
        Verdict::fail(format!(
            "seq {:?} 断裂：{}",
            report.broken_at_seq,
            report.reason.unwrap_or_default()
        ))
    }
}

fn r02(evidence: &Evidence) -> Verdict {
    let steps = steps(&evidence.records);
    let mut pairs = 0usize;
    for (index, earlier) in steps.iter().enumerate() {
        for later in steps.iter().skip(index + 1) {
            if later.forward != earlier.inverse {
                continue;
            }
            pairs += 1;
            if later.seq <= earlier.seq {
                return Verdict::fail(format!(
                    "seq {} 想用改写而不是追加来撤销 seq {}",
                    later.seq, earlier.seq
                ));
            }
        }
    }
    if pairs == 0 {
        return Verdict::skip("这次没有 revert：链上没有「后一条是前一条的逆元」");
    }
    Verdict::pass(format!("{pairs} 对正逆记录，全部落在链尾（追加而非改写）"))
}

fn r03(evidence: &Evidence) -> Verdict {
    let denials: Vec<&Record> = evidence
        .records
        .iter()
        .filter(|record| record.kind == DENIAL)
        .collect();
    if denials.is_empty() {
        return Verdict::skip("这次没有被拒的请求：没有 denial 记录");
    }
    for denial in &denials {
        let fields: Vec<&str> = denial.payload.split('\t').collect();
        if fields.len() != 3 {
            return Verdict::fail(format!(
                "seq {} 的 denial 有 {} 段（应为 戳/attempt/reason）",
                denial.seq,
                fields.len()
            ));
        }
        if !fields[0].starts_with("hlc=") {
            return Verdict::fail(format!("seq {} 的 denial 没有 HLC 戳", denial.seq));
        }
        if fields[1].trim().is_empty() {
            return Verdict::fail(format!("seq {} 的 denial 没有 attempt", denial.seq));
        }
        if fields[2].trim().is_empty() {
            return Verdict::fail(format!("seq {} 的 denial 没有 reason", denial.seq));
        }
    }
    Verdict::pass(format!(
        "{} 条 denial 都带 attempt 与 reason",
        denials.len()
    ))
}

fn r04(evidence: &Evidence) -> Verdict {
    let reads = read_payloads(&evidence.records);
    if reads.is_empty() {
        return Verdict::skip("这次没有 observe：没有 read/1 记录");
    }
    for payload in &reads {
        let fields: Vec<&str> = payload.split('\t').collect();
        if fields.len() != 3 {
            return Verdict::fail(format!(
                "read payload 有 {} 段（应为 读了什么/摘要/长度）：{payload:?}",
                fields.len()
            ));
        }
        if fields[0].trim().is_empty() {
            return Verdict::fail(format!("read payload 没写读了什么：{payload:?}"));
        }
        if fields[1].len() != 16 || !fields[1].chars().all(|c| c.is_ascii_hexdigit()) {
            return Verdict::fail(format!(
                "read payload 的摘要不是 16 位 hex：{:?}",
                fields[1]
            ));
        }
        if fields[2].parse::<u64>().is_err() {
            return Verdict::fail(format!("read payload 的长度不是数：{:?}", fields[2]));
        }
    }
    Verdict::pass(format!(
        "{} 条 read 都只有摘要与长度，没有字节",
        reads.len()
    ))
}

fn r05(evidence: &Evidence) -> Verdict {
    if evidence.records.is_empty() {
        return Verdict::skip("链是空的：还没有可推导的视图");
    }
    for record in &evidence.records {
        if ![INSTRUCTION, EVENT, DENIAL].contains(&record.kind.as_str()) {
            return Verdict::fail(format!(
                "seq {} 的 kind 是 {:?}：视图进了链",
                record.seq, record.kind
            ));
        }
    }
    Verdict::pass(format!(
        "{} 条记录的 kind 只有 instruction／event／denial",
        evidence.records.len()
    ))
}

fn r06(evidence: &Evidence) -> Verdict {
    if !evidence.projection_folds {
        return Verdict::fail("投影折叠失败：视图没能从链上推出来");
    }
    if evidence.projection_writes > 0 {
        return Verdict::fail(format!(
            "折叠投影往链上写了 {} 条：只读打开却有副作用",
            evidence.projection_writes
        ));
    }
    Verdict::pass("投影折叠成功，链长未变")
}

fn r09(evidence: &Evidence) -> Verdict {
    let steps = steps(&evidence.records);
    if steps.is_empty() {
        return Verdict::skip("这次没有路径操作：没有 instruction 记录");
    }
    for step in &steps {
        if decode_user(&step.payload).is_none() {
            return Verdict::fail(format!("seq {} 没有执行者 u<id>", step.seq));
        }
        if step.forward.path().trim().is_empty() {
            return Verdict::fail(format!("seq {} 没有路径", step.seq));
        }
    }
    Verdict::pass(format!("{} 条指令都带执行者与路径", steps.len()))
}

fn r16(evidence: &Evidence) -> Verdict {
    let steps = steps(&evidence.records);
    let mut touched = 0usize;
    for step in &steps {
        if !is_reserved(step.forward.path()) {
            continue;
        }
        touched += 1;
        if !step.payload.contains("t0=") {
            return Verdict::fail(format!(
                "seq {} 改了 protected content 却没有 t0= 授权窗口",
                step.seq
            ));
        }
    }
    if touched == 0 {
        return Verdict::skip("这次没有改 acl/：没有 protected content 的写");
    }
    Verdict::pass(format!("{touched} 次 acl/ 写都带 t0= 授权窗口"))
}

fn r17(evidence: &Evidence) -> Verdict {
    if evidence.read_events == 0 {
        return Verdict::skip("这次没有读证据");
    }
    if !evidence.verified {
        return Verdict::fail("重放与世界对不上：证据链已被改写");
    }
    if evidence.read_appends > 0 {
        return Verdict::fail(format!(
            "读证据往链上追加了 {} 条：只读却写了",
            evidence.read_appends
        ));
    }
    Verdict::pass(format!("{} 次读都没往链上追加", evidence.read_events))
}

/// 台账自检：需求入链之后，必须有一条对**同一 digest**、无 fail、无 skip 的检查记录。
///
/// 这是把「验证过」从一句话变成链上事实的那一刀：没有它，「我验过了」无法被检查，
/// 也不能被撤销、被 diff、被重放。
fn r20(evidence: &Evidence) -> Verdict {
    let Some(recorded) = evidence
        .requirement_events
        .iter()
        .max_by_key(|entry| entry.seq)
    else {
        return Verdict::skip("这次没有把需求入链：没有 requirement/1 记录");
    };
    let check = evidence
        .check_events
        .iter()
        .filter(|check| check.seq > recorded.seq && check.digest == recorded.digest)
        .max_by_key(|check| check.seq);
    let Some(check) = check else {
        return Verdict::fail(format!(
            "seq {} 记了 {} 条需求（digest {}），之后没有对同一 digest 的检查",
            recorded.seq,
            recorded.count,
            &recorded.digest[..12.min(recorded.digest.len())]
        ));
    };
    if check.fail > 0 {
        return Verdict::fail(format!(
            "seq {} 的检查有 {} 条 fail：{}",
            check.seq,
            check.fail,
            check.failed.join(",")
        ));
    }
    // `skip` 不算违规（没触发 ≠ 违反），但它也不算通过——覆盖率由 `status` 报。
    Verdict::pass(format!(
        "seq {} 记需求、seq {} 记检查：{} 条过、{} 条未触发",
        recorded.seq, check.seq, check.pass, check.skip
    ))
}

pub fn monitors() -> &'static [Monitor] {
    const MONITORS: &[Monitor] = &[
        Monitor {
            id: "R01",
            observes: &["record", "chain"],
            check: r01,
        },
        Monitor {
            id: "R02",
            observes: &["change", "instruction"],
            check: r02,
        },
        Monitor {
            id: "R03",
            observes: &["denial", "attempt", "reason"],
            check: r03,
        },
        Monitor {
            id: "R04",
            observes: &["read", "digest", "length"],
            check: r04,
        },
        Monitor {
            id: "R05",
            observes: &["view", "chain"],
            check: r05,
        },
        Monitor {
            id: "R06",
            observes: &["projection", "world"],
            check: r06,
        },
        Monitor {
            id: "R09",
            observes: &["path", "operation", "user"],
            check: r09,
        },
        Monitor {
            id: "R16",
            observes: &["protected", "edit"],
            check: r16,
        },
        Monitor {
            id: "R17",
            observes: &["evidence", "chain"],
            check: r17,
        },
        Monitor {
            id: META_MONITOR,
            observes: &["requirement", "check", "digest"],
            check: r20,
        },
    ];
    MONITORS
}

/// 对一份证据跑全部监视器。
pub fn check(evidence: &Evidence) -> Vec<Reading> {
    monitors()
        .iter()
        .map(|monitor| Reading {
            id: monitor.id,
            verdict: (monitor.check)(evidence),
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_sentence_splits_into_fret_fields() {
        let requirement = parse_sentence(
            "When a record is appended, the kernel shall keep the chain append-only and recomputable.",
        )
        .unwrap();
        assert_eq!(requirement.scope, Scope::When);
        assert_eq!(requirement.component, Component::Kernel);
        assert_eq!(requirement.condition, "a record is appended");
        assert_eq!(
            requirement.behavior,
            "keep the chain append-only and recomputable"
        );
        assert!(!requirement.negated);

        let negated =
            parse_sentence("While evidence is served, the kernel shall not append to the chain.")
                .unwrap();
        assert_eq!(negated.scope, Scope::While);
        assert!(negated.negated);
        assert_eq!(negated.behavior, "append to the chain");
    }

    #[test]
    fn red_second_shall_or_missing_period_is_refused() {
        let two = "When a record is appended, the kernel shall keep the chain and shall log it.";
        assert!(parse_sentence(two)
            .unwrap_err()
            .contains("只能有一个 shall"));
        let no_period = "When a record is appended, the kernel shall keep the chain";
        assert!(parse_sentence(no_period).unwrap_err().contains("句号"));
        let bad_component = "When a record is appended, the server shall keep the chain.";
        assert!(parse_sentence(bad_component)
            .unwrap_err()
            .contains("kernel／interface"));
        let bad_scope = "Whenever a record is appended, the kernel shall keep the chain.";
        assert!(parse_sentence(bad_scope).unwrap_err().contains("范围词"));
    }

    /// 表里没有的词就是歧义：先给它一个可观察落点，再写需求。
    #[test]
    fn red_undeclared_word_is_an_ambiguity() {
        let set = test_set(vec![sample(
            "R01",
            "When a frobnicator is appended, the kernel shall keep it.",
        )]);
        let problems = lint(&set);
        assert!(
            problems.iter().any(
                |problem| problem.code == "FRET-003" && problem.message.contains("frobnicator")
            ),
            "{problems:?}"
        );
    }

    /// 含糊情态有两道关：替掉 `shall` 的，解析期就拒；`shall` 还在但句子混进含糊词的，歧义分析拒。
    #[test]
    fn red_vague_modal_is_refused() {
        assert!(
            parse_sentence("When a record is appended, the kernel should keep the chain.").is_err()
        );
        let set = test_set(vec![sample(
            "R01",
            "When a record is appended, the kernel shall keep the chain and should log it.",
        )]);
        assert!(lint(&set).iter().any(|problem| problem.code == "FRET-002"));
    }

    #[test]
    fn red_contradiction_and_duplicate_are_found() {
        let mut left = sample(
            "R01",
            "When a request is refused, the kernel shall log a denial.",
        );
        let mut right = sample(
            "R02",
            "When a request is refused, the kernel shall not log a denial.",
        );
        left.negated = false;
        right.negated = true;
        let found = contradictions(&[left.clone(), right]);
        assert!(
            found.iter().any(|problem| problem.code == "FRET-010"),
            "{found:?}"
        );

        let copy = sample(
            "R02",
            "When a request is refused, the kernel shall log a denial.",
        );
        let found = contradictions(&[left, copy]);
        assert!(
            found.iter().any(|problem| problem.code == "FRET-011"),
            "{found:?}"
        );
    }

    #[test]
    fn green_shipped_set_parses_and_renders_one_block_per_requirement() {
        let set = load().expect("shipped requirements parse");
        assert!(set.requirements.len() >= 19, "{}", set.requirements.len());
        let rendered = render_semantics(set);
        for requirement in &set.requirements {
            assert!(
                rendered.contains(&format!("## {} · ", requirement.id)),
                "{} 没有语义块",
                requirement.id
            );
        }
        assert_eq!(set.requirements[0].id, "R01");
    }

    fn sample(id: &str, sentence: &str) -> Requirement {
        let mut requirement = parse_sentence(sentence).unwrap();
        requirement.id = id.into();
        requirement
    }

    fn test_set(requirements: Vec<Requirement>) -> Set {
        Set {
            requirements,
            project: Vec::new(),
            terms: parse_vocabulary(VOCABULARY).unwrap(),
        }
    }
}
