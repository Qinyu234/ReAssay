-- ReAssay SQL world (postgresql) — source of truth for migrate (ADR-0027)
CREATE TABLE IF NOT EXISTS log_record (
    seq BIGSERIAL PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('instruction','event','denial')),
    project_id TEXT,
    body_json JSONB NOT NULL,
    ts TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS profile_meta (
    key TEXT PRIMARY KEY,
    value_json JSONB NOT NULL
);
CREATE TABLE IF NOT EXISTS profile_trait (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    score DOUBLE PRECISION,
    evidence_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at_seq BIGINT
);
CREATE INDEX IF NOT EXISTS idx_log_project ON log_record(project_id);
-- 读历史：对 log_record 现场拼 SELECT（DQL）；不设预设查询场景。
