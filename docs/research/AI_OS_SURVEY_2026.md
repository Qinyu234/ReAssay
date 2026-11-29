# AI OS / Agent Runtime Survey — 2026-11-26

Status: research input, not an architecture contract. Recommendations only enter
implementation after the relevant `docs/architecture/*.md` contract is updated.

## 1. Why this survey exists

ReAssay explores an architecture below the coding harness. The question is not
which product brands itself an "AI OS", but which mechanisms remain stable when
models, tools, devices, and projects change. We prioritized primary sources,
papers, and current product docs; vendor claims are labelled as such.

Source classes:

- **[R]** paper or preprint;
- **[W]** workshop/position paper;
- **[P]** production/vendor documentation;
- **[M]** marketing or secondary claim.

## 2. Representative systems

| System | Class / date | Architecture boundary | Session and context | Reversibility | ReAssay relevance |
|---|---|---|---|---|---|
| [AIOS: LLM Agent Operating System](https://arxiv.org/abs/2403.16971) (COLM 2025, v5 2025-08-12) | [R] | Kernel-side scheduler, context/memory/storage/tool/access managers; closed "AIOS syscalls" | Context snapshot/restore; memory with RAM↔disk swapping | `sto_rollback`, not general transactional undo | Trusted managers and closed calls validate ReAssay's service boundary. Author-reported 2.1× throughput is not a safety guarantee. |
| [LSFS](https://arxiv.org/abs/2410.11843) (ICLR 2025) | [R] | NL commands → API → composite syscall → atomic syscall | Semantic indexes | "Semantic rollback", semantics imprecise | Strong precedent for composite→atomic mapping; semantic resolution must remain advisory, never authoritative path logic. |
| [Towards an Agent Operating System](https://arxiv.org/abs/2607.25076) (2026-07-27) | [R] | 13 primitives derived from POSIX/Kubernetes with Open/Partial/Early grades | Context management explicitly open | Saga and checkpoint primitive | Use the grading discipline: name the guarantee, state whether it holds. Field is still pre-standard. |
| [When the Agent Becomes the Kernel](https://arxiv.org/abs/2609.23700) (2026-09-20) | [R] | Trust boundaries B0–B5; provenance vs content; projection principle | Input and intent mediation are structural gaps | Not primary focus | Maps where ReAssay checks belong; do not make the model the arbiter of data vs instruction. |
| [Securing AI Agents Like Operating Systems](https://arxiv.org/abs/2605.14932) (2026-05-14) | [R], under submission | LLM=user, runtime=kernel, tools=syscalls, context=RAM | Mixed trusted/untrusted context in all four studied agents | Known OS defenses mostly available | Natural-language guardrails are suggestions, not enforcement. |
| [Computer-use agent risks](https://arxiv.org/abs/2507.05445) (2025-07-07) | [R] | Weak input provenance and interface-action binding | UI framing can bypass human approval | Not primary focus | Add provenance and exact-action binding; approval must not be a vague "yes". |
| [Inside the Codex sandbox](https://openai.com/index/inside-the-codex-sandbox) (2026-11-18) | [P] | Named permission profiles, deny-wins precedence, OS enforcement, child inheritance | Sandbox process constraints | Snapshot/resume, no semantic undo | Best concrete grant model: profiles, precedence, host enforcement, explicit escalation. |
| [Claude Code permissions](https://docs.claude.com/en/docs/claude-code/permission-modes) and [checkpointing](https://code.claude.com/docs/en/checkpointing) (2026 docs) | [P] | Allow/ask/deny, OS Bash sandbox, critical-path circuit breaker | Local transcripts, compactable, resumable | 100 file checkpoints with many exclusions and GC | Circuit breakers and declared exclusions are honest; checkpoint ≠ full undo. |
| [MCP security best practices](https://modelcontextprotocol.io/docs/2025-11-25/tutorials/security/security_best_practices) (2025-11-25) | [P] | Tool manifests as authorization artifacts; no token passthrough | Tool descriptions are instruction-bearing B2c artifacts | No execution guarantee | Revalidate tools/config per request; no ambient authority. |
| [LangGraph persistence/time travel](https://docs.langchain.com/oss/python/langgraph/use-time-travel) (2025–2026 docs) | [P] | Graph state machine, not an OS boundary | Thread checkpoints and cross-thread store | Replay/fork; nodes re-execute, side effects must be idempotent | Durable execution is not undo; replay can repeat external effects. |
| [E2B runtime](https://github.com/e2b-dev/infra/blob/main/docs/ARCHITECTURE.md) and [sandbox docs](https://docs.e2b.dev/sandbox) (current 2026) | [P] | Firecracker microVM per session; control plane separate | Pause/resume preserves memory and filesystem; fork | Full VM snapshots | Strong isolation/checkpoint primitives, but not causal or semantic undo. Default ~512 MiB conflicts with ReAssay memory target. |
| [OpenHands runtime](https://docs.openhands.dev/usage/architecture/runtime) (current 2026) | [P] | Container per conversation; classifier + human confirmation | EventStream, condenser, persisted state | Disposable sandbox/git | Security analyzer is per-action control, not an isolation boundary. |
| [OpenAI Agents and sandboxes](https://developers.openai.com/api/docs/guides/agents/sandboxes) (2026) | [P] | Explicit harness control plane vs sandbox compute plane | Durable sessions, compaction, steering | Sandbox snapshots and resume | Keep control and compute separate; credentials are runtime config, never prompt content. |
| [Microsoft Agent Framework](https://learn.microsoft.com/en-us/agent-framework/overview) (2025–2026) | [P] | In-process agent/workflow harness; opt-in file access | `AgentSession`, per-call persistence, compaction | Serialize/resume, not rewind | OTel by default; session-scoped file access fails closed. |
| [AWS AgentCore runtime sessions](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/runtime-sessions.html) (current 2026) | [P] | MicroVM per session, ephemeral filesystem, identity/session pinning | Same session ID reuses VM; 8 h cap | Deployment rollback only | In-VM permission bits are not enforced; credentials reachable via MMDS. Scope role narrowly. |
| [Letta/MemGPT](https://docs.letta.com/concepts/memgpt) (2023–2025) | [P]/[R] | Stateful memory service behind APIs | Core/archival/recall; self-editing blocks; lossy compaction | DB persistence, not rewind | Self-editing memory is the opposite of ReAssay's append-only tape. Derived memory must stay outside the tape. |
| [Rivet agentOS](https://rivet.dev/agentos/) (current 2026) | [P] | In-process WASM/V8 isolates, scoped host functions | Durable actors | Durable state, not semantic undo | Vendor-reported ~22 MB/instance and 4.8 ms start; trust model differs from hardware isolation. Potential future adapter only. |
| [The Irreversibility Budget](https://arxiv.org/abs/2609.00275) (AgenticOS@SOSP 2026) | [W] | Reserve → confirm → cancel ledger per principal | Not primary focus | Cumulative residual-risk accounting | Extends ReAssay's time-bounded `irreversible_wait_limit` with aggregate exposure. Pricing is open. |
| [Four Contracts / Flight Recorder](https://binds.ch/blog/four-contracts-epfl-ai-center-2026) (2026-11-06) | [W] | Effect, state, composition, intent contracts | Hash-chained action evidence | Effect contract asks when an action becomes real | Good vocabulary; keep tamper-evident evidence, reject on-chain anchoring for local-first ReAssay. |
| [Rabbit OS3](https://www.wired.com/story/rabbit-r1-os3-jesse-lyu) (2026-09-22) | [M] | Cloud-hosted agent product | Product-level claims | No stated contract | "Agentic OS" is a product label here, not an architectural lesson. |

## 3. Convergent findings

1. **Control plane and compute plane should be separate.** OpenAI, OpenHands,
   E2B, and AgentCore all converge on this. Running the harness inside the
   sandbox merges orchestration with model-directed execution.
2. **A small always-invoked mediator beats model judgement.** AIOS uses kernel
   managers; Codex uses OS-enforced profiles; Claude Code adds circuit breakers
   that no allow rule can bypass. Classifier approvals are useful UX but not a
   security boundary.
3. **Closed operation languages are a real boundary.** AIOS syscalls and LSFS's
   composite→atomic mapping validate ReAssay's parser and registered atom set.
   Natural-language or semantic resolution should be advisory only.
4. **Checkpoint is not undo.** VM snapshots restore bytes; LangGraph replay
   re-executes side effects; Claude Code's rewind excludes Bash edits, symlinks,
   external edits, and remote effects. ReAssay's inverse-before-mutation rule is
   stronger and more honest within its declared scope.
5. **Context is not history.** Letta and most harnesses let memory be edited or
   compacted. ReAssay's append-only tape with derived context selection is a
   defensible distinction, but needs explicit provenance labels.
6. **Observability baseline is OpenTelemetry plus pinned evaluation.** Bench-
   marks such as OSWorld 2.1 show state-only grading can miss harmful actions;
   cold-start numbers vary by measurement boundary. Report honest scopes.
7. **Memory and deployment costs are architectural.** MicroVM-per-session is
   expensive relative to ReAssay's <1 GB target. In-process isolates are cheaper
   but have a different trust model. Neither should be the default foundation.

## 4. Decisions for ReAssay

### Accept into future contracts

- **Complete mediation rule**: no client-, tool-, or model-supplied text creates
  authority; no Workspace path is reached except through the Workspace service.
- **Explicit trusted computing base**: parser, grant resolution, Workspace
  adapter, journal, and application services. HTTP, CLI, web, and providers are
  outside it.
- **Provenance labels** on Session events (user / tool / retrieved / derived),
  with context selection recorded as a derived artifact rather than tape mutation.
- **Deny-wins, versioned permission profiles** with narrower grants overriding
  ancestors, explicit escalation, and host-enforced boundaries where escape is
  possible.
- **Typed effects**: reversible / compensable / irreversible / unknown, with
  declared residual risk. Record preparation, commit, undo, and unresolved as
  separate evidence.
- **Bounded task hygiene**: loop budgets, token/time budgets, and reaping of
  abandoned turns; reserve effect budget before irreversible work.
- **Telemetry evidence fields**: grant decision, configuration revision,
  provenance, send boundary, effect lifecycle, and correlation IDs.
- **Acceptance cases**: indirect injection via tool results, path/symlink
  escape, stale send, duplicate provider delivery, rollback conflict, and
  visible sandbox denial.

### Explicitly reject for the foundation

- Model-as-kernel or model-as-authority designs.
- Self-editing or lossy compaction of the authoritative Session tape.
- Unqualified "checkpoint" claims, "restore = undo", or snapshot-only
  reversibility presented as transactional.
- MicroVM-per-session as the default runtime; optional sandbox adapters only.
- Treating classifier approval, natural-language rules, or tool manifests as
  isolation boundaries.
- Token passthrough, ambient authority, or credentials in prompts/Session tapes.
- On-chain anchoring of local evidence.

### Defer pending evidence

- Capability microkernels and formal-methods designs from early workshops.
- Semantic filesystem resolution as anything more than advisory search.
- Cumulative irreversibility budgets: promising, but pricing and dependency
  modelling are unsolved.
- WASM/V8 isolate adapters: measure memory, trust, and native host function
  boundaries before adopting.

## 5. Impact on current implementation

No roadmap module is changed by this survey. Workspace 2b2b remains the current
focus. The accepted items will be introduced by updating architecture contracts
first, then implementing one module at a time with the same
implementation/test/audit loop.

## 6. Source integrity notes

- Benchmark speedups, cold starts, memory numbers, and scale claims are
  author/vendor-reported unless independently measured.
- Workshop and position papers are labelled [W]; they are early signals, not
  stable interfaces.
- Product documentation describes intended behaviour; it is not proof of
  containment under adversarial use.
- "AIOS" is overloaded: Alation uses the same name for a data-governance
  product. Qualify names in future discussions.
