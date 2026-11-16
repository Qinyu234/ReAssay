//! Pull public unified pricing feed → SQLite (inference / text token only).

use super::endpoint::Endpoint;
use super::store::{default_db_path, schema_path};
use rusqlite::Connection;
use serde::Deserialize;
use serde_json::Value;
use std::fs;
use std::io;
use std::path::Path;

pub const FEED_URL: &str = "https://aicostbudget.github.io/ai-api-pricing-data/api/v1/prices.json";

#[derive(Debug, Deserialize)]
struct Feed {
    generated_at: Option<String>,
    last_verified_at: Option<String>,
    dataset_version: Option<String>,
    models: Vec<FeedModel>,
    providers: Option<Vec<FeedProvider>>,
}

#[derive(Debug, Deserialize)]
struct FeedProvider {
    provider_id: String,
    display_name: Option<String>,
    pricing_url: Option<String>,
    website_url: Option<String>,
}

#[derive(Debug, Deserialize)]
struct FeedModel {
    provider_id: String,
    model_id: String,
    display_name: Option<String>,
    model_family: Option<String>,
    status: Option<String>,
    notes: Option<String>,
    effective_from: Option<String>,
    released_at: Option<String>,
    official_source_url: Option<String>,
    context_window_tokens: Option<u64>,
    input_modality: Option<String>,
    model_category: Option<String>,
    pricing: Option<FeedPricing>,
    time_pricing: Option<Value>,
    #[serde(default)]
    price_records: Vec<Value>,
}

#[derive(Debug, Deserialize)]
struct FeedPricing {
    input: Option<f64>,
    output: Option<f64>,
    cached_input: Option<f64>,
    cache_write: Option<f64>,
    batch_input: Option<f64>,
    batch_output: Option<f64>,
}

/// Download feed (or read local JSON) and rebuild sqlite.
pub fn sync_from_url(url: &str, db_path: impl AsRef<Path>) -> io::Result<SyncReport> {
    let body = ureq::get(url)
        .call()
        .map_err(|e| io::Error::new(io::ErrorKind::Other, e.to_string()))?
        .into_string()
        .map_err(|e| io::Error::new(io::ErrorKind::Other, e.to_string()))?;
    sync_from_json(&body, db_path)
}

pub fn sync_from_json(json: &str, db_path: impl AsRef<Path>) -> io::Result<SyncReport> {
    // 先写临时库再 rename，避免并行测试读到半成品 / readonly 互踩。
    let feed: Feed = serde_json::from_str(json)
        .map_err(|e| io::Error::new(io::ErrorKind::InvalidData, e.to_string()))?;
    let db_path = db_path.as_ref();
    if let Some(parent) = db_path.parent() {
        fs::create_dir_all(parent)?;
    }
    let tmp_path = db_path.with_extension("sqlite.tmp");
    if tmp_path.exists() {
        let _ = fs::remove_file(&tmp_path);
    }
    let schema = fs::read_to_string(schema_path())?;
    let conn = Connection::open(&tmp_path).map_err(io_err)?;
    conn.execute_batch(&schema).map_err(io_err)?;

    let mut providers_seen = std::collections::HashSet::new();
    if let Some(providers) = &feed.providers {
        for p in providers {
            upsert_provider(
                &conn,
                &p.provider_id,
                p.display_name.as_deref().unwrap_or(&p.provider_id),
                p.pricing_url.as_deref(),
                p.website_url.as_deref(),
            )?;
            providers_seen.insert(p.provider_id.clone());
        }
    }

    let mut models = 0u64;
    let mut rates = 0u64;
    let mut skipped = 0u64;

    for m in &feed.models {
        if !is_inference_text_model(m) {
            skipped += 1;
            continue;
        }
        if !providers_seen.contains(&m.provider_id) {
            upsert_provider(&conn, &m.provider_id, &m.provider_id, None, None)?;
            providers_seen.insert(m.provider_id.clone());
        }

        let underlying = extract_underlying_revision(m.notes.as_deref(), m.model_family.as_deref());
        let api_model = m.model_id.clone();
        conn.execute(
            r#"INSERT OR REPLACE INTO model(
                 provider_id, model_id, display_name, model_family, underlying_revision,
                 api_model, status, context_tokens, released_at, effective_from, effective_to,
                 official_source_url, notes
               ) VALUES (?1,?2,?3,?4,?5,?6,?7,?8,?9,?10,NULL,?11,?12)"#,
            rusqlite::params![
                m.provider_id,
                m.model_id,
                m.display_name.as_deref().unwrap_or(&m.model_id),
                m.model_family,
                underlying,
                api_model,
                m.status.as_deref().unwrap_or("active"),
                m.context_window_tokens.map(|v| v as i64),
                m.released_at,
                m.effective_from,
                m.official_source_url,
                m.notes,
            ],
        )
        .map_err(io_err)?;
        models += 1;

        // Prefer structured time_pricing periods when present (DeepSeek peak/off-peak).
        if let Some(tp) = &m.time_pricing {
            if let Some(n) = insert_time_pricing(&conn, m, tp)? {
                rates += n;
                continue;
            }
        }

        if let Some(p) = &m.pricing {
            if p.input.is_some() && p.output.is_some() {
                insert_rate(
                    &conn,
                    &m.provider_id,
                    &m.model_id,
                    "standard",
                    "default",
                    p,
                    m.effective_from.as_deref(),
                    None,
                    true,
                    None,
                )?;
                rates += 1;
            }
        }

        // Also ingest calculation_default text charges from price_records when top-level pricing missing.
        for rec in &m.price_records {
            if let Some(n) = insert_from_price_record(&conn, m, rec)? {
                rates += n;
            }
        }
    }

    conn.execute(
        "INSERT OR REPLACE INTO pricing_meta(key,value) VALUES (?1,?2)",
        ["feed_url", FEED_URL],
    )
    .map_err(io_err)?;
    if let Some(v) = feed.generated_at {
        conn.execute(
            "INSERT OR REPLACE INTO pricing_meta(key,value) VALUES ('generated_at', ?1)",
            [v],
        )
        .map_err(io_err)?;
    }
    if let Some(v) = feed.last_verified_at {
        conn.execute(
            "INSERT OR REPLACE INTO pricing_meta(key,value) VALUES ('last_verified_at', ?1)",
            [v],
        )
        .map_err(io_err)?;
    }
    if let Some(v) = feed.dataset_version {
        conn.execute(
            "INSERT OR REPLACE INTO pricing_meta(key,value) VALUES ('dataset_version', ?1)",
            [v],
        )
        .map_err(io_err)?;
    }
    conn.execute(
        "INSERT OR REPLACE INTO pricing_meta(key,value) VALUES ('license', 'CC BY 4.0')",
        [],
    )
    .map_err(io_err)?;
    drop(conn);
    if db_path.exists() {
        fs::remove_file(db_path)?;
    }
    fs::rename(&tmp_path, db_path)?;

    Ok(SyncReport {
        db_path: db_path.to_path_buf(),
        models,
        rates,
        skipped_non_inference: skipped,
    })
}

pub fn sync_default() -> io::Result<SyncReport> {
    use std::sync::{Mutex, OnceLock};
    static LOCK: OnceLock<Mutex<()>> = OnceLock::new();
    let _guard = LOCK
        .get_or_init(|| Mutex::new(()))
        .lock()
        .map_err(|_| io::Error::new(io::ErrorKind::Other, "pricing sync lock poisoned"))?;
    sync_from_url(FEED_URL, default_db_path())
}

#[derive(Debug, Clone)]
pub struct SyncReport {
    pub db_path: std::path::PathBuf,
    pub models: u64,
    pub rates: u64,
    pub skipped_non_inference: u64,
}

fn is_inference_text_model(m: &FeedModel) -> bool {
    let status = m.status.as_deref().unwrap_or("active");
    if status != "active" {
        return false;
    }
    let id_l = m.model_id.to_ascii_lowercase();
    if id_l.contains("image")
        || id_l.contains("tts")
        || id_l.contains("whisper")
        || id_l.contains("embed")
        || id_l.contains("moderation")
    {
        return false;
    }
    if let Some(mod_in) = m.input_modality.as_deref() {
        if mod_in != "text" {
            return false;
        }
    }
    if let Some(cat) = m.model_category.as_deref() {
        let cat = cat.to_ascii_lowercase();
        if cat.contains("embed")
            || cat.contains("ocr")
            || cat.contains("tts")
            || cat.contains("image")
            || cat.contains("video")
            || cat.contains("document")
            || cat.contains("speech")
        {
            return false;
        }
    }
    // Must have text token prices somehow.
    if let Some(p) = &m.pricing {
        if p.input.is_some() && p.output.is_some() {
            return true;
        }
    }
    if m.time_pricing.is_some() {
        return true;
    }
    !m.price_records.is_empty()
}

fn extract_underlying_revision(notes: Option<&str>, family: Option<&str>) -> Option<String> {
    let notes = notes.unwrap_or("");
    // e.g. "served model version as DeepSeek-V4.1-Flash-1017"
    if let Some(idx) = notes.find("DeepSeek-V") {
        let slice = &notes[idx..];
        let end = slice.find([' ', ',', ';']).unwrap_or(slice.len().min(80));
        return Some(slice[..end].trim_end_matches('.').to_string());
    }
    if let Some(idx) = notes.find("equivalent to snapshot ") {
        let slice = &notes[idx + "equivalent to snapshot ".len()..];
        let end = slice
            .find(|c: char| c == ' ' || c == ',' || c == ';')
            .unwrap_or(slice.len().min(80));
        return Some(slice[..end].trim_end_matches('.').to_string());
    }
    family.map(str::to_string)
}

fn insert_time_pricing(conn: &Connection, m: &FeedModel, tp: &Value) -> io::Result<Option<u64>> {
    let periods = match tp.get("periods").and_then(|v| v.as_array()) {
        Some(p) if !p.is_empty() => p,
        _ => return Ok(None),
    };
    let mut n = 0u64;
    for period in periods {
        let period_id = period
            .get("id")
            .and_then(|v| v.as_str())
            .unwrap_or("default");
        let pricing = period.get("pricing").cloned().unwrap_or(Value::Null);
        let input = pricing.get("input").and_then(|v| v.as_f64());
        let output = pricing.get("output").and_then(|v| v.as_f64());
        let (Some(input), Some(output)) = (input, output) else {
            continue;
        };
        let cached = pricing.get("cached_input").and_then(|v| v.as_f64());
        let feed = FeedPricing {
            input: Some(input),
            output: Some(output),
            cached_input: cached,
            cache_write: None,
            batch_input: None,
            batch_output: None,
        };
        let is_default = period
            .get("is_default")
            .and_then(|v| v.as_bool())
            .unwrap_or(period_id == "peak" || period_id == "default");
        // Mark peak as calculation default for estimators when present.
        let is_calc = period_id == "peak" || (period_id != "off_peak" && is_default);
        let rate_from = tp
            .get("rate_effective_from")
            .and_then(|v| v.as_str())
            .or(m.effective_from.as_deref());
        insert_rate(
            conn,
            &m.provider_id,
            &m.model_id,
            "standard",
            period_id,
            &feed,
            rate_from,
            None,
            is_calc,
            None,
        )?;
        n += 1;
    }
    Ok(if n == 0 { None } else { Some(n) })
}

fn insert_from_price_record(
    conn: &Connection,
    m: &FeedModel,
    rec: &Value,
) -> io::Result<Option<u64>> {
    let mode = rec
        .get("processing_mode")
        .and_then(|v| v.as_str())
        .unwrap_or("standard");
    if mode != "standard" && mode != "batch" {
        return Ok(None);
    }
    let calc_default = rec
        .get("calculation_default")
        .and_then(|v| v.as_bool())
        .unwrap_or(false);
    let charges = match rec.get("charges").and_then(|v| v.as_array()) {
        Some(c) => c,
        None => return Ok(None),
    };
    let mut input = None;
    let mut output = None;
    let mut cached = None;
    let mut batch_in = None;
    let mut batch_out = None;
    for c in charges {
        let component = c.get("component").and_then(|v| v.as_str()).unwrap_or("");
        let modality = c.get("modality").and_then(|v| v.as_str()).unwrap_or("text");
        if modality != "text" {
            continue;
        }
        let amount = c.get("amount").and_then(|v| {
            v.as_f64()
                .or_else(|| v.as_str().and_then(|s| s.parse().ok()))
        });
        let Some(amount) = amount else { continue };
        match component {
            "input" => input = Some(amount),
            "output" => output = Some(amount),
            "cached_input" => cached = Some(amount),
            "batch_input" => batch_in = Some(amount),
            "batch_output" => batch_out = Some(amount),
            _ => {}
        }
    }
    let (Some(input), Some(output)) = (input, output) else {
        return Ok(None);
    };
    let feed = FeedPricing {
        input: Some(input),
        output: Some(output),
        cached_input: cached,
        cache_write: None,
        batch_input: batch_in.or(if mode == "batch" { Some(input) } else { None }),
        batch_output: batch_out.or(if mode == "batch" { Some(output) } else { None }),
    };
    let from = rec.get("effective_from").and_then(|v| v.as_str());
    let until = rec.get("effective_until").and_then(|v| v.as_str());
    insert_rate(
        conn,
        &m.provider_id,
        &m.model_id,
        mode,
        "default",
        &feed,
        from.or(m.effective_from.as_deref()),
        until,
        calc_default || mode == "standard",
        rec.get("checked_at").and_then(|v| v.as_str()),
    )?;
    Ok(Some(1))
}

fn insert_rate(
    conn: &Connection,
    provider_id: &str,
    model_id: &str,
    mode: &str,
    period_id: &str,
    p: &FeedPricing,
    from: Option<&str>,
    to: Option<&str>,
    is_default: bool,
    verified: Option<&str>,
) -> io::Result<()> {
    conn.execute(
        r#"INSERT INTO price_rate(
             provider_id, model_id, processing_mode, period_id, currency, unit,
             input_usd_per_mtok, output_usd_per_mtok, cached_input_usd_per_mtok,
             cache_write_usd_per_mtok, batch_input_usd_per_mtok, batch_output_usd_per_mtok,
             effective_from, effective_to, is_calculation_default, last_verified_at
           ) VALUES (?1,?2,?3,?4,'USD','1M tokens',?5,?6,?7,?8,?9,?10,?11,?12,?13,?14)"#,
        rusqlite::params![
            provider_id,
            model_id,
            mode,
            period_id,
            p.input,
            p.output,
            p.cached_input,
            p.cache_write,
            p.batch_input,
            p.batch_output,
            from,
            to,
            if is_default { 1 } else { 0 },
            verified,
        ],
    )
    .map_err(io_err)?;
    Ok(())
}

fn upsert_provider(
    conn: &Connection,
    provider_id: &str,
    display: &str,
    pricing_url: Option<&str>,
    website_url: Option<&str>,
) -> io::Result<()> {
    let endpoint = Endpoint::from_feed_provider(provider_id);
    let (source, region, alias) = match endpoint {
        Some(ep) => (
            ep.source().as_str(),
            ep.region().as_str(),
            Some(ep.as_str()),
        ),
        None => ("lab", "global", None),
    };
    conn.execute(
        r#"INSERT OR REPLACE INTO provider(
             provider_id, display_name, endpoint_alias, source_kind, region,
             pricing_url, website_url, inference_only
           ) VALUES (?1,?2,?3,?4,?5,?6,?7,1)"#,
        rusqlite::params![
            provider_id,
            display,
            alias,
            source,
            region,
            pricing_url,
            website_url,
        ],
    )
    .map_err(io_err)?;
    Ok(())
}

fn io_err(err: impl std::fmt::Display) -> io::Error {
    io::Error::new(io::ErrorKind::Other, err.to_string())
}
