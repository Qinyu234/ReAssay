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
-- 工具→fs 归属（解释面；运行时核心写 `<state>/maps/tool_fs.tsv`，形状对齐本表）
CREATE TABLE IF NOT EXISTS tool_fs_map (
    id BIGSERIAL PRIMARY KEY,
    tool TEXT NOT NULL,
    argv_digest TEXT NOT NULL,
    seq BIGINT NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_tool_fs_seq ON tool_fs_map(seq);
-- 读历史：对 log_record 现场拼 SELECT（DQL）；不设预设查询场景。
