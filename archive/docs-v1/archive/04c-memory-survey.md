# Two Vendors' Memory Architectures: Research Findings (Evidence, Not a Decision)

Historical snapshot (updated 2026-11-14). Not current truth — current: [ADR-0040](../adr/0040-agent-memory.md), [ROADMAP](../../ROADMAP.md).

Only **the specified sources** are recorded: Anthropic's "The components of agent memory" and OpenAI Codex's Memories implementation.
General memory documentation (Claude's memory tool, ChatGPT memory FAQ, DeepSeek cache) **is not used as evidence**—they discuss consumer-facing features, not an agent's long-term memory mechanism. For the decision, see [`adr/0040`](../adr/0040-agent-memory.md).

## Anthropic: components of agent memory

`https://www.anthropic.com/research/components-of-agent-memory`, the page displays **Nov 6, 2026** (JSON-LD `datePublished` same day). Note: this is an article from 8 days ago and **not within "the last five days"**; there were no new memory-topic articles in the last five days (entries from 11-09..11-13 in the sitemap are not about memory).

- Form: memory notes (files) + memory representations (wiki form) + transcript as a
  **searchable event log** (original caption).
- Location: Managed Agents mounts a memory directory; Claude Code uses `MEMORY.md` + a memory folder.
- Writes: the model decides what is worth remembering ("we leave that judgment up to Claude"); there is also an offline
  **dreaming** round that reviews the transcript and then rewrites notes.
- Reads: the harness **actively injects** top-level memory **at the start of every session**; lower layers are searched on demand.
- Limits (original): "It loads only the first 200 lines or 25 KB of `MEMORY.md`."
  And "longer instruction files reduce adherence" → the injection layer must stay small.
- Versioning/undo: before rewriting, dreaming verifies against the transcript as ground truth ("The transcript gave Claude a ground truth"),
  but there is **no documented rollback** (unverified).
- Explicitly excludes compaction from "memory" (that is a summary replacing old turns).

## OpenAI Codex: Memories

`https://developers.openai.com/codex/memories` (HTML 403, used the same page's `.md` mirror plus repository source).
The page itself has no publication/update date (unverified); the repository's tag at survey time was `rust-v0.169.0` (2026-11-13).

- Form: local memory files—`memory_summary.md`, `MEMORY.md` (called **searchable registry** in the original),
  `rollout_summaries/*.md`, `skills/`, `extensions/`; underneath there is also SQLite's `stage1_outputs`.
- Location: Codex home, default `~/.codex`; v1 `memories/` and v2 `memories_v2/` coexist.
- Writes: **not model tool calls**, but background consolidation—after a session has been idle (default 6h), looking only at those within 10 days,
  at most 2 per startup, with a rate-limit floor of 25%, and secrets are redacted first. The only direct write entry point is
  `extensions/ad_hoc/notes/`, and it is used **only when explicitly requested by the user** ("only when explicitly asked by the user").
- Reads: only the summary is **automatically injected** (`MEMORY_TOOL_DEVELOPER_INSTRUCTIONS_SUMMARY_TOKEN_LIMIT = 2_500`);
  everything else depends on the agent's own retrieval, with the prompt giving a budget of "≤ 4–6 searches".
- Limits (constants): search 200 entries, list 2,000 entries, 20,000 tokens per read, 256 merge candidates, 30 days unused.
- Versioning/undo: `memories.version` + `dual_write` handle v1/v2 migration; "Delete memories" is a full reset.
  **No per-entry history**—consolidation resets "the git baseline of one commit" (from reading the source; unverified against the official docs).
- There is also an `AGENTS.md` channel: before startup, the harness reads and concatenates from the global `~/.codex/AGENTS.md` along root→cwd,
  limit `project_doc_max_bytes` = 32 KiB.

## Impact on ADR-0040 (three points)

1. **The limit falls on "injection", not "a single entry".** Both vendors only automatically inject a small summary (25 KB / 2,500 tokens);
   the rest relies on retrieval. My earlier description of 4KB as a "single-entry limit" was correct but insufficient: the injection budget is what actually carries the load.
   Conclusion: both limits are needed, and the injection layer must be small enough for "adherence" to be measurable.
2. **Writes are not casual model calls.** Anthropic lets the model decide but adds a separate offline dreaming round; Codex simply moves it
   to after background idle, and the only real-time entry point requires an explicit user request. This supports "write at the compaction boundary and let the user review before landing".
3. **Neither provides per-entry history.** Anthropic uses the transcript as ground truth; Codex **resets** history during consolidation.
   Our rule that "memory writes = reversible instructions, with old versions kept in the chain" is genuinely different on this point; it is not something that can be obtained by copying.


