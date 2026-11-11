use crate::client::Completer;
use crate::greedy::{self, MatchRequest, ModelMatch};
use crate::pricing::{self, Endpoint, ModelRate, Region, SourceKind};
use reassay::complete::{self, RoundResult};
use reassay::context::DialogueChoice;
use reassay::engine::Engine;
use reassay::message;
use std::io;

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
}

#[derive(Debug, Clone)]
pub enum ModelSelect {
    Auto,
    Id(String),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ServerRound {
    pub model_id: String,
    pub endpoint: String,
    pub source: String,
    pub region: String,
    pub api: String,
    pub dialogue_choice: DialogueChoice,
    pub estimated_cost_micro_usd: u64,
    pub round: RoundResult,
}

pub fn run_round(
    engine: &mut Engine,
    completer: &dyn Completer,
    req: &RoundRequest,
) -> io::Result<ServerRound> {
    if req.replay {
        return Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            "replay refused: model outbound disabled",
        ));
    }

    let existing = message::list_blocks(engine, &req.dialogue)?;
    let rate = select_rate(req, &existing)?;
    // 无显式多 session 时：有 cached 价则估「历史整段命中」；再与 fresh 比有效价（ADR-0023）。
    let history_tokens = greedy::blocks_input_tokens(&existing, "");
    let prefix_hit = if rate.cached_input_cent_per_mtok.is_some() {
        history_tokens
    } else {
        0
    };
    let pick = greedy::plan_dialogue(
        rate,
        &existing,
        &req.user,
        req.budget_micro_usd,
        prefix_hit,
    );
    let target = if pick.choice == DialogueChoice::Fresh {
        format!("{}_fresh", req.dialogue)
    } else {
        req.dialogue.clone()
    };
    let assistant = completer.complete(rate, &pick.kept, &req.user)?;
    let byte_budget = pick.input_tokens.saturating_mul(4).max(1) as u64;
    let mut round = complete::complete(engine, &target, &req.user, &assistant, byte_budget)?;
    round.choice = pick.choice;
    round.context_price = pick.cost_micro_usd;

    Ok(ServerRound {
        model_id: rate.id.to_string(),
        endpoint: rate.endpoint.as_str().to_string(),
        source: rate.source().as_str().to_string(),
        region: rate.region().as_str().to_string(),
        api: rate.api.as_str().to_string(),
        dialogue_choice: pick.choice,
        estimated_cost_micro_usd: pick
            .cost_micro_usd
            .saturating_add(rate.estimate_output_micro_usd(req.expected_output_tokens)),
        round,
    })
}

fn select_rate(
    req: &RoundRequest,
    existing: &[message::Block],
) -> io::Result<&'static ModelRate> {
    match &req.model {
        ModelSelect::Id(id) => pricing::find(id).ok_or_else(|| {
            io::Error::new(io::ErrorKind::NotFound, format!("unknown model {id}"))
        }),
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

pub fn list_catalog() -> Vec<&'static ModelRate> {
    pricing::catalog().iter().collect()
}

pub fn explain_match(req: &MatchRequest) -> Option<ModelMatch> {
    greedy::match_model(req)
}
