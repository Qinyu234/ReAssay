# human_interface

## Edit

Read-first IDE. `.gitattributes` controls text/binary classification, EOL handling, and diff treatment. Logical lines are stored `\n` lines; visual lines are wrapped rows. Commands and selections use logical `(line, char)`.

### Instruction support

| Action | Command |
|---|---|
| Inspect | `stat <path:path>` |
| List | `ls <dir:dir> [--ignore <pattern:char+>]... [--respect-ignore] [--limit <count:line>]` |
| Find | `find <dir:dir> -name <pattern:char+> [--maxdepth <depth:line>] [--case-sensitive] [--hidden] [--include-ignored] [--after <cursor:path>] [--limit <count:line>]` |
| Read | `cat <path:path> [--line <start:line>] [--char <start:char>] [--chars <count:char>]` |
| Search | `grep [-r] <pattern:char+> <path:path> [-F] [-i] [-n] [-A <n:line>] [-B <n:line>] [-C <n:line>] [-m <n:line>] [-l] [-c] [--glob <pattern:char+>] [--type <name:char+>] [--include-ignored] [--multiline] [--after <n:line>] [--limit <n:line>]` |
| Diff | `diff <path:path> <path:path>` |
| Hash | `sha256sum <path:path>` |
| Save | `tee <path:path> <content:file> [--append] [--create-parents] [--expect-absent]` |
| Create file | `tee <path:path> <content:file> --expect-absent` |
| Create dir | `mkdir <dir:path>` or `mkdir -p <dir:path>` |
| Move | `mv <src:path> <dst:path>` |
| Copy | `cp <src:path> <dst:path>` or `cp -r <src:dir> <dst:dir>` |
| Remove file/link/empty dir | `rm <path:path>` |
| Remove tree | `rm -r <dir:dir>` |
| Remove empty dir | `rmdir <dir:dir>` |
| Touch/truncate | `touch <path:path>` or `truncate -s <size:char> <path:path>` |
| Exec bit | `chmod +x <path:path>` or `chmod -x <path:path>` |
| Create workspace | `workspace.create <name:char+>` |
| Open workspace | `workspace.open <name:char+>` |
| Mount | `workspace.mount <virtual_path:path> <source_path:path>` |
| Unmount | `workspace.unmount <virtual_path:path>` |
| List mounts | `workspace.list [--after <cursor:path>] [--limit <count:line>]` |
| Refresh snapshot | `workspace.refresh <virtual_path:path>` |
| Resolve path | `workspace.resolve <virtual_path:path>` |
| Take over write claim | `authority.takeover_write <scope:path> [--from <principal>]` |

### High-level edit operations

| Human intent | Lowering |
|---|---|
| Copy/paste a file or tree | `cp <src:path> <dst:path>` or `cp -r <src:dir> <dst:dir>` |
| Byte/character modification | local editor buffer, then one file-level `tee` on save |
| Move file or directory | `mv <src:path> <dst:path>` |
| Rename | `mv <old:path> <new:path>` |
| Create file | `tee <path:path> <content:file> --expect-absent` |
| Create directory | `mkdir <dir:path>` or `mkdir -p <dir:path>` |
| Remove file, symlink, or empty directory | `rm <path:path>` |
| Remove directory tree | `rm -r <dir:dir>` |
| Add workspace folder | `workspace.mount <virtual_path:path> <source_path:path>` |
| Remove workspace folder | `workspace.unmount <virtual_path:path>` |
| Ripgrep-like search | `grep -r` plus workspace `.gitignore` rules; honor `--include-ignored` when explicitly requested |
| Find paths with ignore rules | `find` plus workspace `.gitignore` rules; `--include-ignored` bypasses them explicitly |

Human document modification is file-level. Editing, pasting, character changes, and line changes stay in the local editor buffer; save sends one complete `tee` for that file. After the save commits, `traceability` recomputes the minimal forward and backward delta paths between the previous and new file snapshots. No per-character or per-line backend command is sent by the human page.
Text copy/paste is a UI-local clipboard operation. It sends no backend instruction and has no filesystem effect. Only `save` sends the file-level `tee`.
`Rendered` emits no mutating commands. `.gitignore` and related ignore files shape search and traversal only; they are not permissions.
`Source` is editable; `Rendered` is read-only. No VS Code Extension API, plugin command, arbitrary shell, local undo, local merge, or unlisted command.

## Brief

Agent session page. Shows the session continuum, exact model context, model spec, and initial permission seed.

### Instruction support

| Action | Command |
|---|---|
| Define agent spec | `agent_spec.define <spec:file>` |
| Read agent spec | `agent_spec.read <agent_spec_id:char+>` |
| Create session | `session.create <agent_spec:file>` |
| Append context pointer/state | `session.append <session_id:char+> <context_id:char+> <kind:char+>` |
| Archive session | `session.archive <session_id:char+>` |
| Read session | `session.read <session_id:char+> [--from <seq:line>] [--to <seq:line>] [--limit <count:line>]` |
| Search session | `session.grep <session_id:char+> <pattern:char+>` |
| Create context | `context.create <model_spec:file>` |
| Append context event | `context.append <context_id:char+> <expected_seq:line> <event:file>` |
| Archive context | `context.archive <context_id:char+>` |
| Read context | `context.read <context_id:char+> [--from <seq:line>] [--to <seq:line>] [--limit <count:line>]` |
| Search context | `context.grep <context_id:char+> <pattern:char+>` |
| Send dialog message | `session.send <session_id:char+> <message:file>` |
| Steer active turn | `session.steer <session_id:char+> <message:file>` |
| Cancel turn | `session.cancel <session_id:char+> [--turn <turn_id:char+>]` |
| Compact | `session.compact <session_id:char+> [--instructions <file>]` |
| Fork session | `session.fork <session_id:char+> [--at <context_id:char+>]` |
| Retry | `session.retry <session_id:char+> [--turn <turn_id:char+>]` |
| Switch model/config | `session.set_model <session_id:char+> <model_spec:file>` |

`agent_spec = preset × model_spec × auth_seed`; `model_spec = provider × model × think_effort`, with later explicit `temperature` and `loop` fields. The base context/session instructions are primitives; the commands above are the human-facing composites.

`session.set_model` changes the active model context and records the change. Changing `preset` or `auth_seed` requires a new session or an explicit fork; an existing session never mutates its pinned `agent_spec`.

## Assay

Evaluation workbench. It has three panes:

- **Workflows**: immutable specs and their run history.
- **Run trace**: recorded steps, attempts, artifacts, failures, and terminal state.
- **Experiments**: studies, cells, oracles, and comparisons.

A workflow is the subject: it executes and records. An experiment never executes steps; it starts workflow runs, grades their recorded outputs, and compares cells.

Workflow parameters such as budget, retry, timeout, edges, and `agent_spec` references are edited in the spec file and committed with a new `workflow.define`. Study parameters such as assignments, `k`, oracles, and metrics are edited in the study file and committed with a new `experiment.define`. Neither is mutated in place.

### Instruction support

| Action | Command |
|---|---|
| Define workflow | `workflow.define <spec:file>` |
| Start workflow run | `workflow.start <workflow_id:char+> <input:file>` |
| Append workflow event | `workflow.append <run_id:char+> <expected_seq:line> <event:file>` |
| Read workflow run | `workflow.read <run_id:char+> [--from <seq:line>] [--to <seq:line>] [--limit <count:line>]` |
| Archive workflow run | `workflow.archive <run_id:char+>` |
| Cancel workflow run | `workflow.cancel <run_id:char+>` |
| Signal workflow run | `workflow.signal <run_id:char+> <signal:char+> <payload:file>` |
| Fork workflow run | `workflow.fork <run_id:char+> [--at <seq:line>]` |
| Edit graph combinators | `series`, bounded `loop`, `fanout(all|race)` in the spec file, then `workflow.define` |
| Register script | `authority.register_script <script:file>` |
| Read script registration | `authority.read_script <script_id:char+>` |
| Revoke script registration | `authority.revoke_script <script_id:char+>` |
| Define experiment study | `experiment.define <study:file>` |
| Run experiment cell | `experiment.run_cell <study_id:char+> <assignment_id:char+> <repetition:line>` |
| Run oracle | `experiment.oracle <cell_id:char+> <oracle_id:char+>` |
| Compare cells | `experiment.compare <study_id:char+> [--metric <name:char+>]...` |
| Read experiment | `experiment.read <study_id:char+> [--assignment <assignment_id:char+>] [--limit <count:line>]` |
| Archive experiment | `experiment.archive <study_id:char+>` |
| Run all pending cells | `experiment.run <study_id:char+> [--assignment <assignment_id:char+>]... [--repetition <line>]...` |
| Grade recorded cells | `experiment.grade <study_id:char+> [--cell <cell_id:char+>]... [--oracle <oracle_id:char+>]...` |
| Cancel experiment | `experiment.cancel <study_id:char+>` |

## Hybrid

Instructions accepted by both human and model surfaces. Permissions remain separate.

### Instruction support

| Command | Human | Model |
|---|---|---|
| `stat <path:path>` | yes | yes |
| `ls <dir:dir> ...` | yes | yes |
| `find <dir:dir> -name <pattern:char+> ...` | yes | yes |
| `cat <path:path> ...` | yes | yes |
| `grep ...` | yes | yes |
| `diff <path:path> <path:path>` | yes | yes |
| `sha256sum <path:path>` | yes | yes |
| `workspace.list ...` | yes | yes |
| `workspace.resolve <virtual_path:path>` | yes | yes |






