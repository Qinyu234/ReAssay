# Project Practical Guide (split out from the README)

Updated 2026-11-19. The README is the navigation index; this page holds the detailed lists of "what can run now / layout / development / two arms". Entry see [`../README.md`](../README.md).

## What can run now

```bash
reassay mcp-run <root> script.sh          # Fs + Exec only
reassay mcp-run <root> script.sh net,rust # add Net, Rust
reassay model <root> [--json]             # F06 four-field projection
reassay compare <left> <right> [--json]   # F07 restorable / incomparable
reassay objects-grep <root> <needle>      # CAS content-addressed search
reassay tool-map <root>                   # git↔fs tool attribution table
```

Desktop shell `desktop/` (Tauri): Edit / Assay / Brief; Brief = central canvas + parameters on the left, operations on the right; build state draws modules, run state shows blockers ([`views.md`](../views.md), [`desktop/README.md`](../../desktop/README.md)).

- **Alpha channel** is the launch entry: `pwsh -File scripts/dist.ps1` packages `dist/alpha/` with `reassay.cmd` (GUI + kernel CLI + `manifest.json`). `dist/` is gitignored and rebuilt from source, so the folder is an artifact, never a place to edit.

- **FS surface**: read/write, `mkdir -p`, `cp`/`mv`, `grep -rn`/`-v`, `cat a b`, pipes (`sort`/`uniq`/`cut`/`head`/`tail`/`wc`/`grep`/`tee`, `tee` may take several targets), `sed -n p`, `sed -i` (`s`/`d`/`c`/`a`/`i`, including the range addresses `N,Mc`/`N,Md`, `-e` or several `;`), `find [DIR] -name`, `du`, `diff`, `glob`, `sql`.
- **External tools** (admission table → shadow → diff merge): `git`, `cargo`, `go`, `node`/`npm`, `python`/`uv`, `java`/`javac`/`jar`, `curl`, `start`.
- **The dependency tree is a toolchain cache**, not protected contents: `npm install` runs in `<state>/deps`, and only `package.json` and the lockfile come back into the protected tree; running scripts uses a junction into the shadow.
- **`npm run X` is a table lookup and substitution**: `scripts.X` is taken from `package.json` in protected contents, expanded into argv, then run; anything carrying shell syntax, environment assignments, or long-running (`dev`/`serve`/`watch`/`preview`) is rejected.
- **The browser is gated by target**: loopback (localhost, 127/8, [::1]) needs only `Exec`; external hosts additionally need `Net` and record a `ui/open` event.
- **Admission**: F08 inexpressible shapes (free shell, `chmod`/`chown`/`ln`, unregistered verbs) = the whole segment fails to compile and writes no denial; F03 capability / policy rejections record a denial; F09 `src/acl.rs` path×operation presets, `permission_id=root` opens everything.

Rejected shapes: `vacuum`, `chmod`/`chown`/`ln`, `stat`, `bash`/`sh`/`sudo`/`wget`, `npx`/`pnpm`/`mvn`/`gradle`/`make`, `go generate`, `node --test`.

## Layout

| Tree | Meaning |
|---|---|
| `src/` | Kernel · FS instruction machine (`machine.rs`) · `admit_compiled` · `acl` · projection · CAS `objects` · `tool_map` · the SQL sub-grammar · language pre-substitution |
| `src/external/` | external tools: admission skeleton · shadow / incremental cache · diff · `git`/`cargo`/`go`/`node`/`python`/`java`/`curl`/`browser` |
| `src/surface.rs` | the protection surface (gitignore syntax) and the tool's derived surface |
| `desktop/` | Tauri desktop shell: Edit / Assay / Brief |
| `crates/` | `reassay-model` · `reassay-sql` (frozen) |
| `data/fs/` · `data/sql/` | FS tool JSON · SQL schema |
| `docs/` | goal/priority/evaluation/ADR; index [`../README.md`](../README.md) (docs/README); instruction table `docs/data/commands.json` |
| `tests/` · `examples/` | integration suites + the `lang5x2` ten-cell run; the list with counts is in §Development below |
| `scripts/` | quality gate (`check.ps1`) · CRAP (`crap.ps1`) · mutation (`mutants.ps1` full / `mutate.ps1` targeted) |
| `user/` | runtime (gitignore): `accounts/<id>/{profile,projects}` |

## Development

```bash
pwsh -File ./scripts/check.ps1            # fmt + build + default gates (about 15 s)
pwsh -File ./scripts/check.ps1 -Slow      # plus Euler6's three 4032-step cases (about 110 s)
pwsh -File ./scripts/check.ps1 -Full      # plus coverage and CRAP ordering
pwsh -File ./scripts/check.ps1 -Mutants   # plus full cargo-mutants (very slow)
cargo run --release --example perf        # instruction performance ruler
```

CI (`quality.yml`) uses the same ruler as local, only reproducible things: `fmt --all`, `cargo test --workspace`, line coverage ≥85%. CRAP only orders (it becomes a gate only with `-Fail`), mutation runs the targeted `mutate.ps1` — each mutant has a 240-second wall-clock cap, and a hang counts as detected too.

The default-gate tests do not substitute for one another: unit (~402) · workflows(5) · hostile(8) · property(15) · doc_code(16) · replay_undo_equiv(3) · projection_cold_start(2) · projection_compare(2) · roadmap_scheduled(3) · min_work_scenario(2) · polyglot_lang_tasks(3) · secret_kernel(3) · permission_table(11) · users_project(14) · references(6) · brief_spec(7) · ui_motion(4) · requirements_fret(14) · scope(2) · cli_development(2) · `lang5x2` (10 cells). Euler6 only under `-Slow`.

Two-arm experiment (the same bash-surface script; **strategic A/B still frozen**): `reassay agent <root> arm.sh` ×2 → `reassay trial <left> <right>`.
