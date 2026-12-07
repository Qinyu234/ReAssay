# Agent Instruction Catalog

This is a reference appendix, not a tenth concept document. It collects common instruction surfaces used by Linux coding agents so ReAssay can compare them before deciding what to adopt. Product details change; verify against the linked official documentation when making a compatibility decision.

## 0. Consolidated instruction matrix (deduped)

**Scope.** Model-visible tools only. Slash commands, settings pages, plugin manifests, and other host/UI controls are not model instructions and are out of scope here. A row is "documented" only when a local capture or an official page shows the parameter names; otherwise it is marked `not captured`.

### 0.1 Per-vendor parameter formats

| Group | Vendor | Tool | Documented parameters | Required | Notes |
|---|---|---|---|---|---|
| read | Google | `read_file` | `file_path`, `start_line`, `end_line` (arg-key table); `offset`, `limit` (tool page) | `file_path` | The two local captures disagree on the window field names. |
| read | Google | `read_many_files` | `include`, `exclude`, `recursive`, `useDefaultExcludes` | `include` | Batch read, often triggered by `@`. |
| read | Qwen | `read_file` | `file_path`, `offset`, `limit`, `pages` | `file_path` | `pages` is PDF-only; `offset` requires `limit`. |
| read | Kimi | `Read` | `path`, `line_offset`, `column_offset`, `n_lines`, `max_chars` | `path` | Negative `line_offset` reads from the end. |
| read | DeepSeek | `str_replace_editor` (`view`) | `path`, `view_range` | `path` | Directory view is a shallow listing. |
| read | Anthropic | `Read` | `not captured` | — | Behavior page only. |
| list | Google | `list_directory` | `dir_path`, `ignore`, `file_filtering_options` | `dir_path` | `.gitignore` / `.geminiignore` policy is an object. |
| list | Qwen | `list_directory` | `path`, `ignore`, `respect_git_ignore` | `path` | Opt-in; `glob` covers most listing. |
| list | DeepSeek | `str_replace_editor` (`view` on a directory) | `path`, `view_range` | `path` | Two-level listing. |
| glob | Google | `glob` | `pattern`, `dir_path`, `case_sensitive`, `respect_git_ignore`, `respect_gemini_ignore` | `pattern` | Sorted newest first. |
| glob | Qwen | `glob` | `pattern`, `path` | `pattern` | Respects ignore files; 100-file cap. |
| glob | Kimi | `Glob` | `pattern`, `path`, `include_ignored`, `offset`, `head_limit` | `pattern` | Brace patterns; paging. |
| glob | Anthropic | `Glob` | `not captured` | — | Name only. |
| grep | Google | `grep_search` | `pattern`, `dir_path`, `include_pattern`, `exclude_pattern`, `names_only`, `case_sensitive`, `fixed_strings`, `context`, `after`, `before`, `no_ignore`, `max_matches_per_file`, `total_max_matches` | `pattern` | Flat keys, not ripgrep flags. |
| grep | Qwen | `grep_search` | `pattern`, `path`, `glob`, `limit` | `pattern` | Case-insensitive by default. |
| grep | Kimi | `Grep` | `pattern`, `path`, `type`, `glob`, `output_mode`, `-A`, `-B`, `-C`, `-i`, `-n`, `multiline`, `offset`, `head_limit`, `include_ignored` | `pattern` | `output_mode`: `files_with_matches` / `content` / `count_matches`. |
| grep | Anthropic | `Grep` | `not captured` | — | Name only. |
| write | Google | `write_file` | `file_path`, `content` | both | Overwrite or create. |
| write | Qwen | `write_file` | `file_path`, `content` | both | Creates parent directories. |
| write | Kimi | `Write` | `path`, `content`, `mode` | `path`, `content` | `mode`: `overwrite` / `append`; read-before-write on existing files. |
| write | DeepSeek | `str_replace_editor` (`create`) | `path`, `file_text` | both | Refuses to overwrite. |
| write | Anthropic | `Write` | `not captured` | — | Name only. |
| edit | Google | `replace` | `file_path`, `instruction`, `old_string`, `new_string`, `allow_multiple` | first four | Exactly one match unless `allow_multiple`. |
| edit | Qwen | `edit` | `file_path`, `old_string`, `new_string`, `replace_all` | first three | Has a model-based correction loop. |
| edit | Kimi | `Edit` | `path`, `old_string`, `new_string`, `replace_all` | first three | Rejects if the file changed since the read. |
| edit | DeepSeek | `str_replace_editor` (`str_replace`) | `path`, `old_str`, `new_str` | all | No `replace_all`; zero or multiple matches fail. |
| edit | Anthropic | `Edit` | `old_string`, `new_string`, `replace_all` | first two | Exact literal, unique by default, read-before-edit. |
| edit | Qwen | `notebook_edit` | `notebook_path`, `cell_id`, `new_source`, `cell_type`, `edit_mode` | `notebook_path` | Cell IDs come from a prior structured read. |
| patch | OpenAI | `apply_patch` | free-form patch text | — | Client applies the diff. |
| patch | DeepSeek | `apply_patch` | free-form patch text | — | Registered only when `applyPatch: true`. |
| shell | Google | `run_shell_command` | `command`, `description`, `dir_path`, `is_background` | `command` | Interactive and background processes. |
| shell | Kimi | `Bash` | `command`, `cwd`, `timeout`, `run_in_background`, `description`, `disable_timeout` | `command` | Timeout in ms; foreground default 60 s. |
| shell | Anthropic | `Bash` | `command`, `timeout`, `run_in_background` | `command` | Behavior page; full schema not captured. |
| shell | OpenAI | `shell` | `action.commands[]`, `action.timeout_ms`, `action.max_output_length` | `action.commands` | `shell_call` item shape. |
| agent | Kimi | `Agent` | `prompt`, `description`, `subagent_type`, `resume`, `run_in_background`, `model` | `prompt`, `description` | `resume` is mutually exclusive with `subagent_type`. |
| agent | Kimi | `AgentSwarm` | `prompt_template`, `items`, `resume_agent_ids`, `subagent_type`, `model` | `prompt_template`, `items` | One `{{item}}` placeholder per spawned agent. |
| agent | Anthropic | `Agent` | `not captured` | — | Name only. |
| todo | Google | `write_todos` | `todos[]` of `{description, status}` | — | Internal progress list. |
| todo | Kimi | `TodoList` | `todos[]` of `{title, status}` | — | `status`: `pending` / `in_progress` / `done`. |
| plan | Google | `enter_plan_mode` / `exit_plan_mode` | `reason` / `plan_path` | `reason` / `plan_path` | Read-only plan state. |
| plan | Kimi | `ExitPlanMode` | `options[]` of `{label, description}` | — | 1–3 alternatives. |
| ask | Google | `ask_user` | `questions[]` of `{question, header, type, options}` | `questions` | Structured dialog. |
| ask | Kimi | `AskUserQuestion` | `questions[]` of `{question, header, options[], multi_select}`, `background` | `questions` | 1–4 questions; 2–4 options each. |
| web | Google | `google_web_search` / `web_fetch` | `query` / `prompt` | same | Fetch validates private IP ranges. |
| web | Kimi | `WebSearch` / `FetchURL` | `query` / `url` | same | Host-provided implementation. |
| skill | Google | `activate_skill` | `name` | `name` | Loads from `.gemini/skills`. |
| skill | Kimi | `Skill` | `skill`, `args` | `skill` | Inline skills only; depth 3. |
| background | Kimi | `TaskList` / `TaskOutput` / `TaskStop` / `WaitFor` | `active_only`, `limit` / `task_id` / `task_id`, `reason` / `timeout`, `task_id` | varies | `WaitFor` timeout max 90 s. |
| schedule | Kimi | `CronCreate` / `CronList` / `CronDelete` | `cron`, `prompt`, `recurring` / none / `id` | `cron`, `prompt` / — / `id` | 5-field cron; 8 KB prompt. |

### 0.2 Dedup findings

- **Path slot.** `file_path` (Google, Qwen, Anthropic), `path` (Kimi, DeepSeek, OpenCode), `notebook_path` (Qwen notebooks). Same slot, three names.
- **Read window.** `offset` + `limit` (Qwen), `start_line` + `end_line` (Google arg-key table), `line_offset` + `n_lines` + `max_chars` (Kimi), `view_range` (DeepSeek). Same intent, four shapes.
- **Exact edit.** `old_string` / `new_string` (Google, Qwen, Kimi, Anthropic) vs `old_str` / `new_str` (DeepSeek). Multi-match is `replace_all` (Qwen, Kimi, Anthropic) vs `allow_multiple` (Google); DeepSeek has no multi-match flag.
- **Grep.** Google exposes about fourteen flat keys; Kimi uses ripgrep-style flags plus an `output_mode`; Qwen exposes four keys. The intent is the same; no shared schema exists.
- **Shell.** `timeout` in milliseconds (Kimi) vs `timeout_ms` (OpenAI); `cwd` (Kimi) vs `dir_path` (Google); `run_in_background` (Kimi, Anthropic) vs `is_background` (Google).
- **Todo.** `description` (Google) vs `title` (Kimi) for the visible item text.
- **Agent.** `subagent_type` (Kimi, Anthropic summary) is the only common name; resume is by id in Kimi and by label or id elsewhere.

### 0.3 ReAssay normalization

One canonical atom per intent; vendor parameters are adapter inputs, never new kernel names.

| Canonical atom | Accepts | Vendor adapters |
|---|---|---|
| `fs_cat <path> [--offset N --limit N]` | path + optional line window | Google/Qwen `read_file`, Kimi `Read`, DeepSeek `view`, Anthropic `Read` |
| `fs_ls <path> [--ignore GLOB...] [--respect-ignore]` | directory + ignore set | Google/Qwen `list_directory`, DeepSeek directory `view` |
| `fs_glob <pattern> [--root PATH] [--ignore GLOB...] [--limit N]` | glob + root + cap | Google/Qwen/Kimi/Anthropic `glob` |
| `fs_grep <pattern> [--root PATH] [--glob G] [--type T] [--mode files / content / count] [-A N] [-B N] [-C N] [-i] [--limit N]` | pattern + filters | Google/Qwen/Kimi/Anthropic `grep` |
| `fs_tee <path> [--append]` | path + content payload | Google/Qwen `write_file`, Kimi `Write`, DeepSeek `create`, Anthropic `Write` |
| `fs_sed <path> --old <literal> --new <literal> [--all]` | path + exact literals | Google/Qwen/Kimi/Anthropic `edit`/`replace`, DeepSeek `str_replace` |
| patch adapter | free-form patch | OpenAI/DeepSeek `apply_patch`; lowers to N writes plus one `history.commit_batch` |
| `workspace.boxfile.run_probe <argv...> [--cwd PATH] [--timeout-ms N] [--background]` | argv + cwd + timeout | every `Bash`/`shell`/`run_shell_command` |
| `runtime.spawn_child` | task + profile + budget | `Agent`/`AgentSwarm`/`subagent` (candidate) |
| `workflow` / `context.append` | todo list + status | `write_todos`/`TodoList` (candidate; no new instruction) |
| `human_interface` | question set | `ask_user`/`AskUserQuestion` (candidate) |
| `workspace.quarantine_fetch` | url or query | `web_fetch`/`FetchURL`/`WebSearch` (candidate) |
| preset skill load | skill name + args | `activate_skill`/`Skill` (candidate) |
| `concurrency` claim + `workflow` | task id + wait | `TaskList`/`TaskOutput`/`TaskStop`/`WaitFor` (candidate) |
| schedule (not core) | cron + prompt | `CronCreate`/`CronList`/`CronDelete`; host automation, not a kernel atom |

### 0.4 Capture gaps

| Vendor | Captured locally | Not captured |
|---|---|---|
| Anthropic / Claude Code | tool names, `Edit` contract, `Bash` behavior | full JSON schemas for `Read`, `Write`, `Glob`, `Grep`, `Agent` |
| OpenAI / Codex | `shell` example, `apply_patch` page | complete Codex CLI runtime tool set |
| Google / Gemini CLI | full argument-key table | none for the file/shell set |
| Qwen / Qwen Code | full file-system schemas | `run_shell_command` schema |
| Kimi / Kimi Code | full built-in tool schemas | none for the documented set |
| DeepSeek / DSH | `str_replace_editor` schemas, tool names | `read`/`write`/`edit`/`glob`/`grep`/`terminal_*` schemas |
| GLM / ZCode | tool-search behavior | no public initialized schema set |
| OpenCode | product README only | tool schemas |
| Cline | product README only | tool schemas |
| Aider | product README only | no model-visible tool schema; it uses a text SEARCH/REPLACE protocol |

This matrix is a dedup of what the captures document. It is not a claim that every vendor exposes the same instruction set or that every parameter has parity. Missing rows are gaps, not evidence of absence.

### 0.5 Tool inventory by interaction surface — common vs private

**Scope.** A research artifact over the harnesses in [`../research/`](../engineering/research/) and the captured upstream pages. The `6+3+2` core documents state the goal — build a complex system from six objects through the smallest syntax and operations; this section does **not** rewrite them. This step inventories only the two interaction surfaces. §0.1 keeps per-vendor parameter spellings. `not documented` means the captured source is silent; nothing is inferred from capability prose.

**Ordering: find common intents first, then private ones.** Each surface is split in two:
- **Common:** an intent appearing in at least 2 independent harnesses — the cross-vendor intersection. This is what a stable surface primitive must cover.
- **Private:** an intent found in a single harness only — a vendor-specific adoption. It is listed so a preset can mimic it, but it does not define the surface.

Common ≠ parity: spellings, caps, and defaults still differ; those live in the corner-case column and in §0.5.3. A `k+` marker gives the count of contributing harnesses. Model-callable and UI-only stay distinct — a tool in §0.5.1 is accepted as a model call; a control in §0.5.2 is operated by a human.

#### 0.5.1 `model_actuation` — accepted model calls

Model-callable tools: one JSON `{name, arguments}` per call, lowered to a six-object atom in [`model_actuation.md`](../model_actuation.md). Common = cross-vendor; private = single harness.

**Common (cross-vendor):**

| Intent | Vendor names (captured) | Parameters (divergent slots marked) | Return / result | Corner cases / failure | Harnesses |
|---|---|---|---|---|---|
| Read text window | `Read`, `read_file`, `read`, `view` | path: `path`/`file_path`; window: `offset`+`limit`, `start_line`+`end_line`, `line_offset`+`n_lines`+`max_chars`, `view_range`; `pages`; `allow_large` | Numbered lines; image/PDF/notebook content | Caps differ: 25k tokens (Anthropic), 2000 lines (Gemini/Qwen), 100k chars (Kimi), 2000 lines/50 KiB (OpenCode); offset past EOF → line count; UTF-16 strict-then-lossy (Kimi); **partial read does not satisfy read-before-edit** (Anthropic); PDF needs vision bridge ≤4 pages (Qwen) | 5+ |
| List directory | `list_directory`, `read`/`view` on dir | `dir_path`/`path`; `ignore`; `file_filtering_options`/`respect_git_ignore` | Names, `[DIR]` markers; DSH 2-level listing | Shallow / non-recursive; confined to `rootDirectory`; Qwen opt-in, off by default; result payload not published for Google | 4+ |
| Glob | `Glob`, `glob` | `pattern`; `path`/`dir_path`; `case_sensitive`; `respect_git_ignore`/`respect_gemini_ignore`; `hidden`; `offset`/`head_limit`; `limit` | Paths, newest-first | Default cap 100 (Qwen/OpenCode/Kimi), spill to file (DSH), 30 s timeout (OpenCode); **`path` vs `dir_path` conflict across Google's own pages**; sensitive files stay filtered (Kimi) | 5+ |
| Grep | `Grep`, `grep`, `grep_search` | `pattern`; `path`/`dir_path`; `glob`/`include`/`include_pattern`; `-A`/`-B`/`-C`; `-i`; `output_mode`; `head_limit`/`limit`; `include_ignored`; `multiline` | path:line / files-only / per-file count | Cap 250 (DSH/Kimi); 13 flat keys in Google, **10 name-only**; `files_with_matches` default (Kimi), `content` default (Anthropic); sensitive files always filtered; permission checked before path existence | 5+ |
| Write whole file | `Write`, `write_file`, `write` | `path`/`file_path`; `content`; `mode` `overwrite`/`append` (Kimi) | Success vs created message | Prior read required (Kimi existing files; Anthropic notebooks); new files exempt; creates parents; refuses raw notebook JSON (Qwen); diff approval | 5+ |
| Exact edit | `Edit`, `edit`, `replace`, `str_replace` | `path`/`file_path`; `old_string`/`old_str`/`oldString`; `new_string`/`new_str`/`newString`; `replace_all`/`allow_multiple`; `instruction` (Google) | Success + replacement count, or failure | Unique match by default; stale anchor on changed base; read-before-edit; **PARTIAL read does not count** (Anthropic); `new_string` must differ (Kimi/OpenCode); multi-stage fuzzy correction (Qwen) conflicts with zero-fuzzy policy; `replace_all` vs `allow_multiple` naming split | 6+ |
| Structured patch | `apply_patch`, `patch` | `input` / `patchText`: free-form `*** Begin Patch` … `*** End Patch` grammar | Per call: `completed`/`failed` + optional output | **No input schema**; client applies; per-file atomicity is app-decided; path traversal must be validated; GPT-only exposure (OpenCode); V4A diff format (OpenAI) | 3+ |
| Tree mutation | `mv`/`rm`/`mkdir`/`rmdir`/`chmod`, worktree tools | `src`/`dst`, `path`, `force` | Effect on tree | Rarely first-class; usually shell or patch `delete_file`; no `rm -r` in v1; `force` discards uncommitted changes (OpenCode worktree) | 4+ |
| Path resolve / confine | `resolve`, `rootDirectory`, `cwd` | `path` | Resolved path | Outside mount rejected; ignore files shape attention, **not ACL**; symlink / ADS / 8.3-short-name / trailing-dot hazards need lexical guard | 5+ |
| Instruction discovery | `discover_instructions`, GEMINI.md / AGENTS.md / CLAUDE.md | `-n` names | Provenance + scoped text | Hierarchical, nearest wins; **discovery grants no execution permission**; >200-line warning, >4 MiB skipped (Anthropic) | 5+ |
| Command / toolchain probe | `Bash`, `shell`, `run_shell_command`, `pwsh` | `command`/argv; `cwd`/`dir_path`/`workdir`/`directory`; `timeout`/`timeoutMs` (ms); `description`; `is_background`/`run_in_background`/`background` | stdout/stderr, exit code, signal, background PIDs | Foreground default 60 s (Kimi) / 120 s (OpenCode) / 2 min (Anthropic); **timeout moves to background, not kill** (Kimi/DSH/Anthropic); shell chains split and each part validated (Google); scanner-produced command as permission resource (OpenCode); approval gating and sandbox denial marker | 6+ |
| Inbound fetch | `web_fetch`, `FetchURL`, `webfetch` | `url` or `prompt` with 1–20 URLs; `format`; `max-bytes` | Text / markdown / html with attribution | 2 MiB quarantine cap; private/loopback/metadata ranges refused; pinned-IP dialing; 30 s (Kimi) / 5 min (Anthropic) / 120 s (OpenCode) timeouts; `format` controls only `Accept` (Qwen) | 4+ |
| Web search | `WebSearch`, `google_web_search`, `web_search` | `query` / `queries` 1–10; `allowed_domains`; `blocked_domains` | Titles + URLs, synthesised summary | Allowed and blocked lists cannot combine (Anthropic); provider-conditional registration (Qwen), off in bare/safe mode; 200 calls/session cap; schema absent in Qwen | 3+ |
| Ask user | `AskUserQuestion`, `ask_user`, `ask_user_question`, `question` | `questions[]`: `question`/`prompt`, `header` (≤12/16 chars), `options[]` 2–4, `multi_select`/`multiple`, `id`, `background` | Answers keyed by index or id | 1–4 (Google/Kimi), 1–10 (DSH) bounds; **skip is not permission**; timeout auto-continues (Anthropic 60s/5m/10m, ZCode 5 min); free-form answer always available; element schema absent in Qwen/OpenCode | 6+ |
| Skill load | `Skill`, `activate_skill`, `skill` | `name`/`skill`/`id`; `args` | Body without frontmatter, base dir, ≤10 supporting paths | Progressive disclosure: name+description only until activation; consent prompt; inline-only and nesting ≤3 (Kimi); `autoinvoke:false` hides from list but stays loadable; project grants need folder trust | 4+ |
| Plan exit | `ExitPlanMode`, `exit_plan_mode` | `plan` / `plan_path` / `originalRequest` / `researchSummary` / `options[]` 1–3 | `{approved:true}`, revision feedback, or user choice | Human review mandatory; outside plan mode → `PLAN_NOT_ACTIVE`; before first entry → `UNKNOWN_TOOL` (DSH); **cannot be auto-approved by rules or hooks** (Qwen); reserved option labels | 5+ |
| Todo / task state | `TodoList`, `todo_write`, `write_todos`, `todowrite`, Task* | `todos[]` of `{content`/`description`/`title`, `status}`, optional `id` | Session-scoped list | Whole-list replacement; status enums differ (`done` vs `completed`, plus `cancelled`/`blocked` in Google); only one `in_progress` (Google); **opt-in/off by default** in Qwen and OpenCode; `TaskOutput` removed in v2.1.277 | 5+ |
| Delegate / subagent | `Agent`, `subagent`, `task`, dynamic `<agent-name>` | `prompt`, `description`; `subagent_type`/`agent`; `name`; `resume`/`sessionID`; `model`; `run_in_background`; fork: `fork_turns`/`fork_tools`/`fork_profile` | Immediate name or `sessionID`, then async completion notice | `resume` exclusive with `subagent_type`; depth 1 (OpenCode), no nesting (GLM); child uses **its own** permissions, not a parent subset (OpenCode/G-02); fork tools narrow execution, not the declared list; forks never run `ask_user_question` | 5+ |
| Agent messaging / wait / stop | `send_message`, `wait_agent`, `WaitFor`, `TaskStop`, `job_*` | `agent`/`task_id`/`to`; `message`; `timeout` (s or ms); `reason` | Handoff confirm, status, partial output | `WaitFor` timeout is not an error, max 90 s; `TaskStop` on a subagent returns partial text marked incomplete; `send_message` mixes agent id and peer session address; `job_kill.reason` recorded | 3+ |
| Background job control | `TaskList`, `TaskOutput`, `job_list`, `job_output`, `monitor` | `task_id`/`job_id`, `wait`, `timeout_ms`, `max_events`, `idle_timeout_ms` | Inline preview ≤32 KiB + `output_path` | Always non-blocking; 16 concurrent monitors (Qwen); auto-stop on event/idle cap; completion notification deduplicated with `WaitFor` result | 4+ |
| Schedule | `CronCreate`/`CronList`/`CronDelete`, `schedule_*` | `cron` (5-field), `prompt` ≤8 KiB, `recurring`, `id` | id + human schedule + next fire | 50 tasks/session cap; jitter and stale coalescing; one-time auto-delete; requires approval; **host automation, not a kernel atom** | 3+ |
| Rewind / restore (model call) | `history.rewind`, host `/undo`, `/restore` | `target`, `scope` `files`/`context`/`both`, `--compensate` | Appended restore entry | Append-only, never truncates; crossing an irreversible marker needs acknowledgment; skip human-edited files; no fake undo on live mounts | 3+ |
| History query / diff / replay | `history.query`, `history.diff`, `history.reconstruct`, `history.replay` | `snap_id`, `--at hlc`, `--scope`, `--mode state_scrub`/`reexec` | Snapshot, path list, projection | Read-time keyed by `(snap_id, hlc)`; replay is honest re-execution or state scrub, not proof | 2+ |

**Private (single-harness adoption):**

| Harness | Private call | Parameters / return | Why it is not common |
|---|---|---|---|
| Google | `read_many_files` | `include`, `exclude`, `recursive`, `useDefaultExcludes` — all name-only; concatenated content | `@`-triggered; no dedicated page; retired as model tool in Qwen (internal utility) |
| Anthropic / OpenAI | `NotebookEdit` | `notebook_path`, `cell_id`, `new_source`, `cell_type`, `edit_mode` | Cell-level structured format; clears outputs and resets execution count; not a host-tree atom |
| DeepSeek | `str_replace_editor` | `command` enum `view`/`create`/`str_replace`/`insert`; `path`; `old_str`/`new_str`; `view_range` | Single multi-command editor; **no `replace_all`**; `FS_NOT_OBSERVED`/`FS_STALE_VERSION` failures are tool-local |
| GLM / ZCode | `ToolSearch`, `WaitForMcpServers`, `tool_call` | query / name — `not documented` | Tool search is a changelog line only: no name, parameters, or disclosure policy (Z1–Z3) |
| Kimi | `AgentSwarm` | `items`, `prompt_template`; swarm ≤128 | Fan-out variant; must be the sole tool call; no other harness exposes a swarm call |
| Qwen | `web_search` (as a billed call) | `query`/`queries` 1–10; no parameter names published | Provider-conditional registration, off in bare/safe mode; the generic web-search intent is common, this call shape is not |

#### 0.5.2 `human_interface` — human-operated controls

Human-operated controls: places, actions and confirmations in [`human_interface.md`](../human_interface.md). A control here is UI-only unless a model-callable twin exists in §0.5.1. Common = cross-vendor; private = single harness.

**Common (cross-vendor):**

| Control family | Vendor examples | Parameters / arguments | Effect / return | Corner cases | Harnesses |
|---|---|---|---|---|---|
| Send / steer / queue / stop | Enter, Ctrl+X Enter, Esc, Pi `steer`/`followUp`/`abort`, OpenCode `prompt.delivery` | text; `delivery` `steer`/`queue`; Pi requires steer/follow-up choice while streaming | Prompt admitted / steered into active turn / queued after run / interrupted | Four verbs are distinct; RPC success ≠ model completion; `agent_end` is not terminal; editing a prior prompt is a prefix fork, not a history edit | 6+ |
| Session start / switch / resume | `/new`, `/sessions`, `/resume`, `/continue`, `/fork`, session `new`/`list`, Pi `--continue`/`--resume`/`--session` | session id, `session.new_location`, directory | Session created / listed / switched | Session cwd is sticky; `--continue` uses current dir, `--resume` uses stored cwd; a stopped parent cascades to children and resume needs explicit human action | 6+ |
| Fork / branch | Pi `/tree`/`/fork`/`/clone`, OpenCode `session.fork` hook, `/branch` | `targetId`, `oldLeafId`, `commonAncestorId`, summary flags | New branch from a turn | Hook always fires even with no summary; custom summary used only when `userWantsSummary`; if stored cwd is gone, the choice is re-asked | 4+ |
| Rewind / undo / restore | Claude/Cursor/Cline/Windsurf/OpenCode/Copilot/Gemini, `/undo`, `/redo`, `/restore` | scope: code / conversation / both / files / step; optional `tool_call_id`; `/undo [count]` | Stage rollback + restore files from snapshots | **Missing `turn_ref` correlation forces UIs to guess** (HI-03); whole-tree rollback unsafe on live mounts; skip human-edited files; keep archived tail; `/undo` rolls back todo/plan but not code (Kimi) | 7+ |
| Compact | `/compact`, `/compress`, auto-compaction | `session.compact [instructions]` / `/compact [instruction]`; `reserveTokens`, `keepRecentTokens` | Summary + provenance; originals retained | `session.compact` instruction, not a pipeline; write previous round's result + retained facts + source refs to memory; `session.create` with preset appends previous compact result automatically; only at a clean boundary; tool results truncated + thinking omitted (Pi) | 6+ |
| Approve / deny / grants | permission dialogs, `once`/`always`/`reject`, `/approval-mode`, `/permissions trust`, DSH `ApprovalOutcome` | rule `{action, resource, effect}`; tiers `once`/`session`/`always`/`deny`; mode default/acceptEdits/auto/plan/bypass | Allow once, durable project rule, or reject | Low-friction defaults are the market norm; **typed confirmation survives only for irreversible egress/destruction**; `reject` rejects all pending requests in the session; classifier-approved irreversible work is an anti-pattern; plan gate is not batch authorization | 7+ |
| Skills management | `/skills`, `gemini skills`, `$ARGUMENTS`, frontmatter fields | `name`, `description`, `whenToUse`, `disable-model-invocation`, `user-invocable`, `paths`, `priority`, `allowedTools` | Discover / install / link / enable / reload | Only name+description advertised; user roots and project roots collide by precedence; Qwen `paths` gates model discovery until a matching file is touched; project hooks need folder trust | 5+ |
| Hooks | `hooks` config in settings.json / config.toml / config.json | events + `{matcher, sequential, hooks[]}`; command/args/timeout/async; `onError`/`onFailure` | Block, rewrite input, add context, or observe | Exit 0 success / 2 block / other = warning, **but Kimi fails open**; Google timeout in ms (60000), Qwen in seconds (60, values ≥1000 read as ms); `updatedInput` re-validated; Google tool-selection hooks cannot deny | 5+ |
| Agent / subagent definitions | `.gemini/agents`, `.qwen/agents`, `.zcode/agents`, `.codex/agents`, `.agents/agents` | `name`, `description`, `model`, `tools`/`disallowedTools`, `approvalMode`/`permissionMode`, `mcpServers`, `hooks`, `maxTurns` | Host-mediated discovery + system prompt | **No agent-to-agent discovery protocol**; discovery is host-mediated; nesting blocked (GLM/Gemini) or depth 1 (OpenCode); explicit `approvalMode` wins over `permissionMode` (Qwen); inherited tools may widen child scope (G-02) | 5+ |
| Integrations / MCP / providers | `/mcp`, `/mcps`, `/connect`, `/extensions`, `/import-config` | server name, OAuth / key / command flow, `codemode` | List / connect / authenticate / disconnect | Policies only tighten, never prompt; browser namespace only when desktop app attaches a browser; `browser` deny with `*` removes the whole catalog; session-start MCP connections are invisible to later subagents | 6+ |
| Model / effort selection | `/model`, `/effort`, `/agents`, `F2`, `experimental.model.resolve` hook | model id, `--fast`/`--vision`/`--image`, effort `low`…`max` | Session model / agent switched | A session stores its model separately from its agent; `experimental.model.resolve` may mutate only within the same provider; Pi returns an error for unknown models | 5+ |
| Context pins / side channels | `@path`, `@skill-id`, `!command`, `/btw`, `/advisor`, `` !`cmd` `` | file path + `#line-range`, question text, shell command | Attachment resolved, shell run in session cwd, transient answer | `/btw` answer is **not added to history**; shell-block templates run outside the tool permission flow; Pi RPC rejects `@file` arguments; `@path` is not expanded in stored templates | 4+ |
| Diff / review / export / share | `/diff`, `d` scope, `/export`, `/share`, `/status`, `/usage` | scope All/Committed/Uncommitted/Last turn/Base; export html/md/json/jsonl | VCS diff view, exported or uploaded session | Exported sessions can contain prompts, tool args, command output, file contents; upload needs no login; OpenCode V2 does not document `/init`, `/help`, `/export`, `/share` | 4+ |
| Settings / instruction files | `settings.json`, `config.toml`, `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `/config` | dot-path settings, `paths` frontmatter, `@` imports | Precedence-ordered config + persistent instructions | Managed keys override; flags/env override files; imports ≤4 hops; instruction files are not ACLs; trust gates project rules | 6+ |

**Private (single-harness adoption):**

| Harness | Private control | Parameters / effect | Why it is not common |
|---|---|---|---|
| Qwen | `/compress-fast` | Strips context without an AI call | Fast-path variant of the common `compact` family; no other harness documents it |
| Qwen | `F2` model-switch shortcut | Keybinding only | A binding, not a new control; `/model` is the common form |
| Anthropic / OpenCode | `/btw`, `/advisor` | Question text; transient answer | Side-channel answer is not added to history; a partial member of the common pins family, not a standalone primitive |
| Kimi | `/undo [count]` | Count of steps to roll back | Numeric-undo variant; the common undo family is scope-based, not count-based |
| OpenCode | `prompt.delivery` keybinds | `steer`/`queue` delivery mode | UI binding over the common steer/queue verbs; V2-specific config |
| DSH | `ApprovalOutcome` typed result | `{action, resource, effect}` outcome object | A typed API shape for the common approve/deny control, exposed by one harness only |

#### 0.5.3 Evidence boundaries to keep visible

- **Roster ≠ catalog.** DSH publishes 76 distinct model-visible names as the default-config union of shipped plugins; the per-session roster is `ctx.tools.getAll(agent)` filtered by `ToolRestriction`, and its size is `not documented` (D1). A catalog entry is not a mounted tool in any profile.
- **Zero published schemas.** GLM/ZCode publishes 8 tool names and 0 JSON Schemas; tool-search is a changelog line with no name, parameters, or disclosure policy (Z1–Z3). Do not infer request declarations from capability prose.
- **Prose, not schemas, for Kimi.** No tool publishes a JSON Schema; `Edit.replace_all` default, `Grep` context-flag types, `ReadMediaFile` detail controls, and `NotifyUser` field requirements cannot be pinned (K1–K5).
- **Google contradicts itself on four parameter names**: `glob.path`/`dir_path`, `grep_search.path`/`dir_path`, `grep_search.include`/`include_pattern`, `read_file.offset`+`limit`/`start_line`+`end_line`. An adapter must accept both spellings. Ten of thirteen `grep_search` keys and all four `read_many_files` keys are name-only (§4).
- **Qwen name-only tools**: `web_search`, `ask_user_question`, `tool_search`, `tool_call`, `list_agents`, `send_message`, `task_stop`, `image_gen`, `workflow`. `web_search` documents billing, timeouts and caps but no parameter names.
- **Anthropic gap resolved to prose-only.** The captured `tools-reference.html` does contain `old_string`, `replace_all`, `offset` and `limit`, but the tool table gives names/descriptions/permissions, not full JSON Schemas; required/default/type are often absent. The earlier `not captured` mark means "no formal schema", not "no evidence".
- **OpenCode V1→V2 renames**: `bash`→`shell`, `task`→`subagent`, `list`→`read` (non-recursive dir listing); `lsp` and `doom_loop` are absent as V2 tools and permission actions. `todowrite` sits behind `experimental.todo`.
- **UI-only vs model-callable.** Model-callable: `skill`, `subagent`, `question`, patch/edit tools, background flags, MCP resource tools. UI-only: `/new`, `/sessions`, `/undo`, `/redo`, `/compact`, `/btw`, all permission dialogs, keybinds, and every compaction recipe. Keep this split when reading §4's actor/function table.
- **Hook timeout units differ**: Google ms (default 60000), Qwen seconds (default 60; values ≥1000 read as ms), ZCode `timeoutMs` ms (60000) with `timeout` seconds alternative, Kimi seconds (1–600, default 30). A shared hook field must carry its unit.
- Each row above cites captured pages through [`../research/crawl/`](../engineering/research/crawl/), the per-vendor tables in §0.1, and [`upstream/`](upstream/); the condensed habit notes ([`habit_survey_human`](../engineering/research/habit_survey_human_2026-12-06.md), [`habit_survey_model`](../engineering/research/habit_survey_model_2026-12-06.md)) carry the cross-vendor patterns and gap IDs (HI-/G-), not primary schemas.
- **Promote only into the six objects; leave the three cross-cutting documents alone.** This section classifies common/private intents on the two interaction surfaces; it does not rewrite `authority`, `concurrency`, `trace`, or invent syntax. Common primitives still need a minimal lowering into the six objects.

## 1. Linux shell and search tools

### Common Bash forms

| Class | Common forms |
|---|---|
| File/directory | `pwd`, `cd`, `ls`, `find`, `stat`, `file`, `cat`, `head`, `tail`, `touch`, `mkdir`, `rmdir`, `cp`, `mv`, `rm`, `ln`, `readlink`, `chmod`, `chown`, `truncate`, `install`, `mktemp` |
| Search/text | `grep`, `rg`/`ripgrep`, `sed`, `awk`, `cut`, `sort`, `uniq`, `wc`, `tr`, `xargs`, `tee`, `diff`, `cmp`, `comm`, `patch` |
| Archive/space | `tar`, `gzip`, `gunzip`, `zip`, `unzip`, `du`, `df`, checksums (`sha256sum`) |
| Quoting/expansion | quotes, escapes, tilde, assignments, globbing, brace expansion, parameter expansion |
| Composition | pipes `\|`, `\|&`; lists `;`, `&&`, `\|\|`; command grouping, subshells, redirection and here-documents |
| Control | `if`, `case`, `for`, `while`, `until`, functions, `return`, `break`, `continue`, `test`, `[[ ]]` |
| Process/environment | `export`, `unset`, `source`, `set`, `shopt`, `$?`, `PIPESTATUS`, jobs, `&`, `wait`, signals, command/process/arithmetic substitution |

This inventory is deliberately broad. Bash syntax and builtins are distinct from external executables resolved through `PATH`; GNU Coreutils, Findutils, Grep, Sed, Gawk, Diffutils, and ripgrep each have their own manuals and version/option surfaces. Official upstream links for those manuals are indexed in this directory's [`README.md`](README.md). `filesystem.md` owns the exposed host `Filesystem` Bash-native `fs_*` surface and bounded declarative lowering. `workspace.md` owns paths and integration with an existing tree; `workflow.md` owns future resumable multi-step control; `authority.md` owns what may run and where. The catalog is not a promise to implement arbitrary Bash or every installed executable.

### ripgrep (`rg`)

Frequently used forms to study: `rg PATTERN [PATH...]`, `-n`, `-i`, `-F`, `-g GLOB`, `-t TYPE`, `-l`, `-L`, `-c`, `-C N`, `-A/-B N`, `--hidden`, `--no-ignore`, `--glob '!PATTERN'`, `--files`, `--files-with-matches`, `--count-matches`, `--json`, `--follow`.

For an agent harness, separate pure workspace search from host search. Recursive traversal, ignore rules, hidden files, symlink following, binary handling, encoding, output truncation, and stable ordering all affect results and authority. Reference: [ripgrep user guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md).

## 2. Model-initialized tool definitions

Here, a **tool** means the name, description, input schema, and call/result contract initialized into a model request by a vendor harness. Product UI features, slash commands, plugin catalogs, and generic API tool-call transport are not evidence that a particular model-visible tool exists. Keep those layers separate when comparing vendors.

The comparison in [`model_visible_tools.md`](model_visible_tools.md) summarizes these tools; captured source descriptions and upstream links are in [`README.md`](README.md). In particular, Claude Code's `Edit` is an exact `old_string` → `new_string` replacement tool, not a reference to Bash `sed`.

| Vendor / harness | Documented model-visible examples | Boundary |
|---|---|---|
| Anthropic / Claude Code | `Read`, `Write`, `Edit`, `Bash`, `Glob`, `Grep`, `Agent` | `Edit` is exact unique literal replacement by default. |
| OpenAI / Responses API | `shell`, `apply_patch` | Native API tools; Codex CLI's full runtime tool set is a separate, configuration-dependent catalog. |
| Google / Gemini CLI | `read_file`, `list_directory`, `glob`, `grep_search`, `replace`, `write_file`, `run_shell_command` | Registry/configuration controls availability; `replace` is exact literal replacement by default. |
| DeepSeek / DSH | Profile-selected `bash`, filesystem tools, `str_replace_editor`, search and other packages | Consult the full catalog; a catalog entry is not necessarily mounted in a profile. |
| GLM / ZCode | Tool search can load definitions on demand | Public references here do not expose the complete initialized schema set. |
| Kimi / Kimi Code | `Read`, `Write`, `Edit`, `Grep`, `Glob`, `ReadMediaFile`, `Bash`, task and web tools | Built-ins are documented separately from optional host-provided tools. |
| Qwen / Qwen Code | `read_file`, `write_file`, `edit`, `notebook_edit`, `list_directory`, `glob`, `grep_search`, `run_shell_command` | Some tools are opt-in; notebook edits use prior-read cell IDs. |

### Provider-specific references

- Anthropic: [Claude Code tools reference](https://code.claude.com/docs/en/tools-reference).
- OpenAI: [Responses API tools](https://developers.openai.com/api/docs/guides/tools), [shell](https://developers.openai.com/api/docs/guides/tools-shell), [apply patch](https://developers.openai.com/api/docs/guides/tools-apply-patch), [Codex CLI](https://learn.chatgpt.com/docs/codex/cli).
- Google: [Gemini CLI file-system tools](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/file-system.md), [shell tool](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/shell.md), [tools reference](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/tools.md).
- DeepSeek: [Harness tool catalog](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/tool-catalog.md); API function tools are caller-defined ([tool calls](https://api-docs.deepseek.com/guides/tool_calls/)).
- GLM: [ZCode Agent](https://zcode.z.ai/en/docs/agents), [ADE tools](https://zcode.z.ai/en/docs/ADE-tools), [tool search FAQ](https://zcode.z.ai/en/docs/qa).
- Kimi: [Kimi Code built-in tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md).
- Qwen: [Qwen Code tool introduction](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md), [file-system tools](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/file-system.md).

## 3. SQL and time-travel / audit patterns

Common approaches worth comparing:

1. **Append-only event history / event sourcing:** store ordered commands or state-transition events; rebuild a view by replay. ReAssay's instruction-sequence-to-snapshot idea is closest to this.
2. **Temporal tables / system-versioned rows:** keep prior row versions with valid-time boundaries. Useful for relational metadata, but not automatically a filesystem snapshot format.
3. **Write-ahead log / transaction log:** database recovery and replication mechanisms. These are engine-level logs, not necessarily a stable application API for arbitrary workspace reconstruction.
4. **Snapshot plus delta/checkpoint:** periodically store a base snapshot and replay subsequent instructions. This bounds reconstruction cost while preserving selected historical boundaries.
5. **Audit/change tables and triggers:** record who changed what and when. Audit logs are useful evidence, but often do not contain enough reversible payload to reconstruct state.

### SQLite consideration (Adopted for Phase 1–3)

SQLite is transactional and serializable, and serializes database writes: multiple readers may coexist, only one writer is active at a time. WAL improves reader/writer coexistence without creating multi-writer concurrency. For ReAssay's Phase 1–3 singleplayer + multiagent local runtime, brief single-writer SQLite serialization is acceptable (agent turns spend seconds in LLM inference while SQLite commits take sub-millisecond time) and avoids heavyweight server daemon overhead; PostgreSQL remains an optional Phase-4 multiuser backend ([`../concurrency.md`](../concurrency.md)). SQLite's transaction and isolation behavior is documented in [transactions](https://www.sqlite.org/lang_transaction.html), [isolation](https://www.sqlite.org/isolation.html), and [transactional guarantees](https://www.sqlite.org/transactional.html).

SQL standard temporal features, engine transaction logs, and application-level event history solve different problems. The design explicitly states what SQL stores (sequence relationships and Merkle tree metadata), where immutable file content versions live (on-disk CAS blobs; optional `zstd` compression deferred as a future optimization), how the central 2-tuple HLC establishes order, and which historical boundaries remain reconstructible. Do not confuse SQLite's WAL with application-level `history`.

## 4. Agent functions: model-facing and user-facing

This is a functional inventory, not a claim that every product or model supports every feature. Keep model-callable tools distinct from controls operated by the user. Feature names and UI commands vary by vendor.

| Actor / function | Common capabilities to compare | Core-doc owner |
|---|---|---|
| Model: inspect and change project | Read/list/search; exact edit/replace or patch; shell/terminal; inspect diffs and command results | `filesystem.md`, `workspace.md`, `session.md` |
| Model: use external capabilities | Web search/fetch, browser/computer, image/media input, tool discovery/loading, MCP-backed calls | `session.md`, `authority.md`, `experiment.md` |
| Model: structure work | Activate a skill; plan/todo; ask user; delegate to subagent; run/wait/stop background jobs | `session.md`, `workflow.md`, `concurrency.md` |
| User: operate a context | Start/clear, continue/resume, fork/branch, rename, select workspace/model, attach context, inspect status/context, compact, interrupt/steer/cancel | `session.md`, `history.md`, `workflow.md` |
| User: control access and review | Approve/deny actions, choose permission mode, inspect proposed diffs, restore/checkpoint, grant workspace paths or tools | `authority.md`, `workspace.md`, `traceability.md` |
| User: manage reusable procedures | Find, enable/disable, install, invoke, and reload skills; inspect their descriptions and resources | `session.md`, `experiment.md` |
| User: manage integrations | Connect/disconnect MCP or other tool providers; inspect active tools and grants | `authority.md`, `experiment.md`, `session.md` |
| Harness: preserve and recover | Append calls/results, retain sequence/IDs, link commands to filesystem effects, cancel safely, reconstruct selected snapshots | `history.md`, `traceability.md`, `concurrency.md`, `filesystem.md` |

### Project-native instruction files

The three development conventions to interoperate with are OpenAI Codex `AGENTS.md`, Anthropic Claude Code `CLAUDE.md`, and Google Gemini CLI `GEMINI.md`. Read them as project instructions, preserve which file and directory supplied each instruction, and support root-to-subdirectory scope. Codex also recognizes `AGENTS.override.md`; Claude Code can use `AGENTS.md` in place of `CLAUDE.md`; Gemini can load `GEMINI.md` hierarchically and just in time. Do not translate one format into another or import private/user-level context by default. Exact precedence and duplicate-file behavior remain an implementation decision. See [`workspace.md`](../workspace.md) and the official references linked below.

Project-instruction sources: [Codex AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md), [Claude Code project instructions](https://code.claude.com/docs/en/overview), and [Gemini CLI GEMINI.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/gemini-md.md).

User controls and reusable-function sources: [Claude Code commands](https://code.claude.com/docs/en/commands), [Codex CLI](https://learn.chatgpt.com/docs/codex/cli), [Codex skills](https://learn.chatgpt.com/docs/build-skills), [Gemini CLI commands](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/commands.md), [Gemini skills](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/skills.md), [Kimi Code tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md), and [Qwen Code tools](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md).

The `6+3+2` core owns these concerns: six objects `filesystem`, `workspace`, `context`, `history`, `workflow`, `experiment`; cross-cutting `authority`, `concurrency`, `trace`; interaction surfaces `human_interface`, `model_actuation`. In particular `filesystem` owns host-tree syntax/lowering; `workspace` owns mounts/roots/discovery/toolchains; `context` owns model-visible stream + window; `history` owns recorded effects/snapshots/forward-backward recovery; `workflow` owns durable recorded control + dataflow; `experiment` owns reproducible evaluation; `concurrency` owns ordering/conflicts; `trace` projects observations; `authority` owns grants/permission. The [capability inventory](capability_inventory.md) keeps broader de-duplicated features and product differences.

## 5. Remaining open design questions

- Which exact flag subsets per utility (`rg`, `find`, `cp -r`, `rm -r`) should be admitted by the declarative AST allowlist filter?
- How should **pipelines (`|`) as ephemeral intermediate values** be scoped—bounded pure-filter shell pipes, pattern-matched pipeline templates, or explicit typed intermediate handles?
- How should **interpreter pattern-matching + declarative template rules** be authored and versioned for extending compound commands, benchmark workflows, and external app connectors without imperative plugins?
- What compact compaction summary format preserves enough information to continue autoregressive work and reconstruct a selected workspace snapshot?
- What schemas should future external app connectors (`meta_app_connectors`) standardize across browser search, MCP, and desktop/SaaS integrations?

*(Resolved earlier questions: vendor-native edit tools are owned by `Preset` lowering deterministically to `fs_sed` / `fs_tee`; Phase 1–3 uses embedded single-writer SQLite WAL with optional Phase-4 PostgreSQL scaling; the accepted shell subset is strictly declarative and zero-scripting via an existing parser library.)*

## 6. Classification of Pulled Instructions: Two-Tier Operator Basis, Declarative Compilation & Irreversible Boundary

To derive the smallest useful grammar and operator basis jointly across [`filesystem`](../filesystem.md) and [`history`](../history.md), operators are stratified first into **Tier 1 (Definitional Necessary Basis)** and then **Tier 2 (Composable High-Leverage Operators)**, parsed via an existing battle-tested shell parser library (no hand-written parser code) acting strictly as an allowlist filter over a purely declarative, zero-scripting subset, lowered via step-by-step CoW virtual snapshots, and persisted in lean 2-table SQLite AST storage (`ast_programs` + `source_invocations`).

### 6.1 Tier-1 Definitional Necessary vs. Tier-2 Composable Summary (Compensability Model)
- **Reversibility = Minimal Compensability + Frequency-Weighted Memory**: Rather than 1-to-1 inverse operator pairs, all reversible file/namespace mutations compile to a **3-primitive CAS compensation basis** (`comp.rebind_path` supporting both file blobs and directory `{kind:"dir", tree_sha256}` subtrees, `comp.set_dir`, `comp.set_branch_head`). Infrequent human character-level forward edits are subsumed by logical line-level replacement (`fs_sed`), while immutable on-disk CAS blobs make every content/namespace undo a 32-byte $O(1)$ byte-exact `comp.rebind_path`; the remaining four operational concepts (`workspace`, `context`, `workflow`, `experiment`) participate via their own minimal compensation primitives in `domain_compensations` ([`../history.md`](../history.md) §2).
- **Tier 1 — Atomic Bash-Native Operators (`fs_<cmd>` / `fs_<cmd>_<variant>`, e.g., `fs_sed_r`)**:
  - `Filesystem` (11): `fs_stat`, `fs_cat`, `fs_sed_r`, `fs_ls`, **`fs_grep`** *(atomic read search)*, plus opt-in writes `fs_sed`, `fs_tee` *(lowers `>`/`>>`/`touch`/`truncate`)*, `fs_rm`, `fs_mv`, `fs_mkdir`/`fs_rmdir`, `fs_chmod`. *(No custom invented names like `file.splice`/`fs.bind`; internal CAS `file_blobs` and Merkle `file_trees` are snapshot storage mechanics under `history`, live-synced unless explicitly marked `mount_mode = 'copy'`.)*
  - `history` (8): `history.commit_batch` (`history.commit`), `history.record_irreversible`, `history.reconstruct`, `history.rollback_to` *(direct object time-point rollback for files/`context`/`Session`)*, `history.fork` *(independent copy in `workspace_copy_mounts` by default)*, `history.diff` *(time-based diff service)*, `history.query` *(read/search optimization)*, `history.replay` *(`state_scrub` vs. isolated `reexec`; winner promotion reuses `fs_rm_r`/`fs_rmdir` + `fs_mv`, no `adopt_winner`)*.
- **Tier 2 — Composable Common Bash Filesystem Utilities**:
  - Read/inspect/diff/filter utilities: `fs_head`, `fs_tail`, `fs_file`, `fs_pwd`, `fs_cd`, `fs_find` *(+ bounded glob)*, `fs_diff`, `fs_cmp`, `fs_comm`, pure filters (`fs_wc`, `fs_sort`, `fs_uniq`, `fs_cut`, `fs_tr`, `fs_sha256sum`, `fs_basename`, `fs_dirname`).
  - Bounded opt-in mutations lowering into one atomic `history.commit_batch`: `fs_cp` (`cp`/`cp -r`), `fs_rm_r` (`rm -r`), `fs_touch`, `fs_truncate`, `Preset` edit adapters.

### 6.2 Declarative Zero-Scripting Subset, Per-Operator Rewriting & Read-Only-First Pipeline Law
- **Read-Only First (Mutations Disabled by Default)**: All sessions, workspace scopes, external app connectors, and command surfaces start strictly read-only (`WriteSet = ∅`); mutating operators (`fs_sed`, `fs_tee`, `fs_rm`, `fs_mv`, `fs_mkdir`, `fs_rmdir`, `fs_chmod`, `>`/`>>`, `boxfile.*`, mutating `allowed_apps`) are **disabled by default** until explicitly opted in.
- **Retain**: Simple commands, literal single/double quotes and escapes, bounded workspace globs (`*`, `**`, `?` with cardinality/depth caps and `--` terminator), unconditional sequential `;`, and explicit input redirection (`<`; `>`/`>>` require mutation opt-in and terminal-stage placement only). **Open candidate — Value-Only Pipelines (`|`)**: bounded read-only pipelines exclusively into pure filters (`WriteSet = ∅`) as ephemeral intermediate values that avoid temporary workspace files and excessive context tokens; intermediate pipe values must **never** determine downstream mutation/permission targets (avoiding `def -> use` lock barriers).
- **Per-Operator Rewriting, Closed Flag Allowlist, Local Authority & Feasibility (No Hand-Written Parser)**: Existing parser library AST parse (`mvdan.cc/sh/v3/syntax` or Tree-sitter) $\to$ strict declarative allowlist filter $\to$ **per-operator internal pattern-matching/template rewriting + closed flag allowlist + local authority & feasibility checks** on canonical physical paths over CoW `(v_snap, v_cwd)` $\to$ canonical AST/invocation persistence (`ast_programs` + `source_invocations`) and atomic CAS/SQLite-first `history.commit_batch` when mutations are enabled.
- **Reject at Parse/Filter Time (Zero Scripting / No Code Constructs)**: Shell control flow (`if`, `case`, `for`, `while`, `until`, functions, `test`/`[[ ]]`), runtime status branching (`&&`, `||`), subshells/grouping `(...)`, all dynamic expansions (`$VAR`, `${...}`, `$'...'`, `$(...)`, backticks `` `...` ``, `$((...))`, `<(...)`/`>(...)`, tilde/brace expansion), `<>`/non-stdio FDs (`2>`, `&>`), `export`/`unset`/`source`/`set`/`shopt`, `eval`/`sh -c`, `find -exec`/`-execdir`/`-delete`/`-fprint`, `sort -o`/`--compress-program`, `rg --pre`/`-f`/`--follow`, arbitrary `xargs`, background `&`/`jobs`/`wait`/signals/PTY, and arbitrary `sed`/`awk` scripts.

### 6.3 Command-by-Command Algebraic Classification

| Pulled Instructions / Tools | Class | Minimal Lowering / Owner | Reversibility & Guardrail |
|---|---|---|---|
| `cat`, `sed -n`, `head`, `tail`, `read` | **Class 0 (Pure Read)** | Tier-1 `fs_cat`, `fs_sed_r` (+ Tier-2 `fs_head`, `fs_tail`) | Zero mutation; records `ContentRead` + private taint |
| `ls`, `find`, `glob`, `stat`, `file`, `pwd`, `cd` | **Class 0 (Pure Read)** | Tier-1 `fs_ls`, `fs_stat` + Tier-2 `fs_find`, `fs_file`, `fs_pwd`, `fs_cd` | Zero mutation; records `DirListing`/`GlobMatch`; respects `.gitignore` discovery scope |
| `grep`, `rg` | **Class 0 (Tier-1 Atomic Read)** | Tier-1 `fs_grep` | Zero mutation; atomic read search; structured output, never piped into target-determining mutations like `xargs rm` |
| `diff`, `cmp`, `comm`, `sha256sum`, `wc`, `sort`, `uniq`, `cut`, `tr`, `basename`, `dirname` | **Class 0 (Pure Transform/Filter)** | Tier-2 `fs_diff`, `fs_cmp`, `fs_comm` or pure typed pipe filters (`fs_wc`, `fs_sort`, ...) | Zero mutation; pure deterministic data transform |
| `>` / `>>` / `tee`, `touch`, `truncate`, bounded `sed`, human char-level edits | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_sed`, `fs_tee` (+ Tier-2 `fs_touch`, `fs_truncate`) | Disabled by default; $O(1)$ 32B byte-exact `comp.rebind_path` (infrequent char forward edits subsumed by line-scoped `fs_sed`) |
| Vendor edit tools (`Edit`, `str_replace`, `replace`, `apply_patch`, `str_replace_editor`, `notebook_edit`) | **Class 1 (Compensable via `Preset`, opt-in)** | `Preset.edit_lowering_adapter` $\to$ `fs_sed` / `fs_tee` | Zero fuzzy guessing; $O(1)$ `comp.rebind_path`; unconstrained Turing-complete `sed` scripts excluded |
| `cp` (bounded `cp -r`) | **Class 1 (Compensable, opt-in)** | Tier-2 `fs_cp` $\to$ `fs_cat` + `fs_tee` + `fs_mkdir` (top-down with ancestor-cycle check) | Compensated via `comp.rebind_path(dst, prev_or_ABSENT)` + `comp.set_dir` |
| `mv` | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_mv(src, dst)` (internally rewrites POSIX overwrite & dir moves) | Compensated via `[comp.rebind_path(src, pre_src), comp.rebind_path(dst, pre_dst_or_ABSENT)]` |
| `rm` (bounded `rm -r`) | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_rm` / Tier-2 `fs_rm_r` (bottom-up unbind; on-disk CAS snapshot blob intact) | Compensated via `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)` + `comp.set_dir` |
| `mkdir`, `rmdir` | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_mkdir` / `fs_rmdir` | Compensated via `comp.set_dir(dir_path, prev_exists)` |
| `chmod +x` (executable bit only) | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_chmod` | Compensated via `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)` |
| `ln` (symlinks), `readlink`, `realpath` | **Excluded / Deferred** | Rejected at canonical path boundary & `Boxfile` `lstat` diff (`workspace.md`) | Prevents root-escape & ambiguous path footprints |
| Compilers, tests, linters, formatters (`cargo`, `go`, `tsc`, `pytest`, `javac`, `rustfmt`, `clang`), local `git` & everyday dev tools, staging `tar`/`gzip`/`zip` | **Class 2 (Quasi-Reversible `Boxfile`)** | `boxfile.run_probe` (RO) or `boxfile.run_transform` (per-slot `lstat` diff $\to$ snapshot commit in `history`) | Snapshot-boundary reversible only; shared `scratch_caches` excluded; monotonic `mtime` bump; Windows Job Object / Linux `bwrap` *(Dockerized env open/uncertain)* |
| Remote `git push`/`fetch`, `pkg_registry` installs, mutating `curl`/webhooks, physical blob purge, `chown`, host writes outside root | **Class 3 (Irreversible)** | Separate `authority` class (never inside `filesystem` grammar) | **No fabricated inverse**; bounded timeout wait + mandatory `WaitingHuman` confirmation (audited gate) |
| Model inference `context.send` | **Class 3 (Typed Egress Exemption)** | `context.send` via `allowed_endpoints` (`data_tier`) + OS-keychain Secret broker | Cannot un-send billed tokens; pre-egress `context_send_reservations` (+ future auto-dedup); recorded append-only in `context_events` + `trace` |
| Future external apps (MCP, desktop/SaaS; browser integration uncertain/open) | **Class 3 (Typed App Exemption)** | `allowed_apps` (`meta_app_connectors` with `data_tier` + `access_mode`) | Separate from raw `net_domains`; `public_only` apps blocked when tainted |
| `/compact`, context fork/switch, skill activation, tool discovery | **Class 4 (Non-Filesystem Control)** | [`context`](../session.md) API | Context Engineering surface, not shell grammar |
| Subagent spawn/wait/join, `&`/`jobs`/`wait`/`kill`, plan/todo | **Class 4 (Non-Filesystem Control)** | [`concurrency`](../concurrency.md) / future [`workflow`](../workflow.md) API | Permission boundaries + optional TTL leases; explicit semantic delegation instructions (no fixed Mode A/B) |
| Approvals, permission modes, grant scoping | **Class 4 (Non-Filesystem Control)** | [`authority`](../authority.md) API | Compiled-effect gate; rechecked on resumption |
