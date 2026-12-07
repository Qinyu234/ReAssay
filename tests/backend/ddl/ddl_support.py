"""Suite A support library: DDL extraction, seed helpers, reference Git trees.

This module is imported by `conftest.py` and the tests via an explicit, uniquely
named module (`ddl_support`) rather than a second `conftest` import, so the two
suites under `tests/backend/` can never shadow each other's helpers.

Everything here is derived from `docs/engineering/schema_and_contracts.md` and nothing else.
"""

from __future__ import annotations

import hashlib
import json
import re
import sqlite3
from dataclasses import dataclass, field
from typing import Any, Iterable

import git_tree

FENCE = "`" * 3

# Pinned: the document currently carries exactly seven ```sql blocks.
# 0 PRAGMAs | 1 meta_* | 2 file_*/snapshots/branches/tx_log | 3 context_*
# 4 run state | 5 trace_* | 6 triggers & indexes
EXPECTED_BLOCK_COUNT = 7

_FENCE_RE = re.compile(
    r"^[ \t]*" + re.escape(FENCE) + r"sql[ \t]*\r?\n(.*?)^[ \t]*" + re.escape(FENCE),
    re.S | re.M,
)


@dataclass(frozen=True)
class DdlBlock:
    """One ```sql block, in document order."""

    index: int
    first_line_no: int  # 1-based line number of the first SQL line
    text: str

    def __str__(self) -> str:  # pragma: no cover - debugging aid
        return f"<DdlBlock #{self.index} @line {self.first_line_no}>"


def extract_sql_blocks(markdown: str) -> list[DdlBlock]:
    """Extract every ```sql fenced block, preserving document order."""
    blocks: list[DdlBlock] = []
    for match in _FENCE_RE.finditer(markdown):
        body = match.group(1)
        first_line_no = markdown[: match.start(1)].count("\n") + 1
        blocks.append(DdlBlock(index=len(blocks), first_line_no=first_line_no, text=body))
    return blocks


def apply_all(con: sqlite3.Connection, blocks: Iterable[DdlBlock]) -> None:
    """Execute every block in document order on ``con``."""
    for block in blocks:
        con.executescript(block.text)


# --------------------------------------------------------------------------- #
# Object census helpers
# --------------------------------------------------------------------------- #

def table_names(con: sqlite3.Connection) -> list[str]:
    rows = con.execute(
        "SELECT name FROM sqlite_master WHERE type='table' "
        "AND name NOT LIKE 'sqlite_%' ORDER BY name"
    ).fetchall()
    return [r[0] for r in rows]


def trigger_names(con: sqlite3.Connection) -> list[str]:
    rows = con.execute(
        "SELECT name FROM sqlite_master WHERE type='trigger' ORDER BY name"
    ).fetchall()
    return [r[0] for r in rows]


def explicit_index_names(con: sqlite3.Connection) -> list[str]:
    """Indexes the DDL actually declares (excludes sqlite_autoindex_*)."""
    rows = con.execute(
        "SELECT name FROM sqlite_master WHERE type='index' AND sql IS NOT NULL ORDER BY name"
    ).fetchall()
    return [r[0] for r in rows]


def count(con: sqlite3.Connection, table: str) -> int:
    return int(con.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0])  # noqa: S608


# --------------------------------------------------------------------------- #
# Hashing helpers
# --------------------------------------------------------------------------- #

def sha256_bytes(*parts: bytes) -> bytes:
    h = hashlib.sha256()
    for part in parts:
        h.update(part)
    return h.digest()


def tree_sha(entries: dict[str, dict[str, Any]]) -> bytes:
    """32-byte `file_trees.tree_sha256` for ``entries``.

    Pinned reading of `schema_and_contracts.md` §1.2: "entries_json MUST be
    emitted with keys sorted by Git's tree-entry rule ... and tree_sha256 is
    computed over exactly those bytes" — i.e. sha256 over the canonical
    `entries_json` byte string (see git_tree.tree_sha256).
    """
    return git_tree.tree_sha256(entries)


def empty_tree_sha() -> bytes:
    return tree_sha({})


# --------------------------------------------------------------------------- #
# Seed helpers — the minimal valid world
# --------------------------------------------------------------------------- #

@dataclass
class World:
    """Identifiers for one minimally-valid, fully-linked world."""

    wp_id: str = "wp-0001"
    tree_sha256: bytes = field(default_factory=empty_tree_sha)
    snap_id: str = "snap-0001"
    branch_id: str = "branch-0001"
    preset_id: str = "preset-0001"
    endpoint_id: str = "endpoint-0001"
    grant_id: str = "grant-0001"
    context_id: str = "ctx-0001"
    session_id: str = "session-0001"
    turn_id: str = "turn-0001"
    token_sha256: bytes = field(default_factory=lambda: sha256_bytes(b"turn-token-1"))
    principal_id: str = "principal-0001"
    _hlc: int = 0

    def next_hlc(self) -> tuple[int, int]:
        """A distinct (wall_ms, counter) pair per call (tx_log is UNIQUE on it)."""
        self._hlc += 1
        return (1_700_000_000_000 + self._hlc, self._hlc)


def seed_tree(con: sqlite3.Connection,
              entries: dict[str, dict[str, Any]] | None = None) -> bytes:
    entries = entries or {}
    sha = tree_sha(entries)
    con.execute(
        "INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)",
        (sha, git_tree.canonical_entries_json(entries)),
    )
    return sha


def seed_workspace(
    con: sqlite3.Connection,
    wp_id: str = "wp-0001",
    *,
    name: str | None = None,
    is_private: int = 1,
    workspace_kind: str = "standard",
) -> str:
    con.execute(
        "INSERT INTO meta_workspaces (wp_id, name, workspace_kind, is_private, boxfile_toml,"
        " created_hlc_wall_ms, created_hlc_counter) VALUES (?,?,?,?,?,?,?)",
        (wp_id, name or f"workspace-{wp_id}", workspace_kind, is_private, "", 1, 0),
    )
    return wp_id


def seed_root(
    con: sqlite3.Connection,
    wp_id: str = "wp-0001",
    mount_path: str = "project_name/fs_1",
    host_path: str = "C:/reassay/host/fs_1",
    *,
    mount_mode: str = "live",
) -> tuple[str, str]:
    con.execute(
        "INSERT INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)"
        " VALUES (?,?,?,?)",
        (wp_id, mount_path, host_path, mount_mode),
    )
    return (wp_id, mount_path)


def seed_snapshot(
    con: sqlite3.Connection,
    wp_id: str,
    snap_id: str,
    root_tree_sha256: bytes,
    *,
    parent_snap_id: str | None = None,
    hlc_wall_ms: int = 1,
    hlc_counter: int = 0,
) -> str:
    con.execute(
        "INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256,"
        " hlc_wall_ms, hlc_counter) VALUES (?,?,?,?,?,?)",
        (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter),
    )
    return snap_id


def seed_branch(
    con: sqlite3.Connection,
    wp_id: str,
    branch_id: str,
    fork_snap_id: str,
    head_snap_id: str,
    *,
    parent_branch_id: str | None = None,
    version_seq: int = 0,
) -> str:
    con.execute(
        "INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id,"
        " head_snap_id, version_seq) VALUES (?,?,?,?,?,?)",
        (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq),
    )
    return branch_id


def seed_preset(con: sqlite3.Connection, preset_id: str = "preset-0001") -> str:
    con.execute(
        "INSERT INTO meta_presets (preset_id, name, system_prompt, tool_defs_json,"
        " edit_lowering_adapter, created_at_ms) VALUES (?,?,?,?,?,?)",
        (preset_id, f"preset-name-{preset_id}", "you are reassay", "[]", "apply_patch_v1", 1),
    )
    return preset_id


def seed_endpoint(
    con: sqlite3.Connection,
    endpoint_id: str = "endpoint-0001",
    *,
    wire_protocol: str = "openai_chat",
    data_tier: str = "private_approved",
    enabled: int = 1,
) -> str:
    con.execute(
        "INSERT INTO meta_endpoints (endpoint_id, wire_protocol, base_url, data_tier,"
        " secret_ref, enabled) VALUES (?,?,?,?,?,?)",
        (endpoint_id, wire_protocol, "http://127.0.0.1:11454/v1", data_tier, None, enabled),
    )
    return endpoint_id


def seed_grant(
    con: sqlite3.Connection,
    grant_id: str = "grant-0001",
    *,
    parent_grant_id: str | None = None,
    wp_scopes: dict[str, Any] | None = None,
    max_depth: int = 1,
    net_domains: list[str] | None = None,
) -> str:
    con.execute(
        "INSERT INTO session_grants (grant_id, parent_grant_id, allowed_ops_json,"
        " exempt_exec_json, wp_scopes_json, net_domains_json, allowed_endpoints_json,"
        " allowed_apps_json, secret_refs_json, max_depth)"
        " VALUES (?,?,?,?,?,?,?,?,?,?)",
        (
            grant_id,
            parent_grant_id,
            '["fs_stat","fs_cat","context.append","context.send"]',
            "[]",
            json.dumps(wp_scopes if wp_scopes is not None
                       else {"wp-0001": {"mode": "RO", "path_prefixes": ["."]}}),
            json.dumps(net_domains or []),
            "[]",
            "[]",
            "[]",
            max_depth,
        ),
    )
    return grant_id


def seed_context(
    con: sqlite3.Connection,
    context_id: str = "ctx-0001",
    *,
    preset_id: str = "preset-0001",
    archived: int = 0,
    tainted_private: int = 0,
) -> str:
    con.execute(
        "INSERT INTO context_streams (context_id, preset_id, archived, tainted_private)"
        " VALUES (?,?,?,?)",
        (context_id, preset_id, archived, tainted_private),
    )
    return context_id


def seed_session(
    con: sqlite3.Connection,
    session_id: str = "session-0001",
    *,
    wp_id: str = "wp-0001",
    context_id: str = "ctx-0001",
    branch_id: str = "branch-0001",
    grant_id: str = "grant-0001",
    wait_state: str = "Ready",
    tainted_private: int = 0,
    parent_session_id: str | None = None,
) -> str:
    con.execute(
        "INSERT INTO sessions (session_id, parent_session_id, concurrency_mode,"
        " task_contract_json, wp_id, active_context_id, branch_id, grant_id,"
        " tainted_private, wait_state, active_turn_id, wait_reason_json, model_spec_json)"
        " VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)",
        (
            session_id,
            parent_session_id,
            "reversible_first",
            None,
            wp_id,
            context_id,
            branch_id,
            grant_id,
            tainted_private,
            wait_state,
            None,
            None,
            '{"provider":"deepseek","endpoint_id":"endpoint-0001","model_id":"deepseek-chat"}',
        ),
    )
    return session_id


def seed_turn_token(
    con: sqlite3.Connection,
    *,
    token_sha256: bytes,
    session_id: str = "session-0001",
    grant_id: str = "grant-0001",
    turn_id: str = "turn-0001",
    principal_id: str = "principal-0001",
    expires_at_ms: int = 9_999_999_999_999,
    revoked: int = 0,
) -> bytes:
    con.execute(
        "INSERT INTO turn_tokens (token_sha256, principal_id, session_id, grant_id,"
        " turn_id, expires_at_ms, revoked) VALUES (?,?,?,?,?,?,?)",
        (token_sha256, principal_id, session_id, grant_id, turn_id, expires_at_ms, revoked),
    )
    return token_sha256


def seed_context_event(
    con: sqlite3.Connection,
    context_id: str = "ctx-0001",
    seq: int = 1,
    *,
    role: str = "user",
    idempotency_key: str | None = None,
    hlc: tuple[int, int] = (1, 0),
) -> int:
    con.execute(
        "INSERT INTO context_events (context_id, seq, writer_principal, role,"
        " project_instr_refs_json, canonical_blocks_json, provider_opaque_blocks_json,"
        " idempotency_key, hlc_wall_ms, hlc_counter) VALUES (?,?,?,?,?,?,?,?,?,?)",
        (
            context_id,
            seq,
            "principal-0001",
            role,
            "[]",
            '[{"kind":"text","text":"hello"}]',
            "[]",
            idempotency_key,
            hlc[0],
            hlc[1],
        ),
    )
    return seq


def seed_tx(
    con: sqlite3.Connection,
    world: World,
    *,
    base_snap_id: str | None = None,
    new_snap_id: str | None = None,
    is_reversible: int = 1,
    descriptor_json: str | None = None,
    hlc: tuple[int, int] | None = None,
) -> int:
    base = base_snap_id or world.snap_id
    new = new_snap_id or world.snap_id
    if is_reversible == 0 and descriptor_json is None:
        descriptor_json = '{"why":"irreversible"}'
    wall_ms, counter = hlc or world.next_hlc()
    cur = con.execute(
        "INSERT INTO tx_log (wp_id, branch_id, base_snap_id, new_snap_id, writer_principal,"
        " descriptor_json, is_reversible, hlc_wall_ms, hlc_counter)"
        " VALUES (?,?,?,?,?,?,?,?,?)",
        (world.wp_id, world.branch_id, base, new, world.principal_id, descriptor_json,
         is_reversible, wall_ms, counter),
    )
    return int(cur.lastrowid)


def seed_reservation(
    con: sqlite3.Connection,
    *,
    reservation_id: str,
    context_id: str = "ctx-0001",
    expected_seq: int = 1,
    idempotency_key: str = "idem-1",
    payload_jcs_sha256: str | None = "a" * 64,
    principal_id: str = "principal-0001",
    endpoint_id: str = "endpoint-0001",
    status: str = "IN_FLIGHT",
    created_at_ms: int = 1,
    expires_at_ms: int = 9_999_999_999_999,
) -> str:
    con.execute(
        "INSERT INTO context_send_reservations (reservation_id, context_id, expected_seq,"
        " idempotency_key, payload_jcs_sha256, principal_id, endpoint_id, status,"
        " created_at_ms, expires_at_ms) VALUES (?,?,?,?,?,?,?,?,?,?)",
        (reservation_id, context_id, expected_seq, idempotency_key, payload_jcs_sha256,
         principal_id, endpoint_id, status, created_at_ms, expires_at_ms),
    )
    return reservation_id


def seed_exec_ticket(
    con: sqlite3.Connection,
    *,
    ticket_id: str = "ticket-0001",
    token_sha256: bytes | None = None,
    grant_id: str = "grant-0001",
    turn_id: str = "turn-0001",
    op: str = "context.send",
    args_sha256: bytes | None = None,
    expires_at_ms: int = 9_999_999_999_999,
    consumed: int = 0,
) -> str:
    con.execute(
        "INSERT INTO exec_tickets (ticket_id, token_sha256, grant_id, turn_id, op,"
        " args_sha256, expires_at_ms, consumed) VALUES (?,?,?,?,?,?,?,?)",
        (
            ticket_id,
            token_sha256 if token_sha256 is not None else sha256_bytes(b"turn-token-1"),
            grant_id,
            turn_id,
            op,
            args_sha256 if args_sha256 is not None else sha256_bytes(b'{"path":"a"}'),
            expires_at_ms,
            consumed,
        ),
    )
    return ticket_id


def seed_span_start(
    con: sqlite3.Connection,
    *,
    trace_id: str = "1" * 32,
    span_id: str = "1" * 16,
    name: str = "context.send",
    kind: str = "INTERNAL",
    parent_span_id: str | None = None,
    session_id: str | None = "session-0001",
    hlc: tuple[int, int] = (1, 0),
) -> str:
    con.execute(
        "INSERT INTO trace_span_starts (trace_id, span_id, parent_span_id, name, kind,"
        " start_time_ns, hlc_wall_ms, hlc_counter, session_id, attributes_json)"
        " VALUES (?,?,?,?,?,?,?,?,?,?)",
        (trace_id, span_id, parent_span_id, name, kind, 1, hlc[0], hlc[1], session_id, "{}"),
    )
    return span_id


def seed_span_end(con: sqlite3.Connection, *, span_id: str = "1" * 16,
                  status_code: str = "OK", hlc: tuple[int, int] = (2, 0)) -> str:
    con.execute(
        "INSERT INTO trace_span_ends (span_id, end_time_ns, hlc_wall_ms, hlc_counter,"
        " status_code, attributes_json) VALUES (?,?,?,?,?,?)",
        (span_id, 2, hlc[0], hlc[1], status_code, "{}"),
    )
    return span_id


def seed_span_event(con: sqlite3.Connection, *, span_id: str = "1" * 16,
                    name: str = "state.waiting_human",
                    hlc: tuple[int, int] = (3, 0)) -> int:
    cur = con.execute(
        "INSERT INTO trace_span_events (span_id, name, time_ns, hlc_wall_ms, hlc_counter,"
        " attributes_json) VALUES (?,?,?,?,?,?)",
        (span_id, name, 3, hlc[0], hlc[1], "{}"),
    )
    return int(cur.lastrowid)


def seed_world(con: sqlite3.Connection, **overrides: Any) -> World:
    """Seed one minimally valid, fully-linked world and return its identifiers."""
    world = World(**overrides)
    seed_workspace(con, world.wp_id)
    seed_root(con, world.wp_id)
    seed_tree(con, {})
    seed_snapshot(con, world.wp_id, world.snap_id, world.tree_sha256)
    seed_branch(con, world.wp_id, world.branch_id, world.snap_id, world.snap_id)
    seed_preset(con, world.preset_id)
    seed_endpoint(con, world.endpoint_id)
    seed_grant(con, world.grant_id)
    seed_context(con, world.context_id, preset_id=world.preset_id)
    seed_session(
        con,
        world.session_id,
        wp_id=world.wp_id,
        context_id=world.context_id,
        branch_id=world.branch_id,
        grant_id=world.grant_id,
    )
    return world
