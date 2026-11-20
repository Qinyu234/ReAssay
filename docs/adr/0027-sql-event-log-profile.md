# ADR-0027 SQL event store + profile + revertible SQL subset

Status: accepted

## Context

G2/G3, [`0019`](0019-event-instruction-stream.md), [`0025`](0025-append-only-log-epov.md). The user space must look like a common agent: `user/projects/<名>`, `user/profile/`. Events / instructions / forward·backward are strongly associated and land in **one** JSON-capable long log. **SQLite and PostgreSQL are pre-registered database backends** — the same standing as the already-adopted Filesystem: not "SQL must be used everywhere", but implementations the system has already registered and can attach, selectable alongside FS. If the instruction side allowed arbitrary DDL/keyless deletes, arbitrary event rollback could not be proven.

## Decision

1. **User tree (runtime, not in the database)**  
   - **Account layout (current code main path)**: `user/accounts/<id>/profile/` · `user/accounts/<id>/projects/<名>/` (Euler6 / UI / `account.rs`).  
   - **Flat projection (`user_layout`)**: `user/profile/` + `user/projects/<id>/` may also be opened directly (a convenience root without the account prefix).  
   - The authoritative profile row is in the attached SQL database; the directory may hold an export file.
2. **Reconstruction backbone** = the same append-only table `log_record(seq, kind, project_id, body_json)`; `kind∈{instruction,event,denial}`. An instruction's `body_json` holds `forward`+`inverse` (FS commands or a **safe SQL pair**). User SQL is forbidden to **modify** `log_*`. **Reading the log** = assemble DQL on the spot (`SELECT … FROM log_record WHERE …`); no preset query scenarios. jsonl can still serve as compatible on-disk storage when no database is attached.
3. **Pre-registered backends**: Filesystem (adopted) · **SQLite** · **PostgreSQL**. The latter two share an isomorphic schema (JSON = TEXT/JSONB). Deployment picks one to attach; dual-open is not mandatory. The zero-dependency core only defines the subset; execution is in `reassay-sql`.
4. **Classify by family first, then talk about rollback** (`SqlFamily`):  

   | Family | Example | Agent rollback gate |
   |---|---|---|
   | **DML** | INSERT/UPDATE/DELETE | may be an instruction; an inverse is required (currently the only opened one) |
   | **DQL** | SELECT… | read-only; does not enter instructions |
   | **DDL** | CREATE/ALTER/DROP… | rejected by the agent; migration channel only (no pretending arbitrary rewind) |
   | **DCL** | GRANT/REVOKE | rejected by the agent; permissions = Gate2 preset roles (pgsql etc.), zero-trust still passes Gate1 |

5. **DML sub-syntax** (dispatched separately from the FS graph SM, see [`0028`](0028-fs-graph-sql-subsyntax.md))  
   - Table allowlist: `profile_meta`, `profile_trait`.  
   - `INSERT … VALUES`; `UPDATE/DELETE … WHERE <pk>=<字面量>`.  
   - Forbidden: multiple statements, JOIN, subqueries, `OR`/`IN`, modifying `log_*`.  
   - Synthesize the inverse before execution; rollback = inverse, with no re-enacting of external effects.  
   - Traceability: governed by official audit commitments + a measured matrix (e.g. PG core GRANT ≠ audit log; pgAudit must be enabled separately); do not default to "DELETE is untraceable".
6. **Double zero-trust**: Gate1 = family classification + sub-syntax; Gate2 = pre-registered database roles/authorizer. Neither may be missing.
7. **Capability**: `sql` = the table above; not arbitrary SQL / unregistered engines.

## Consequences

- Benefit: one gate per family; DML's traceable path is clear; DDL/DCL do not mix into rewind.  
- Cost: DDL migration is a separate channel; expressiveness is narrow.  
- Coverage: abolishes "sql always rejected"; without an attached database, jsonl/FS remain usable.
