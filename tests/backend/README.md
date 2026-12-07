# ReAssay backend contract suites

Black-box, language-agnostic tests for the **spec**, not the implementation.
Nothing here imports `backend/`, `app/` or any other source tree — if the backend
is rewritten in another language tomorrow, these suites still describe the
contract.

Two independent suites:

| Suite | Path | Needs | What it pins |
|---|---|---|---|
| **A — DDL invariants** | `ddl/` | nothing but Python 3 + `pytest` | The SQL law in `docs/engineering/schema_and_contracts.md`, executed on in-memory SQLite |
| **B — RPC conformance** | `rpc/` | a `reassayd` binary | The wire port in `docs/engineering/api_contract.md` |

## Running

```powershell
python -m pip install pytest
python -m pytest tests/backend -v
```

- **Suite A always runs.** It needs no backend at all: it extracts the ```sql
  blocks from the DDL law and pins their behaviour.
- **Suite B is green-but-armed.** With no daemon binary every test is collected
  and **skipped**, with a reason naming how to arm it. It never silently passes.

Arming Suite B (explicit opt-in — discovery alone does **not** run tests):

```powershell
# preferred: point at the build under test
$env:REASSAYD = "D:\ReAssay\backend\cmd\reassayd\reassayd.exe"
python -m pytest tests/backend/rpc -v

# or: auto-discover a binary already on disk (e.g. backend/reassayd.exe)
$env:REASSAY_SUITE_B = "1"
python -m pytest tests/backend/rpc -v
```

Discovery searches `REASSAYD` first, then `backend/cmd/reassayd/reassayd[.exe]`,
`backend/bin/`, `backend/reassayd[.exe]`, the repo root, and `PATH`.  A stray
`backend/reassayd.exe` must not start an hour-long hang — without `REASSAYD` or
`REASSAY_SUITE_B=1` the whole RPC directory is **skipped**.

Launch handshake (harness-only, not in `api_contract.md`): preferred JSON on
stdout; current builds print `listening on 127.0.0.1:<port>` on stdout and the
admin token on stderr — parsed in `rpc/support.py` only.

Default RPC client headers (harness-only): `Host: <host>:<port>`,
`Origin: http://127.0.0.1:<port>` (see `gateway/origin.go`), and for the human
plane `Authorization: Bearer <admin_token>` (see `gateway/auth.go`). CSRF probes
pass `with_headers(..., origin=None)` or a hostile origin string explicitly.

Useful subsets:

```powershell
python -m pytest tests/backend/ddl -v                  # Suite A only
python -m pytest tests/backend/rpc -v                  # Suite B only
python -m pytest tests/backend -v -rxX                 # show xfail/xpass detail
python -m pytest tests/backend/ddl/test_send_reservations.py -v   # one contract
```

## The rule

1. **Backend PRs keep Suite A green.** Suite A is the gate: it runs on every
   machine, it needs no build, and it fails loudly when the DDL law changes
   shape (block count, table/trigger/index census, invariants).
2. **New DDL invariants land as Suite A tests FIRST.** Before backend code
   consumes a new constraint, the constraint gets a test here. The test is the
   contract; the implementation follows it.
3. **Suite B arms automatically** the moment `reassayd` builds. It must not need
   edits to switch on. If a Suite B test needs a hand-written fixture that only
   the implementation can produce, that is a *spec gap* to report, not a test to
   weaken.
4. **`docs/` is read-only from here.** A test that disagrees with a document is
   a finding, not a licence to edit the document. Real spec bugs are reported
   and pinned (see below), never patched by rewriting the spec.

## Layout

```
tests/backend/
  conftest.py                  repo/doc paths shared by both suites
  ddl/
    conftest.py                ordered ```sql extraction (asserts exactly 7 blocks) + db/world fixtures
    ddl_support.py             extraction, seed helpers, World, census helpers
    git_tree.py                independent reference impl of git's tree-entry ordering + OID
    test_ddl_compiles.py       all blocks execute; table/trigger/index census pinned
    test_immutability.py       append-only tables refuse UPDATE and DELETE, accept INSERT
    test_append_only_coverage.py  which tables §2.1 claims vs. which are actually guarded
    test_taint_monotonic.py    0->1 ok, 1->0 rejected (sessions AND context_streams)
    test_send_reservations.py  the anti-double-billing partial unique index
    test_archived_context.py   archived stream: no append, no send, frozen row
    test_exec_tickets.py       single-use consumption, expiry, revoked token
    test_file_trees_canonical.py  git tree-entry sort vectors + real-`git` cross-check
    test_tree_hash_git_roundtrip.py  the canonical-JSON vs. git-OID contradiction
  rpc/
    conftest.py                binary discovery; skipif-arms every test
    support.py                 JSON-RPC client, raw-socket SSE reader, pagination, daemon launch
    test_envelope_and_errors.py     JSON-RPC 2.0 shape, code -32000, data.err
    test_localhost_hardening.py     Host/Origin allowlists, loopback bind, admin token
    test_dual_plane_auth.py         admin plane vs principal_token plane, no escalation
    test_pagination.py              <=200 cap, keyset no-skip/no-dup across live appends
    test_notifications.py           ids+HLC only; stream.delta the sole payload
    test_approvals.py               typed confirmation mandatory at tier 3
    test_context_send_idempotency.py  replay + ErrIdempotencyPayloadMismatch + ErrSeqBlocked
    test_rollback.py                eh.rollback_to is a forward commit + crossed_irreversible
```

## Two ways a test can be "not a pass"

- **`skip`** — the precondition is unreachable *through documented RPCs*. Suite B
  uses this when no binary exists, and when `api_contract.md` offers no method to
  build a precondition (e.g. minting an approval ticket). A skip is a visible
  spec hole, never a green tick.
- **`xfail(strict=True)`** — a real spec bug, pinned. It reports as an expected
  failure today and becomes an **XPASS failure** the moment the spec or DDL is
  fixed, which is the prompt to delete the marker.

Run with `-rxX` to see both listed explicitly.

## Known spec bugs (pinned, not fixed here)

Found while writing these suites; `docs/` was not edited.

1. **§2.1 append-only list is not enforced by the DDL.** The prose names 13
   tables; the trigger block guards 7. `file_blobs`, `snapshots`,
   `file_trees`, `ast_programs`, `source_invocations` and `domain_compensations`
   have no guard trigger, so a raw `DELETE` succeeds — and an unguarded
   referrer (`sessions`, `branches`, `source_invocations`) releases the foreign
   keys that were the only protection. Pinned in
   `ddl/test_append_only_coverage.py`.
2. **`tree_sha256` cannot be both `sha256(entries_json)` and a Git tree OID.**
   §1.2 requires the hash be computed "over exactly those bytes" *and* states
   the purpose is a Git OID round-trip. Those are different hash domains
   (`sha256(JSON text)` vs. git's `tree <len>\0<mode> <name>\0<oid>...`), so the
   stated consequence ("breaking import/export_to_git") follows from the hash
   rule itself. The *ordering* half of the rule is correct and is cross-checked
   against a real `git write-tree`. Pinned in
   `ddl/test_tree_hash_git_roundtrip.py`.
3. **The launch handshake is unspecified.** Suite B must start the daemon and
   learn its port and per-boot admin token, but `api_contract.md` documents
   neither a startup flag nor a handshake format. `rpc/support.py` pins one
   assumption in a single place (`HANDSHAKE_FLAGS`) so it is easy to correct.
4. **NullBackend stub refusals** — while `cmd/reassayd` wires `gateway.NullBackend`,
   `approval.list` / `approval.decide` answer `ErrTicketNotFound` and `session.list`
   answers `ErrUnknownWorkspace` (see `null_backend.go`). Suite B maps those to
   **skips** via `rpc/support.py` `BACKEND_STUB_SKIP` (not failures). There is still
   no RPC to mint approval tickets for tier-3 tests once a store exists.

5. **Partial world bootstrap.** `meta.workspaces.create` and `meta.roots.add` are
   store-backed in `cmd/reassayd`; `bootstrap_workspace` / `meta_workspace` pin
   that path. `spec_world` still skips at undocumented `branch.create` /
   `session.create` / `context.create`. Nothing mints an approval ticket.
   `meta_presets.upsert` / `meta_endpoints.upsert` are documented without a
   request shape.
