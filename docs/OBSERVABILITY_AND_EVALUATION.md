# Observability and Evaluation

## Two Different Questions

Observability answers: **what actually happened across the session, model calls, and reversible `filesystem` operations?** Evaluation answers: **did the system satisfy its stated behavioral and safety criteria?** A trace is not a score; a score without its input, locked Configuration digest, session log, and `filesystem` hash chain is weak evidence.

## Trace, Session, and Chain Evidence

ReAssay correlates three complementary evidence sources without conflating them:

1. **Reversible `filesystem` Hash Chain**:
   - Authoritative record of every workspace mutation.
   - Stores the monotonic sequence number (`Seq`), group ID (`Group`), immutable principal (`user_id` / actor), surface command, `PrevHash`, `Hash`, and the list of `Pair{Do, Undo}` atomic instructions.
   - Proves exact byte and path transitions and enables deterministic undo/redo independent of Git.

2. **Append-Only Session Log**:
   - Authoritative record of the conversation prefix and dynamic tail (**User Send**, **Skill Return**, **Tool Return**).
   - Stores read receipts (`ReadRef` with SHA-256 content digests), locked Configuration and Persona digests, token usage (including prefix KV cache reads and writes), and Source-to-Atom provenance references (`FsSeq`, `FsGroup`, `FsAtoms`).

3. **OpenTelemetry Trace Context**:
   - Propagates W3C `traceparent` across `projectserver`, the Code Mode compiler, atomic `filesystem` execution, `modelserver`, and upstream model vendors.
   - Correlates `session.send`, `tool.execute`, and `model.chat` spans with `session.id` and `reassay.configuration_id`.

If an assistant message claims a file was modified, the claim is verifiable directly against the Source-to-Atom provenance table and the `filesystem` hash chain.

## Dataset and Experiment Model

An experiment is a repeatable run of a locked Configuration (`id`, `revision`, `digest`) over a versioned evaluation dataset.

Each dataset case defines a initial workspace fixture, a task prompt or deterministic step plan, and a verification gate (such as compiler and test suite execution before and after the run, plus full undo round-trip verification). Each experiment records:

- Case identity, language/toolchain, and initial fixture digest.
- Locked Configuration digest and Persona digest.
- Number of `filesystem` chain records committed, atomic instruction kinds exercised, and read receipts recorded in the `Session`.
- Verification gate exit codes before mutation, after forward execution, and after executing the `Undo` pairs on the chain.
- Latency, TTFT, and token usage (uncached input, cached prefix reads, cache writes, output, and reasoning tokens).

## Multi-Language Verification Cases

The repository includes executable verification cases (`go/cases`) spanning C, Go, Java, Python, Rust, and TypeScript. Each case validates:

1. Forward execution through the Code Mode compiler and pre-registered `filesystem` atomic operations transitions the project from its initial state to passing the language toolchain gate.
2. Read operations record accurate content digests in the `Session` without polluting the `filesystem` mutation chain.
3. Reversing the committed `Pair{Do, Undo}` records on the hash chain restores the workspace bytes to their exact pre-run state.

## Industry References

- OpenTelemetry W3C Trace Context propagation and GenAI semantic attributes (`gen_ai.provider.name`, `gen_ai.request.model`, `gen_ai.usage.*`).
- Langfuse session correlation (`langfuse.session.id`) and dataset/experiment evaluation workflows.
