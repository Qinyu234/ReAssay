# Trace — Working Draft

> Status: draft. Trace is append-only execution evidence and cross-reference data, not a workflow controller or a replacement for Context, Execution History, or filesystem state.

## Purpose

Make it possible to answer: what did the agent see, what operation did it request, what instruction sequence ran, what changed, and which workspace snapshot existed at a selected time?

## Event relationships

- Context messages form an append-only sequence. Trace links to `(context_id, seq)` rather than copying the conversation.
- Filesystem commands compile to ordered ISA instruction IDs in Execution History. Trace links source command spans to those IDs and the central HLC boundary needed to reconstruct workspace state.
- Tool calls/results link to the originating Context record and Workflow/Experiment context.
- Background jobs and subagent outputs link to owner, request, result, and their observed/committed HLC boundaries.
- Evaluation activity links to Experiment run, case, attempt, and variant IDs; those identifiers attribute existing Context, Execution History, Authority, and artifact records rather than duplicating them.

Store stable IDs and compact outcomes. File payloads and full messages remain in their owning stores; trace does not duplicate them unless a retention/evidence requirement says otherwise.

## Evaluation and telemetry boundary

Trace links run/case/attempt identity to model requests, tool calls, compiled filesystem effects, HLC boundaries, authority decisions, concurrency outcomes, and artifact references. It should retain enough evidence to explain a run; whether every payload is retained or referenced is still a privacy and retention decision. Experiment owns dataset versions, variants, graders, scores, and aggregate comparisons.

OpenTelemetry span, event, and metric conventions are a useful naming/export model. They are not the canonical replay record: sampling, redaction, or omitted payloads can make telemetry insufficient to reconstruct a model context or workspace. Keep exact replay/backtest requirements attached to Context and Execution History. See the [capability inventory](refernece/capability_inventory.md) for the current feature map.

## Append-only rule

For supported Bash, retain the original command span and parse/lowering result, utility identity/options, exit status, and stdout/stderr references. A pipeline or compound command may map to multiple instruction groups; do not treat shell text as an executable replay log. Bash and utility manuals are indexed in [`refernece/README.md`](refernece/README.md).

Trace records are appended, never edited in place. Corrections are new events referencing prior events. HLC is the only temporal order source. Snapshots are selected by HLC and filesystem sequence relationships; trace itself does not guarantee concurrency correctness.

## Git-backed workspace scope

For a Git workspace, Trace and workspace discovery follow the repository's tracked tree plus unignored new paths. Read root and nested `.gitignore` rules automatically; ignored untracked paths stay outside context discovery and trace snapshots by default. A document created in an unignored project path enters the trace immediately and appears as a Git worktree change; staging and commit remain separate, visible Git events. Record the Git root, relevant ignore-rule version/state, path, and repository status with snapshot boundaries so the trace can explain which files were in scope. Do not treat `.gitignore` as a permission grant.

Project-native instructions from `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` are context inputs. Trace their path, applicable directory scope, load order, and content version/hash, rather than copying instruction text into every unrelated event. This compatibility concerns project files only.

In the history-adjusting concurrency mode, keep actual execution/HLC facts distinct from revised logical history. Represent each adjustment as a traceable revision with its conflict cause and affected order/dependency links. Whether the canonical logical history is updated in place or materialized from revisions is open; the revision evidence must remain inspectable.

Historical reconstruction in this mode may depend on both the selected HLC and the selected logical-history revision. Decide whether a canonical rewrite is allowed to change the result of a previously reconstructed HLC, or whether reconstruction must pin a history revision. An unqualified snapshot query may be undefined when those histories diverge.

## Open decisions

Event granularity; what tool output is retained vs referenced; error/partial-operation events; privacy/redaction; export formats; retention and compaction; whether OTel is a direct representation or an export adapter. A trace is not proof that an operation actually committed unless linked to the execution record.
