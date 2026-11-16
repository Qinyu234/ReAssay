-- ReAssay SQL world (sqlite) — source of truth for migrate (ADR-0027)
CREATE TABLE IF NOT EXISTS log_record (
    seq INTEGER PRIMARY KEY AUTOINCREMENT,
    kind TEXT NOT NULL CHECK (kind IN ('instruction','event','denial')),
    project_id TEXT,
    body_json TEXT NOT NULL,
    ts TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE TABLE IF NOT EXISTS profile_meta (
    key TEXT PRIMARY KEY,
    value_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS profile_trait (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    score REAL,
    evidence_json TEXT NOT NULL DEFAULT '{}',
    updated_at_seq INTEGER
);
CREATE INDEX IF NOT EXISTS idx_log_project ON log_record(project_id);
-- 工具→fs 归属（解释面；运行时核心写 `<state>/maps/tool_fs.tsv`，形状对齐本表）
CREATE TABLE IF NOT EXISTS tool_fs_map (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tool TEXT NOT NULL,
    argv_digest TEXT NOT NULL,
    seq INTEGER NOT NULL,
    recorded_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE INDEX IF NOT EXISTS idx_tool_fs_seq ON tool_fs_map(seq);
-- 读历史：对 log_record 现场拼 SELECT（DQL）；不设预设查询场景。
