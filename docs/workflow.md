# Workflow — Working Draft

> Status: intentionally unresolved. The system already has many usable operations; no new workflow DSL/FSM should be assumed without a concrete gap.

## Why this is hard

Workflow is not merely the list of operations. It may decide what runs next, coordinate long-running or delegated work, react to results, and determine whether execution stops, waits, retries, or resumes. That layer could duplicate Bash composition, Context controls, subagent tools, job controls, or provider product features.

## Major design issue: authority

Workflow permissions are a large unresolved problem. A composite workflow can invoke many individually permitted actions, delegate to a child, pause, and later resume under changed conditions. A valid design must preserve per-operation checks, attenuate authority on delegation, and revalidate on resume. Grouping operations must never create broader authority than the constituent grants. It must also expose which principal/tool is authorized at each step. See [authority.md](authority.md).

## Boundary with Trace

Do not duplicate Bash sequencing as a workflow language by default. Candidate shell composition (`|`, redirections, `&&`, `||`, `;`, grouping, conditionals, loops, functions, command substitution, and backgrounding) belongs to the bounded Bash grammar; Workflow should own only resumable multi-operation control that cannot be expressed there. Full control constructs remain undecided.

[Trace](trace.md) is append-only evidence of what happened: Context sequence links, tool calls/results, Execution History instruction IDs, HLC order, and snapshot boundaries. Workflow, if needed, answers what should happen next. Trace should not become a controller; Workflow should not keep a duplicate history.

## Coordination horizon

Current scope is singleplayer + multiagent: one human owns the experiment/run and may coordinate multiple agents. Multiplayer + multiagent is future work. Dispatching tasks to another agent when the current agent reaches a blocked point is a possible later mechanism, not a current workflow requirement; defer its queue, ownership transfer, and permission rules.

Concurrency has two planned tradeoff modes in [Concurrency](concurrency.md): reversible-first with bounded waits for irreversible actions, and history-adjusting correctness with possible undefined behavior. Workflow does not define their locking, timeout, or reconciliation protocol; any workflow-level mode selection remains open.

## Candidate questions, not decisions

- What concrete task cannot be expressed with current shell syntax, tools, and Context controls?
- Is the missing capability control flow, permission composition, resumability, or merely observability?
- Which of these belongs to Workflow, Context, or Concurrency?
- Can user-defined workflow steps be represented as ordinary instructions with grants, or is another language necessary?
- How do retries and resume avoid duplicating non-idempotent effects?

Do not design a graph editor, FSM, trigger engine, retry system, or workflow ISA until a real agent task demonstrates the missing capability and its permission model.
