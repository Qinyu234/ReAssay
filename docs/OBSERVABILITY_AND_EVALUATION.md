# Observability and Evaluation

## Two Different Questions

Observability answers what happened across the Session, model calls, and reversible
filesystem operations. Evaluation answers whether the system satisfied its
behavioral and safety criteria. A trace is not a score; a score without its input,
locked Configuration digest, Session log, and filesystem chain is weak evidence.

## Target Evidence Alignment

ReAssay correlates three complementary evidence sources:

1. **Reversible `filesystem` Hash Chain**: monotonic sequence, group, principal,
   surface command, `PrevHash`, `Hash`, and inverse pairs for every workspace
   mutation.
2. **Append-Only Session Log**: conversation prefix, dynamic tail, read receipts,
   Configuration and Persona digests, token usage, and Source-to-Atom references.
3. **OpenTelemetry Trace Context**: W3C `traceparent` across the project runtime,
   compiler, filesystem execution, modelserver, and upstream vendors.

If an assistant claims a file changed, the claim should be verifiable against exact
Source-to-Atom references and the filesystem chain.

## Current Checkout

The chain and Session store provide durable local evidence. Telemetry recording
exists, but cross-process and vendor trace propagation are not fully verified.
Exact per-atom provenance is still incomplete.

## Five-Language Benchmark Suite

`go/cases` requires one case each for Rust, TypeScript, Go, Python, and Java.
C is not part of the current suite.

The current harness copies a fixture to a temporary workspace and runs its declared
language toolchain commands. It does not yet execute mutations through Code Mode or
verify an undo round-trip. Those remain target acceptance criteria.

Each case records its identity, language, commands, exit codes, output tail,
elapsed time, acceptance statements, source files, and determinism note.

## Industry References

- OpenTelemetry W3C Trace Context propagation and GenAI semantic attributes.
- Langfuse session correlation and dataset/experiment evaluation workflows.
