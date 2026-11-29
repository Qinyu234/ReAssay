# Web Open Issues

Status: active risk-ranked maintenance backlog. This file records verified
contract and implementation gaps; it does not record user aesthetic judgment.

| ID | Severity | Status | Issue and required action |
|---|---|---|---|
| WUI-01 | Critical | TypeScript rewrite | Decode `Event.payload` as the actual raw JSON object/value emitted by Go. Use runtime-validated discriminated types; never parse it as a string. |
| WUI-02 | Critical | TypeScript rewrite | Replace swallowed loader errors with explicit loaded/stale/failed results. Initial success must require every authoritative request to succeed. |
| WUI-03 | Critical | TypeScript rewrite | Make Workspace, Session, and Configuration selection transactional. Invalidate stale operation/event/grep responses across rapid selection changes. |
| WUI-04 | Critical | TypeScript rewrite | Replace the 100-event truncation with a paged or windowed event-range model, visible range counts, older-range loading, and polling after the newest loaded sequence. |
| WUI-05 | Critical | API contract required | Edit lacks complete file discovery, current read-only projection, historical content, and universal Session-turn links. `ListOperations` is oldest-first, capped at 200, and has no cursor; newer operations can be invisible. Define cursor-based operation history and a read/history projection before claiming the full file-and-traceback workflow. A bounded recorded-path/path-state inspector is possible but is not implemented. |
| WUI-06 | Critical | Frontend schema required | Brief lacks effective-context reconstruction and durable frontend-owned lineage. Define lineage persistence and Fork/Inherit semantics or label the feature unavailable. |
| WUI-07 | Critical | TypeScript rewrite | Add a mutation lifecycle for ambiguous network outcomes. No automatic POST retry; reconcile non-idempotent mutations before explicit retry. |
| WUI-08 | High | API/UI contract required | Undo eligibility must be server-authoritative or exactly derived from complete history, with confirmation and a specific ineligible reason. The current oldest-first 200-operation cap prevents proving the global latest operation; the UI disables Undo when capped. |
| WUI-09 | High | TypeScript rewrite | Centralize focus ownership so dialogs never restore focus into a hidden page. Add selected semantics and accessible names to dynamic controls. |
| WUI-10 | High | Evidence required | No current real-data desktop/phone evidence or three-model review exists. Freeze a build and snapshot after critical fixes, then run the full gate. |
| WUI-11 | High | TypeScript rewrite | Add one-level full-text/raw-JSON disclosure for long evidence; ellipsis-only rendering is insufficient for causal inspection. |
| WUI-12 | High | Page rewrite | The Project rail does not show ordered membership, availability, or Session filtering. Rewrite around `ProjectView` or remove the deceptive selector. |
| WUI-13 | High | Module scope decision | Assay lacks complete Configuration traits and Experiment workflows. Implement the domain or narrow the contract; never fill the gap with sample rows. |
| WUI-14 | High | Closed | Strict `tsc -p web/tsconfig.json` passes with the vendored TypeScript 4.4.4; `moduleResolution` is `node` and a dialog DOM shim is included. A fresh strict emit reproduces all 29 flat `web/*.js` files byte-identically. |

## Destructive update rule

Each issue is closed by rewriting the complete affected function, component,
type, or page unit. Do not add compatibility branches, preserve obsolete JS
source, or simulate unavailable backend evidence.

## Review order

1. Close WUI-01 through WUI-04 and WUI-07 in the shared TypeScript core.
2. Close WUI-09 and WUI-11 in UI primitives and renderers.
3. Resolve WUI-05, WUI-06, WUI-08, WUI-12, and WUI-13 at their owning contract
   boundary before claiming the related page workflow complete.
4. Keep `tsc` reproducible, regenerate assets from TypeScript, and close WUI-14.
5. Capture current real-data evidence and close WUI-10 with HungerG, Hy4 flash,
   and DeepSeek V4.1 Flash independently scoring at least 9/10.
