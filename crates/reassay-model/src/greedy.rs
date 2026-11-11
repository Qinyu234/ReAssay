use crate::pricing::{
    estimate_tokens, catalog, Endpoint, ModelRate, Region, SourceKind,
};
use reassay::context::DialogueChoice;
use reassay::message::Block;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MatchRequest {
    pub input_tokens: u32,
    pub expected_output_tokens: u32,
    pub budget_micro_usd: u64,
    pub endpoint: Option<Endpoint>,
    pub source: Option<SourceKind>,
    pub region: Option<Region>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ModelMatch {
    pub rate: &'static ModelRate,
    pub cost_micro_usd: u64,
}

pub fn match_model(req: &MatchRequest) -> Option<ModelMatch> {
    let need = req
        .input_tokens
        .saturating_add(req.expected_output_tokens);
    catalog()
        .iter()
        .filter(|rate| req.endpoint.map_or(true, |e| e == rate.endpoint))
        .filter(|rate| req.source.map_or(true, |s| s == rate.source()))
        .filter(|rate| match req.region {
            None | Some(Region::Global) => true,
            Some(region) => rate.region() == region || rate.region() == Region::Global,
        })
        .filter(|rate| rate.context_tokens >= need)
        .map(|rate| ModelMatch {
            rate,
            cost_micro_usd: rate
                .estimate_round_micro_usd(req.input_tokens, req.expected_output_tokens),
        })
        .filter(|m| m.cost_micro_usd <= req.budget_micro_usd)
        .min_by_key(|m| m.cost_micro_usd)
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
    pub kept: Vec<Block>,
}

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

/// 在候选中取有效价最低且 ≤ budget（例：s1≈1、s2≈2、fresh≈1.1 → s1）。
pub fn pick_session(
    rate: &ModelRate,
    bids: &[SessionBid],
    new_user: &str,
    budget_micro_usd: u64,
) -> Option<SessionPick> {
    let user_tokens = estimate_tokens(new_user.len());
    bids.iter()
        .filter_map(|bid| {
            let history = if bid.is_fresh {
                0
            } else {
                tokens_of(&bid.blocks)
            };
            let total = bid
                .baseline_tokens
                .saturating_add(history)
                .saturating_add(user_tokens);
            let cost = effective_input_cost(rate, total, bid.prefix_hit_tokens);
            if cost > budget_micro_usd {
                return None;
            }
            let choice = if bid.is_fresh {
                DialogueChoice::Fresh
            } else {
                DialogueChoice::Reuse
            };
            Some(SessionPick {
                choice,
                session_id: bid.id.clone(),
                input_tokens: total,
                cost_micro_usd: cost,
                kept: if bid.is_fresh {
                    Vec::new()
                } else {
                    bid.blocks.clone()
                },
            })
        })
        .min_by(|a, b| {
            a.cost_micro_usd
                .cmp(&b.cost_micro_usd)
                .then_with(|| a.kept.len().cmp(&b.kept.len()))
                .then_with(|| a.session_id.cmp(&b.session_id))
        })
}

/// 单对话兼容：当前 session（可带 prefix_hit）vs fresh（baseline＝历史体量，模拟从零重建上下文）。
pub fn plan_dialogue(
    rate: &ModelRate,
    existing: &[Block],
    new_user: &str,
    budget_micro_usd: u64,
    prefix_hit_tokens: u32,
) -> SessionPick {
    let history_tokens = tokens_of(existing);
    let mut bids = vec![SessionBid {
        id: "fresh".into(),
        is_fresh: true,
        blocks: Vec::new(),
        prefix_hit_tokens: 0,
        baseline_tokens: history_tokens,
    }];
    if !existing.is_empty() {
        bids.push(SessionBid {
            id: "current".into(),
            is_fresh: false,
            blocks: existing.to_vec(),
            prefix_hit_tokens,
            baseline_tokens: 0,
        });
    }
    pick_session(rate, &bids, new_user, budget_micro_usd).unwrap_or(SessionPick {
        choice: DialogueChoice::Fresh,
        session_id: "fresh".into(),
        input_tokens: estimate_tokens(new_user.len()),
        cost_micro_usd: effective_input_cost(rate, estimate_tokens(new_user.len()), 0),
        kept: Vec::new(),
    })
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
    use crate::pricing::find;
    use reassay::message::Role;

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
        let rate = find("gpt-4o").unwrap();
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
        let pick = pick_session(rate, &bids, "next", 50_000_000).unwrap();
        assert_eq!(pick.session_id, "session1");
        assert_eq!(pick.choice, DialogueChoice::Reuse);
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
}
