# 5×2 single-language task fixtures

Updated 2026-11-19. Two tasks per language: **sweet** (one real thing from that language's **home turf**) + **agent** (a minimal tool build, as simple as it can be). Mixed / C ABI are **not covered here**.

Selection principle: not translating the same task five times—that would leave only syntax differences across five languages. Each cell must land on **the reason this language is actually chosen**, and on a scenario still written that way today.

| Lang | Home turf | What this cell demonstrates | What another language would cost | Lines | Cell time* |
|---|---|---|---|---|---|
| py | machine learning / scripting | synthetic data → standardization → mini-batch SGD → validation metrics; change a line, run once, read the number | a static language: "just try it" needs compiling and type gymnastics; only numpy buys speed | 110 | 3.9s |
| go | remote deployment / concurrency control | routing + middleware + token-bucket rate limiting + singleflight coalescing + bounded fan-out + deadlines, one binary | a scripting language: concurrency and timeouts must come from libraries; C++: you carry deployment and thread lifetimes yourself | 191 | 88s* |
| ts | frontend frameworks | vnode → keyed diff → patch → **actually applied back to the old tree**, the core of isomorphic rendering | a server-side language: without the DOM / event-loop culture almost nobody writes this code; the cost is untyped at runtime | 100 | 4.7s |
| rs | memory safety + hardware control | fixed-length binary frame parsing + ring-buffer backpressure: constant memory, zero runtime, out-of-bounds caught at compile time | a GC language: peak memory cannot be pinned down; C: the same code must prove its own bounds | 120 | 14.4s |
| jvm | pure business, cloud | double-entry bookkeeping in batches: array-style (zero objects) and `BigDecimal`-style (readable) give the same result | a scripting language: amount precision and concurrent scaling fall on you; Rust: the compile cost of business changes is high | 70 | 13.5s |

\*Wall time for that cell in `cargo run --example lang5x2`, including compile and startup. The 80–90 seconds for `go` is almost entirely **cold-cache compiling the http stack**: locally measured `go build` at 57s cold / 4.2s warm—the bill for "single-binary deployment" comes at build time, not run time. The same applies to the other cells: most of `rs` is `rustc`, and `jvm` is JVM startup and shutdown.

## Each cell is one development session

The ten cells no longer test "run once and look at the output" but the same loop (each language with its own toolchain):

1. `edit <file> <line> "<break it>"` → compile/run → **should not** produce the right result
2. `edit <file> <line> "<fix it back>"` → compile/run → produces the right result (whole-line comparison)
3. `undo` the line-level instruction from step 2 → run again → the correct result disappears again

The criterion is therefore paired: **breakage must break, the fix must work, undo must restore**. Line numbers are taken from the file content
(`line_of`), so moving a fixture line by one does not silently hit another line. Success lines:

- py: `train=320 val=80 epochs=40 loss=0.31 acc=0.90` (two decimals—the last digit of libm is not portable across platforms)
- go: `burst=6 allowed=3 limited=3` / `singleflight upstream=1 clients=3` / `deadline=504`
- ts: `patch=remove /1 slot=1` / `patch=insert /1 <li key=c>C</li>` / `patched=<main>…</main>`
- rs: `frames=8 ok=6 magic_bad=1 crc_bad=1` / `ring cap=4 pushed=6 overwritten=2`
- jvm: `entries=8 balanced=true` / `total=0` / `paths_equal=true`

## Edit verbs

```text
edit   <path> <from>[-<to>] <text>   replace by line (1-based; one line at a time; omitting text deletes these lines)
insert <path> <after> <text>         insert one line after line after (0 = insert at the very front)
sed -i 's/old/new/' <path>           regex replacement
```

`edit`/`insert` and `sed -i` land the same kind of line-level instruction (`fs.sed_subst` / `fs.sed_insert`),
so inverses, replay, and `verify` do not fork. The text **does not interpret escapes**: a `\n` in source code is two characters—
otherwise changing one line of a C string would corrupt the file.

Known boundary: line-level inverses are **line-number addressed**, so they hold only for "undo the most recent one"; undoing an earlier change out of order,
if lines were inserted or deleted in between, lands on a different line.

## Agent contract (same shape in five languages)

```text
read  <path>
grep  <pattern> [glob]
glob  <pattern>
write <path> <content>
```

Secret paths (`.env` / `.env.*` / `credentials.json` / private-key types, etc.) → exit code 2; `grep` / `glob` results skip secrets.

## Files

| Lang | sweet | agent |
|---|---|---|
| py | `py/sweet/risk.py` | `py/agent/tools.py` |
| go | `go/sweet/` | `go/agent/` |
| ts | `ts/sweet/view.js` | `ts/agent/tools.js` |
| rs | `rs/sweet/main.rs` | `rs/agent/tools.rs` |
| jvm | `jvm/sweet/Main.java` | `jvm/agent/Tools.java` |

For the verification layer (mut / fuzz / CRAP, lint discipline, precompilation, checkpoint≈performance) see [`docs/detail/lang-verify-toolkit.md`](../../docs/detail/lang-verify-toolkit.md).
