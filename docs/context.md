# Context — Working Draft

> Status: draft. Context is the model-visible message history and its controlled interaction surface. It replaces the old `Tape` name for this domain.

## Purpose

Represent the inputs and outputs used by the autoregressive model: user and system messages, selected project instructions and skills, tool definitions, model responses, tool calls, and surfaced tool results. A send consumes a defined context prefix; execution happens outside Context; the relevant result is appended before the next send.

The six operations deliberately constrain how the model can interact with this history and make interaction complexity explicit. Context is not the instruction-level workspace history or a general-purpose execution log.

## Six operations

The proposed surface is `create`, `send`, `append`, `archive`, `read`, and `grep`.

- `create`: start a context, optionally from a prior prefix or preset.
- `send`: submit the selected model-visible prefix and append the response/tool calls.
- `append`: add user, tool-result, or explicit summary records.
- `archive`: close the context against further appends/sends.
- `read`: read an ordered range.
- `grep`: search retained message and surfaced-result content.

Exact signatures and multi-tool-call completion rules remain open. Preserve stable call IDs; parallel independent tool calls are scheduled by the execution system and their results are linked back by call ID.

## Context construction

Context may include system instructions, native project instructions (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`), selected skills, tool definitions, and the active Workspace. Workspace owns file discovery and project-root scope; Authority owns permissions. Context records what was actually sent, or immutable references and hashes sufficient to establish that input.

Keep provider/model/effort selection distinct from provider wire protocol. Preserve provider-specific opaque continuation data only as needed for valid continuation. Pi is an API reference for useful model/agent semantics; language- or runtime-specific surfaces may be rewritten. See [refernece/README.md](refernece/README.md).

## Compact and retention

Compact adds an explicit summary/context boundary; it does not rewrite prior messages. The summary should preserve active task, user constraints, decisions, pending work, and references needed to continue. Prompt compaction and physical retention/cleanup are separate policies.

Internal pipeline buffers and stage logs do not become Context messages automatically. Append only the output selected for the model or user; internal execution records belong to Execution History/Trace as appropriate.

## Open decisions

Exact record schema; send retry/idempotency; handling of provider timeouts with unknown outcomes; opaque continuation retention; compact summary contract; context forks; physical retention; whether `send` appends the full response or returns records for separate `append`.
