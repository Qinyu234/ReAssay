# Human interface

Human-facing design guidance for ReAssay UI. Not a source migration; preserve current pinned read-only behavior and do not redesign.

## Three pinned UI surfaces

1. **Read / IDE** (`/`, `/w/files`): pinned read-only workspace; file tree; source view; rendered view; diff inspection; snapshot-pinned reads keyed by `(snap_id, hlc)`; `Rendered`, `Source`; shared bottom scrubber; `Scrub scope global/file`; `Close`, `Close all`; no hidden editing.
2. **Agent / Session** (`/s/:id`): transcript; `user` right, `assistant` left, `tool` center; `role-user`, `role-assistant`, `role-tool`, `role-system_summary`; tool cards; spans/events; `Events & Spans`; `Workflow Run`; `/fork`, `/rewind`, `/approvals`, `/compact`; `REWIND`; `Head`, `Fork`, `Rewind`, `follow`, `follow head`, `minimized_files`; `/compact` is honest preview only.
3. **Flow** (`/workflow`, `/experiment`): `WorkflowSpec`, `series`, `provider`, `model_id`, `reasoning_config`, bounded `loop(counter)`, `fanout(concu|race)`, `reversible`, `hard`, CAS-ref edges only, `Events & Spans`, `Workflow Run`; `/experiment` stays honest, no synthetic experiment.

Secondary pinned surfaces remain `/tree`, `/approvals`, `/workflow`, `/experiment`, `*`; `/approvals` uses mounted app approval route; no redesign. Routes preserve `/`, `/w/files`, `/s/:id`, `/workflow`, `/experiment`, `/tree`, `/approvals`, `*`.

## Framework-level design

- Pinned read-only; no fake undo; no fake `reexec`; no fake verification; no hiding limits.
- `eh.rollback_to` is forward compensation; `eh.replay` safe; `eh.replay reexec` rejected; `crossed_irreversible`, `ErrCrossesIrreversible`, `ErrConfirmationMismatch`, `REWIND`.
- CAS-first; reachable `base_snap_id`; `NewSnapID != BaseSnapID`; exact edit anchors; no fuzzy matching.
- Approvals explicit; Tier-3 repeats original operation `git push origin main` / `args_human.command`; `args_json.command/cmd/argv`; `args_human`; `requiredToken`; `normalizeConfirmation`; `typed_confirmation`; trim + collapse whitespace + lowercase; `allow_once`, `allow_for_turn`, `deny`; reject `tk_push`, `ALLOW`, `op`, `egress.typed_token`, wrong/missing token.
- Shared shell: `ActivityRail`, `CommandPalette`, `StatusBar`, `TimeScrubber`, `app-shell`, `app-frame`, `app-main`, `rail`, `rail-btn`, `rail-label`, `rail-tag`, `mock`, `Ctrl/Cmd+K`, `Esc`, `J/K`, `Ctrl/Cmd+Enter`.
- `mode:'mock'`, `MockGateway`, no app-live Ollama, no API key, no hidden live provider, no generated artifacts in UI baseline.
- Theme/styling preserves current `app/src/styles/app.css`, tokens, no gradients, no glassmorphism, no decorative shadows, no no-op pure-copy, no invented product/game names, no `UIdesign`.
- Truthful status; no secret/PII leak; no redesign; no source migration.

## Existing designs to reference / preserve

Current UI is source of truth. Preserve existing `app/src/App.tsx`, `app/src/main.tsx`, `app/src/shell/ActivityRail.tsx`, `app/src/shell/CommandPalette.tsx`, `app/src/shell/StatusBar.tsx`, `app/src/shell/TimeScrubber.tsx`, `app/src/routes/IdeReadRoute.tsx`, `app/src/routes/SourceView.tsx`, `app/src/routes/FileTree.tsx`, `app/src/routes/SessionRoute.tsx`, `app/src/routes/session/ApprovalCards.tsx`, `app/src/routes/ApprovalsRoute.tsx`, `app/src/routes/approvals/ApprovalsRoute.tsx`, `app/src/routes/WorkflowRoute.tsx`, `app/src/routes/ExperimentRoute.tsx`, `app/src/routes/TreeRoute.tsx`, `app/src/routes/workspace`, `app/src/routes/ide`, `app/src/routes/tree`, `app/src/styles/app.css`, `app/src/theme`, `app/src/gateway/client.ts`, `app/src/gateway/types.ts`, `app/src/gateway/MockGateway.ts`, `app/src/gateway/mockApprovals.ts`, `app/src/state/cursor.ts`, `app/src/state/gateway.tsx`, `app/e2e/three-surfaces.spec.ts`, `app/e2e/shell.spec.ts`, saved UI baseline; no migration before UI oracle verification.

Not allowed: no `session.compact`, no `session.resume`, no `eh.commit_batch`, no `eh.record_irreversible`, no `eh.replay reexec`, no `Boxfile`, no full Q4 Authorizer, no full `Command`, no app-live, no `README_zh`, no repo CJK.
