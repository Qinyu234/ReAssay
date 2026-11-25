# Platform Architecture

## Purpose

ReAssay is an architecture below coding harnesses. It coordinates agents and provides stable platform services: identity, project and session lifecycle, versioned configuration, pre-registered reversible `filesystem` atomic operations, Code Mode compilation, durable evidence, and repeatable evaluation. It is not a coding harness and not an operating system.

The design target is OS-grade interface stability at the platform boundary: implementations can be optimized or replaced while published contracts remain compatible.

## Two-Process Separation

ReAssay separates model interaction and workspace execution into two cooperating server processes:

```text
Clients / Harnesses / CLI
         │
         ├──► projectserver (Configuration permission lock, Code Mode compiler,
         │                   three dynamic streams: User Send, Skill Return, Tool Return,
         │                   and pre-registered reversible filesystem atomic operations)
         │           │
         │           ▼
         └──► modelserver   (Reads append-only Session, prepends static Persona prefix,
                             dispatches to vendor with prefix KV cache affinity,
                             and appends the assistant reply to Session)
```

1. **`modelserver`**:
   - Reads the append-only `Session`, prepends the static Persona prefix from the pinned Configuration, sends the request to the model vendor, and appends the reply to the `Session`.
   - Never touches workspace files or executes local commands.
   - Preserves prompt prefix stability so vendor prefix KV caching remains hot across turns.
   - Enforces per-provider concurrency seats, request idempotency (`Receipt`), and usage ledger recording.

2. **`projectserver`**:
   - Holds the Configuration permission lock and capability scope for the project workspace.
   - Runs the Code Mode compiler that translates composite surface expressions into pre-registered reversible `filesystem` atomic operations.
   - Coordinates the three dynamic input streams into the session: **User Send**, **Skill Return**, and **Tool Return**.

## Architecture Documents

- [Pre-Registered Reversible `filesystem` Atomic Operations](architecture/REVERSIBLE_FILESYSTEM.md): the closed primitive vocabulary, inverse pairs, and hash-linked mutation history.
- [Code Mode as a Compiler](architecture/CODE_MODE.md): composite-to-atomic lowering, Source-to-Atom provenance, and the surface vocabulary.
- [Append-Only Session and Vendor Prefix KV Caching](architecture/SESSION.md): session lifecycle, workspace decoupling, and prefix stability.
- [Configuration Permission Lock and Extension Rules](architecture/CONFIGURATION.md): immutable configuration revisions and capability attenuation.
- [Stable Contracts](CONTRACTS.md): session, compiler, configuration, model server, and evidence boundaries.
- [Observability and Evaluation](OBSERVABILITY_AND_EVALUATION.md): aligned evidence sources and repeatable verification.
