//! Inference pricing: SQL catalog synced from public unified feed (ADR-0021).
//! Do not hand-author rate tables here.

mod endpoint;
mod store;
pub mod sync;

pub use endpoint::{ApiKind, Endpoint, Provider, Region, SourceKind};
pub use store::{default_db_path, open_db};
pub use sync::{sync_default, sync_from_json, sync_from_url, SyncReport, FEED_URL};

use std::io;
use std::sync::{Mutex, OnceLock};

#[derive(Debug, Clone, PartialEq)]
pub struct ModelRate {
    pub endpoint: Endpoint,
    pub id: String,
    pub api_model: String,
    pub display_name: String,
    pub model_family: Option<String>,
    /// Substantive served revision when known (e.g. DeepSeek-V4.1-Flash-1017).
    pub underlying_revision: Option<String>,
    pub api: ApiKind,
    /// USD×100 per 1M tokens (legacy estimator unit: $0.30 → 30).
    pub input_cent_per_mtok: u32,
    pub output_cent_per_mtok: u32,
    pub cached_input_cent_per_mtok: Option<u32>,
    pub batch_input_cent_per_mtok: Option<u32>,
    pub batch_output_cent_per_mtok: Option<u32>,
    pub context_tokens: u32,
    pub processing_mode: String,
    pub period_id: String,
    pub model_effective_from: Option<String>,
    pub model_effective_to: Option<String>,
    pub rate_effective_from: Option<String>,
    pub rate_effective_to: Option<String>,
    pub feed_provider_id: String,
    pub feed_model_id: String,
}

impl ModelRate {
    pub fn source(&self) -> SourceKind {
        self.endpoint.source()
    }

    pub fn region(&self) -> Region {
        self.endpoint.region()
    }

    pub fn estimate_input_micro_usd(&self, tokens: u32) -> u64 {
        (self.input_cent_per_mtok as u64)
            .saturating_mul(tokens as u64)
            .saturating_mul(10_000)
            / 1_000_000
    }

    pub fn estimate_output_micro_usd(&self, tokens: u32) -> u64 {
        (self.output_cent_per_mtok as u64)
            .saturating_mul(tokens as u64)
            .saturating_mul(10_000)
            / 1_000_000
    }

    pub fn estimate_round_micro_usd(&self, input_tokens: u32, output_tokens: u32) -> u64 {
        self.estimate_input_micro_usd(input_tokens)
            .saturating_add(self.estimate_output_micro_usd(output_tokens))
    }

    pub fn estimate_batch_round_micro_usd(&self, input_tokens: u32, output_tokens: u32) -> u64 {
        let inn = self
            .batch_input_cent_per_mtok
            .unwrap_or(self.input_cent_per_mtok);
        let out = self
            .batch_output_cent_per_mtok
            .unwrap_or(self.output_cent_per_mtok);
        let a = (inn as u64)
            .saturating_mul(input_tokens as u64)
            .saturating_mul(10_000)
            / 1_000_000;
        let b = (out as u64)
            .saturating_mul(output_tokens as u64)
            .saturating_mul(10_000)
            / 1_000_000;
        a.saturating_add(b)
    }
}

static CATALOG: OnceLock<Mutex<Vec<ModelRate>>> = OnceLock::new();

fn catalog_lock() -> &'static Mutex<Vec<ModelRate>> {
    CATALOG.get_or_init(|| Mutex::new(load_catalog_or_empty()))
}

fn load_catalog_or_empty() -> Vec<ModelRate> {
    match open_db(default_db_path()).and_then(|c| store::load_catalog(&c)) {
        Ok(v) => v,
        Err(e) => {
            eprintln!("pricing: catalog load failed: {e}");
            Vec::new()
        }
    }
}

pub fn catalog() -> Vec<ModelRate> {
    catalog_lock().lock().expect("pricing catalog").clone()
}

pub fn reload_catalog() -> io::Result<usize> {
    let rates = open_db(default_db_path()).and_then(|c| store::load_catalog(&c))?;
    let n = rates.len();
    *catalog_lock().lock().expect("pricing catalog") = rates;
    Ok(n)
}

pub fn find(id: &str) -> Option<ModelRate> {
    catalog().into_iter().find(|rate| {
        rate.id == id
            || rate.api_model == id
            || rate.feed_model_id == id
            || rate.id.ends_with(&format!("/{id}"))
    })
}

/// Greedy 规划用字节启发式（≠ 账单 token；账单以 provider usage 为准）。
pub fn estimate_tokens(bytes: usize) -> u32 {
    ((bytes + 3) / 4) as u32
}

/// 测试用：进程内串行保证 `pricing.sqlite` 就绪（避免并行 sync 互踩）。
#[cfg(test)]
pub fn ensure_pricing_db_for_tests() {
    static LOCK: OnceLock<Mutex<()>> = OnceLock::new();
    let _guard = LOCK
        .get_or_init(|| Mutex::new(()))
        .lock()
        .expect("pricing ensure");
    let path = default_db_path();
    let needs_sync = !path.is_file()
        || open_db(&path)
            .and_then(|c| store::load_catalog(&c))
            .map(|rows| rows.is_empty())
            .unwrap_or(true);
    if needs_sync {
        sync_default().expect("pricing-sync");
    }
    reload_catalog().expect("pricing reload");
}

#[cfg(test)]
mod tests {
    use super::*;

    fn ensure_db() {
        ensure_pricing_db_for_tests();
    }

    #[test]
    fn catalog_from_sql_has_inference_labs() {
        ensure_db();
        let cats = catalog();
        assert!(
            cats.len() >= 10,
            "expected imported inference models, got {}",
            cats.len()
        );
        assert!(cats.iter().any(|r| r.endpoint == Endpoint::OpenAi));
        assert!(cats.iter().any(|r| r.endpoint == Endpoint::DeepSeek));
        assert!(cats.iter().any(|r| r.endpoint == Endpoint::DashScope));
    }

    #[test]
    fn deepseek_flash_records_underlying_revision() {
        ensure_db();
        let flash = find("deepseek-flash").expect("deepseek-flash");
        assert_eq!(flash.api_model, "deepseek-flash");
        let rev = flash.underlying_revision.as_deref().unwrap_or("");
        assert!(
            rev.contains("1017")
                || rev.contains("V4.1")
                || flash.model_family.as_deref() == Some("DeepSeek V4.1"),
            "revision={rev:?} family={:?}",
            flash.model_family
        );
        assert!(flash.output_cent_per_mtok > 0);
    }

    #[test]
    fn bailian_qwen_ids_resolve() {
        ensure_db();
        assert_eq!(Endpoint::parse("bailian"), Some(Endpoint::DashScope));
        let hit = catalog()
            .into_iter()
            .find(|r| r.endpoint == Endpoint::DashScope)
            .expect("alibaba-qwen / bailian rows");
        assert!(hit.id.starts_with("bailian/") || hit.feed_provider_id == "alibaba-qwen");
    }

    #[test]
    fn endpoints_expose_base_url_and_key_env() {
        assert!(Endpoint::DeepSeek.default_base_url().contains("deepseek"));
        assert_eq!(Endpoint::OpenRouter.api_key_env(), "OPENROUTER_API_KEY");
        assert_eq!(Endpoint::DashScope.source(), SourceKind::Lab);
        assert_eq!(Endpoint::SiliconFlow.source(), SourceKind::Platform);
    }
}
