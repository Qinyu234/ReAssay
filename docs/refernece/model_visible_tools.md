# Vendor-Initialized Model-Visible Tools

## Scope

This comparison covers tools a vendor harness initializes into a model request: tool name, description, argument schema, and call/result contract. It includes Anthropic, OpenAI, Google, DeepSeek, GLM/Z.ai, Kimi, and Qwen. A vendor's generic function-calling API is only transport; product UI, slash commands, and plugin catalogs count only when they contribute definitions visible to the model. The actual set can vary by model, profile, configuration, and session.

## Comparison

| Vendor and harness | Publicly documented model-visible tools | Distinctive file-edit contract | Evidence boundary |
|---|---|---|---|
| Anthropic — Claude Code | `Read`, `Write`, `Edit`, `Bash`, `Glob`, `Grep`, `Agent`, `Skill`, and other session/web/task tools | `Edit` replaces exact `old_string` with `new_string`; match must be unique unless `replace_all` is enabled. Read-before-edit and stale/ambiguous content checks apply. | Full Claude Code tools reference captured as [`claude-code-tools.html`](claude-code-tools.html). Anthropic API built-ins are a separate interface. |
| OpenAI — Responses API / Codex | Responses API documents native `shell` and `apply_patch`; Codex CLI supplies its own runtime tool set, which changes with model, configuration, and environment. | API `apply_patch` emits structured create/update/delete operations containing diffs; the client applies them and returns a result. The shell tool is a separate command-execution interface. | Official API docs describe the API contract. Do not infer the complete Codex CLI runtime schema from generic API tool docs. |
| Google — Gemini CLI | `read_file`, `read_many_files`, `list_directory`, `glob`, `grep_search`, `replace`, `write_file`, `run_shell_command`, and other registered tools. | `replace` uses `file_path`, `instruction`, exact `old_string`, `new_string`, and optional `allow_multiple`; by default exactly one match is required. | Current official file-system and shell references are linked in [`README.md`](README.md); the registered set is configurable. |
| DeepSeek — DeepSeek Harness (DSH) | Package/profile-selected native tools including `read`, `write`, `edit`, `apply_patch`, `read_image`, `str_replace_editor`, `glob`, `grep`, and Bash variants. | `str_replace_editor` combines `view`, `create`, exact unique `str_replace`, and line-based `insert`; DSH may also expose overlapping `edit`/`apply_patch`. | Full official catalog captured as [`dsh-tool-catalog.md`](dsh-tool-catalog.md). A catalog entry is not necessarily mounted in every profile. |
| GLM — ZCode / Z.ai | Public docs show a tool-search setting that loads tools on demand, but do not publish the complete initialized model-request tool schemas in this reference set. | No exact built-in editor schema claimed from the available public docs. | Captured official agent/ADE pages are retained; see [`README.md`](README.md). Treat detailed product capability lists as distinct from model-visible schemas. |
| Kimi — Kimi Code | Built-ins documented include `Read`, `Write`, `Edit`, `Grep`, `Glob`, `ReadMediaFile`, `Bash`, web tools, task controls, planning and scheduling tools. | `Edit` performs precise literal replacement using `old_string`/`new_string`, requires a prior `Read`, and rejects stale file contents; duplicate matches require `replace_all`. | The full official built-in tools reference is linked in [`README.md`](README.md). Host-provided web tools and optional tools may be absent. |
| Qwen — Qwen Code | `read_file`, `write_file`, `edit`, `notebook_edit`, `list_directory`, `glob`, `grep_search`, `run_shell_command`, `monitor`, web, agent, todo and plan tools. | `edit` performs exact old/new replacement and is unique by default; notebook edits target cell IDs from a prior structured read. | Full official tool docs captured as `qwen-code-*.md`; tools can be opt-in or profile-dependent. |

## Design observations for ReAssay

- Literal replacement is common across Claude Code, Gemini CLI, Kimi Code, and Qwen Code, but their freshness, matching, and retry contracts differ.
- DSH's dedicated `str_replace_editor` packages multiple file operations behind one schema; its profile composition determines whether the model also sees overlapping edit tools.
- OpenAI's `apply_patch` is a patch proposal protocol with client-side application and result feedback; it is not an exact-string editor schema.
- Tool names alone do not identify behavior. Persist the exact initialized definition/version and the selected tool set if experiments compare model behavior.
- This comparison informs ReAssay's candidate design; it does not freeze a file instruction or ISA.

## Captured material and official sources

See [`README.md`](README.md) for full captured documents and upstream links. Captured source snapshots are mutable-version evidence, not adopted specifications.
