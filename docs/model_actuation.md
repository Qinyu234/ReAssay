# model_actuation

Instruction parsing: one JSON object `{"name": ..., "arguments": ...}`. Unknown name, unknown field, missing field, bad type, bad range, or trailing JSON rejects the whole call. Free prose is never executed.

## Edit

Model filesystem and workspace calls. The model sees virtual workspace paths, never host paths.

### Instruction support

| Call | Lowering |
|---|---|
| `Stat` | `stat <path:path>` |
| `List` | `ls <dir:dir> [--ignore <pattern:char+>]... [--respect-ignore] [--limit <count:line>]` |
| `Glob` | `find <dir:dir> -name <pattern:char+> [--maxdepth <depth:line>] [--case-sensitive] [--hidden] [--include-ignored] [--after <cursor:path>] [--limit <count:line>]` |
| `Read` | `cat <path:path> [--line <start:line>] [--char <start:char>] [--chars <count:char>]` |
| `Grep` | `grep [-r] <pattern:char+> <path:path> [-F] [-i] [-n] [-A <n:line>] [-B <n:line>] [-C <n:line>] [-m <n:line>] [-l] [-c] [--glob <pattern:char+>] [--type <name:char+>] [--include-ignored] [--multiline] [--after <n:line>] [--limit <n:line>]` |
| `Diff` | `diff <path:path> <path:path>` |
| `Hash` | `sha256sum <path:path>` |
| `Write` | `tee <path:path> <content:file> [--append] [--create-parents] [--expect-absent]` |
| `Edit` | `sed <path:path> --old <old:file> --new <new:file> [--line <line:line>] [--all]` |
| `Insert` | `sed <path:path> --insert <at:line>:<char> <text:file>` |
| `Delete` | `sed <path:path> --delete <at:line>:<char> <count:char>` |
| `Mkdir` | `mkdir <dir:path>` or `mkdir -p <dir:path>` |
| `Rmdir` | `rmdir <dir:dir>` |
| `Move` | `mv <src:path> <dst:path>` |
| `Copy` | `cp <src:path> <dst:path>` or `cp -r <src:dir> <dst:dir>` |
| `Remove` | `rm <path:path>` or `rm -r <dir:dir>` |
| `Touch` | `touch <path:path>` |
| `Truncate` | `truncate -s <size:char> <path:path>` |
| `Chmod` | `chmod +x <path:path>` or `chmod -x <path:path>` |
| `Patch` | batch of filesystem commands; one `traceability` batch |
| `Command` | one accepted bash program from `filesystem.md` |
| `WorkspaceList` | `workspace.list [--after <cursor:path>] [--limit <count:line>]` |
| `WorkspaceResolve` | `workspace.resolve <virtual_path:path>` |

### High-level edit calls

| Model call | Lowering |
|---|---|
| `Copy` | `cp` / `cp -r` |
| `Move` | `mv` |
| `Rename` | `mv` |
| `CreateFile` | `tee --expect-absent` |
| `CreateDir` | `mkdir` / `mkdir -p` |
| `Remove` | `rm` / `rm -r` |
| `Search` | `grep -r` with workspace ignore rules; aliases `Grep` |
| `AddFolder` | `workspace.mount`; rejected for the model because it has no workspace write registration |
| `RemoveFolder` | `workspace.unmount`; rejected for the model because it has no workspace write registration |
Vendor aliases: `Read`/`read_file`/`view`, `read_many_files`, `list_directory`, `Glob`/`glob`, `Grep`/`grep_search`, `Write`/`write_file`, `Edit`/`edit`/`replace`/`str_replace`, `str_replace_editor`, `apply_patch`/`patch`, `NotebookEdit`, `ReadMediaFile`/`read_image`. They lower to the calls above and never widen the set.

## Brief

Context and session are runtime/human-owned. The model receives only the projected context window. The model does not directly call session control; the runtime executes it on the model turn's behalf.

The model never receives an actuator for `agent_spec`, `model_spec`, `think_effort`, `temperature`, `loop`, or `auth_seed`. It cannot change its own configuration or permissions. Config changes are human/runtime instructions that create new records.

### Instruction support

| Operation | API | Direct model call |
|---|---|---|
| Define agent spec | `agent_spec.define` | no |
| Read agent spec | `agent_spec.read` | no |
| Create session from agent spec | `session.create` | no |
| Send dialog message | `session.send` | no |
| Steer active turn | `session.steer` | no |
| Cancel turn | `session.cancel` | no |
| Compact | `session.compact` | no |
| Fork session | `session.fork` | no |
| Retry | `session.retry` | no |
| Switch model/config | `session.set_model` | no |
| Read context | `context.read` | no |
| Search context | `context.grep` | no |

## Assay

Workflow and experiment are runtime/human-owned. The model does not define or start workflows, append run events, define studies, start cells, or grade results.

The model under test never sees the study, assignments, oracles, metrics, or cell scores. It sees only its workflow input and projected context. This separation prevents the subject from optimizing against the grader.

### Instruction support

| Operation | API | Direct model call |
|---|---|---|
| Define workflow | `workflow.define` | no |
| Start workflow run | `workflow.start` | no |
| Append workflow event | `workflow.append` | no |
| Read workflow run | `workflow.read` | no |
| Archive workflow run | `workflow.archive` | no |
| Cancel workflow run | `workflow.cancel` | no |
| Signal workflow run | `workflow.signal` | no |
| Fork workflow run | `workflow.fork` | no |
| Register script | `authority.register_script` | no |
| Read script registration | `authority.read_script` | no |
| Revoke script registration | `authority.revoke_script` | no |
| Define experiment study | `experiment.define` | no |
| Run experiment cell | `experiment.run_cell` | no |
| Run oracle | `experiment.oracle` | no |
| Compare cells | `experiment.compare` | no |
| Read experiment study | `experiment.read` | no |
| Archive experiment study | `experiment.archive` | no |
| Run all pending cells | `experiment.run` | no |
| Grade recorded cells | `experiment.grade` | no |
| Cancel experiment | `experiment.cancel` | no |

## Hybrid

Calls accepted by both human and model surfaces. Permissions remain separate; the model currently has read registration only.

### Instruction support

| Model call | Human command |
|---|---|
| `Stat` | `stat <path:path>` |
| `List` | `ls <dir:dir> ...` |
| `Glob` | `find <dir:dir> -name <pattern:char+> ...` |
| `Read` | `cat <path:path> ...` |
| `Grep` | `grep ...` |
| `Diff` | `diff <path:path> <path:path>` |
| `Hash` | `sha256sum <path:path>` |
| `WorkspaceList` | `workspace.list ...` |
| `WorkspaceResolve` | `workspace.resolve <virtual_path:path>` |




