# T0b external tools: pre-substitution admission

Updated 2026-11-14. Ordering in [`02-priority.md`](../02-priority.md); entities and interaction in [`05-entities.md`](05-entities.md).

## In one sentence

**External tools do not enter protected content.** Their effects are either pre-substituted into `fs.*` instructions or the whole command is refused.

## Four decisions

1. **`.git` is outside the world.** `GIT_DIR` points to `<state>/vcs/`; the world receives only the working tree. Reason: `resolve()` refuses every dot-prefixed path segment, and letting git objects into the chain would blow up the world and the pre-image.
2. **`cargo` local commands are forced offline; registry commands need `Net`.** Local ones (`build`/`test`/`run`…) always get `CARGO_NET_OFFLINE=true`; outbound ones like `add`/`update`/`install` are first granted `Capability::Net`, then an `external` event is recorded. Network is not a prohibition—one grant is enough ([`06`](06-tools.md)).
3. **Admission = compile-time pre-substitution, not interactive approval.** At script compile time, every operation that could affect the FS is substituted with registered atoms: **if the substitution is invalid the line is refused; if valid it detours through our instrumentation**, and it enters the chain via forward/backward with plan attribution. There is no "approve once" action, so there is also no remembering or allowlisting.
4. **The compiler needs both kinds of substitution.** Invocation shape (`rustc` → our wrapper, output lands in the shadow) and arguments/source (`--remap-path-prefix` and the like, so that output bytes are reproducible). The two land in two phases.

Meaning of item 3: **review is folded into pre-substitution**. There is exactly one criterion for validity—whether the command's entire effect on protected content can be written as registered `Command`s; if it cannot be written, it is invalid and refused at the entry point, the same rule as the FS surface's "refuse when you cannot answer the forward/inverse pair".

## The four mechanism steps

```
intercept → pre-substitute → shadow → merge
```

1. **Intercept**: `machine` recognizes `git`/`cargo`/`go`/`node`/`python`/`java` (becomes `Step::Tool`), and decides against each tool's admission table before that; lines outside the table become `Step::Unsupported` + denial.
2. **Pre-substitute**: register for that command the "expected write surface" (git = working tree, cargo = `target/`) and the substitution form; if invalid, `Step::Unsupported` + denial.
3. **Shadow**: copy the world to `<state>/shadow/<id>/` and run the command there. **The shadow provides observable differences, not write isolation**—the process is not caged; it can still write absolute paths, write protected content itself, and spawn subprocesses. Only the OS can give isolation.
4. **Merge**: compare the shadow against the real protected tree file by file, persist differences as `fs.*` instructions, and take the inverse from the **real protected tree** pre-image; after merging, run `verify` again. The derived surfaces declared by the tool (`target/`, `node_modules/`) are not compared; only one event is recorded.

Build outputs **do not enter the protected part** ([`04b`](04b-evidence-and-gates.md) item 18): `target/` is on disk but does not enter protected content; one `cargo build` records only one event, not thousands of instructions. Each tool first declares its own derived surface; only differences outside the declaration are merged ([`06`](06-tools.md)).

## Three tiers of side effects: only the first is in the model

Reversibility is a property **inside the model**. The world models only `(path, bytes)` inside the subtree, so:

| Side effect | In the model | Shadow can observe | Can be deterministically closed | Handling |
|---|---|---|---|---|
| File writes inside the subtree | yes | yes | — | merged into `fs.*`, reversible |
| File writes outside the subtree | no | no | no | record `external` event, **not guaranteed** |
| Process launch (`build.rs`, git hooks, proc-macro) | no | no | hooks can, `build.rs`/proc-macro cannot | structural decision → pass 0034 five steps first |
| Network | no | no | inbound can be closed (`--offline`); outbound cannot | outbound records an event; inbound locks versions ([`06`](06-tools.md)) |
| Interface (opening a browser) | no | no | — | record `ui/open` event, requires `Exec` |
| Clock / environment variables | no | no | no | record event, **not guaranteed** |

**The criterion is structural, not content scanning** ([`0043`](../adr/0043-reversibility-model-boundary.md)). "Does this crate have a `build.rs`" and "is this dependency a proc-macro" are determinate and decidable offline in vendored source; whereas scanning the code of `build.rs` is a denylist, equivalent to the known `langrun` rule that `getattr` can bypass—the same mistake should not be made twice.

By mechanism:

- **git**: force `-c core.hooksPath=` (pointing to an empty directory), `-c protocol.ext.allow=never`, `GIT_CONFIG_NOSYSTEM=1`. Hooks are **deterministically closable**, so most git commands can be reduced to "file level".
- **cargo / rustc**: if the dependency tree contains `build.rs` or a proc-macro crate, it is not file-level. This class **cannot be closed**; it can only be detected → go through [`0034`](../adr/0034-dangerous-operation-auth.md) five steps ([`0043`](../adr/0043-reversibility-model-boundary.md)).
- The cost must be accepted: common dependencies like `serde` are proc-macros, so most real Rust projects will be judged "non-file-level".

## git↔fs mapping table

The mapping table is not an execution mechanism; it is **attribution and explanation**. The mechanism is shadow differences; the table answers "why does this `fs.redirect` exist"—`git checkout <sha> → {fs.redirect×n, fs.rm×m}`. Only the `external` event + merged `fs.*` remain on the chain.

**Placement (2026-11-16)**: the core writes `<state>/maps/tool_fs.tsv` (`tool` / `argv_digest` / `seq`); the SQL schema row is in `data/sql/schema/*` as `tool_fs_map`; CLI `reassay tool-map`.

## Shadow cost

**Delivered (2026-11-16)**: persistent `shadow/cache/` synced incrementally by content; this run's `work/` is hardlinked (copy on failure). A second materialize of an unchanged world has `cache_bytes_written=0` (see `tests/roadmap_scheduled.rs`).

## Unresolved

- **Non-reproducibility beyond network**: environment variables, clock, local toolchain versions are likewise not in the chain.
- **`pre_substitute` only performs invocation-shape substitution for Rust** (`rustc` → output → `./NAME`, [`0033`](../adr/0033-kernel-zones-registry.md)); Go/Python/TS still only persist the source file, and deterministic argument injection (`--remap-path-prefix` and the like) is not done yet.
- The shadow subtree needs disk space and a command allowlist; a new command must first answer "where does it write, does it need network".
