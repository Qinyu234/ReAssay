# Reassay

Registration-oriented reversible execution and experimentation: finite instructions, append-only history, counterfactual replay and paired backtesting.
Not an agent framework — a constrained runtime layer so recorded execution stays re-runnable, diffable, and attributable. Model calls and compilers stay external: the kernel registers and records them, it never sends the request itself.

## Status

Pre-release. `go/` is the only active trunk: one binary, embedded UI, no build step (stdlib plus vendored zstd for object payloads).
Prior implementations are frozen in `archive/*.tar.gz` (`archive/MANIFEST.md`); `tar -xzf archive/<block>.tar.gz` restores one block at the repo root.
MVP gate: `snapshot → fork → swap tool → rerun → diff → attribute`. "Fork" here is a replay from a checkpoint (`POST /v1/replay`), not a persistent branch — see ROADMAP.
What works, what does not, and what is missing before it can be handed to anyone: [`ROADMAP.md`](ROADMAP.md).

## Run

```bash
bash go/build.sh
./go/reassay.exe -smoke             # self-check
./go/reassay.exe -grants all        # serve <exe>/user/<project> on http://127.0.0.1:8080
./go/reassay.exe -read <state>      # inspect disk state without starting
```

A world is a directory: `<exe>/user/<project>/`. Its text files are committed once as
the seed frame, and after that every committed change is written through to the
directory. `.gitignore` decides what is tracked, hidden names are skipped, and a file
edited on disk behind the runtime's back is reported as a conflict (`conflict`) rather
than overwritten. State lives outside the tree, in `<exe>/.reassay/<project>/`:
`format.json` + `journal.jsonl` + `objects/`. No runtime deps.

## Model

Capabilities are atomic manifests resolved through one closed table (`capabilityTable`); a manifest names an implementation and is authorized by capability + version + path scope. One trigger exists today: HTTP/UI (`/v1/commands`). MCP and worker triggers are not implemented.
Every world change goes through one executor: resolve → authorize → record the instruction → record the permit → run → record the frame → record the conclusion. A refusal is recorded too.
A capability that can move the world must declare, at registration, how to undo it — as a command in the same grammar, so the inverse can be replayed and re-authorized.
Writes are serialized (single-writer actor, immutable registry snapshots); reads are concurrent.
Journal order is the authority; message ids are hybrid logical clock stamps, never the order.

## Docs

`docs/00-product.md` (stance) · `docs/01-requirements.md` · `docs/04-design.md` · `docs/03-kernel.md` (code truth) · `docs/specs/registry-capability-design.md` (registry semantics) · `docs/testing/README.md` · `ROADMAP.md`

## License

MIT — see [`LICENSE`](LICENSE).
