# Platform Architecture

## Purpose

ReAssay is an architecture below coding harnesses. It coordinates agents and provides
stable platform services: identity, project and session lifecycle, versioned
configuration, pre-registered reversible `filesystem` atomic operations, Code Mode
compilation, durable evidence, and repeatable evaluation. It is not a coding harness
and not an operating system.

The design target is OS-grade interface stability at the platform boundary:
implementations can be optimized or replaced while published contracts remain
compatible.

## Target Two-Process Separation

ReAssay separates model interaction and workspace execution into two cooperating
server processes:

```text
Clients / Harnesses / CLI
          │
          ├──► projectserver (Configuration permission lock, Code Mode compiler,
          │                   three dynamic streams: User Send, Skill Return,
          │                   Tool Return, and reversible filesystem operations)
          │           │
          │           ▼
          └──► modelserver   (Reads append-only Session, prepends static Persona
                              prefix, dispatches to vendor, and appends the reply)
```

1. **`modelserver`** owns Session persistence and vendor calls. It reads the
   append-only Session, prepends the static Persona prefix, sends the request to the
   model vendor, and appends the reply. It never touches workspace files or executes
   local commands.
2. **`projectserver`** owns Configuration permission locks, capability scope,
   Code Mode compilation, reversible filesystem execution, and the three dynamic
   streams.

## Closed Surface Vocabulary

- Commands: `echo`, `cat`, `ls`, `grep`, `head`, `tail`, `wc`, `find`, `diff`,
  `pwd`, `touch`, `rm`, `rmdir`, `mkdir`, `cp`, `mv`, `sed`, `cd`.
- Pipeline stages: `cat`, `grep`, `sort`, `uniq`, `cut`, `head`, `tail`, `wc`.
- Operators: `;`, `&&`, `||`, `!`, `(`, `)`, `{`, `}`, `|`.
- Filesystem primitives: `fs.redirect`, `fs.redirect_append`, `fs.splice`,
  `fs.splice_restore`, `fs.sed_subst`, `fs.sed_insert`, `fs.sed_delete`,
  `fs.sed_restore`, `fs.rm`, `fs.rm_undo`, `fs.unlink`, `fs.cp`, `fs.mv`,
  `fs.mkdir`, `fs.rmdir`.
- External markers: `ext.effect`, `ext.effect_undo`.

## Current Checkout Mapping

The target separation is not complete in this checkpoint:

- `go/modelserver` contains the merged Session API and vendor layer.
- `go/mcpserver` currently carries the project runtime and still writes the Session
  store directly. It is not yet a pure `projectserver` client.
- `go/codemode`, `go/filesystem`, and `go/executor` contain the compiler and
  execution substrate.
- There is no `go/cmd/projectserver` binary yet.
- `go/cmd/reassay` serves a read-only desktop prototype from `web/` through system
  Chromium or Edge app mode.

## Implementation Status

`go test ./...` and the comment/language check pass. The engineering-standard
linter still reports legacy file-size, complexity, and test-splitting findings.

Release blockers include principal enforcement, exact Source-to-Atom references,
capability preflight, one canonical Session writer, provider endpoint flags, and
reversible benchmark integration.

## Architecture Documents

- [Pre-Registered Reversible `filesystem` Atomic Operations](architecture/REVERSIBLE_FILESYSTEM.md):
  the closed primitive vocabulary, inverse pairs, and hash-linked mutation history.
- [Code Mode as a Compiler](architecture/CODE_MODE.md):
  composite-to-atomic lowering, Source-to-Atom provenance, and surface vocabulary.
- [Append-Only Session and Vendor Prefix KV Caching](architecture/SESSION.md):
  session lifecycle, workspace decoupling, and prefix stability.
- [Configuration Permission Lock and Extension Rules](architecture/CONFIGURATION.md):
  immutable configuration revisions and capability attenuation.
- [Stable Contracts](CONTRACTS.md):
  target session, compiler, configuration, model server, and evidence boundaries.
- [Observability and Evaluation](OBSERVABILITY_AND_EVALUATION.md):
  evidence sources and the five-language benchmark suite.
