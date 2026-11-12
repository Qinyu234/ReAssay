-- Inference-only LLM API pricing (ADR-0021).
-- Authoritative feed: AICostBudget ai-api-pricing-data (CC BY 4.0).
-- Units in rate tables: USD microdollar per 1M tokens (1 USD = 1_000_000);
-- also store centi_usd_per_mtok (= USD * 100) for legacy estimators.

PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS pricing_meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS provider (
  provider_id TEXT PRIMARY KEY,           -- feed id, e.g. deepseek / alibaba-qwen
  display_name TEXT NOT NULL,
  endpoint_alias TEXT,                    -- reassay Endpoint wire id when known
  source_kind TEXT NOT NULL CHECK (source_kind IN ('lab','platform')),
  region TEXT NOT NULL CHECK (region IN ('us','cn','global')),
  pricing_url TEXT,
  website_url TEXT,
  inference_only INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS model (
  provider_id TEXT NOT NULL REFERENCES provider(provider_id),
  model_id TEXT NOT NULL,                 -- API / feed id (e.g. deepseek-flash)
  display_name TEXT NOT NULL,
  model_family TEXT,                      -- e.g. DeepSeek V4.1
  underlying_revision TEXT,               -- e.g. DeepSeek-V4.1-Flash-1017
  api_model TEXT NOT NULL,                -- string sent on the wire
  status TEXT NOT NULL,                   -- active|retired|…
  context_tokens INTEGER,
  released_at TEXT,                       -- ISO date
  effective_from TEXT,                    -- model row / identity window
  effective_to TEXT,
  official_source_url TEXT,
  notes TEXT,
  PRIMARY KEY (provider_id, model_id)
);

-- One billing row: processing mode × period × validity window.
CREATE TABLE IF NOT EXISTS price_rate (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  provider_id TEXT NOT NULL,
  model_id TEXT NOT NULL,
  processing_mode TEXT NOT NULL DEFAULT 'standard', -- standard|batch|…
  period_id TEXT NOT NULL DEFAULT 'default',        -- peak|off_peak|default
  currency TEXT NOT NULL DEFAULT 'USD',
  unit TEXT NOT NULL DEFAULT '1M tokens',
  input_usd_per_mtok REAL,
  output_usd_per_mtok REAL,
  cached_input_usd_per_mtok REAL,
  cache_write_usd_per_mtok REAL,
  batch_input_usd_per_mtok REAL,
  batch_output_usd_per_mtok REAL,
  effective_from TEXT,                    -- ISO8601; NULL = unknown
  effective_to TEXT,                      -- NULL = open-ended
  is_calculation_default INTEGER NOT NULL DEFAULT 1,
  last_verified_at TEXT,
  FOREIGN KEY (provider_id, model_id) REFERENCES model(provider_id, model_id)
);

CREATE INDEX IF NOT EXISTS idx_price_model ON price_rate(provider_id, model_id);
CREATE INDEX IF NOT EXISTS idx_price_window ON price_rate(effective_from, effective_to);
