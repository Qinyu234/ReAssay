# Stable Contracts and Extension Rules

## Contract Boundaries

ReAssay defines versioned contracts across its two-process architecture ([Platform Architecture](ARCHITECTURE.md)):

1. **Session Contract**: Append-only lifecycle and query operations (`create`, `append`, `kill`, `read`, `search`, `send`).
2. **Code Mode & Reversible `filesystem` Contract**: Compilation of composite expressions into the 17 pre-registered reversible primitives with `Pair{Do, Undo}`, Source-to-Atom provenance mapping, and immutable `user_id`.
3. **Configuration Lock & Stream Contract**: Versioned Configuration binding (`id`, `revision`, `digest`) and the three dynamic streams managed by `projectserver` (**User Send**, **Skill Return**, **Tool Return**).
4. **Model Server Contract**: Prefix-stable chat completion and tool catalog filtering in `modelserver`, backed by idempotency receipts and per-provider concurrency seats.
5. **Evidence Envelope**: Hash-linked `filesystem` chain records, session event logs, and W3C/OpenTelemetry trace spans.

Public payloads use stable identifiers and documented JSON schemas. Internal language types and vendor SDK objects remain behind adapters.

## Session Contract (`create`, `append`, `kill`, `read`, `search`, `send`)

The `Session` store is an append-only log decoupled from workspace file state:

- **`create`**: Allocates a new session with immutable header metadata (session ID, project key, working directory, provider/model defaults, creation timestamp, and lineage metadata).
- **`append`**: Appends a typed event to the session tail with server-assigned monotonic `seq` and timestamp. Rejects client-supplied sequence numbers or writes to a killed session (`409 Conflict`).
- **`kill`**: Appends a terminal `kill` event with a reason. Once killed, a session is permanently sealed against further `append` or `send` operations.
- **`read`**: Retrieves the session header and ordered event stream, including read receipts (`ReadRef`) and references to `filesystem` chain records (`FsSeq`, `FsGroup`, `FsAtoms`).
- **`search`**: Queries across sessions and events by project, lineage, operation references, or content predicates without mutating state.
- **`send`**: Coordinates a turn across `projectserver` and `modelserver`, feeding the three dynamic streams (**User Send**, **Skill Return**, **Tool Return**) while preserving prefix KV cache layout.

## Code Mode Compiler and Provenance Contract

When `projectserver` executes a tool call or composite Code Mode expression (such as `A | B`):

- **Immutable Principal (`user_id`)**: The caller's `user_id` is bound into the execution context before compilation and recorded immutably on every resulting operation and chain record.
- **Source-to-Atom Provenance Table**: The compiler emits an explicit mapping table from each surface stage (`Stage` index, source command/expression, and call ID) to the exact atomic `filesystem` instructions executed (`Seq` on the hash chain, exit code, and skipped flag).
- **Algebraic Inverse Guarantee (`Pair{Do, Undo}`)**: Every mutating atomic instruction must produce a verified `Pair{Do, Undo}` before bytes change on disk. If any stage fails permission validation or reversibility checks, no unrecorded partial mutation is left behind.
- **Explicit Refusal on Irreversible External Effects**: Operations that cross external boundaries (`ext.effect` / `ext.effect_undo`) record their resource anchor and compensation command, and refuse automatic silent rollback unless explicitly authorized.

## Configuration Lock and the Three Dynamic Streams

`projectserver` enforces a strict Configuration permission lock on every execution:

- **Static Persona Prefix**: The Persona prompt and resolved Skill instructions form a static prefix identified by `persona_id`, `persona_revision`, and `persona_digest`.
- **Permission Lock**: The Configuration defines the closed set of permitted tools, path scopes, and step/token budgets. Requesting a tool outside the locked Persona/Configuration scope fails with `400 Bad Request` before reaching `modelserver`. A digest mismatch between the requested Configuration and the store fails with `409 Conflict`.
- **Three Dynamic Streams**:
  1. **User Send**: User prompts appended as outbound user message events.
  2. **Skill Return**: Scoped skill or sub-task completions returning structured results under attenuated capabilities.
  3. **Tool Return**: Outputs and read digests from compiled atomic `filesystem` operations appended as tool events linked to the Source-to-Atom provenance table.

## Versioning and Compatibility

- Additive optional fields are compatible by default.
- Unknown required fields, digest mismatches, and unmet capability requirements fail explicitly.
- Durable session events and `filesystem` chain records carry explicit schema versions and cryptographic digests.
