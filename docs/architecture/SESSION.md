# Append-Only Session and Vendor Prefix KV Caching

[Back to Platform Architecture](../ARCHITECTURE.md) |
[Stable Contracts](../CONTRACTS.md)

A `Session` is strictly append-only and decoupled from workspace file mutations:

- **Core Operations**: `create`, `append`, `kill`, `read`, `search`, and `send`.
- **Decoupled from Workspace Mutation**: file mutations live on the reversible
  `filesystem` hash chain; the Session stores conversation events, tool references,
  and read receipts. Rolling back the chain never rewrites or truncates Session
  history.
- **Prefix KV Cache Optimization**: a static Persona prefix for a pinned
  Configuration keeps the vendor message prefix stable. Dynamic events enter only
  at the tail through User Send, Skill Return, and Tool Return.

The [Configuration permission lock](CONFIGURATION.md) pins the static prefix.
The [Code Mode compiler](CODE_MODE.md) records filesystem work through provenance
references rather than mutating Session history.

## Current Checkout

The SQLite store implements append-only events, decoded-value search, Unicode
folding, lineage metadata, and event-ID uniqueness. The HTTP Session API now uses
strict append DTOs, session-scoped receipts, replay comparison, and typed errors.

Principal attribution is not wired yet. `mcpserver` still writes the Session store
directly, so the target rule that only `modelserver` writes Session persistence is
not yet satisfied.
