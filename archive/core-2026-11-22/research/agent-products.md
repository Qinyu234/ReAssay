# How existing systems model "subagent" vs "session"

ReAssay research note, 2026-11-22. Question: which process-management semantics (ownership, monotonic permission
attenuation, shared-resource concurrency, explicit lifecycle, responsibility for outputs/files) do real systems
implement?

Access caveat: `code.claude.com` did not resolve and `cursor.com` was blocked from this environment, so those two
parts rely on the official pages' indexed excerpts plus Anthropic's engineering blog, flagged where I could not
open the page. Everything else was read from vendor docs.

## 1. Anthropic Claude Code: subagents (in-process) and "agent teams" (sessions)

**Mechanism.** Subagents are agent profiles (description, tools, model) launched by the main agent through the Task
tool; each explores "its area independently" and the parent synthesizes the findings
([sub-agents](https://code.claude.com/docs/en/sub-agents)). Anthropic's engineering write-up describes the same
shape: subagents run "in parallel with their own context windows", with "distinct tools, prompts, and exploration
trajectories", returning condensed results to the lead agent
([multi-agent research](https://www.anthropic.com/engineering/multi-agent-research-system)).

**Ownership / lifecycle.** Who holds the plan: the lead agent decomposes and owns the task, and each subagent gets
"an objective, an output format, guidance on the tools and sources to use, and clear task boundaries". A subagent
ends when it returns one result, and runs *synchronously* — "the lead agent can't steer subagents, subagents can't
coordinate", which Anthropic names as a bottleneck
([same](https://www.anthropic.com/engineering/multi-agent-research-system)).

**Files/outputs.** Anthropic recommends *not* funneling everything through the parent: "subagent output to a
filesystem to minimize the 'game of telephone'", the child writing artifacts and passing "lightweight references
back to the coordinator" ([same](https://www.anthropic.com/engineering/multi-agent-research-system)).

**Permissions.** The sub-agents page has a "Permission modes" section
([sub-agents](https://code.claude.com/docs/en/sub-agents)); whether a child's tool list is intersected with the
parent's is **unverified** — page unreadable here. The newer *agent teams* surface ("Orchestrate teams of Claude
Code sessions") has its own Permissions section and states that a teammate "treats an approval claim relayed from
another agent as untrusted input rather than confirmation from you"
([agent-teams](https://code.claude.com/docs/en/agent-teams)) — a session-level boundary, not a subagent one.
Subagent = in-process child with fresh context and a returned result, not a process; "agent teams" is the vendor
admitting multi-*session* coordination needs its own trust story.

> **Implication for us:** the meaningful line is "child *session*", not "child agent" — put trust, identity and file
> ownership on the session, keep the subagent a context-isolation trick inside one trust domain.

## 2. OpenAI Codex (CLI + Cloud) and OpenAI's sandbox model

**Mechanism.** Codex Cloud "runs coding tasks on OpenAI-managed computers using reusable cloud environments",
configured with repositories, credentials and *network access*. Locally, two independent knobs govern it:
`sandbox_mode` (e.g. `read-only`) and `approval_policy` (e.g. `on-request`); the older `untrusted` approval policy
was removed in CLI 0.149.0 ([help center](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan)).

**Ownership / delegation.** The refreshed CLI advertises "Multi-agent tools: Let agents open, read, or fork other
tasks" and "Worktrees: Keep work for separate tasks in separate Git worktrees"
([same](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan)) — the owned unit is the
*task*, and tasks are forkable, i.e. closer to our "session" than to a nested tool call.

**Approvals as delegated authority.** "Auto-review lets a separate reviewer check eligible actions that would
otherwise pause for your approval"; on denial Codex retries safer or asks
([same](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan)). A second agent holds
approval authority over the first: authority flows *to* a reviewer, never up from it.

**OpenAI's explicit vocabulary (Agents SDK).** `SandboxAgent` + `Manifest` (fresh-session workspace contract: files,
repos, mounts, env), a live *sandbox session* that owns commands and file changes, and saved state/snapshots for
resume. "The outer runtime still owns approvals, tracing, handoffs, and tracking the state needed to resume runs";
"a session does not itself guarantee OS-level confinement"; separate sessions "do not guarantee OS-level isolation".
The page names four pieces: Manifest, **Permissions**, SnapshotSpec, Sandbox lifecycle
([sandbox concepts](https://openai.github.io/openai-agents-python/sandbox/guide/)). Changes land in the sandbox
session's workspace; durability comes from explicit snapshot/session state, not the conversation. **Unverified:** the
full `sandbox_mode` enum (`read-only`/`workspace-write`/`danger-full-access`) and default network policy —
`developers.openai.com` returned HTTP 403 here, so I only have values quoted in the help article.

> **Implication for us:** OpenAI keeps three things apart — agent definition, the session/sandbox that owns files,
> and the outer runtime that owns approvals; permission decisions sit outermost and delegate only down.

## 3. Devin, OpenHands, SWE-agent: session vs sandbox vs task

**Devin CLI subagents — the most explicit attenuation model found.** Subagents "operate in their own conversation
chain — it does not inherit the parent's conversation history"; foreground runs block the parent and prompt per tool
call, background runs are parallel and "unapproved tools are automatically denied" and cannot prompt for new
permissions; each has its own context window and cost ([subagents](https://docs.devin.ai/cli/subagents.md)). Profiles
are enforced capability sets: `subagent_explore` is "read-only codebase tools plus web search; cannot edit files or
fetch arbitrary URLs", `subagent_general` gets "full tool access (foreground) or pre-approved tools only
(background)"; custom profiles declare `allowed-tools`, and `ask_user_question` "is always withheld from subagents".
Nesting is off by default ("only the root agent can") unless a profile sets `max-nesting`
([same](https://docs.devin.ai/cli/subagents.md)).

**Lifecycle.** Subagents are cancellable, *park* on interruption instead of dying, and are resumable by id; resuming
"always run in the foreground, so you can approve any tool calls that were previously denied"
([same](https://docs.devin.ai/cli/subagents.md)). Permission precedence is one-directional — org, session grants,
project-local, project, user — and "a deny rule always wins"
([permissions](https://docs.devin.ai/cli/reference/permissions.md)).

**OpenHands — conversation vs sandbox.** "A conversation is the session shown in the OpenHands application… A
sandbox is the execution environment… used by one or more conversations", and "a separate conversation is not a
security boundary when it shares a sandbox with another conversation"
([conversations and sandboxes](https://docs.openhands.dev/enterprise/conversations-and-sandboxes.md)). Lifecycle is
two orthogonal state machines — `sandbox_status` (STARTING/RUNNING/PAUSED/ERROR/MISSING) and `execution_status`
(IDLE/RUNNING/WAITING_FOR_CONFIRMATION/FINISHED/STUCK) — plus idle-pause, delete-after-pause and a hard 12-hour cap;
on cleanup the transcript survives but "workspace files" and "sandbox state" do not
([same](https://docs.openhands.dev/enterprise/conversations-and-sandboxes.md)).

**OpenHands subagents.** TaskToolSet sub-agents "run **synchronously** — the parent blocks", carry a `task_id` for
resumption, and their concurrency is governed by the *parent's* `tool_concurrency_limit`, not their own
([task tool set](https://docs.openhands.dev/sdk/guides/task-tool-set.md)).

**SWE-agent.** **Unverified** — I did not retrieve SWE-agent's docs, so no claims about its session/task model.

> **Implication for us:** attenuation is implementable as capability subtraction plus removing the approval channel;
> and a child that looks like a session but shares a sandbox is not an isolation boundary.

## 4. Frameworks: ownership and lifecycle as library concepts, not process semantics

**AutoGen.** The only lifecycle primitive is a *termination condition*: a stateful callable over messages since its
last call, evaluated "after each agent responds", combinable with `&`/`|` (`MaxMessageTermination`,
`TimeoutTermination`, `HandoffTermination`, `ExternalTermination`)
([termination](https://microsoft.github.io/autogen/stable/user-guide/agentchat-user-guide/tutorial/termination.html)).
Agents share one process and tool surface; no attenuation concept.

**CrewAI.** Lifecycle = a *process*: `sequential` or `hierarchical`, where a `manager_llm`/`manager_agent` "oversees
task execution, including planning, delegation, and validation. Tasks are not pre-assigned; the manager allocates
tasks to agents based on their capabilities"
([processes](https://docs.crewai.com/v1.15.44/en/concepts/processes.md)). Ownership is managerial, not enforced.

**LangGraph.** A subagent is a *subgraph* (a graph used as a node), and persistence is an explicit choice:
`checkpointer=None` = per-invocation/fresh, `True` = per-thread/accumulating, `False` = stateless, which "runs like a
plain function call. No interrupts or durable execution". It names the concurrency hazard: parallel calls to a
per-thread subgraph "cause checkpoint conflicts", and independent subgraphs need distinct namespaces
([subgraphs](https://docs.langchain.com/oss/python/langgraph/use-subgraphs.md)). Closest thing in framework land to
explicit lifecycle + shared-resource conflict.

**OpenAI Agents SDK.** A *handoff* transfers control — "it's as though the new agent takes over the conversation, and
gets to see the entire previous conversation history" — inside one run, with input guardrails applying "only to the
first agent in the chain" ([handoffs](https://openai.github.io/openai-agents-python/handoffs/)). `Agent.as_tool(...)`
is the documented alternative for "a nested specialist without transferring the conversation". The only attenuation
lever is `input_filter`, which filters *context*, not authority.

> **Implication for us:** borrow their vocabulary (termination condition, checkpoint scope, handoff vs nested call),
> but expect to build ownership, restriction and file responsibility above them.

## 5. Cursor / Windsurf: parallel agents as worktree + Kanban, not processes

**Windsurf.** Parallelism is expressed through git — "Automatically set up git worktrees for parallel Cascade tasks"
([worktrees](https://docs.windsurf.com/windsurf/cascade/worktrees.md), read from the docs index) — with an "Agent
Command Center" to "Manage all of your Windsurf agents — local and cloud — from a single Kanban-style view" and
"Spaces" grouping "agent sessions, PRs, files, and context" ([index](https://docs.devin.ai/llms.txt)).
Worktree-per-task settles write conflicts only; nothing there defines ownership or a permission hierarchy.

**Cursor.** **Unverified** — `cursor.com` and its docs redirect were unreachable; I will not state its concurrency
limits or worktree behaviour from memory.

> **Implication for us:** steal worktree-per-task for the filesystem layer, but it answers "who writes where", not
> "who may do this" or "who answers for the result".

## 6. Where it is just "another chat"

**AutoGen teams** (N agents, one process, one tool surface, no separate lifetime —
[link](https://microsoft.github.io/autogen/stable/user-guide/agentchat-user-guide/tutorial/termination.html));
**Agents SDK handoffs** (same run, same conversation, history copied wholesale —
[link](https://openai.github.io/openai-agents-python/handoffs/)); **CrewAI sequential/hierarchical** (a scheduling
pattern over one crew — [link](https://docs.crewai.com/v1.15.44/en/concepts/processes.md)); **Claude Code
subagents** (explicitly a *context* device, valued for separate context windows and separation of concerns —
[link](https://www.anthropic.com/engineering/multi-agent-research-system)); **OpenHands conversations sharing a
sandbox** (docs say it outright: not a security boundary —
[link](https://docs.openhands.dev/enterprise/conversations-and-sandboxes.md)).

## Comparison table

| System / mechanism | Unit that owns work | How the child ends | Files the child changed | Permissions vs parent |
| - | - | - | - | - |
| Claude Code subagent (Task tool) | lead agent's plan | returns one result; synchronous | artifacts + lightweight reference to parent ([link](https://www.anthropic.com/engineering/multi-agent-research-system)) | per-subagent tool list + "Permission modes"; inheritance **unverified** ([link](https://code.claude.com/docs/en/sub-agents)) |
| Claude Code agent teams | separate Claude Code sessions | teammate exits / approves / rejects | shared repo, per-session context | approvals relayed from another agent are untrusted ([link](https://code.claude.com/docs/en/agent-teams)) |
| Codex Cloud task | managed environment + task | task finishes; forkable | inside that environment | `sandbox_mode` + `approval_policy`; auto-reviewer approves/denies ([link](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan)) |
| OpenAI sandbox agent | sandbox session (Manifest → session → snapshot) | run ends; state saved | workspace of that session | outer runtime owns approvals; `Permissions` first-class ([link](https://openai.github.io/openai-agents-python/sandbox/guide/)) |
| Devin CLI subagent | parent session, per profile | cancel / park / resume by id | shares parent workspace | strictly ≤ parent when background; `ask_user_question` withheld ([link](https://docs.devin.ai/cli/subagents.md)) |
| OpenHands conversation | conversation placed in a sandbox | ERROR/MISSING, idle-pause, 12h cap | deleted with the sandbox | shares sandbox credentials/compute; not a security boundary ([link](https://docs.openhands.dev/enterprise/conversations-and-sandboxes.md)) |
| AutoGen team | team run | termination condition | whatever tools did | none defined ([link](https://microsoft.github.io/autogen/stable/user-guide/agentchat-user-guide/tutorial/termination.html)) |
| CrewAI crew | manager / task order | crew run completes | whatever tools did | none enforced ([link](https://docs.crewai.com/v1.15.44/en/concepts/processes.md)) |
| LangGraph subgraph | parent graph + checkpoint namespace | node returns; persistence per mode | whatever tools did | none defined; parallel-call conflict risk ([link](https://docs.langchain.com/oss/python/langgraph/use-subgraphs.md)) |
| Agents SDK handoff | one run | chain ends | whatever tools did | none; `input_filter` scopes context only ([link](https://openai.github.io/openai-agents-python/handoffs/)) |
| Windsurf parallel Cascade | task + git worktree | task finishes | isolated worktree | not documented ([link](https://docs.windsurf.com/windsurf/cascade/worktrees.md)) |

## What this implies for us

Every system that got serious converged on **three layers, not two**: an agent definition; an execution environment
that owns files and whose lifetime is a state machine (OpenAI sandbox session, OpenHands sandbox, Codex cloud
environment); and an outer authority that owns approvals and delegates only downward (OpenAI "outer runtime", Devin's
org→session→project precedence, Codex auto-review). "Subagent" consistently means *cheap child inside one authority
domain*; "session" means *the thing with its own authority domain, its own file ownership and an explicit end state* —
and the failure mode is public: a child that looks like a session but shares a sandbox is "not a security boundary"
([OpenHands](https://docs.openhands.dev/enterprise/conversations-and-sandboxes.md)). The one asymmetry worth adopting:
permission sets inherited by intersection and only shrinking, no approval channel inside the child, file changes
attributed to the child with the parent owning the reference
([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system),
[Devin](https://docs.devin.ai/cli/subagents.md)).
