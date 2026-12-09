-- Metadata schema. Record tables are append-only; triggers enforce it.

CREATE TABLE IF NOT EXISTS traces (
  trace_id        BLOB PRIMARY KEY,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  instruction     TEXT NOT NULL,
  principal       TEXT NOT NULL,
  input_snapshot  BLOB,
  output_snapshot BLOB,
  status          TEXT NOT NULL CHECK (status IN ('ok','rejected','failed')),
  error_code      TEXT,
  UNIQUE (hlc_wall_ms, hlc_counter)
);

CREATE TABLE IF NOT EXISTS snapshots (
  snapshot_id  BLOB PRIMARY KEY,
  workspace_id        TEXT NOT NULL,
  parent       BLOB,
  root_tree    BLOB NOT NULL,
  hlc_wall_ms  INTEGER NOT NULL,
  hlc_counter  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS trees (
  tree_id      BLOB PRIMARY KEY,
  entries_json TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS blobs (
  blob_id     BLOB PRIMARY KEY,
  raw_size    INTEGER NOT NULL,
  stored_size INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS workspaces (
  workspace_id               TEXT PRIMARY KEY,
  name                TEXT NOT NULL UNIQUE,
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS mounts (
  workspace_id       TEXT NOT NULL REFERENCES workspaces(workspace_id),
  mount_path  TEXT NOT NULL,
  source_root TEXT NOT NULL,
  snapshot_id BLOB,
  PRIMARY KEY (workspace_id, mount_path)
);

CREATE TABLE IF NOT EXISTS grants (
  grant_id    BLOB PRIMARY KEY,
  principal   TEXT NOT NULL,
  scope_json  TEXT NOT NULL,
  exec_allow  TEXT NOT NULL DEFAULT '[]',
  exec_deny   TEXT NOT NULL DEFAULT '[]',
  hlc_wall_ms INTEGER NOT NULL,
  hlc_counter INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS claims (
  scope       TEXT PRIMARY KEY,
  principal   TEXT NOT NULL,
  expected    BLOB NOT NULL,
  hlc_wall_ms INTEGER NOT NULL,
  hlc_counter INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
  session_id          TEXT PRIMARY KEY,
  model               TEXT NOT NULL,
  archived            INTEGER NOT NULL DEFAULT 0,
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS session_messages (
  session_id TEXT NOT NULL REFERENCES sessions(session_id),
  seq        INTEGER NOT NULL,
  role       TEXT NOT NULL,
  payload    TEXT NOT NULL,
  PRIMARY KEY (session_id, seq)
);

CREATE TABLE IF NOT EXISTS contexts (
  context_id TEXT PRIMARY KEY,
  model_spec TEXT NOT NULL,
  archived   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS context_events (
  context_id TEXT NOT NULL REFERENCES contexts(context_id),
  seq        INTEGER NOT NULL,
  kind       TEXT NOT NULL,
  payload    TEXT NOT NULL,
  PRIMARY KEY (context_id, seq)
);

CREATE TRIGGER IF NOT EXISTS traces_no_update BEFORE UPDATE ON traces
BEGIN SELECT RAISE(ABORT, 'traces is append-only'); END;

CREATE TRIGGER IF NOT EXISTS traces_no_delete BEFORE DELETE ON traces
BEGIN SELECT RAISE(ABORT, 'traces is append-only'); END;

CREATE TRIGGER IF NOT EXISTS snapshots_no_update BEFORE UPDATE ON snapshots
BEGIN SELECT RAISE(ABORT, 'snapshots is append-only'); END;

CREATE TRIGGER IF NOT EXISTS snapshots_no_delete BEFORE DELETE ON snapshots
BEGIN SELECT RAISE(ABORT, 'snapshots is append-only'); END;

CREATE TRIGGER IF NOT EXISTS grants_no_update BEFORE UPDATE ON grants
BEGIN SELECT RAISE(ABORT, 'grants is append-only'); END;

CREATE TRIGGER IF NOT EXISTS grants_no_delete BEFORE DELETE ON grants
BEGIN SELECT RAISE(ABORT, 'grants is append-only'); END;

CREATE TRIGGER IF NOT EXISTS session_messages_no_update BEFORE UPDATE ON session_messages
BEGIN SELECT RAISE(ABORT, 'session_messages is append-only'); END;

CREATE TRIGGER IF NOT EXISTS session_messages_no_delete BEFORE DELETE ON session_messages
BEGIN SELECT RAISE(ABORT, 'session_messages is append-only'); END;

CREATE TRIGGER IF NOT EXISTS context_events_no_update BEFORE UPDATE ON context_events
BEGIN SELECT RAISE(ABORT, 'context_events is append-only'); END;

CREATE TRIGGER IF NOT EXISTS context_events_no_delete BEFORE DELETE ON context_events
BEGIN SELECT RAISE(ABORT, 'context_events is append-only'); END;
