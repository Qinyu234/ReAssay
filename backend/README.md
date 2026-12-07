# ReAssay backend — test, fuzz, and mutation pipeline

This directory currently contains the **two real components** chosen as the first
targets for the test/fuzz/mutation pipeline, plus the pipeline itself:

| Package | LoC | Role | Why it is first |
|---|---|---|---|
| `internal/hlc` | ~450 | Hybrid logical clock | Small, security-relevant (timestamp uniqueness), pure logic |
| `internal/securepath` | ~700 | NTFS lexical path guard | The security boundary for every `fs_*` operator, pure logic |

Both are **stdlib-only** and **I/O-free at the logic layer** — `securepath` does
no OS I/O at all, and `hlc`'s only I/O is behind an injectable `Store`
interface. That is what makes them exactly fuzzable and exactly mutable: no
mocks, no fixtures, no clock, no filesystem.

Background and the design verdicts these implement:

- `docs/research/storage_history.md` item 8 — HLC: keep bespoke, copy the
  Cockroach *algorithm*, drop wait-out-max-offset-at-startup.
- `docs/research/filesystem_tools.md` item 16 — the NTFS lexical hazard table.
- `docs/workspace.md` §1 "Canonical Path Guard".

---

## 1. Toolchain

Go **≥ 1.25** is required (`os.OpenRoot` landed in 1.24; the `Root` methods the
resolver needs landed in 1.25). This host runs **go1.27.4 windows/amd64**.

There is no `make`, `just`, `task`, or `gcc` on this machine, so the canonical
entry points are the PowerShell scripts in `scripts/`. The `Makefile` is a thin
delegation shim for hosts that do have `make`.

```powershell
# Resolve the toolchain automatically (no Go on PATH is fine; see scripts/common.ps1)
pwsh -File scripts/test.ps1      # gofmt + vet + test gate
pwsh -File scripts/fuzz.ps1      # every Fuzz* target, 30s each
pwsh -File scripts/mutate.ps1    # mutation testing, both packages
pwsh -File scripts/tidy.ps1      # go mod tidy is a no-op AND zero external deps
```

If Go is not where the scripts expect it:

```powershell
$env:RESEASSAY_GO = 'C:\path\to\go.exe'
```

### Network note

`proxy.golang.org` is unreachable from this network (TCP connect timeout).
`scripts/common.ps1` pins `GOPROXY=https://goproxy.cn,direct` and
`GOSUMDB=sum.golang.google.cn` unless the caller has already set them. This only
matters for installing the mutation tool — the packages themselves have **zero
external dependencies**, so `go build`/`go test`/`go fuzz` never touch the network.

---

## 2. Test gate

`scripts/test.ps1` runs three checks in order:

1. **`gofmt -l`** must be empty. Formatting is not a review comment.
2. **`go vet`** must be clean.
3. **`go test`** must be green, with `-race` **if** the host supports it.

`-race` needs cgo and a C compiler. This host has neither, so the script detects
that, says so explicitly, and runs without `-race` rather than silently
weakening the gate. In CI (Linux, with gcc) `-race` is picked up automatically.

Scope note: `go test ./...` covers the whole module. While another branch is
mid-write elsewhere in the same module, gate just the packages you own:

```powershell
pwsh -File scripts/test.ps1 -Packages ./internal/hlc/,./internal/securepath/
```

Coverage:

```powershell
pwsh -File scripts/test.ps1 -Cover -Packages ./internal/hlc/,./internal/securepath/
```

---

## 3. Fuzzing

### Running

```powershell
pwsh -File scripts/fuzz.ps1                      # all targets, 30s each
pwsh -File scripts/fuzz.ps1 -FuzzTime 5m         # longer soak
pwsh -File scripts/fuzz.ps1 -Target 'FuzzRecv'   # one target
pwsh -File scripts/fuzz.ps1 -KeepGoing           # don't stop at the first finding
```

The script **discovers** targets by scanning `*_test.go` for
`func Fuzz…(f *testing.F)`, so adding a target is enough — there is no list to
update. It runs each target in its own `go test -fuzz` invocation (Go can only
fuzz one target per invocation) and fails if any crasher file appears under
`<pkg>/testdata/fuzz/<Target>/`.

### The targets

| Target | Package | Property |
|---|---|---|
| `FuzzNowMonotonic` | `hlc` | Arbitrary wall-clock sequences never make the clock regress; output is deterministic. |
| `FuzzRecv` | `hlc` | Merge output is ≥ the remote input, ≥ the previous output, ≥ the local physical reading. |
| `FuzzTimestampText` | `hlc` | The text codec round-trips **every** `Timestamp` value. |
| `FuzzValidateNoPanic` | `securepath` | Arbitrary bytes → no panic, deterministic verdict, well-formed `*Error` with a known kind. |
| `FuzzContainment` | `securepath` | Every accepted relative path stays inside the root after `Clean`+`Join`. |
| `FuzzNoSilentRewrite` | `securepath` | An accepted path is never silently rewritten into a different path. |
| `FuzzCaseCollision` | `securepath` | Collision detection is symmetric, permutation-invariant, and agrees with an O(n²) reference model. |

### Findings this pipeline has already produced

Both were **real bugs caught by the fuzzers**, not hypotheticals. The crasher
files are kept as regression seeds.

1. **`hlc` codec contract break.** `Timestamp.String()` emitted `-20.0`, but
   `ParseTimestamp` refused negative walls — so the codec did not round-trip a
   constructible value (`Timestamp.WallMs` is an `int64`). Fixed by letting the
   parser accept anything it can encode, and moving the "a persisted upper bound
   may not be negative" rule to `Open`, where it actually belongs. Seed:
   `internal/hlc/testdata/fuzz/FuzzTimestampText/e75b41c57845f77d`.

2. **`securepath` panic on a NUL-bearing key.** `CheckSiblings` packed
   `(key, name)` into one NUL-separated string and split it back apart, so a
   directory key containing `\x00` mis-split the pair and panicked. Fixed by
   replacing the packed string with a `siblingGroup` struct (no delimiter to
   forge). Seed:
   `internal/securepath/testdata/fuzz/FuzzCaseCollision/3a3f103c75848c83`.

### Adding a new fuzz target

1. Write it in the package's `*_test.go`:

   ```go
   func FuzzMyThing(f *testing.F) {
       f.Add("seed")                       // at least one seed
       f.Fuzz(func(t *testing.T, s string) {
           // Assert a PROPERTY, not just "does not panic".
           // Prefer invariants that would hold for any correct implementation:
           // idempotence, monotonicity, round-trip, symmetry, agreement with a
           // reference model written a different way.
       })
   }
   ```

2. `pwsh -File scripts/fuzz.ps1 -Target 'FuzzMyThing' -FuzzTime 30s`.
3. Commit the target **and** any crasher it finds. A crasher under
   `testdata/fuzz/` is replayed as a normal unit test on every `go test`, which
   is how the regression stays fixed.

**Rules of thumb**, learned from the two findings above:

- Assert a *contract between two functions* where possible (encode/decode,
  add/compare, group/report). Single-function "no panic" targets find bugs, but
  the round-trip targets find *more*.
- Every fuzz target must be **deterministic**. If the target allocates a clock,
  a map iteration order, or a timestamp, seed it or make it explicit. A
  non-deterministic target produces false crashers — this pipeline hit exactly
  that while developing `FuzzNowMonotonic` (it compared a clock that had been
  advanced six times against a fresh one).
- Assert the *shape* of errors (kind, path), not the message.

---

## 4. Mutation testing

### Tool choice — evaluated, not assumed

| Tool | Verdict on this host |
|---|---|
| `github.com/zimmski/go-mutesting` | **Does not build.** Its 2019 dependency `zimmski/osutil` calls `syscall.Getrlimit`/`Setrlimit`/`Rlimit`/`RLIMIT_NOFILE` in `limits.go` with no Windows build tag → 8 × `undefined: syscall.Rlimit`. Unmaintained; not patchable without vendoring. |
| `github.com/go-gremlins/gremlins` | **Works.** Installs clean with `go install …@latest` on go1.27.4/windows-amd64; `gremlins unleash` runs correctly. |

So the pipeline uses **gremlins**, and the honest record of why the other option
was rejected is in `MUTATION.md` and in the header of `scripts/mutate.ps1`.

```powershell
pwsh -File scripts/mutate.ps1                       # both packages, 100% gate
pwsh -File scripts/mutate.ps1 -Package internal/hlc # one package
pwsh -File scripts/mutate.ps1 -Install              # (re)install gremlins first
```

Reports land in `backend/mutation-report/` as `<pkg>.json` (gremlins' native
schema) and `summary.json` (aggregate). The human-readable narrative, including
every survivor and its disposition, is `MUTATION.md`.

### Metrics, defined

- **Efficacy** = `KILLED / (KILLED + LIVED)`. This is the number the gate uses.
  It deliberately excludes `NOT COVERED` and `NOT VIABLE` mutants, so the score
  measures *test quality*, not code volume.
- **Mutator coverage** = `(KILLED + LIVED) / total`. A low number means the
  *tests* are thin (whole branches unexercised); a high number with low efficacy
  means the tests run the code but do not check the result.
- **`TIMED OUT`** is never treated as equivalent. A mutation that makes the code
  not terminate is a robustness signal and fails the gate. (Note: on this host,
  *spurious* timeouts also occur because gremlins runs one `go test` per mutant
  and four workers contend — see `MUTATION.md` for the timeout tuning that
  separates the two.)

### Expectations for a security-boundary package

**Target: 100% efficacy on `securepath` and `hlc`.** A survivor in a path
validator is an unasserted security decision, and the whole point of this layer
is that every rejection is load-bearing.

Two dispositions are acceptable for a survivor, and only two:

1. **Add the test.** Preferred. Most survivors are *boundary* gaps — a test that
   checks "too long is rejected" cannot tell `>` from `>=`. `boundary_test.go`
   exists purely for this: each test there names the mutant it kills.
2. **Document it as equivalent**, with the reason. An equivalent mutant is one
   whose mutated code is observationally identical to the original for *all*
   inputs, given the surrounding guards. Examples that legitimately occur here:
   - A mutant that changes an *error detail string*. The contract is the
     `ErrKind`; `docs/engineering/api_contract.md` explicitly makes messages unstable, so
     no test may assert them.
   - A guard that is *provably unreachable* from any exported entry point
     (e.g. `smallestName`'s `len(names) == 0` branch, since it is only called
     with a colliding group). These are still tested directly so the behaviour
     is pinned rather than assumed.
   - A boundary move that changes *which rule fires* but not *whether* the input
     is rejected, where both rules are individually covered.

Anything else — a survivor that changes whether a hazardous path is **accepted**
— is a bug in the suite, and the gate fails until it is fixed.

### Adding a killed-mutant example

When you add a test to kill a mutant, say so in a comment naming the mutant:

```go
// TestMaxPathBoundary pins the whole-path limit at its exact edge.
// Kills the CONDITIONALS_BOUNDARY mutant at relative.go:59 (`>` -> `>=`).
func TestMaxPathBoundary(t *testing.T) { … }
```

Line numbers drift, so the *test name* and the *property* are the durable part;
a stale line reference is better than no reference at all.

---

## 5. Layout

```
backend/
├── go.mod                     module github.com/reassay/reassay, zero requires
├── Makefile                   thin shim -> scripts/*.ps1
├── README.md                  this file
├── MUTATION.md                mutation scores, survivors, dispositions
├── scripts/
│   ├── common.ps1             toolchain discovery, proxy, output helpers
│   ├── test.ps1               gofmt + vet + test gate
│   ├── fuzz.ps1               discover + run every Fuzz* target
│   ├── mutate.ps1             gremlins per package + report parsing
│   └── tidy.ps1               tidy-is-a-noop + zero-external-deps gate
└── internal/
    ├── hlc/
    │   ├── doc.go             package overview + the restart policy
    │   ├── timestamp.go       Timestamp, Compare, text codec
    │   ├── clock.go           Clock, Now, Recv, the persisted-bound guard
    │   ├── store.go           Store, MemoryStore, FileStore
    │   ├── hlc_test.go        unit tests + 3 fuzz targets
    │   └── testdata/fuzz/     regression seeds from real findings
    └── securepath/
        ├── doc.go             the non-ASCII policy and the rule ordering
        ├── errors.go          ErrKind, Error
        ├── invariants.go      limits, tables, character classes
        ├── component.go       ValidateComponent + the hazard rules
        ├── relative.go        ValidateRelative + containment
        ├── collision.go       Sibling, CheckSiblings, CheckNoCollision
        ├── *_test.go          hazard table, boundaries, invariants
        └── testdata/fuzz/     regression seeds from real findings
```

## 6. What this pipeline still does not cover

Honest gaps, so nobody assumes otherwise:

- **No `-race` on this host** (no C compiler). The concurrency test
  (`TestConcurrentNowIsUnique`) is a real uniqueness check, but it cannot detect
  a data race on this machine. Run the gate on Linux CI before trusting the
  race-freedom of `Clock`.
- **`securepath` has no OS I/O tests**, by design — the package does no I/O. The
  `os.Root` wiring, `GetLongPathName` confirmation for 8.3 names, and
  `GetFinalPathNameByHandleW` canonicalisation are a *later* layer and will need
  their own integration tests against a real NTFS volume.
- **Case folding is the caller's job.** `Sibling.Key` is supplied by the caller
  because the correct fold differs per host (NTFS's fixed uppercase table vs
  APFS's NFD case fold). That fold needs its own test on each host.
- **Fuzz runs here are 30s.** That is a smoke test, not coverage. The targets are
  cheap (hundreds of thousands of execs in 30s), so a nightly multi-minute soak
  is worth it; the crashers found so far appeared within seconds, which is
  encouraging but not evidence of saturation.
- **No `go test -shuffle=on` in the default gate** yet — worth adding once the
  module has package-level state, which these two do not.
