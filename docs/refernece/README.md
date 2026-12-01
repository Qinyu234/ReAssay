# Reference Sources

This directory compares model-visible tools initialized by vendor harnesses. Markdown sources and product pages have been captured where available. Scope is tool name, description, argument schema, and call/result contract—not general product features.

ReAssay uses `context` for model-message history and `execution_history` for compiled instruction history and snapshot reconstruction. Vendor references retain vendor terms such as “session”; those terms are evidence about the product, not ReAssay concept names. Multiword ReAssay identifiers use `snake_case`.

Start with [`model_visible_tools.md`](model_visible_tools.md) for the comparison across seven vendors and [`agent_tool_inventory.md`](agent_tool_inventory.md) for the investigation notes.

For a deduplicated catalog of model-facing and human-facing capabilities, Bash
surface, `experiment`/`trace` functions, product-specific differences, and fit to
the nine concept APIs, see [`capability_inventory.md`](capability_inventory.md).

## Pi API references

Pi is the primary reference for ReAssay's model/agent API shape. Reuse useful semantics, while rewriting language- and runtime-specific interfaces as needed; these are references, not adopted contracts.

- [Pi SDK](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/sdk.md): in-process TypeScript/Node API.
- [Pi RPC mode](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/rpc.md): JSONL subprocess protocol intended for other-language integrations.
- [Pi AI package documentation](https://github.com/earendil-works/pi/blob/main/packages/ai/README.md): model/provider API, streaming, message content, and tool-call contracts.

The SDK and RPC are distinct surfaces. Compare their lifecycle, message/event model, cancellation, and error behavior before deciding which concepts belong in ReAssay's language-neutral contract.

## Linux Bash and command references

The Bash manual covers Bash language syntax, expansion, redirection, builtins, and shell behavior. Coreutils, Findutils, Grep, Sed, Gawk, and Diffutils are separate external programs commonly invoked from Bash; `rg` is a separate third-party command. They are reference candidates, not an implied ReAssay allowlist.

| Local source snapshot | Upstream source |
|---|---|
| [`gnu-bash-reference-manual.html`](gnu-bash-reference-manual.html) | [GNU Bash Reference Manual](https://www.gnu.org/software/bash/manual/bash.html) — Bash 5.3, last updated 2025-05-18 |
| [`gnu-coreutils-manual.html`](gnu-coreutils-manual.html) | [GNU Coreutils manual](https://www.gnu.org/software/coreutils/manual/coreutils.html) |
| [`gnu-findutils-manual.html`](gnu-findutils-manual.html) | [GNU Findutils manual](https://www.gnu.org/software/findutils/manual/find.html) |
| [`gnu-grep-manual.html`](gnu-grep-manual.html) | [GNU Grep manual](https://www.gnu.org/software/grep/manual/grep.html) |
| [`gnu-sed-manual.html`](gnu-sed-manual.html) | [GNU Sed manual](https://www.gnu.org/software/sed/manual/sed.html) |
| [`gnu-gawk-manual.html`](gnu-gawk-manual.html) | [GNU Gawk manual](https://www.gnu.org/software/gawk/manual/gawk.html) |
| [`gnu-diffutils-manual.html`](gnu-diffutils-manual.html) | [GNU Diffutils manual](https://www.gnu.org/software/diffutils/manual/diffutils.html) |
| [`ripgrep-guide.md`](ripgrep-guide.md) | [ripgrep upstream guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md) |

| Vendor | Local source snapshot | Official source |
|---|---|---|
| Anthropic / Claude Code | [`claude-code-tools.html`](claude-code-tools.html) | [Tools reference](https://code.claude.com/docs/en/tools-reference) |
| OpenAI / Responses API | [`openai-shell.html`](openai-shell.html), [`openai-apply-patch.html`](openai-apply-patch.html) | [Shell](https://developers.openai.com/api/docs/guides/tools-shell), [Apply Patch](https://developers.openai.com/api/docs/guides/tools-apply-patch) |
| OpenAI / Codex | No separate runtime schema snapshot; see API tools above | [Codex CLI docs](https://learn.chatgpt.com/docs/codex/cli), [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) |
| Google / Gemini CLI | [`google-gemini-filesystem-tools.md`](google-gemini-filesystem-tools.md), [`google-gemini-shell-tool.md`](google-gemini-shell-tool.md) | [File-system tools](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/file-system.md), [Shell tool](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/shell.md), [Tools reference](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/tools.md) |
| DeepSeek / Harness | [`dsh-tool-catalog.md`](dsh-tool-catalog.md) | [Tool catalog](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/tool-catalog.md) |
| GLM / ZCode | [`zcode-agent.html`](zcode-agent.html), [`zcode-ade-tools.html`](zcode-ade-tools.html) | [Agent](https://zcode.z.ai/en/docs/agents), [ADE tools](https://zcode.z.ai/en/docs/ADE-tools), [FAQ: tool search](https://zcode.z.ai/en/docs/qa) |
| Kimi / Kimi Code | [`kimi-code-tools.md`](kimi-code-tools.md) | [Built-in tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md) |
| Qwen / Qwen Code | [`qwen-code-tools-overview.md`](qwen-code-tools-overview.md), [`qwen-code-filesystem-tools.md`](qwen-code-filesystem-tools.md), [`qwen-code-shell-tool.md`](qwen-code-shell-tool.md), [`qwen-code-agent-tool.md`](qwen-code-agent-tool.md) | [Tools introduction](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md) |

## Context and user controls

These references describe user-operated functions such as vendor session commands, skills, and context controls. They supplement the model-visible schemas above; UI commands are not automatically model-callable tools. Vendor session controls are compatibility evidence, not an adopted `context` API.

- Anthropic: [commands](https://code.claude.com/docs/en/commands), [skills](https://code.claude.com/docs/en/skills).
- OpenAI: [Codex CLI](https://learn.chatgpt.com/docs/codex/cli), [Codex skills](https://learn.chatgpt.com/docs/build-skills), [AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md).
- Google: [CLI commands](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/commands.md), [skills](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/skills.md), [GEMINI.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/gemini-md.md).
- DeepSeek, GLM, Kimi, and Qwen controls are documented in the linked harness/product references above; exact command menus depend on the active product and profile.

These references are research inputs, not specifications ReAssay has adopted. Upstream pages can change; local snapshots are point-in-time evidence. Where a vendor does not publish the full initialized schema, that limit is stated rather than inferred from product capabilities.

