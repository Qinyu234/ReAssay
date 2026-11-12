use reassay::capability::Caps;
use reassay::context::OrderKind;
use reassay::engine::Engine;
use reassay_model::client::{DryRun, HttpCompleter};
use reassay_model::greedy::{MatchRequest, DEFAULT_SCORE_LIMIT};
use reassay_model::mcp_tools;
use reassay_model::pricing::{self, Endpoint, Region, SourceKind};
use reassay_model::server::{self, ModelSelect, RoundRequest};
use std::env;
use std::fs;
use std::io;
use std::process;
use std::time::Duration;

fn main() {
    if let Err(error) = run() {
        eprintln!("error: {error}");
        process::exit(1);
    }
}

fn run() -> io::Result<()> {
    reassay_model::envfile::load_dotenv()?;
    let args: Vec<String> = env::args().collect();
    match args.as_slice() {
        [_, cmd] if cmd == "ui" => {
            let addr = env::var("REASSAY_UI_ADDR").unwrap_or_else(|_| "127.0.0.1:8787".into());
            reassay_model::ui::serve(&addr)
        }
        [_, cmd, addr] if cmd == "ui" => reassay_model::ui::serve(addr),
        [_, cmd] if cmd == "pricing-sync" => {
            let report = pricing::sync_default()?;
            let _ = pricing::reload_catalog()?;
            println!(
                "ok db={}\tmodels={}\trates={}\tskipped_non_inference={}\tfeed={}",
                report.db_path.display(),
                report.models,
                report.rates,
                report.skipped_non_inference,
                pricing::FEED_URL
            );
            Ok(())
        }
        [_, cmd] if cmd == "catalog" => {
            let _ = pricing::reload_catalog();
            for rate in server::list_catalog() {
                println!(
                    "{}\t{}\t{}\t{}\t{}\t{}\tin={}\tout={}\tctx={}\trev={}\tbatch_in={:?}\tbatch_out={:?}",
                    rate.source().as_str(),
                    rate.region().as_str(),
                    rate.endpoint.as_str(),
                    rate.id,
                    rate.api.as_str(),
                    rate.api_model,
                    rate.input_cent_per_mtok,
                    rate.output_cent_per_mtok,
                    rate.context_tokens,
                    rate.underlying_revision.as_deref().unwrap_or("-"),
                    rate.batch_input_cent_per_mtok,
                    rate.batch_output_cent_per_mtok
                );
            }
            Ok(())
        }
        [_, cmd, input_text, output_text, budget_text] if cmd == "match" => {
            let input_tokens = input_text.parse().map_err(|_| invalid("input tokens"))?;
            let output_tokens = output_text.parse().map_err(|_| invalid("output tokens"))?;
            let budget = budget_text.parse().map_err(|_| invalid("budget micro-usd"))?;
            match server::explain_match(&MatchRequest {
                input_tokens,
                expected_output_tokens: output_tokens,
                budget_micro_usd: budget,
                endpoint: env_endpoint(),
                source: env_source(),
                region: env_region(),
            }) {
                Some(chosen) => {
                    println!(
                        "source={}\tregion={}\tendpoint={}\tmodel={}\tapi={}\tcost_micro_usd={}",
                        chosen.rate.source().as_str(),
                        chosen.rate.region().as_str(),
                        chosen.rate.endpoint.as_str(),
                        chosen.rate.id,
                        chosen.rate.api.as_str(),
                        chosen.cost_micro_usd
                    );
                    Ok(())
                }
                None => {
                    println!("matched=false");
                    process::exit(1);
                }
            }
        }
        [_, cmd, root, dialogue, user_path, budget_text, model_text]
            if cmd == "complete" || cmd == "complete-dry" =>
        {
            let budget = budget_text.parse().map_err(|_| invalid("budget micro-usd"))?;
            let user = fs::read_to_string(user_path)?;
            let model = if model_text == "auto" {
                ModelSelect::Auto
            } else {
                ModelSelect::Id(model_text.clone())
            };
            let mut engine = Engine::open(root)?;
            let mut req = RoundRequest::new(dialogue.clone(), user, budget);
            req.model = model;
            req.endpoint = env_endpoint();
            req.source = env_source();
            req.region = env_region();
            req.replay = env::var("REASSAY_REPLAY").ok().as_deref() == Some("1");
            req.order = env_order();
            req.score_limit = env_score_limit();
            if let Ok(pid) = env::var("REASSAY_PERMISSION_ID") {
                if !pid.is_empty() {
                    req.permission_id = reassay::capability::PermissionId::new(pid)
                        .map_err(|e| invalid_dyn(e))?;
                }
            }
            req.api_user_id = env::var("REASSAY_API_USER_ID").ok().filter(|s| !s.is_empty());
            let result = if cmd == "complete-dry" {
                server::run_round(&mut engine, &DryRun, &req)?
            } else {
                server::run_round(&mut engine, &HttpCompleter::default(), &req)?
            };
            println!(
                "source={}\tregion={}\tendpoint={}\tmodel={}\tapi={}\torder={:?}\tprefix={:?}\tscore={}\tdialogue_choice={:?}\tcost_micro_usd={}",
                result.source,
                result.region,
                result.endpoint,
                result.model_id,
                result.api,
                result.order,
                result.prefix,
                result.score,
                result.dialogue_choice,
                result.estimated_cost_micro_usd
            );
            for item in &result.round.executed {
                println!("executed={item}");
            }
            println!(
                "ok=true\tuser_seq={}\tassistant_seq={}",
                result.round.user_seq, result.round.assistant_seq
            );
            Ok(())
        }
        [_, cmd] if cmd == "tools-list" => {
            let tools = mcp_tools::load_layered(mcp_tools::default_tools_root())?;
            println!("{}", serde_json::to_string_pretty(&mcp_tools::list_result(&tools)).unwrap());
            Ok(())
        }
        [_, cmd, root, name, args_json] if cmd == "tools-call" => {
            let tools = mcp_tools::load_layered(mcp_tools::default_tools_root())?;
            let tool = mcp_tools::find(&tools, name).ok_or_else(|| {
                io::Error::new(io::ErrorKind::NotFound, format!("unknown tool {name}"))
            })?;
            let arguments: serde_json::Value = serde_json::from_str(args_json)
                .map_err(|e| io::Error::new(io::ErrorKind::InvalidInput, e.to_string()))?;
            let mut engine = Engine::open(root)?;
            let result =
                mcp_tools::call(&mut engine, &Caps::default_open(), tool, &arguments)?;
            println!(
                "{}",
                serde_json::to_string_pretty(&mcp_tools::call_result(&result)).unwrap()
            );
            if result.is_error {
                process::exit(1);
            }
            Ok(())
        }
        _ => {
            eprintln!(
                "usage: reassay-model pricing-sync\n       reassay-model catalog\n       reassay-model match <input_tokens> <output_tokens> <budget_micro_usd>\n       reassay-model complete-dry <root> <dialogue> <user.txt> <budget_micro_usd> <auto|model-id>\n       reassay-model complete <root> <dialogue> <user.txt> <budget_micro_usd> <auto|model-id>\n       reassay-model tools-list\n       reassay-model tools-call <root> <tool> '<json-args>'\nenv: REASSAY_SOURCE=lab|platform  REASSAY_REGION=us|cn|global  REASSAY_ENDPOINT=<id>  REASSAY_REPLAY=1\npricing: data/model/pricing (AICostBudget CC BY 4.0 feed → sqlite; inference only)"
            );
            process::exit(2);
        }
    }
}

fn env_endpoint() -> Option<Endpoint> {
    env::var("REASSAY_ENDPOINT")
        .ok()
        .and_then(|value| Endpoint::parse(&value))
}

fn env_source() -> Option<SourceKind> {
    env::var("REASSAY_SOURCE")
        .ok()
        .and_then(|value| SourceKind::parse(&value))
}

fn env_region() -> Option<Region> {
    env::var("REASSAY_REGION")
        .ok()
        .and_then(|value| Region::parse(&value))
}

fn env_order() -> OrderKind {
    match env::var("REASSAY_ORDER").ok().as_deref() {
        Some("free") | Some("bundle") => OrderKind::Free,
        _ => OrderKind::Fixed,
    }
}

fn env_score_limit() -> Duration {
    env::var("REASSAY_SCORE_MS")
        .ok()
        .and_then(|v| v.parse::<u64>().ok())
        .map(Duration::from_millis)
        .unwrap_or(DEFAULT_SCORE_LIMIT)
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message)
}

fn invalid_dyn(error: io::Error) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, error.to_string())
}
