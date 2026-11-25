# Stable Contracts and Extension Rules

These contracts describe the target platform. The current checkpoint does not yet
enforce every rule end to end.

## Contract Boundaries

ReAssay defines versioned contracts across its target two-process architecture
([Platform Architecture](ARCHITECTURE.md)):

1. **Session Contract**: append-only lifecycle and query operations
   (`create`, `append`, `kill`, `read`, `search`, `send`).
2. **Code Mode & Reversible `filesystem` Contract**: compilation of composite
   expressions into the 17 pre-registered reversible primitives with
   `Pair{Do, Undo}`, Source-to-Atom provenance mapping, and immutable `user_id`.
3. **Configuration Lock & Stream Contract**: versioned Configuration binding
   (`id`, `revision`, `digest`) and the three dynamic streams managed by
   `projectserver` (**User Send**, **Skill Return**, **Tool Return**).
4. **Model Server Contract**: prefix-stable chat completion and tool catalog
   filtering in `modelserver`, backed by idempotency receipts and per-provider
   concurrency seats.
5. **Evidence Envelope**: hash-linked `filesystem` chain records, session event
   logs, and W3C/OpenTelemetry trace spans.

Public payloads use stable identifiers and documented JSON schemas. Internal
language types and vendor SDK objects remain behind adapters.

## Session Contract

The `Session` store is an append-only log decoupled from workspace file state:

- **`create`**: allocates a new session with immutable header metadata and an
  authenticated principal supplied by the trusted host boundary.
- **`append`**: appends only public message, tool-return, or skill-return events
  with server-assigned `seq` and timestamp. It rejects lifecycle, assistant,
  context, digest, principal, and other server-owned fields.
- **`kill`**: appends a terminal `kill` event with a reason. Once killed, a session
  is permanently sealed against further `append` or `send` operations.
- **`read`**: retrieves the session header and ordered event stream, including
  read receipts and references to `filesystem` chain records.
- **`search`**: queries across sessions and events by project, lineage, operation
  references, or decoded content values without mutating state.
- **`send`**: coordinates a turn across `projectserver` and `modelserver` while
  preserving prefix KV cache layout. Vendor delivery and Session append are
  at-least-once, not exactly-once.

## Code Mode Compiler and Provenance Contract

When `projectserver` executes a tool call or composite Code Mode expression:

- **Immutable Principal (`user_id`)**: the caller's principal is bound before
  compilation and recorded immutably on every operation and chain record.
- **Source-to-Atom Provenance Table**: the compiler emits a mapping from each
  surface stage to the exact atomic instructions executed, including chain
  sequence, exit code, and skipped flag.
- **Algebraic Inverse Guarantee (`Pair{Do, Undo}`)**: every mutating atomic
  instruction constructs and verifies its inverse before bytes change. Append or
  clock failure rolls back the mutation and clears pending state.
- **Explicit Refusal on Irreversible External Effects**: external boundary markers
  record their resource anchor and compensation command and never claim automatic
  silent rollback.

## Configuration Lock and the Three Dynamic Streams

`projectserver` enforces a Configuration permission lock on every execution:

- **Static Persona Prefix**: the Persona prompt and resolved Skill instructions
  form a static prefix identified by `persona_id`, `persona_revision`, and
  `persona_digest`.
- **Permission Lock**: Configuration defines the closed set of permitted tools,
  path scopes, and budgets. Out-of-scope requests fail before vendor dispatch;
  digest mismatch fails with `409 Conflict`.
- **Three Dynamic Streams**: User Send, Skill Return, and Tool Return enter only at
  the Session tail.

## Versioning and Compatibility

- Additive optional fields are compatible by default.
- Unknown required fields, digest mismatches, and unmet capability requirements
  fail explicitly.
- Durable session events and `filesystem` chain records carry explicit schema
  versions and cryptographic digests.
