# Agent Capability Inventory and API Mapping

Research appendix, not an API promise. It merges upstream Bash, utility,
and agent-tool references with official product documentation. Equivalent
capabilities are grouped; product-specific behavior and incompatible contracts
remain listed as variants. A feature appearing in product documentation does
not imply that it is enabled or callable in every runtime.

## Expression scale

- **Direct**: the current concept/API draft already names the operation or fact.
- **Compose**: can plausibly compile through a small, bounded grammar into the
  current APIs and filesystem instructions.
- **Partial**: the concept owns it, but behavior or a state transition is not
  specified enough to claim compatibility.
- **Gap**: no current API/grammar represents it. Do not emulate it silently.

These are design-fit judgments from the documents, not implementation results.
The current core owners are six objects (filesystem, workspace, context,
history, workflow, experiment), three cross-cutting documents (concurrency,
trace, authority), and two interaction surfaces (human_interface,
model_actuation); `6+3+2`, not a separate extra-owner or parallel kernel.

## Why collect these capabilities

The inventory is meant to connect common human- and model-used functions to
the APIs needed for multiagent + multiuser use. The current operating topology
is still singleplayer + multiagent. Treat microservice APIs as stable capability
boundaries, then compile a deliberately finite instruction language into them.
That allows useful operations to compose while making their inherent authority,
concurrency, ordering, recovery, and failure complexity visible. The goal is
not to reproduce every vendor tool or to flatten that complexity behind a large
collection of one-off commands.

## Model-facing capabilities

| Deduplicated capability | Variants worth retaining | Owner(s) | Fit |
|---|---|---|---|
| Read file or media | Whole file; line/byte range; bounded multi-read; text vs image/media; notebook/cell reads | filesystem, workspace, context | Partial: bounded reads fit; media payload and notebook identity need contracts |
| List and inspect paths | Directory listing, metadata/stat, file type, cwd, path resolution | filesystem, workspace | Compose: `pwd` can be constructed; root/cwd and metadata rules need bounds |
| Find paths | Glob, recursive listing, file-type filters, hidden and ignored files, result limits/order | filesystem, workspace | Compose: bounded glob/list; ignore and hidden semantics must be explicit |
| Search content | Literal or regex; recursive; include/exclude globs; context lines; count/path-only; structured output | filesystem, workspace, trace | Compose: finite `rg`/grep profile; preserve vendor option differences and output limits |
| Create or overwrite file | New-file creation, full replacement, heredoc or redirected output | filesystem, authority, history | Partial: create-vs-overwrite precondition, atomicity, and inverse need definition |
| Edit existing content | Exact unique replacement, replace-all, line insertion, anchored/ranged edit | filesystem, context, authority, history | Partial: Claude/Gemini literal semantics, Kimi stale-read rejection, and DSH editor forms differ |
| Apply structured patch | Create/update/delete hunks; client-applied patch; preview/diff; partial failure | filesystem, authority, history, trace | Partial: base version, hunk atomicity, receipts and inverse construction are unspecified |
| Move, copy, link, remove, make directory | Recursive variants; symlinks; overwrite conflicts; `rm`/move semantics | filesystem, workspace, history, authority | Partial: tree effects need reversible records; remove is logical/reconstructible, not host deletion |
| Run a command | Foreground command, cwd, timeout, env, stdout/stderr, exit status, shell persistence | workflow, workspace, authority, trace | Partial: only the bounded command grammar is plausible; arbitrary shell is a gap |
| Compare or inspect changes | Diff, changed paths, patch preview, status, tool-result inspection | filesystem, workspace, trace | Partial: diff/preview can be composed; stable snapshot base and result contract needed |
| Discover/load tools | Tool search, lazy schema loading, profile/mounted tool sets, MCP-backed tools | context, authority, trace | Partial: context can carry the active tool schema; registry/discovery lifecycle is absent |
| Use web or external tools | Search/fetch, browser/computer interaction, LSP, image/media, MCP calls | workflow, authority, context, trace, experiment | Gap/partial: invocation can be traced and authorized, but no common operation contract exists |

### Product-specific contracts and conflicts

- **Editing is not one interchangeable tool.** Claude and Gemini document exact
  literal replacement (often unique-match by default); Kimi requires a prior
  read and rejects stale content; DSH has view/create/replace/line-insert
  operations; OpenAI Apply Patch is a structured patch protocol. Preserve these
  as adapter behavior and test dimensions, not separate core APIs by vendor.
- **Tool availability is runtime-specific.** DSH tools can be profile-selected;
  Qwen tools may be opt-in; ZCode documents tool search but the public
  documentation does not expose a complete initialized schema; Codex CLI varies by
  configuration. Do not infer a model-visible contract from a product feature.
- **Shell results vary.** Upstream schemas differ on cwd, timeout, environment,
  background execution, PTY, stdout/stderr, attachments, spill references,
  approval callbacks, and persistent shell state. Record variants rather than
  normalizing away observable behavior.
- **Read results vary.** Range limits, multi-file ordering, media blocks,
  notebook cell IDs, truncation, and continuation/spill handles are not uniform.
- **Search is not execution.** Search output should remain structured path/text
  data. Do not implicitly turn matching lines or paths into `xargs` commands.

## Human and harness capabilities

| Deduplicated capability | Variants worth retaining | Owner(s) | Fit |
|---|---|---|---|
| Start and select work | Start/clear; select or switch workspace, folder, model, profile | workspace, context, authority | Partial: workspace is a lightweight desktop-like multi-folder surface, reader-first; not a full IDE contract |
| Resume or branch context | Continue/resume, fork, rename, inspect current context, attach input | context, history, trace | Partial: message history has six operations; fork/rename and selection lifecycles need definitions |
| Compact context | Summarize/compact, preserve boundary, continue from compacted context | context, experiment, trace | Partial: boundary can be represented; summary fidelity and replay identity remain open |
| Project instructions and skills | Discover/read scoped instruction files; find/enable/install/invoke/reload skills | workspace, context, authority, experiment | Partial: source/scope can be pinned; do not import product memory policies |
| Plan and todo | Plan mode, todo list/update, exit-plan confirmation | workflow, context, authority | Partial: no workflow DSL adopted; vendor UX and approval boundaries vary |
| Steer, ask, interrupt, cancel | Human message injection; pause/continue; cancellation and acknowledgement | context, workflow, concurrency, trace | Partial: control ownership, cancellation point and partial result must be recorded |
| Review and approve | Permission mode, allow/deny, diff review, per-call approval, path/tool grants | authority, workflow, trace | Partial: common owner exists; approval granularity and persistence differ by product |
| Delegate and manage agents | Spawn, fork/partition, list, message, wait, resume, interrupt, join | workflow, context, concurrency, authority, trace | Partial: context/grant inheritance, ownership, cancellation and result join need contracts |
| Manage long-running work | Background jobs, status/output, notifications, timeout, kill/signal, PTY input | workflow, concurrency, authority, trace | Partial: job handles may fit workflow; PTY and process semantics are gaps |
| Manage integrations | Connect/disconnect provider, inspect active tools/grants | authority, context | Partial: active definitions/grants can be represented; connection UX/lifecycle is absent |
| Inspect and recover | Status, logs, trace view, checkpoint, restore, historical snapshot selection | trace, history, workspace | Partial: snapshot reconstruction is central; UI/read APIs are not specified |

`workspace` should describe the user's working surface: one or more folders and,
where useful, selected software surfaces. Keep it deliberately light and
reader-first. Folder navigation, reading, and reference inspection are the
default; editor automation or full VS Code feature parity is not implied.

## Bash and utility surface in upstream references

The manuals include more than filesystem commands. This is a broad study list,
not the supported grammar. Builtins/syntax and external programs are separate.

- **Paths and navigation:** `pwd`, `cd`, `pushd`, `popd`; absolute/relative
  paths, `.`, `..`, tilde, glob and brace expansion; `basename`, `dirname`,
  `realpath`, `readlink`.
- **Inspect/read:** `ls`, `find`, `stat`, `file`, `cat`, `head`, `tail`,
  `read`, `printf`.
- **Filesystem effects:** `mkdir`, `rmdir`, `touch`, `cp -r`, `mv`, `rm -r`,
  `ln`, `chmod`, `chown`, `truncate`, `install`, `mktemp`.
- **Search and text processing:** `grep -r/-R`, `rg` (`-n`, `-i`, `-F`, `-g`,
  `-t`, `-l`, `-L`, `-c`, `-C`, `-A`, `-B`, `--hidden`, `--no-ignore`,
  `--files`, `--json`, `--follow`); `sed` (ranges, substitution, `-i`);
  `awk` (record/field transforms); `cut`, `sort`, `uniq`, `wc`, `tr`,
  `xargs`, `tee`, `diff`, `cmp`, `comm`, `patch`.
- **Archives and space:** `tar`, `gzip`, `gunzip`, `zip`, `unzip`, `du`, `df`,
  `mount`, `findmnt`, `sha256sum`.
- **Syntax and control:** quoting/escaping; assignments, `export`, `unset`,
  `source`; parameter/command/arithmetic/process substitution; pipelines
  `|`/`|&`; lists/newlines/`;`/`&&`/`||`; `<`, `>`, `>>`, stderr redirection,
  here-documents; grouping/subshells; `if`, `case`, loops, functions,
  `return`/`break`/`continue`, `test`, `[[ ]]`, `$?`, `PIPESTATUS`; `&`, jobs,
  `wait`, signals.

Composition candidates seen in practice include `rg | head/wc` and `diff`
followed by edit/patch. Their presence in references does not commit the grammar
to arbitrary programs, environment expansion, `&&`/`||` branching, `find -exec`,
arbitrary `xargs` commands, shell scripts, `eval`, or job control.
See [instruction_catalog.md](instruction_catalog.md) for the broader command
catalog and Bash manuals for full syntax.

### Small grammar fit

The current [filesystem specification](../filesystem.md) defines a purely
declarative, zero-scripting subset parsed via an existing shell parser library
(no hand-written parser code): simple commands, literal quoting/escaping,
bounded path globs, sequential `;`, typed read-only pipelines (`|`), and
`<`, `>`, `>>`. This grammar preserves familiar Linux Bash file/directory use
while lowering effects cleanly across the two separated ISA layers—bottom pure
`File` (`file.read`, `file.splice` with canonical `file.line_replace`,
`file.grep`, `file.diff`) and upper `Filesystem` Merkle trees (`fs.resolve`,
`fs.ls`, `fs.tree_diff_refs`, `fs.bind`, `fs.rm`, `fs.mv`, `fs.mkdir`,
`fs.rmdir`). Model-specific edit tools belong to `Preset`
([`../session.md`](../session.md)) and lower deterministically to
`file.line_replace`/`file.splice + fs.bind` (`sed` is excluded from the `File`
kernel).

| Common form | Candidate lowering through current concepts | Main unresolved edge |
|---|---|---|
| `pwd`, path arguments, `cd` | workspace cwd/path resolution; `pwd` is a constructed result | cwd lifetime, root escape, symlink normalization |
| `cat`, `head`, `tail`, `read` | `fs.resolve` + `file.read` with a bounded selector | byte vs line ranges, encoding, truncation |
| `ls`, `find`, `glob` | `fs.ls` plus bounded path filtering; workspace ignore/root rules | stable ordering, symlinks, huge result continuation |
| `grep`/`rg` | `fs.ls` + `file.grep` (linear-time RE2) finite read-only profile | regex subset, output form, ignore/hidden options |
| `cp`, `mv`, `rm`, `mkdir` | Compile to `fs.resolve`/`fs.bind`/`fs.mv`/`fs.rm`/`fs.mkdir`; persist `forward_ops`/`compensation_ops` in `history` | recursive tree fan-out caps and flag allowlists |
| Exact text replace (`Preset` edit tool) | `Preset` adapter rejects stale/ambiguous anchors and lowers to `file.line_replace`/`file.splice` + `fs.bind` | unique-vs-all, line anchors, overlap and encoding |
| `diff` then patch/edit | `fs.tree_diff_refs` + `file.diff`; compile patch hunks via `Preset` adapter to `file.line_replace`/`file.splice` + `fs.bind` | base snapshot, hunk atomicity, partial failure |
| `rg ... \| head/wc` | Pure bounded pipeline; output remains typed data for the next stage | pipe type, cancellation, output caps and exit status |
| `find ... \| xargs ...` | Rejected in declarative grammar; use typed `fs.find` PathVector + explicit bounded batch ops instead | never split arbitrary text into command execution |
| `>`, `>>`, `tee` | Explicit `file.line_replace`/`file.splice` + `fs.bind` destinations; trace each effect and its CAS compensation | replace vs append, multiple targets, partial writes |
| `&`, `jobs`, `wait`, `kill` | Not Bash grammar; explicit concurrency/workflow job handles (`WaitingTool`) | process lifecycle, cancellation, authority and partial results |

A conservative grammar does not cover Bash as a scripting language. Variable,
command, arithmetic and process substitution; grouping/subshells; loops,
functions; `eval`/`sh -c`; and Bash job control add dynamic effect and authority
semantics. Keep them as explicit gaps unless evaluation shows they are needed.
Product controls such as plan, approval, tool loading, subagent lifecycle,
browser/MCP, and compact belong to the other concept APIs and are not shell
syntax.

## experiment and trace capabilities

experiment is the evaluation goal; it is not limited to testing filesystem
syntax. Model-client invocation belongs inside an experiment run, not in a
separate top-level model_client concept.

| Capability | Canonical owner | Fit / boundary |
|---|---|---|
| Evaluation objective, task cases, datasets, expected results/assertions | experiment | Partial: the document needs explicit case/version identity |
| Base project/workspace and pre-operation snapshot | workspace + history; referenced by experiment | Partial: pin exact snapshot and relevant ignored/tracked scope |
| Model/provider/harness/tool schema/context/compiler/ISA/concurrency variants | experiment; inputs referenced from context, workspace, concurrency | Partial: pin identities/versions before each run; omit credential values |
| Run, case, attempt, retry, parent/replicate identity | experiment + trace | Partial: IDs and retry semantics are not yet specified |
| Human, deterministic, and model-based graders; scores and labels | experiment | Gap/partial: grader input/output schemas and aggregation are open |
| Paired comparison, A/B, repeated trials, confidence/variance | experiment | Gap/partial: use same dataset/base/evaluator; statistical protocol remains open |
| Replay/backtest of recorded actions and state | history + context + trace, evaluated by experiment | Partial: distinguish deterministic historical reconstruction from calling the model again |
| Model request/response, tool call/result/error, stream and token/cost/latency | context + trace; aggregate in experiment | Partial: keep message ownership in context and metrics/run attribution in experiment |
| Command source, compilation/effects, forward/compensation IDs, HLC, state changes | history + trace | Partial: history is reconstruction truth; trace links observations and causes |
| Tests/build outputs, diffs, artifacts, logs, screenshots, human review | experiment references artifacts; trace records event/ref | Partial: payload location, privacy, retention and completeness are open |
| Cancellation, authority decision, waits, lock/conflict, stale read, history adjustment | authority + concurrency + trace; compare in experiment | Partial: record outcome and mode; never erase actual HLC execution facts |
| OTel export and standard span/metric/event names | trace export/adapter; experiment consumes aggregates | Compose: telemetry convention is useful, not the canonical replay store |

### Evaluation record separation

- **experiment** owns what was compared: objective, dataset/case version,
  variant, run/attempt identity, grader/metrics, aggregate result, artifact refs.
- **context** owns the exact messages/tool definitions/calls/results presented
  in the model context, including compact boundaries.
- **history** owns filesystem forward/compensation effects and snapshot
  reconstruction. It does not own scores or every diagnostic log.
- **trace** links run/case/context/tool/action/HLC/artifact/authority events. It
  is evidence and correlation, not by itself a guarantee of replay completeness.
- **concurrency** owns observed versions, waits, conflicts, cancellation and
  any explicitly opted-in history adjustment. Actual order remains the central
  HLC order.
- **authority** owns grants and approval decisions; secrets are not evaluation
  records.

OpenTelemetry's span/event/metric vocabulary is a useful export and naming
reference. It should not replace canonical context or history: a
telemetry pipeline may sample, redact, or omit payloads. Keep replay/backtest
requirements explicit about which exact payloads and versions are retained.

## Optional OpenUI inspiration (not adoption)

[OpenUI](https://www.openui.com) is an optional external reference for
constrained generated UI. OpenUI Lang describes components from a registered
component library; a streaming renderer renders model-generated component trees;
integrations target existing apps/frameworks. Relevant inspiration for
`human_interface` is component-library-constrained rendering, progressive
streaming, inspection, and explicit action handling. It is **not** a required
dependency, a fourth surface, a new kernel object, a silent-apply mechanism, or a
replacement for `model_actuation`, `authority`, `concurrency`, `trace`, or
recorded `history`. Source checked 2026-12-07; see also
<https://github.com/thesysdev/openui>.

## Sources

Upstream official tool references are indexed in [README.md](README.md). This
appendix also consulted official evaluation and telemetry references:

- [OpenTelemetry trace data model](https://opentelemetry.io/docs/specs/otel/trace/data-model/)
- [OpenTelemetry GenAI semantic conventions](https://github.com/open-telemetry/semantic-conventions-genai)
- [Langfuse datasets and experiments](https://langfuse.com/docs/evaluation/experiments/datasets)
- [Langfuse compare experiments](https://langfuse.com/docs/evaluation/experiments/compare-experiments)
- [Langfuse evaluation data model](https://langfuse.com/docs/evaluation/experiments/data-model)
- [OpenAI evaluation best practices](https://developers.openai.com/api/docs/guides/evaluation-best-practices) (functional reference, not a service recommendation)
