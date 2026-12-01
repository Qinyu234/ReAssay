# Authority — Working Draft

> Status: central unresolved design concern, especially for composed Workflows.

## Goal

Every operation has an identifiable principal and explicit authority over workspace paths, tools, processes, network, and secrets. Permission checks should be understandable to the user and consistent between Bash syntax, dedicated tools, subagents, and resumed work.

## Candidate model

- A principal is a human, root agent, subagent, or service actor.
- A grant contains allowed operation families, workspace/path scope, network scope, secret references, and delegation depth.
- A child grant cannot exceed its parent. Workflow composition cannot synthesize extra permissions from individually granted operations.
- Evaluate permissions on the compiled instruction, not just the original command string. A command such as recursive `rm`, `cp`, or `find` can expand to many paths.
- Re-check grants at execution/commit and after pause/resume. Revocation must take effect for future operations.

## Workflow's difficult permission problem

A Workflow can combine commands, delegate to subagents, wait for jobs, and resume later. The authorization model must state whether grants are checked per operation, at workflow admission, or both. It must prevent a broad workflow wrapper from laundering a denied operation, preserve attenuated grants across delegation, and handle permission changes while paused. This design is not settled; no workflow DSL should be designed without this model.

## Bash and host boundary

The allowlist, parser, path resolver, and executor must agree. Arbitrary shell execution is a major boundary change: pipes/redirection may be safely lowered while command substitution, process substitution, loops, and external programs may escape a narrow filesystem model. Network commands, environment variables, and secret-bearing files need explicit policies. Never assume syntactic restriction alone is a sandbox.

## User control

Bash builtins/syntax and external utilities have different authority surfaces. External utilities such as `find`, `xargs`, `sed`, and `awk` can traverse or transform broad path sets; network commands, environment variables, and secret-bearing files need explicit policy. Reference manuals describe behavior, not authorization grants, and syntax restriction alone is not a sandbox.

Read-only, reversible local operations may need different interaction from external, destructive, or irreversible actions. `rm` in the filesystem model removes visibility while retaining reconstructible content; physical purge, publish, deploy, and remote mutation are separate authority classes.

In the default reversible-first mode, an irreversible action waits at its conflict point for a bounded period; timeout must stop, cancel, or surface a human decision without executing it. History-adjusting compensation is manual opt-in and may change the interpreted logical history for stale-read conflicts, but it cannot rewrite actual Execution History, widen a principal's grants, or authorize an otherwise denied side effect. Exact prompts and timeout outcomes remain open.

## Open decisions

PDP/PEP split; where grants live; path-prefix semantics; environment/secret isolation; command approval granularity; subagent attenuation; workflow-level authorization; cross-process token revocation; how permission denials appear in Context, Execution History, and Trace.
