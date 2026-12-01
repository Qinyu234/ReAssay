# Agent Instruction and Context Catalog

This is a reference appendix, not a tenth concept document. It collects common instruction surfaces used by Linux coding agents so ReAssay can compare them before deciding what to adopt. Product details change; verify against the linked official documentation when making a compatibility decision.

## 1. Linux shell and search tools

### Common Bash forms

| Class | Common forms |
|---|---|
| File/directory | `pwd`, `cd`, `ls`, `find`, `stat`, `file`, `cat`, `head`, `tail`, `touch`, `mkdir`, `rmdir`, `cp`, `mv`, `rm`, `ln`, `readlink`, `chmod`, `chown`, `truncate`, `install`, `mktemp` |
| Search/text | `grep`, `rg`/`ripgrep`, `sed`, `awk`, `cut`, `sort`, `uniq`, `wc`, `tr`, `xargs`, `tee`, `diff`, `cmp`, `comm`, `patch` |
| Archive/space | `tar`, `gzip`, `gunzip`, `zip`, `unzip`, `du`, `df`, checksums (`sha256sum`) |
| Quoting/expansion | quotes, escapes, tilde, parameters, assignments, globbing, brace expansion, parameter expansion |
| Composition | pipes `|`, `|&`; lists `;`, `&&`, `||`; command grouping, subshells, redirection and here-documents |
| Control | `if`, `case`, `for`, `while`, `until`, functions, `return`, `break`, `continue`, `test`, `[[ ]]` |
| Process/environment | `export`, `unset`, `source`, `set`, `shopt`, `$?`, `PIPESTATUS`, jobs, `&`, `wait`, signals, command/process/arithmetic substitution |

This inventory is deliberately broad. Bash syntax and builtins are distinct from external executables resolved through `PATH`; GNU Coreutils, Findutils, Grep, Sed, Gawk, Diffutils, and ripgrep each have their own manuals and version/option surfaces. Those manuals are captured in this directory's [`README.md`](README.md). `filesystem.md` owns the proposed file/directory subset and its instruction lowering. `workspace.md` owns paths and integration with an existing tree; `workflow.md` owns command sequencing and process lifecycle; `authority.md` owns what may run and where. The catalog is not a promise to implement arbitrary Bash or every installed executable.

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

### SQLite consideration

SQLite is transactional and serializable, but serializes database writes: multiple readers may coexist, only one writer is active at a time. WAL improves reader/writer coexistence but does not create multi-writer concurrency. That may fit a single-machine, short-transaction, single-writer design; it becomes a constraint if independent agents need simultaneous durable commits or if a central HLC/order allocator is expected to scale across processes. Decide based on measured write contention and durability requirements, not the word “embedded.” SQLite's transaction and isolation behavior is documented in [transactions](https://www.sqlite.org/lang_transaction.html), [isolation](https://www.sqlite.org/isolation.html), and [transactional guarantees](https://www.sqlite.org/transactional.html).

SQL standard temporal features, engine transaction logs, and application-level event history solve different problems. The design must explicitly state what SQL stores (sequence relationships), where file content versions live, how the central HLC establishes order, and which historical boundaries remain reconstructible. Do not assume SQLite's WAL is the application's time-travel history.

## 4. Agent functions: model-facing and user-facing

This is a functional inventory, not a claim that every product or model supports every feature. Keep model-callable tools distinct from controls operated by the user. Feature names and UI commands vary by vendor.

| Actor / function | Common capabilities to compare | Core-doc owner |
|---|---|---|
| Model: inspect and change project | Read/list/search; exact edit/replace or patch; shell/terminal; inspect diffs and command results | `filesystem.md`, `workspace.md`, `context.md` |
| Model: use external capabilities | Web search/fetch, browser/computer, image/media input, tool discovery/loading, MCP-backed calls | `context.md`, `authority.md`, `experiment.md` |
| Model: structure work | Activate a skill; plan/todo; ask user; delegate to subagent; run/wait/stop background jobs | `context.md`, `workflow.md`, `concurrency.md` |
| User: operate a context | Start/clear, continue/resume, fork/branch, rename, select workspace/model, attach context, inspect status/context, compact, interrupt/steer/cancel | `context.md`, `execution_history.md`, `workflow.md` |
| User: control access and review | Approve/deny actions, choose permission mode, inspect proposed diffs, restore/checkpoint, grant workspace paths or tools | `authority.md`, `workspace.md`, `trace.md` |
| User: manage reusable procedures | Find, enable/disable, install, invoke, and reload skills; inspect their descriptions and resources | `context.md`, `experiment.md` |
| User: manage integrations | Connect/disconnect MCP or other tool providers; inspect active tools and grants | `authority.md`, `experiment.md`, `context.md` |
| Harness: preserve and recover | Append calls/results, retain sequence/IDs, link commands to filesystem effects, cancel safely, reconstruct selected snapshots | `execution_history.md`, `trace.md`, `concurrency.md`, `filesystem.md` |

### Project-native instruction files

The three development conventions to interoperate with are OpenAI Codex `AGENTS.md`, Anthropic Claude Code `CLAUDE.md`, and Google Gemini CLI `GEMINI.md`. Read them as project instructions, preserve which file and directory supplied each instruction, and support root-to-subdirectory scope. Codex also recognizes `AGENTS.override.md`; Claude Code can use `AGENTS.md` in place of `CLAUDE.md`; Gemini can load `GEMINI.md` hierarchically and just in time. Do not translate one format into another or import private/user-level context by default. Exact precedence and duplicate-file behavior remain an implementation decision. See [`workspace.md`](../workspace.md) and the official references linked below.

Project-instruction sources: [Codex AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md), [Claude Code project instructions](https://code.claude.com/docs/en/overview), and [Gemini CLI GEMINI.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/gemini-md.md).

User controls and reusable-function sources: [Claude Code commands](https://code.claude.com/docs/en/commands), [Codex CLI](https://learn.chatgpt.com/docs/codex/cli), [Codex skills](https://learn.chatgpt.com/docs/build-skills), [Gemini CLI commands](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/commands.md), [Gemini skills](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/skills.md), [Kimi Code tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md), and [Qwen Code tools](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md).

The nine concept docs own these concerns: `filesystem.md` owns shell syntax and file-operation compilation; `workspace.md` owns folder sets, Git scope, ignore rules, and native project instruction files; `context.md` owns model-visible messages and tool calls/results; `execution_history.md` owns instruction-level forward/backward reconstruction; `workflow.md` owns plan/continue/yield/finish; `experiment.md` owns agent evaluation; `concurrency.md` owns subagent and background-job scheduling; `trace.md` records context/tool/sequence relationships; `authority.md` owns tool availability and grants. The [capability inventory](capability_inventory.md) keeps the broader de-duplicated feature list and product-specific differences.

## 5. Open design questions

- Which commands are syntax conveniences and which need dedicated ISA atoms for model usability or bounded history growth?
- Should model-facing edit tools be provider-native, one custom anchored edit, a line/byte splice, or more than one adapter?
- Which shell syntax subset covers the evaluation projects without importing general-purpose execution?
- Is SQLite appropriate for the target number of concurrent writers and the central HLC role, or should only the sequence metadata move to a client/server SQL engine?
- What compact summary preserves enough information to continue autoregressive work and reconstruct a selected workspace snapshot?
