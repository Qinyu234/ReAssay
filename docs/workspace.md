# Workspace — Working Draft

> Status: draft. This document concerns the existing project tree and how ReAssay attaches to it; it does not define a second filesystem ISA.

## Purpose

Workspace is a lightweight, desktop-like working surface over one or more folders and, where useful, selected software surfaces. The default experience is reader-first: navigate, inspect, and review. It is not a full VS Code clone. The evaluation and daily-development project remains the user's real project with its real toolchain; ReAssay should attach with low friction and reconstruct workspace states when requested.

## Scope

- Select/open one or more folders and determine the current working directory.
- Present folders and selected software surfaces in a simple desktop-like view, centered on reading and inspection.
- Resolve relative paths and constrain traversal to authorized workspace roots.
- Decide treatment of hidden files, ignore files (`.gitignore`, ripgrep ignores), symlinks, generated files, and external paths.
- Import an existing tree and present agent/human changes without replacing the project's own build/test/tooling conventions.
- Keep workspace snapshots addressable by a filesystem instruction boundary and central HLC.

The precise boundary between the host tree and a managed snapshot is unresolved. A mirror, overlay, direct filesystem mutation, and copy-on-write store have different performance and integration costs; choose based on real evaluation tasks.

## Git and trace scope

Git is the default project boundary for synchronization and trace protection. On opening a Git workspace, read the repository's root and nested `.gitignore` rules automatically before discovering or snapshotting paths. Create new project documents in the Git worktree by default, and include unignored new files in Trace as soon as they are created. Git should report those files as worktree changes; staging and commits remain visible boundaries rather than an implicit consequence of file creation. Keep tracked files in scope, exclude ignored untracked paths by default, and never silently bypass an ignore rule.

The effective ignore decision must be consistent for context discovery, `glob`, `find`, `rg`, filesystem snapshots, and trace. A tracked file remains tracked even if a later ignore rule matches it. Ignore rules define discovery/snapshot scope; they are not an authorization boundary. Non-Git workspaces need an explicit fallback scope and retention policy.

## Native project instruction files

Support the three common project-native instruction files as they exist: Codex `AGENTS.md` (and its `AGENTS.override.md` variant), Claude Code `CLAUDE.md`, and Gemini CLI `GEMINI.md`. Discover applicable root and nested files without rewriting them; retain file path and source order so the model context and Trace can show provenance. Honor the originating tool's intended hierarchy where it is known, while defining deterministic behavior when files from several conventions coexist. Do not derive a translation between formats.

| Native development mode | Project files | Documented discovery behavior |
|---|---|---|
| OpenAI Codex | `AGENTS.md`, `AGENTS.override.md` | Builds an instruction chain from the project root through the current directory; a directory override takes precedence over its regular file. |
| Anthropic Claude Code | `CLAUDE.md`; can use `AGENTS.md` when no `CLAUDE.md` is present | Project instructions are loaded into the session; preserve their file and directory provenance. Cross-file precedence with the other formats needs an explicit ReAssay rule. |
| Google Gemini CLI | `GEMINI.md` | Loads hierarchical project files and can discover more specific instructions as tools access paths. |

Only project instruction files belong to this compatibility surface. Exact cross-vendor precedence and size limits remain open. Sources: [Codex AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md), [Claude Code project instructions](https://code.claude.com/docs/en/overview), [Gemini CLI GEMINI.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/gemini-md.md).

## Path behavior questions

Bash path context belongs here: define initial/per-session cwd, `cd`/`pwd`, relative-path resolution, glob expansion boundaries, and whether `pushd`/`popd` exist in the supported subset. These are shell builtins; external `find`/`realpath` behavior is only a candidate and must resolve against the same workspace root. Bash and Findutils manuals are indexed under [`refernece/`](refernece/README.md).

Canonical path normalization must be stable across Bash syntax and dedicated tools. Define behavior for `.`/`..`, case sensitivity, Unicode normalization, hard links, symlinks, mount points, permission errors, and paths outside root. Do not let `glob`, `rg`, `find`, and `read` silently disagree about hidden/ignored files.

## UI/workflow boundary

Workspace display is for inspection and human review. It should make selected folders, current path, snapshot boundary, and agent edits legible, with reading as the default interaction. Some software surfaces may be opened where useful, but this does not imply a general editor, extension host, or full IDE feature set. Model context belongs to [context.md](context.md); versioned file operations belong to [filesystem.md](filesystem.md); instruction-level reconstruction belongs to [execution_history.md](execution_history.md); cross-reference inspection belongs to [trace.md](trace.md). The broader capability inventory records product-specific UI variants in [`refernece/capability_inventory.md`](refernece/capability_inventory.md).

## Open decisions

Direct tree vs mirror/overlay; what counts as a snapshot; external file behavior; ignore-policy override; symlink policy; cross-vendor instruction precedence; UI scope. Judge these by friction in the five language-specific evaluation projects, not by abstract uniformity.
