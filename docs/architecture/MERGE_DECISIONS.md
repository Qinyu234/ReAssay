# Backend A/B Merge Decisions

Status: authoritative conflict-resolution table for the rewrite. Where the two
implementations disagree, the row below decides the merged behavior. The source
of truth is the unchanged web client, the legacy wire contract in
`HTTP_API.md`, and `BACKEND_REWRITE_SPEC.md`.

## Decisions

| Area | Winner | Merged behavior |
|---|---|---|
| Session `next_seq` | A | `next_seq = last_event_seq + 1` after creation and every append. The web client sends `expected_seq = next_seq - 1`. B's `next_seq = last_event_seq` is wrong. |
| Operation `sequence` | A | Journal record sequence. B's per-operation counter is wrong. |
| Operation cursor end | B | `next_after = 0` when the page is the last one. A must not echo the last sequence on a terminal page. |
| Project workflow fields | Both | Emit both `configuration_id`/`configuration_revision` (legacy) and `active_configuration_id`/`active_revision` (frozen module 04) as additive fields. |
| Host guard | Strict test contract | Frozen `HTTP_API.md` allows only `127.0.0.1[:port]`, `localhost[:port]`, `[::1][:port]` and the same names without a port. Reject trailing dot, bare `::1`, port 0, empty port, whitespace and foreign hosts with 403 `forbidden`. This supersedes the legacy lenient implementation. |
| Bearer header | A | Exactly `Bearer <token>` with case-insensitive scheme and no extra whitespace. B's `strings.Fields` acceptance is wrong. |
| Duplicate JSON keys | B | Reject with 400 in both implementations. |
| Duplicate query parameters | B | Reject with 400 in both implementations. |
| Token placeholder | B | HTML-escape the token before injecting into `index.html`. |
| Critical paths | B | Reject `.reassay/*`, `.git/config`, `.git/hooks/*`, `.env*` in DSL paths, file projection paths, and workspace root registration. Symlink/junction roots are rejected. |
| Secret host pin | B | Exact pins match only the exact host; `*.host` matches one or more labels. A's suffix match is wrong. |
| Glob `**` | A | `**` consumes zero or more whole path segments; `a/**/b` matches `a/x/y/b` and `a/b`. |
| Glob `*` | Strict | `*` never matches an empty segment. |
| DSL grammar | A workspace parser | Support `ls`, `cat`, `stat`, `mkdir`, `write --text`, `append --text`, `rm`, `mv`, `cp`, `sed -i` with a line address (for example `1s/a/b/`), `echo >>`, `tee`, `truncate -s N path`, `pwd`, `cd`, `touch`, `head -n`, and pipe-to-grep. Reject unaddressed `sed`, `truncate path N`, `eval`, subshells, shell pipes to a shell, NUL in quoted text, symlinks/junctions and `../`. The A workspace parser is the reference for wire-visible behavior. |
| File projection miss | A | Return 200 with `state.exists = false`; B's 404 is wrong. |
| Failed rollback | A | Return an error status, not HTTP 200 with `status: rolled_back`. |
| Grep literal search | Strict | Fixed-string searches containing `\1` or `(?=...)` must be treated as literals, not rejected. Excerpts must end on a rune boundary. |
| Windows device names | Strict | Reject reserved names with or without an extension (`COM1`, `COM1.txt`). |
| Session filter validation | B | Unknown `project_id` returns 404; duplicate `project_id` returns 400. |
| Member position | B | Reject negative positions. |
| Archive vs cached send | A | Archived check precedes idempotency replay; repeated send after archive returns 409 `archived`. |
| Undo eligibility | Spec | Server-authoritative, limited to the global latest operation, with a specific ineligible reason. |

## Merge target

Both trees remain compilable so the hybrid differential suite continues to run.
Each implementation is fixed to the merged behavior above. Version A at
`internal/kernel`, `internal/user`, `cmd/reassay` is the primary target;
version B at `internal/alt`, `cmd/reassay-b` is the retained independent
implementation. All tests must pass against both.
