use crate::pricing::{
    estimate_tokens, catalog, Endpoint, ModelRate, Region, SourceKind,
};
use reassay::context::{ContextStrategy, DialogueChoice, OrderKind};
use reassay::message::Block;
use std::collections::BTreeMap;
use std::time::{Duration, Instant};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MatchRequest {
    pub input_tokens: u32,
    pub expected_output_tokens: u32,
    pub budget_micro_usd: u64,
    pub endpoint: Option<Endpoint>,
    pub source: Option<SourceKind>,
    pub region: Option<Region>,
}

#[derive(Debug, Clone, PartialEq)]
pub struct ModelMatch {
    pub rate: ModelRate,
    pub cost_micro_usd: u64,
}

pub fn match_model(req: &MatchRequest) -> Option<ModelMatch> {
    let need = req
        .input_tokens
        .saturating_add(req.expected_output_tokens);
    catalog()
        .into_iter()
        .filter(|rate| req.endpoint.map_or(true, |e| e == rate.endpoint))
        .filter(|rate| req.source.map_or(true, |s| s == rate.source()))
        .filter(|rate| match req.region {
            None | Some(Region::Global) => true,
            Some(region) => rate.region() == region || rate.region() == Region::Global,
        })
        .filter(|rate| rate.context_tokens >= need)
        .map(|rate| {
            let cost_micro_usd = rate
                .estimate_round_micro_usd(req.input_tokens, req.expected_output_tokens);
            ModelMatch {
                rate,
                cost_micro_usd,
            }
        })
        .filter(|m| m.cost_micro_usd <= req.budget_micro_usd)
        .min_by_key(|m| m.cost_micro_usd)
}

/// Model server 收到的 context：本质 enum（顺序有关 / 无关）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ModelContext {
    Sequential(Vec<Block>),
    Bundle(BTreeMap<String, Block>),
}

impl ModelContext {
    pub fn from_strategy(strategy: &ContextStrategy) -> Self {
        match strategy {
            ContextStrategy::Sequential(files) => {
                Self::Sequential(files.iter().map(|f| f.to_block()).collect())
            }
            ContextStrategy::Bundle(parts) => Self::Bundle(
                parts
                    .iter()
                    .map(|(k, f)| (k.clone(), f.to_block()))
                    .collect(),
            ),
        }
    }

    pub fn order(&self) -> OrderKind {
        match self {
            Self::Sequential(_) => OrderKind::Fixed,
            Self::Bundle(_) => OrderKind::Free,
        }
    }

    /// 送给提供商 API 的有序列表（Bundle 按 key 字典序）。
    pub fn blocks_for_api(&self) -> Vec<Block> {
        match self {
            Self::Sequential(blocks) => blocks.clone(),
            Self::Bundle(parts) => parts.values().cloned().collect(),
        }
    }
}

/// 粗糙命中估计：Hit＝冻结前缀走 cache；Miss＝全价。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PrefixGuess {
    Hit,
    Miss,
}

/// DSH session-prefix：仅**前导 System** 视为字节稳定、可 cache 的冻结前缀；
/// 一旦遇到非 System（对话波动区）即截断。Bundle/无 System → 0。
pub fn frozen_prefix_tokens(blocks: &[Block]) -> u32 {
    let mut tokens = 0u32;
    for block in blocks {
        if block.role != reassay::message::Role::System {
            break;
        }
        let role_overhead = block.role.as_str().len() + 1;
        tokens = tokens.saturating_add(estimate_tokens(
            block.body.len().saturating_add(role_overhead),
        ));
    }
    tokens
}

/// 一个可比价的对话候选（含 fresh）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionBid {
    pub id: String,
    pub is_fresh: bool,
    pub blocks: Vec<Block>,
    /// 已可确定按 cached input 计费的前缀 token。
    pub prefix_hit_tokens: u32,
    /// 新开对话仍要付的基线 token（如默认 system），按 input 全价；续 session 通常为 0。
    pub baseline_tokens: u32,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SessionPick {
    pub choice: DialogueChoice,
    pub session_id: String,
    pub input_tokens: u32,
    pub cost_micro_usd: u64,
    /// budget − cost；越高越好。
    pub score: u64,
    pub prefix: PrefixGuess,
    pub kept: Vec<Block>,
}

/// 默认可评分时限（进程内粗糙扫；超时保留已评最高分）。
pub const DEFAULT_SCORE_LIMIT: Duration = Duration::from_millis(50);

/// 有效 input 价：cached×hit + input×(total−hit)。无 2×fresh 规则。
pub fn effective_input_cost(
    rate: &ModelRate,
    total_tokens: u32,
    prefix_hit_tokens: u32,
) -> u64 {
    let hit = prefix_hit_tokens.min(total_tokens);
    let miss = total_tokens.saturating_sub(hit);
    let cached_cent = rate
        .cached_input_cent_per_mtok
        .unwrap_or(rate.input_cent_per_mtok);
    cent_tokens_to_micro(cached_cent, hit).saturating_add(cent_tokens_to_micro(
        rate.input_cent_per_mtok,
        miss,
    ))
}

/// 在候选中取最高分且 ≤ budget（分＝budget−cost；例：s1≈1、s2≈2、fresh≈1.1 → s1）。
pub fn pick_session(
    rate: &ModelRate,
    bids: &[SessionBid],
    new_user: &str,
    budget_micro_usd: u64,
) -> Option<SessionPick> {
    let user_tokens = estimate_tokens(new_user.len());
    bids.iter()
        .filter_map(|bid| {
            let guess = if bid.is_fresh || bid.prefix_hit_tokens == 0 {
                PrefixGuess::Miss
            } else {
                PrefixGuess::Hit
            };
            score_bid(
                rate,
                bid,
                user_tokens,
                budget_micro_usd,
                guess,
                bid.prefix_hit_tokens,
            )
        })
        .max_by(|a, b| {
            a.score
                .cmp(&b.score)
                .then_with(|| b.cost_micro_usd.cmp(&a.cost_micro_usd))
                .then_with(|| a.kept.len().cmp(&b.kept.len()))
                .then_with(|| a.session_id.cmp(&b.session_id))
        })
}

/// 先评新开，再对衔接会话做命中/未命中粗糙组合；时限到则停，保留已评最高分。
pub fn score_sessions(
    rate: &ModelRate,
    continue_bids: &[SessionBid],
    new_user: &str,
    budget_micro_usd: u64,
    time_limit: Duration,
) -> SessionPick {
    let deadline = Instant::now() + time_limit;
    let user_tokens = estimate_tokens(new_user.len());
    let mut best: Option<SessionPick> = None;

    let rebuild_baseline = continue_bids
        .iter()
        .filter(|b| !b.is_fresh)
        .map(|b| tokens_of(&b.blocks))
        .max()
        .unwrap_or(0);
    let fresh = SessionBid {
        id: "fresh".into(),
        is_fresh: true,
        blocks: Vec::new(),
        prefix_hit_tokens: 0,
        baseline_tokens: rebuild_baseline,
    };
    // 1) 新开对话先评分
    consider_pick(
        &mut best,
        score_bid(
            rate,
            &fresh,
            user_tokens,
            budget_micro_usd,
            PrefixGuess::Miss,
            0,
        ),
    );

    // 2) 衔接：命中 / 未命中各评一次，找最高分
    for bid in continue_bids.iter().filter(|b| !b.is_fresh) {
        if Instant::now() >= deadline {
            break;
        }
        let hit_tokens = if bid.prefix_hit_tokens > 0 {
            bid.prefix_hit_tokens
        } else {
            // 无显式 hint：只乐观冻结 System 前缀，不整段历史当 Hit
            frozen_prefix_tokens(&bid.blocks)
        };
        consider_pick(
            &mut best,
            score_bid(
                rate,
                bid,
                user_tokens,
                budget_micro_usd,
                PrefixGuess::Hit,
                hit_tokens,
            ),
        );
        if Instant::now() >= deadline {
            break;
        }
        consider_pick(
            &mut best,
            score_bid(
                rate,
                bid,
                user_tokens,
                budget_micro_usd,
                PrefixGuess::Miss,
                0,
            ),
        );
    }

    best.unwrap_or_else(|| fallback_fresh(rate, new_user))
}

/// 单对话兼容：当前 session vs fresh；走 score_sessions（命中/未命中粗糙）。
pub fn plan_dialogue(
    rate: &ModelRate,
    existing: &[Block],
    new_user: &str,
    budget_micro_usd: u64,
    prefix_hit_tokens: u32,
) -> SessionPick {
    plan_dialogue_timed(
        rate,
        existing,
        new_user,
        budget_micro_usd,
        prefix_hit_tokens,
        DEFAULT_SCORE_LIMIT,
    )
}

pub fn plan_dialogue_timed(
    rate: &ModelRate,
    existing: &[Block],
    new_user: &str,
    budget_micro_usd: u64,
    prefix_hit_tokens: u32,
    time_limit: Duration,
) -> SessionPick {
    let mut continue_bids = Vec::new();
    if !existing.is_empty() {
        continue_bids.push(SessionBid {
            id: "current".into(),
            is_fresh: false,
            blocks: existing.to_vec(),
            prefix_hit_tokens,
            baseline_tokens: 0,
        });
    }
    score_sessions(rate, &continue_bids, new_user, budget_micro_usd, time_limit)
}

fn score_bid(
    rate: &ModelRate,
    bid: &SessionBid,
    user_tokens: u32,
    budget_micro_usd: u64,
    guess: PrefixGuess,
    prefix_hit_tokens: u32,
) -> Option<SessionPick> {
    let history = if bid.is_fresh {
        0
    } else {
        tokens_of(&bid.blocks)
    };
    let total = bid
        .baseline_tokens
        .saturating_add(history)
        .saturating_add(user_tokens);
    let hit_tokens = prefix_hit_tokens.min(total);
    let cost = effective_input_cost(rate, total, hit_tokens);
    if cost > budget_micro_usd {
        return None;
    }
    Some(SessionPick {
        choice: if bid.is_fresh {
            DialogueChoice::Fresh
        } else {
            DialogueChoice::Reuse
        },
        session_id: bid.id.clone(),
        input_tokens: total,
        cost_micro_usd: cost,
        score: budget_micro_usd.saturating_sub(cost),
        prefix: guess,
        kept: if bid.is_fresh {
            Vec::new()
        } else {
            bid.blocks.clone()
        },
    })
}

fn consider_pick(best: &mut Option<SessionPick>, cand: Option<SessionPick>) {
    let Some(cand) = cand else {
        return;
    };
    let replace = match best.as_ref() {
        None => true,
        Some(cur) => {
            cand.score > cur.score
                || (cand.score == cur.score && cand.cost_micro_usd < cur.cost_micro_usd)
                || (cand.score == cur.score
                    && cand.cost_micro_usd == cur.cost_micro_usd
                    && cand.session_id < cur.session_id)
        }
    };
    if replace {
        *best = Some(cand);
    }
}

fn fallback_fresh(rate: &ModelRate, new_user: &str) -> SessionPick {
    let tokens = estimate_tokens(new_user.len());
    let cost = effective_input_cost(rate, tokens, 0);
    SessionPick {
        choice: DialogueChoice::Fresh,
        session_id: "fresh".into(),
        input_tokens: tokens,
        cost_micro_usd: cost,
        score: 0,
        prefix: PrefixGuess::Miss,
        kept: Vec::new(),
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DispatchPreference {
    /// 立即 realtime 发送
    Speed,
    /// 等待 batch 窗口；超时降级 realtime
    Batch,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SendMode {
    Realtime,
    Batch,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DispatchPlan {
    pub preference: DispatchPreference,
    pub mode: SendMode,
    /// UI 可展示倒计时；Batch 偏好时默认 5000ms。
    pub wait_ms: u64,
    /// batch 相对 realtime 的费用比例（基点，5000＝五折）。仅作计划提示。
    pub batch_price_bps: u32,
}

pub const DEFAULT_BATCH_WAIT_MS: u64 = 5000;

pub fn plan_dispatch(preference: DispatchPreference, batch_price_bps: u32) -> DispatchPlan {
    match preference {
        DispatchPreference::Speed => DispatchPlan {
            preference,
            mode: SendMode::Realtime,
            wait_ms: 0,
            batch_price_bps,
        },
        DispatchPreference::Batch => DispatchPlan {
            preference,
            mode: SendMode::Batch,
            wait_ms: DEFAULT_BATCH_WAIT_MS,
            batch_price_bps,
        },
    }
}

/// 等待结束后：若仍要发且未进入 batch，降级 realtime。
pub fn after_wait(plan: &DispatchPlan, batch_ready: bool) -> SendMode {
    match plan.preference {
        DispatchPreference::Speed => SendMode::Realtime,
        DispatchPreference::Batch => {
            if batch_ready {
                SendMode::Batch
            } else {
                SendMode::Realtime
            }
        }
    }
}

pub fn blocks_input_tokens(blocks: &[Block], new_user: &str) -> u32 {
    tokens_of(blocks).saturating_add(estimate_tokens(new_user.len()))
}

fn cent_tokens_to_micro(cent_per_mtok: u32, tokens: u32) -> u64 {
    (cent_per_mtok as u64)
        .saturating_mul(tokens as u64)
        .saturating_mul(10_000)
        / 1_000_000
}

fn tokens_of(blocks: &[Block]) -> u32 {
    blocks
        .iter()
        .map(|block| {
            let role_overhead = block.role.as_str().len() + 1;
            estimate_tokens(block.body.len().saturating_add(role_overhead))
        })
        .fold(0u32, u32::saturating_add)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::pricing::{find, reload_catalog, sync_default, default_db_path};
    use reassay::message::Role;

    fn ensure_pricing() {
        if !default_db_path().exists() {
            sync_default().expect("pricing-sync");
        }
        let _ = reload_catalog();
    }

    fn block(dialogue: &str, seq: u64, role: Role, body: &str) -> Block {
        Block {
            dialogue: dialogue.into(),
            seq,
            role,
            body: body.into(),
        }
    }

    #[test]
    fn picks_session_with_best_prefix_hit_not_two_times_fresh() {
        ensure_pricing();
        let rate = find("gpt-5.4")
            .or_else(|| find("gpt-5.5"))
            .expect("openai chat model in feed");
        let history = vec![
            block("s1", 1, Role::System, &"p".repeat(400)),
            block("s1", 2, Role::User, &"u".repeat(400)),
        ];
        let history_tokens = tokens_of(&history);
        let bids = vec![
            SessionBid {
                id: "session1".into(),
                is_fresh: false,
                blocks: history.clone(),
                prefix_hit_tokens: history_tokens,
                baseline_tokens: 0,
            },
            SessionBid {
                id: "session2".into(),
                is_fresh: false,
                blocks: history.clone(),
                prefix_hit_tokens: 0,
                baseline_tokens: 0,
            },
            SessionBid {
                id: "fresh".into(),
                is_fresh: true,
                blocks: Vec::new(),
                prefix_hit_tokens: 0,
                // 从零开对话仍要重建同等上下文 → 全价 baseline
                baseline_tokens: history_tokens,
            },
        ];
        let pick = pick_session(&rate, &bids, "next", 50_000_000).unwrap();
        assert_eq!(pick.session_id, "session1");
        assert_eq!(pick.choice, DialogueChoice::Reuse);
        assert_eq!(pick.prefix, PrefixGuess::Hit);
    }

    #[test]
    fn batch_preference_waits_five_seconds_then_can_fallback() {
        let plan = plan_dispatch(DispatchPreference::Batch, 5000);
        assert_eq!(plan.wait_ms, 5000);
        assert_eq!(plan.mode, SendMode::Batch);
        assert_eq!(after_wait(&plan, false), SendMode::Realtime);
        assert_eq!(after_wait(&plan, true), SendMode::Batch);
    }

    #[test]
    fn speed_preference_never_waits() {
        let plan = plan_dispatch(DispatchPreference::Speed, 5000);
        assert_eq!(plan.wait_ms, 0);
        assert_eq!(after_wait(&plan, true), SendMode::Realtime);
    }

    /// 对照 ADR-0023：核心字节预算只答「能不能塞」；session 边车答「哪条最便宜」。
    #[test]
    fn session_usd_prefix_beats_opaque_byte_budget() {
        ensure_pricing();
        let rate = find("deepseek-flash").expect("deepseek-flash");
        let history = vec![block("s1", 1, Role::System, &"p".repeat(800))];
        let history_tokens = tokens_of(&history);
        let user = "next-ask";
        let total = history_tokens + estimate_tokens(user.len());
        let hit = effective_input_cost(&rate, total, history_tokens);
        let miss = effective_input_cost(&rate, total, 0);
        assert!(hit < miss);
        let pick = plan_dialogue(&rate, &history, user, 50_000_000, history_tokens);
        assert_eq!(pick.choice, DialogueChoice::Reuse);
        assert_eq!(pick.session_id, "current");
        assert_eq!(pick.cost_micro_usd, hit);
        assert_eq!(pick.prefix, PrefixGuess::Hit);
        // 核心 greedy_choice：同一历史在「够大」字节预算下也会 Reuse，但单位不是 USD、无 cache。
        let core = reassay::context::greedy_choice(&history, u64::MAX, user.len());
        assert_eq!(core, DialogueChoice::Reuse);
    }

    #[test]
    fn score_sessions_fresh_first_then_hit_miss_picks_highest() {
        ensure_pricing();
        let rate = find("deepseek-flash").expect("deepseek-flash");
        let history = vec![block("s1", 1, Role::System, &"p".repeat(800))];
        let history_tokens = tokens_of(&history);
        let bids = vec![SessionBid {
            id: "s1".into(),
            is_fresh: false,
            blocks: history,
            prefix_hit_tokens: history_tokens,
            baseline_tokens: 0,
        }];
        let pick = score_sessions(&rate, &bids, "ask", 50_000_000, Duration::from_secs(1));
        assert_eq!(pick.session_id, "s1");
        assert_eq!(pick.prefix, PrefixGuess::Hit);
        assert_eq!(pick.choice, DialogueChoice::Reuse);
        assert!(pick.score > 0);
        // 同会话 Miss 分更低（仍可能入选若 Hit 超时；此处时限充足）
        let miss = effective_input_cost(
            &rate,
            history_tokens + estimate_tokens(3),
            0,
        );
        assert!(pick.cost_micro_usd < miss);
    }

    #[test]
    fn frozen_prefix_only_leading_system() {
        let blocks = vec![
            block("s", 1, Role::System, &"p".repeat(40)),
            block("s", 2, Role::User, &"u".repeat(40)),
            block("s", 3, Role::System, &"late".repeat(10)),
        ];
        let frozen = frozen_prefix_tokens(&blocks);
        assert!(frozen > 0);
        // 后置 System 不计入冻结前缀
        assert_eq!(
            frozen,
            frozen_prefix_tokens(&[blocks[0].clone()])
        );
        assert_eq!(frozen_prefix_tokens(&blocks[1..]), 0);
    }

    #[test]
    fn model_context_from_fixed_and_free_strategy() {
        let blocks = vec![block("main", 1, Role::User, "a")];
        let fixed = ContextStrategy::from_blocks(&blocks, OrderKind::Fixed);
        let free = ContextStrategy::from_blocks(&blocks, OrderKind::Free);
        assert_eq!(ModelContext::from_strategy(&fixed).order(), OrderKind::Fixed);
        assert_eq!(ModelContext::from_strategy(&free).order(), OrderKind::Free);
        assert_eq!(
            ModelContext::from_strategy(&fixed).blocks_for_api()[0].body,
            "a"
        );
    }
}
