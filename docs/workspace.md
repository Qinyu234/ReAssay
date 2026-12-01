# workspace — Working Draft

`workspace` is a lightweight, desktop-like working surface over one or more folders and selected software surfaces. It is reader-first: open, navigate, inspect, and review. It does not promise a full IDE or VS Code feature set.

## Scope

- Select one or more folder roots and resolve paths relative to the active root.
- Use the existing project tree and toolchain with low friction.
- Present file changes and readable snapshot boundaries.
- Discover project instructions such as `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md`, retaining their path and scope.
- Read `.gitignore` automatically. Tracked files and unignored new files are in the default discovery/snapshot scope; ignored untracked files are excluded unless explicitly selected.

Ignore rules define discovery scope, not permission. `authority` decides what an actor may access. Git staging and commits remain explicit user actions. Non-Git folders need a defined fallback scope.

`filesystem` owns file operations. `execution_history` reconstructs a selected state. `trace` links workspace events. The workspace view should make those boundaries inspectable without adding another filesystem model.

## Unresolved

External paths, symlinks, overlapping roots, non-Git scope, and how selected software surfaces appear alongside folders. Keep the default experience focused on reading rather than editor features.
