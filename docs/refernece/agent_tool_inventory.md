# Vendor Model-Visible Tool Investigation

This inventory covers Anthropic, OpenAI, Google, DeepSeek, GLM, Kimi, and Qwen. “Tool” means the definition sent to the model by a vendor harness: name, description, argument schema, and result protocol. Generic function-calling support, product UI, slash commands, plugins, and user-facing features are separate unless they produce a model-visible definition.

## Findings

- **Anthropic / Claude Code:** `Edit` uses exact unique `old_string` → `new_string` replacement, with optional replace-all and read-before-edit behavior. This is the structured string-replacement tool the user recalled; it is distinct from Bash `sed`.
- **OpenAI / Responses API and Codex:** Responses API documents native `shell` and structured `apply_patch`. The patch tool proposes file operations as diffs; the harness applies them and returns per-call status. Codex CLI has a separate, configuration-dependent runtime tool set, so API docs alone do not establish its complete initialized catalog.
- **Google / Gemini CLI:** documented built-ins include structured file read/write/list/search tools, exact `replace`, and `run_shell_command`; tool configuration controls which are enabled. `replace` requires one exact old-text match by default.
- **DeepSeek / DSH:** the official catalog contains detailed schemas grouped by tool package and profile. The minimal surface can be persistent `bash` plus `str_replace_editor`; larger profiles may also mount `edit`, `apply_patch`, search, and other families.
- **GLM / ZCode:** public docs establish on-demand tool search and describe product capabilities, but this reference set does not expose a complete initialized tool-schema catalog. Do not infer schemas from the capability list.
- **Kimi / Kimi Code:** official built-in tool docs describe `Read`, `Write`, `Edit`, ripgrep-backed `Grep`, `Glob`, `Bash`, and orchestration tools. `Edit` requires a prior read, rejects stale contents, and does unique literal replacement by default.
- **Qwen / Qwen Code:** official docs describe schema-backed filesystem, shell, web, agent, todo, and planning tools. Its `edit` is exact old/new replacement; notebook edits use previously read cell IDs. Some tools are opt-in.

## ReAssay implications

1. Compare the initialized definitions actually sent on each request, not names copied from product marketing. Record vendor, harness/version, model, profile/configuration, exact schemas/descriptions, and call/result fields with each experiment.
2. Editing contracts differ in anchor semantics, stale-read checks, replacement uniqueness, patch application, and retry feedback. These affect model turns and therefore reconstruction cost.
3. This investigation supports evaluating a compact ReAssay edit primitive; it does not select or freeze one.

## Source map

[`README.md`](README.md) lists upstream official documentation and shows which documents are currently captured locally. [`model_visible_tools.md`](model_visible_tools.md) contains the side-by-side summary.
