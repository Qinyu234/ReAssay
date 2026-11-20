# Research: PenguinHarness (reference, not committed)

Updated 2026-11-12. Primary: [penguin-harness](https://github.com/Prism-Shadow/penguin-harness) (Apache-2.0), [architecture](https://penguin.ooo/docs/architecture/).  
Borrow scope for this reference is [`0015`](../adr/0015-build-or-reuse.md)'s (contract shapes only, no TS / Electron port); this page records what was observed.

## Key points

Local agent harness: fixed model, evolving prompts/Skills/tools. Surfaces = CLI+Web+Electron+SDK. Narrative = RSI (multiple toolkits run side by side and scored).

| Layer | Responsibility |
|---|---|
| CLI/Web | Pure rendering; HTTP + AMSP/SSE |
| Server | Human boundary; **not** the Trace source of truth |
| core | ReAct orchestration, three interfaces |
| `~/.penguin/data` | State + **append-only Trace JSONL** |

Three realms: Human · LLM · Environment. Errors become in-stream messages. Tools are approved step by step. Evolution only touches editable file state.

## Against ReAssay

| | Penguin | ReAssay | ADR |
|---|---|---|---|
| Chain of truth | Trace JSONL | Monitor jsonl/SQL + hash chain | [`0015`](../adr/0015-build-or-reuse.md) (REUSE) |
| Reversible | Snapshot tar | Forward and inverse instructions + checkpoint | [`0015`](../adr/0015-build-or-reuse.md) (BUILD) · [`0014`](../adr/0014-two-arm-trial-slice.md) |
| Desktop | Electron | **Tauri** (Electron STOP) | [`0015`](../adr/0015-build-or-reuse.md) STOP list |
| Stack | TS | Rust | [`0006`](../adr/0006-rust.md) |

Observed shapes relevant to that ADR: Trace = recovery source; step-by-step approval; errors enter the stream; the three realms; evolution leaves the harness core alone. The borrow / STOP verdict for each is [`0015`](../adr/0015-build-or-reuse.md)'s Decision section, not this page's.

Primary-document level; not cloned into the repo.
