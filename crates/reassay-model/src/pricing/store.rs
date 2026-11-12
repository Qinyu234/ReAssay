//! Load inference rates from `data/model/pricing/pricing.sqlite`.

use super::endpoint::{ApiKind, Endpoint};
use super::ModelRate;
use rusqlite::Connection;
use std::io;
use std::path::{Path, PathBuf};

pub fn default_db_path() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../data/model/pricing/pricing.sqlite")
}

pub fn schema_path() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../data/model/pricing/schema.sql")
}

pub fn open_db(path: impl AsRef<Path>) -> io::Result<Connection> {
    let path = path.as_ref();
    if !path.exists() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!(
                "pricing db missing at {}; run: cargo run -p reassay-model -- pricing-sync",
                path.display()
            ),
        ));
    }
    Connection::open(path).map_err(io_err)
}

/// Active standard rates for greedy / catalog (prefer peak over off_peak).
pub fn load_catalog(conn: &Connection) -> io::Result<Vec<ModelRate>> {
    let mut stmt = conn
        .prepare(
            r#"
            SELECT
              m.provider_id,
              m.model_id,
              m.display_name,
              m.model_family,
              m.underlying_revision,
              m.api_model,
              COALESCE(m.context_tokens, 128000),
              m.effective_from,
              m.effective_to,
              p.endpoint_alias,
              r.processing_mode,
              r.period_id,
              r.input_usd_per_mtok,
              r.output_usd_per_mtok,
              r.cached_input_usd_per_mtok,
              r.batch_input_usd_per_mtok,
              r.batch_output_usd_per_mtok,
              r.effective_from,
              r.effective_to
            FROM model m
            JOIN provider p ON p.provider_id = m.provider_id
            JOIN price_rate r ON r.provider_id = m.provider_id AND r.model_id = m.model_id
            WHERE m.status = 'active'
              AND r.processing_mode = 'standard'
              AND r.input_usd_per_mtok IS NOT NULL
              AND r.output_usd_per_mtok IS NOT NULL
              AND r.is_calculation_default = 1
            ORDER BY m.provider_id, m.model_id,
              CASE r.period_id WHEN 'peak' THEN 0 WHEN 'default' THEN 1 ELSE 2 END
            "#,
        )
        .map_err(io_err)?;

    let mut out = Vec::new();
    let mut seen = std::collections::HashSet::new();
    let mut rows = stmt.query([]).map_err(io_err)?;
    while let Some(row) = rows.next().map_err(io_err)? {
        let provider_id: String = row.get(0).map_err(io_err)?;
        let model_id: String = row.get(1).map_err(io_err)?;
        let key = format!("{provider_id}/{model_id}");
        if !seen.insert(key) {
            continue;
        }
        let endpoint_alias: Option<String> = row.get(9).map_err(io_err)?;
        let endpoint = endpoint_alias
            .as_deref()
            .and_then(Endpoint::parse)
            .or_else(|| Endpoint::from_feed_provider(&provider_id));
        let Some(endpoint) = endpoint else {
            continue;
        };
        let input: f64 = row.get(12).map_err(io_err)?;
        let output: f64 = row.get(13).map_err(io_err)?;
        let cached: Option<f64> = row.get(14).map_err(io_err)?;
        let batch_in: Option<f64> = row.get(15).map_err(io_err)?;
        let batch_out: Option<f64> = row.get(16).map_err(io_err)?;
        let display_name: String = row.get(2).map_err(io_err)?;
        let api_model: String = row.get(5).map_err(io_err)?;
        out.push(ModelRate {
            endpoint,
            id: if provider_id == "alibaba-qwen" {
                format!("bailian/{model_id}")
            } else {
                model_id.clone()
            },
            api_model,
            display_name,
            model_family: row.get(3).map_err(io_err)?,
            underlying_revision: row.get(4).map_err(io_err)?,
            api: ApiKind::for_endpoint(endpoint),
            input_cent_per_mtok: usd_to_centi(input),
            output_cent_per_mtok: usd_to_centi(output),
            cached_input_cent_per_mtok: cached.map(usd_to_centi),
            batch_input_cent_per_mtok: batch_in.map(usd_to_centi),
            batch_output_cent_per_mtok: batch_out.map(usd_to_centi),
            context_tokens: row.get::<_, i64>(6).map_err(io_err)? as u32,
            processing_mode: row.get(10).map_err(io_err)?,
            period_id: row.get(11).map_err(io_err)?,
            model_effective_from: row.get(7).map_err(io_err)?,
            model_effective_to: row.get(8).map_err(io_err)?,
            rate_effective_from: row.get(17).map_err(io_err)?,
            rate_effective_to: row.get(18).map_err(io_err)?,
            feed_provider_id: provider_id,
            feed_model_id: model_id,
        });
    }
    Ok(out)
}

fn usd_to_centi(usd: f64) -> u32 {
    (usd * 100.0).round().max(0.0) as u32
}

fn io_err(err: impl std::fmt::Display) -> io::Error {
    io::Error::new(io::ErrorKind::Other, err.to_string())
}
