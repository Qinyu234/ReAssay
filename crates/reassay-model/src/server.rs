use crate::client::Completer;
use crate::greedy::{
    self, MatchRequest, ModelContext, ModelMatch, PrefixGuess, SessionBid, DEFAULT_SCORE_LIMIT,
};
use crate::pricing::{self, Endpoint, ModelRate, Region, SourceKind};
use reassay::capability::{self, Caps, PermissionId};
use reassay::complete::{self, RoundResult};
use reassay::context::{self, DialogueChoice, OrderKind};
use reassay::engine::Engine;
use reassay::message;
use std::io;
use std::time::Duration;

#[derive(Debug, Clone)]
pub struct RoundRequest {
    pub dialogue: String,
    pub user: String,
    pub budget_micro_usd: u64,
    pub expected_output_tokens: u32,
    pub model: ModelSelect,
    pub endpoint: Option<Endpoint>,
    pub source: Option<SourceKind>,
    pub region: Option<Region>,
    pub replay: bool,
    /// Context 顺序：Fixed 顺着；Free 结构化 bundle。
    pub order: OrderKind,
    /// 评分时限；默认 50ms。
    pub score_limit: Duration,
    /// 权限 id：走消息侧；与 `api_user_id` 无关。
    pub permission_id: PermissionId,
    /// 厂商 API `user` 字段；勿填 permission_id。
    pub api_user_id: Option<String>,
    /// 调用门 Caps；默认 complete_open。
    pub caps: Caps,
}

impl RoundRequest {
    pub fn new(
        dialogue: impl Into<String>,
        user: impl Into<String>,
        budget_micro_usd: u64,
    ) -> Self {
        Self {
            dialogue: dialogue.into(),
            user: user.into(),
            budget_micro_usd,
            expected_output_tokens: 256,
            model: ModelSelect::Auto,
            endpoint: None,
            source: None,
            region: None,
            replay: false,
            order: OrderKind::Fixed,
            score_limit: DEFAULT_SCORE_LIMIT,
            permission_id: PermissionId {
                value: "local".into(),
            },
            api_user_id: None,
            caps: Caps::complete_open(),
        }
    }
}

#[derive(Debug, Clone)]
pub enum ModelSelect {
    Auto,
    Id(String),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ServerRound {
    /// The assistant text exactly as the provider returned it; the agent loop reads it for tools.
    pub assistant: String,
    pub model_id: String,
    pub endpoint: String,
    pub source: String,
    pub region: String,
    pub api: String,
    pub dialogue_choice: DialogueChoice,
    pub order: OrderKind,
    pub prefix: PrefixGuess,
    pub score: u64,
    pub estimated_cost_micro_usd: u64,
    pub round: RoundResult,
}

pub fn run_round(
    engine: &mut Engine,
    completer: &dyn Completer,
    req: &RoundRequest,
) -> io::Result<ServerRound> {
    if req.replay {
        let err = io::Error::new(
            io::ErrorKind::PermissionDenied,
            "replay refused: model outbound disabled",
        );
        let _ = engine.record_denial("model/replay", &err.to_string());
        return Err(err);
    }

    // 1) 先构建 context（DSH pre-step：composition → gate）
    let existing = message::list_blocks(engine, &req.dialogue)?;
    let compiled = context::compile_ordered(&existing, u64::MAX, &req.user, req.order);
    let model_ctx = ModelContext::from_strategy(&compiled.strategy);

    // 2) context 已定：再过 outbound 门；拒绝写入 denial
    if let Err(error) = capability::allow_model_call(&req.caps) {
        let _ = engine.record_denial("model/outbound", &error.to_string());
        return Err(error);
    }
    if let Err(error) =
        capability::api_user_id_decoupled(&req.permission_id, req.api_user_id.as_deref())
    {
        let _ = engine.record_denial("model/api_user_id", &error.to_string());
        return Err(error);
    }

    let rate = select_rate(req, &existing)?;
    let bids = collect_session_bids(engine, &req.dialogue, &rate)?;
    let pick = greedy::score_sessions(
        &rate,
        &bids,
        &req.user,
        req.budget_micro_usd,
        req.score_limit,
    );

    let target = if pick.choice == DialogueChoice::Fresh {
        format!("{}_fresh", req.dialogue)
    } else {
        pick.session_id.clone()
    };
    let api_blocks = if pick.kept.is_empty() {
        model_ctx.blocks_for_api()
    } else {
        pick.kept.clone()
    };
    let send_blocks = if pick.choice == DialogueChoice::Fresh {
        Vec::new()
    } else {
        api_blocks
    };
    let assistant =
        completer.complete(&rate, &send_blocks, &req.user, req.api_user_id.as_deref())?;
    let _ = std::fs::write(
        engine.workspace().root().join(".last_assistant"),
        &assistant,
    );
    let byte_budget = pick.input_tokens.saturating_mul(4).max(1) as u64;
    let mut round = complete::complete_with(
        engine,
        &target,
        &req.user,
        &assistant,
        byte_budget,
        &req.caps,
        &req.permission_id,
        req.api_user_id.as_deref(),
    )?;
    round.choice = pick.choice;
    round.context_price = pick.cost_micro_usd;

    Ok(ServerRound {
        assistant,
        model_id: rate.id.to_string(),
        endpoint: rate.endpoint.as_str().to_string(),
        source: rate.source().as_str().to_string(),
        region: rate.region().as_str().to_string(),
        api: rate.api.as_str().to_string(),
        dialogue_choice: pick.choice,
        order: model_ctx.order(),
        prefix: pick.prefix,
        score: pick.score,
        estimated_cost_micro_usd: pick
            .cost_micro_usd
            .saturating_add(rate.estimate_output_micro_usd(req.expected_output_tokens)),
        round,
    })
}

fn collect_session_bids(
    engine: &Engine,
    preferred: &str,
    rate: &ModelRate,
) -> io::Result<Vec<SessionBid>> {
    let mut bids = Vec::new();
    for dialogue in message::list_dialogues(engine)? {
        let blocks = message::list_blocks(engine, &dialogue)?;
        if blocks.is_empty() {
            continue;
        }
        // 有 cache 价时只把冻结 System 前缀当 Hit，不整段历史乐观命中
        let prefix_hit = if rate.cached_input_cent_per_mtok.is_some() {
            greedy::frozen_prefix_tokens(&blocks)
        } else {
            0
        };
        bids.push(SessionBid {
            id: dialogue,
            is_fresh: false,
            blocks,
            prefix_hit_tokens: prefix_hit,
            baseline_tokens: 0,
        });
    }
    // 优先评当前 dialogue：挪到前面（score_sessions 仍先评 fresh）
    if let Some(pos) = bids.iter().position(|b| b.id == preferred) {
        bids.swap(0, pos);
    }
    Ok(bids)
}

fn select_rate(req: &RoundRequest, existing: &[message::Block]) -> io::Result<ModelRate> {
    match &req.model {
        ModelSelect::Id(id) => pricing::find(id)
            .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, format!("unknown model {id}"))),
        ModelSelect::Auto => {
            let input_tokens = greedy::blocks_input_tokens(existing, &req.user);
            let matched = greedy::match_model(&MatchRequest {
                input_tokens,
                expected_output_tokens: req.expected_output_tokens,
                budget_micro_usd: req.budget_micro_usd,
                endpoint: req.endpoint,
                source: req.source,
                region: req.region,
            })
            .ok_or_else(|| {
                io::Error::new(io::ErrorKind::NotFound, "no model fits budget/context")
            })?;
            Ok(matched.rate)
        }
    }
}

pub fn list_catalog() -> Vec<ModelRate> {
    pricing::catalog()
}

pub fn explain_match(req: &MatchRequest) -> Option<ModelMatch> {
    greedy::match_model(req)
}
