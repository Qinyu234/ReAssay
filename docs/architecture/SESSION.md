# Append-Only Session and Vendor Prefix KV Caching

[Back to Platform Architecture](../ARCHITECTURE.md) | [Stable Contracts](../CONTRACTS.md)

A `Session` is strictly append-only and decoupled from workspace file mutations:

- **Core Operations**: `create`, `append`, `kill`, `read`, `search`, and `send`.
- **Decoupled from Workspace Mutation**: File mutations live on the reversible `filesystem` hash chain; the `Session` stores conversation events, tool call references (`FsSeq`, `FsGroup`, `FsAtoms`), and read receipts (`ReadRef` with content digest). Rolling back the `filesystem` chain never rewrites or truncates `Session` history.
- **Prefix KV Cache Optimization**: Because the `Session` is append-only and the Persona prefix is static for a pinned Configuration, `modelserver` always presents a monotonically growing message prefix to the model vendor. Dynamic events arrive strictly at the tail via the three `projectserver` streams (**User Send**, **Skill Return**, **Tool Return**), maximizing vendor prefix KV cache hit rates.

The [Configuration permission lock](CONFIGURATION.md) pins the static Persona prefix. The [Code Mode compiler](CODE_MODE.md) records filesystem work through provenance references rather than mutating session history.
