# ReAssay

**ReAssay** is a local-first, reversible workbench for coding with AI agents—giving you clear control over what the model sees, what it is allowed to touch, and how to inspect or rewind any step afterward.

> **Current Status (Phase 0 — Specification & Contracts)**: This repository currently contains the reconciled design documents and SQLite/RPC contracts. Production runtime code has not started yet.

---

## What Changes in Your Experience

1. **Read-Only by Default — Explore Without Anxiety**
   - Every new session starts strictly read-only. You can point an agent at real repositories to read, search, and plan without worrying about surprise edits, destructive commands, or hidden side effects. Enabling edits or tool execution is always an explicit choice.
2. **Real Rewind & Safe Experimentation (Without Breaking Your IDE Workflow)**
   - Your workspace stays live-synced with your real folders by default so your own editor and `git` workflow keep working normally—while external edits you make in your IDE are detected rather than silently overwritten.
   - When an agent goes down the wrong path, rewind a single file, a folder, only the conversation, or both conversation and files back to an earlier point. Want to test a risky approach or run a parallel attempt? Manually fork an independent copy and keep only what works.
3. **See What Happened From Three Clear Perspectives**
   - Stop scrolling through noisy raw terminal logs to guess what went wrong. Inspect runs through three dedicated views:
     - **Workspace view**: see clearly how files changed (including rendered views for documents/non-code files, not only raw source).
     - **Model first-person view**: see the exact instructions, files, tool outputs, and edits the model actually saw and produced at each step.
     - **Time tree**: navigate across turns, forks, and delegated subagents over time *(evolving with real usage)*.
4. **Transparent, Editable Context & Freedom to Switch Models**
   - Compressing a long conversation (`/compact`) writes a **plain, visible, editable local memory file**—so you can read, fix, or trim what carries into the next session instead of trusting an invisible summary.
   - Bring your existing **`AGENTS.md`**, **`CLAUDE.md`**, **`GEMINI.md`**, and Markdown skills as-is, without converting formats or fighting plugin ecosystems.
   - Switch between providers and models mid-session (DeepSeek, OpenAI, Anthropic, Google Gemini, OpenRouter, OpenCode, Volcengine, Kimi, GLM, Hunyuan, or custom-port local Ollama) with per-model reasoning controls and zero lock-in. *(Alibaba Cloud / DashScope is excluded from default presets.)*
5. **Lightweight Local-First Footprint (No Desktop Bloat or Cloud Lock-In)**
   - Built as a lightweight local Web UI backed by a single embedded local store—avoiding >1 GB desktop apps, background database daemons, or mandatory external observability servers.
   - Works across multiple folders and projects in one view alongside `git` and your existing language toolchains, with clean Git import/export and standard patch diffs.
6. **Runs Worth Keeping When Models Change**
   - Agent evaluations are expensive, good test cases are scarce, models rotate rapidly, and hosted APIs can be retired without warning. Keeping exact snapshots, inputs, and local traces means past runs remain inspectable, reproducible, and comparable over time.

---

## Compatibility at a Glance

| Area | Planned Experience |
|---|---|
| **Platforms** | Local-first on **Windows** and **Linux** (lightweight native execution; Dockerized workspaces and browser integration remain open/uncertain). |
| **Models** | Starts with **DeepSeek Official API** (Phase-1 MVP), expanding to OpenAI, Anthropic, Google Gemini, OpenRouter, OpenCode, Volcengine (Ark), Kimi, GLM, Hunyuan, and custom-port local **Ollama**. |
| **Project Files** | Reads `.gitignore`, `AGENTS.md`, `AGENTS.override.md`, `CLAUDE.md`, `GEMINI.md`, and plain Markdown skills directly—no format migration. |
| **Git & Languages** | Zero repo lock-in (import from Git, export to Git branches or standard unified diffs); native toolchains for **TypeScript, Rust, Go, Python 3, and Java**. |

---

## Where to Read the Design & Contracts

- [`ROADMAP.md`](ROADMAP.md) — Phased delivery plan (Phase 0 $\to$ Phase 4), open questions, and non-goals.
- [`docs/README.md`](docs/README.md) — Full specification index across the 9 concept documents (`filesystem`, `workspace`, `context`, `execution_history`, `concurrency`, `trace`, `authority` *[open/AI-drafted]*, plus placeholder notes for `workflow` and `experiment`).
- [`docs/schema_and_contracts.md`](docs/schema_and_contracts.md) — Single-source-of-truth SQLite schema, triggers, security invariants, and wire contracts.
- [`docs/reference/README.md`](docs/reference/README.md) — Curated 7-vendor tool comparison, capability inventory, and reference appendices.
- [`spec/README.md`](spec/README.md) — Archived pre-code TLA+ exploratory sketches.

---

<details>
<summary><strong>Personal Motivation, Naming & Context Notes</strong> (click to expand)</summary>

### Naming
Because of recent work building production systems, experimenting with model architectures, and wiring workflows, the constant loop has been `enum -> parallel debug -> assay -> debug -> enum`. Since `assay` is already widely reused, this project is called **ReAssay**.

### Design Thesis
> Text is the boundary of human specification. Today's agent capability is **`Taste + Model + Scaffold`**, where `Scaffold` is the mandatory bridge converting `Context -> Execution`. As human `Taste` is progressively absorbed by alignment and joint model-harness co-training, future agents will increasingly bootstrap their own environments. ReAssay's goal is therefore **not** a rigid monolithic harness or a 1-click runtime plugin ecosystem, but a **minimal, reversible, universal subset of primitives** with stable capability API boundaries.

### Practical Observations From Existing Tools
- **Resource footprint**: Many existing desktop agent apps exceed 1 GB on disk and consume 600+ MB of RAM at startup, making concurrent local runs costly on modest machines.
- **DSH**: The core concerns are breaking changes and the security/extensibility tradeoffs of its plugin architecture. Making extension deliberately hard (via explicit declarative rules rather than 1-click plugins) is a feature, not a flaw—especially for meta-extensions, which carry double doubt around both concurrency complexity and real usefulness.
- **Pi**: Useful as a reference for selected interaction API semantics (`sdk`/`rpc`/`ai`), not as a mutable in-process plugin runtime to copy wholesale.
- **Codex**: Observed file-path flickering in practice (synthetic sandbox paths jumping back and forth—likely from two competing interface implementations—alongside occasional GUI generation glitches).
- **Claude Code**: Not reliably usable in practice due to cross-region account-access/ban risks.
- **Side personal interest (`clice`)**: [`clice`](https://github.com/clice-io/clice) (a modern Clang-based C/C++ LSP) is purely a recent personal interest—not an established ReAssay direction or guidance (the C++ ecosystem remains messy, though C ABI interop still matters for performance paths).

</details>
