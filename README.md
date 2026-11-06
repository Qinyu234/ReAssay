# Reassay

Event-sourced agent runtime: time travel + counterfactual backtesting.
Not a framework — a runtime layer that makes history forkable, re-runnable, diffable, attributable.

## Status

`go/` is the only active trunk: one binary, stdlib only, embedded UI. Prior implementations are frozen in `archive/*.tar.gz` (`archive/MANIFEST.md`); `tar -xzf archive/<block>.tar.gz` restores one block at the repo root.
MVP gate: `snapshot → fork → swap tool → rerun → diff → attribute`.

## Run

```bash
bash go/build.sh
./go/reassay.exe -smoke          # self-check
./go/reassay.exe                 # http://127.0.0.1:8080
./go/reassay.exe -read <state>   # inspect disk state without starting
```

State is a directory: `format.json` + `journal.jsonl` + `objects/`. No runtime deps.

## Model

Capabilities are T0–T3 manifests declared via predicates; one registration tool, multiple triggers (UI / MCP / worker) — see spec §4.4.2.
Writes are serialized (single-writer actor, immutable registry snapshots); reads are concurrent.
No async workers, no multi-service split: journal order is the authority — see spec §5.5 / §5.6.

## Docs

`docs/00-product.md` (stance) · `docs/01-requirements.md` · `docs/04-design.md` · `docs/03-kernel.md` · `docs/specs/registry-capability-design.md` (authority) · `docs/testing/README.md` · `ROADMAP.md`

## License

TBD.
