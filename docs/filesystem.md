# Filesystem — Working Draft

> Status: draft for manual revision. This document owns Linux file/directory commands, their stable syntax and lowering to a small reversible instruction set. “Filesystem” is the domain name; the supported surface is still undecided.

## Purpose

Let an agent enter an existing development tree with little workflow friction, while allowing the workspace at a selected time to be reconstructed reliably. Keep commands familiar, syntax narrow and predictable, and the instruction set small enough that model use, permission checks, and replay stay manageable.

## Candidate Linux Bash surface

This is an inventory to select from, not a promise of compatibility. Separate Bash language/builtins from external programs: `pwd`, `cd`, `pushd`, `popd`, `read`, `printf`, `test`, `[[ ]]`, and `type` are Bash behavior; `ls`, `find`, `cat`, `head`, `tail`, `grep`, `rg`, `stat`, `wc`, `touch`, `mkdir`, `rmdir`, `cp`, `mv`, `rm`, `ln`, `chmod`, `truncate`, `tee`, `sed`, `awk`, `patch`, `diff`, `cmp`, `comm`, `tar`, `gzip`, `zip`, `unzip`, `basename`, `dirname`, and `realpath` are external utility candidates. Common variants include recursive `-r/-R`, glob/path filters, bounded line/range options, and output context options. Host/system commands (`df`, `du`, `mount`, `findmnt`) may be outside workspace semantics. Reference manuals are collected under [`refernece/`](refernece/README.md); this candidate list is intentionally narrower than those manuals.

Common syntax candidates: quotes/escapes; variable and parameter expansion; tilde and glob expansion; `<`, `>`, `>>`, stderr redirection; pipes; `&&`, `||`, `;`; command substitution; subshell/grouping; `if`/`case`; loops/functions; background jobs and status (`$?`, `PIPESTATUS`). Each construct adds parsing, authority, and replay questions. Initial syntax should avoid arbitrary execution and only include forms that compile deterministically.

## Minimal syntax boundary

Keep syntax as a small, explicit language rather than “Bash except for a denylist.” Candidate first layer:

- Simple command plus arguments; support single/double quotes and escapes so paths and patterns can be passed reliably.
- Newline/`;` for sequence, `&&`/`||` for status-gated sequence, and `|` for command composition.
- `<`, `>`, `>>` for file input/output; each redirection must compile to an explicit read or reversible write effect.
- Bounded pathname globbing, expanded against the same cwd, ignore, and authority rules as other path discovery.

This boundary is provisional. Common human command idioms include search→filter→context (`rg | sed/head/wc`), short-circuit chains (`check && edit || report`), transform→redirect (`sed/awk ... > file`), and discovery→batch actions (`find ... -print0 | xargs -0 ...`). Preserve their useful composition where effects can be made explicit; do not assume that allowing a command name means accepting its full scripting language.

Parse the complete input into a source-linked syntax/DAG before execution. Then resolve dynamic glob/find results and calculate concrete read/write effects at each node's execution boundary, against its observed workspace state; authorize and lock those effects before commit. Independent nodes may run concurrently. `&&`/`||` and pipeline data edges impose dependencies. Do not claim that all dynamic effects can be preflighted before the first node runs.

The minimal core candidate leaves variable/command/process substitution, grouping/subshells, loops/functions, and background shell jobs out. Do not equate that with dismissing common human use: separately assess bounded parameter/brace expansion, simple `for path in ...` as explicit fan-out, and constrained `find`/`xargs` forms. Keep arbitrary command generation (`eval`, `sh -c`), sourced scripts, and unbounded dynamic execution outside unless a real workflow justifies their authority and replay cost. Preserve source spans, define per-node or per-group partial-failure semantics, and reject unsupported syntax before any effect.

### Common idiom inventory

| Idiom | Useful constrained form | Main design cost |
|---|---|---|
| Search and inspect | `rg`/`grep`/`find` with bounded filters, then read/context/count transforms | Read-set includes directory enumeration and file versions; output order and ignore/symlink rules must be stable. |
| Filter pipeline | A pipeline of bounded, side-effect-free stream filters | Pipeline stages are concurrent and data-dependent; define exit status, cancellation, and output ordering. |
| Conditional chain | `;`, `&&`, and possibly `||` over simple commands | Later effects depend on prior status; commit each node or define an atomic group. |
| Write transformed output | `<`, `>`, `>>`, `tee`, or a restricted text transform | Destination is a write effect; `>` replacement and `>>` append need different reversible records. |
| Discover then mutate many paths | `find` plus a constrained batch operation or structured path vector | Materialize targets from one snapshot; check the whole target set and revalidate before mutation. Avoid newline-delimited path parsing. |
| Directory-tree operations | Recursive copy/move/remove with explicit link and metadata policy | Needs subtree read/write scope; avoid per-descendant history explosion. |

Treat `find -print0 | xargs -0` as a common but higher-risk idiom: NUL framing handles unusual path names, while arbitrary child commands, `xargs -P`, and the discovery-to-mutation race still need a constrained fan-out contract. Bash `&`/`wait` is not required to obtain parallelism; the executor can schedule independent compiled nodes.

## Proposed minimal filesystem ISA

Start with seven candidate atoms:

| Atom | Semantics | Why keep it |
|---|---|---|
| `read(path, selector?)` | Return bytes or a bounded view | Basic observation |
| `list(path, selector?)` | Return direct entries and required metadata | Basic directory observation |
| `write(path, bytes)` | Create or replace a file | Create and redirect |
| `edit(path, anchor, replacement, mode)` | Apply bounded local edit with exact match semantics | Avoids whole-file rewrites; gives models a direct edit target |
| `remove(path, recursive?)` | Remove visible binding/subtree, retaining content for reconstruction | Stable semantic removal avoids huge recursive logs |
| `move(source, destination)` | Move one binding/subtree atomically | Directory rename as one operation |
| `make_dir(path, parents?)` | Create empty directory and optional parents | Supports empty dirs and `mkdir -p` |

Names/signatures remain open. A smaller set is not automatically better: keep a dedicated atom if composition is unreliable for models or causes disproportionate instruction/replay growth. `sed` is a candidate shell form, but models often handle it poorly. Compare restricted `sed` with custom `edit` variants (unique literal anchor, line/hash anchor, splice) in the language-specific agent tasks.

## Syntax-to-ISA binding

Every supported shell form has a deterministic parse and lowering rule. Compile to explicit dependency edges, read/write effects, and then ISA records. Derived commands may combine atoms with bounded pure transformations. For example, `cp` is read+write; `grep` and `find` are list/read plus filtering; recursive `rm` becomes one subtree removal or a deterministic list of removes. If composition causes disproportionate log/replay growth, unstable authorization, or repeated model failure, keep a justified dedicated atom; otherwise do not add one.

## Reconstructing workspace snapshots

Forward/backward is a workspace reconstruction mechanism, not a user-facing undo stack. Mutating instructions retain enough prior binding/content references to reconstruct selected states. `rm` is not physical deletion. Directory move/remove must avoid descendant expansion where it would create excessive history. Missing payload or mismatched preconditions stop reconstruction rather than guessing.

SQL links source-command spans to compiled instruction sequence numbers in [Execution History](execution_history.md). One central HLC is the temporal ordering source. Avoid a second timestamp/order authority. Trace can refer to Context records and filesystem instruction/HLC boundaries without copying file payloads.

## Bash feature allocation

- This document: file/dir commands, path/content syntax, lowering, reversible effects.
- [workspace.md](workspace.md): cwd, project root, real tree integration, ignore rules and links.
- [context.md](context.md): model-facing command/tool calls and provider-specific edit schemas.
- [execution_history.md](execution_history.md): committed instruction records, explicit backward compensation, and snapshot reconstruction.
- [workflow.md](workflow.md): sequencing, jobs and permissions of composed work.
- [experiment.md](experiment.md): command/atom subset evaluation.
- [concurrency.md](concurrency.md): conflicting access and ordering.
- [trace.md](trace.md): source-to-instruction links and outcomes.
- [authority.md](authority.md): allowlist, grants, approvals and host boundaries.

## Open decisions

Exact Bash syntax and options; symlinks and permissions; edit atom shape; subtree representation; command results/errors; central HLC allocation; SQL engine; snapshot/checkpoint policy; retention horizon. See [model_visible_tools.md](refernece/model_visible_tools.md), [agent_tool_inventory.md](refernece/agent_tool_inventory.md), and [instruction_catalog.md](refernece/instruction_catalog.md) for vendor tool evidence and the broader command/context inventory.
