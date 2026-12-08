# Reference Sources

This directory curates primary-source comparisons of model-visible tools initialized by vendor harnesses, Linux Bash/utility surfaces, SQL time-travel patterns, and Pi API references. Scope is tool name, description, argument schema, and call/result contract—not general product features.

**Raw upstream captures** (for mechanical `sha256` verification) live under [`upstream/`](upstream/) with [`upstream/INDEX.json`](upstream/INDEX.json). Summaries here must cite those files when claiming vendor/system facts; re-fetch only when intentionally refreshing evidence.

ReAssay uses `context` for model-message history and `history` (the generalized `Tape` substrate) for compiled instruction history and snapshot reconstruction. Vendor references retain vendor terms such as “session”; those terms are evidence about the product, not ReAssay concept names. Multiword ReAssay identifiers use `snake_case`.

Start with [`model_visible_tools.md`](model_visible_tools.md) for the comparison across seven vendors and [`agent_tool_inventory.md`](agent_tool_inventory.md) for the investigation notes.

For a deduplicated catalog of model-facing and human-facing capabilities, Bash surface, `experiment`/`trace` functions, product-specific differences, and fit to the `6+3+2` core, see [`capability_inventory.md`](capability_inventory.md) and [`instruction_catalog.md`](instruction_catalog.md).

## Relation to the 6+3+2

The `6+3+2` core documents under `docs/` cite this reference layer and each other only. This layer and the deeper engineering notes may link back up to those concept documents.

## Survey index

The product surveys behind the concept documents live under `../engineering/research/` and are indexed here so the concept documents do not link into engineering directly.

- [`../engineering/research/filesystem_product_survey.md`](../engineering/research/filesystem_product_survey.md)
- [`../engineering/research/workspace_product_survey.md`](../engineering/research/workspace_product_survey.md)
- [`../engineering/research/context_product_survey.md`](../engineering/research/context_product_survey.md)
- [`../engineering/research/execution_history_product_survey.md`](../engineering/research/execution_history_product_survey.md)
- [`../engineering/research/workflow_product_survey.md`](../engineering/research/workflow_product_survey.md)
- [`../engineering/research/experiment_product_survey.md`](../engineering/research/experiment_product_survey.md)
- [`../engineering/research/microsoft_agent_survey.md`](../engineering/research/microsoft_agent_survey.md)

## Pi API references

Pi is a useful reference for selected ReAssay model/agent API semantics—not a mutable plugin runtime to copy wholesale. Reuse useful semantics while rewriting language- and runtime-specific interfaces as needed; these are references, not adopted contracts.

- [Pi SDK](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/sdk.md): in-process TypeScript/Node API.
- [Pi RPC mode](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/rpc.md): JSONL subprocess protocol intended for other-language integrations.
- [Pi AI package documentation](https://github.com/earendil-works/pi/blob/main/packages/ai/README.md): model/provider API, streaming, message content, and tool-call contracts.

The SDK and RPC are distinct surfaces. Compare their lifecycle, message/event model, cancellation, and error behavior before deciding which concepts belong in ReAssay's language-neutral contract.

## Linux Bash and command references

The Bash manual covers Bash language syntax, expansion, redirection, builtins, and shell behavior. Coreutils, Findutils, Grep, Sed, Gawk, and Diffutils are separate external programs commonly invoked from Bash; `rg` is a separate third-party command. They are reference candidates, not an implied ReAssay allowlist.

| Reference | Official upstream source |
|---|---|
| GNU Bash | [GNU Bash Reference Manual](https://www.gnu.org/software/bash/manual/bash.html) — Bash 5.3 |
| GNU Coreutils | [GNU Coreutils manual](https://www.gnu.org/software/coreutils/manual/coreutils.html) |
| GNU Findutils | [GNU Findutils manual](https://www.gnu.org/software/findutils/manual/find.html) |
| GNU Grep | [GNU Grep manual](https://www.gnu.org/software/grep/manual/grep.html) |
| GNU Sed | [GNU Sed manual](https://www.gnu.org/software/sed/manual/sed.html) |
| GNU Gawk | [GNU Gawk manual](https://www.gnu.org/software/gawk/manual/gawk.html) |
| GNU Diffutils | [GNU Diffutils manual](https://www.gnu.org/software/diffutils/manual/diffutils.html) |
| ripgrep (`rg`) | [ripgrep upstream guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md) |

## Vendor harness tool references

| Vendor | Official upstream source |
|---|---|
| Anthropic / Claude Code | [Tools reference](https://code.claude.com/docs/en/tools-reference) |
| OpenAI / Responses API | [Shell](https://developers.openai.com/api/docs/guides/tools-shell), [Apply Patch](https://developers.openai.com/api/docs/guides/tools-apply-patch) |
| OpenAI / Codex | [Codex CLI docs](https://learn.chatgpt.com/docs/codex/cli), [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) |
| Google / Gemini CLI | [File-system tools](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/file-system.md), [Shell tool](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/shell.md), [Tools reference](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/tools.md) |
| DeepSeek / Harness (DSH) | [Tool catalog](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/tool-catalog.md) |
| GLM / ZCode | [Agent](https://zcode.z.ai/en/docs/agents), [ADE tools](https://zcode.z.ai/en/docs/ADE-tools), [FAQ: tool search](https://zcode.z.ai/en/docs/qa) |
| Kimi / Kimi Code | [Built-in tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md) |
| Qwen / Qwen Code | [Tools introduction](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md), [File-system tools](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/file-system.md) |

## Context and user controls

These references describe user-operated functions such as vendor session commands, skills, and context controls. They supplement the model-visible schemas above; UI commands are not automatically model-callable tools. Vendor session controls are compatibility evidence, not an adopted `context` API.

- Anthropic: [commands](https://code.claude.com/docs/en/commands), [skills](https://code.claude.com/docs/en/skills).
- OpenAI: [Codex CLI](https://learn.chatgpt.com/docs/codex/cli), [Codex skills](https://learn.chatgpt.com/docs/build-skills), [AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md).
- Google: [CLI commands](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/commands.md), [skills](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/skills.md), [GEMINI.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/gemini-md.md).
- DeepSeek, GLM, Kimi, and Qwen controls are documented in the linked harness/product references above; exact command menus depend on the active product and profile.

These references are research inputs, not specifications ReAssay has adopted. Upstream pages can change; verify against upstream documentation when making compatibility decisions. Where a vendor does not publish the full initialized schema, that limit is stated rather than inferred from product capabilities.
