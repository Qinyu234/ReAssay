# Module 02 (Kernel Object 1): `File(system)` (`internal/kernel/filesystem`)

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — Kernel end of Axis 1 (`Edit`). Global invariants in [`docs/README.md`](../README.md) apply.

Code package: `internal/kernel/filesystem`.

---

## 1. Registered Surface Grammar & 4 Minimal Reversible Atoms

`File(system)` strips all privilege-escalation channels (`sh`, `pwsh`, `os/exec`, `subprocess`, `eval`, symlinks/junctions) upfront. Its **registered atomic capabilities + registered composition grammar** ($\cong$ controlled Py/TS scripts) lower every operation into read probes or **4 reversible mutation atoms**:

1. **Read & Inspection Verbs** (record `PathState.SHA256` into `ReadSet`; zero mutation atoms):
   - Virtual navigation: `pwd`, `cd <dir>` (compile-time resolution).
   - File/tree inspection: `ls [-a] [-l|--long] [path]`, `cat <path...>`, `head [-n N] <path>`, `tail [-n N] <path>`, `wc [-l|-c|-w] <path>`, `nl/read <path> [start] [end]`, `grep [-n] [-i] [-F] <pattern> [path]`, `find [path] -name <glob>`, `diff <pathA> <pathB>`, `du [-s] [path]`.
2. **Mutation Verbs $\rightarrow$ 4 Reversible Atoms**:
   - **`splice` / `splice_restore`**: Byte-slice delta `[offset, offset+del_len) -> ins_bytes` (or file creation) with `Before`/`After` `SHA256`. Target of `touch`, `write`, `append`, `echo [-n] > / >>`, `tee [-a]`, `truncate -s`, and `sed -i` (`s`, `d`, `a`, `i`).
   - **`unlink_quarantine` / `restore_quarantine`**: Moves deleted regular file into `.reassay/fs-quarantine/<tx>/<atom>` inside the **Tombstone Escape Window** (`64` ticks AND `24h` TTL, `512 MiB` quota). Target of `rm`. Force-purge before expiry requires Typed Pledge (`force_purge_quarantine`).
   - **`mkdir` / `rmdir`**: Single directory create / empty directory remove.
   - **`rename` / `rename_back`**: No-overwrite move within `os.Root`. Target of `mv` (`cp` lowers to `splice` create).
3. **Composition & Pre-Registered External Tools (`T0b`)**:
   - In-memory pipes (`|`) and redirects (`>`, `>>`, `| tee`) up to `8 MiB`.
   - Registered `T0b` adapters (`git`, `cargo`, `go`, `uv`, `npm`, `javac`) scrub host root paths in output and record pre/post tree diff witnesses (or classify external egress like `git push` as Irreversible Pivot).
4. **Linear-Time Pattern Matching (`O(N)`)**:
   - `grep` and `sed -i` use Go's RE2 Thompson NFA (`len(pattern) <= 256B`, `<= 2,048` NFA instructions, zero backtracking). `find -name` uses `access.MatchPathGlobLinear`.

---

## 2. Reader & Compiler Static Analysis Primitives (Supporting `Edit` 3-Column Reader)

To power the `Edit` page's Left Column (**Hard-Linked Files**), Center Column (**HTML Reader**), and Right Column (**Compiler Function Analysis & Symbol References**), `kernel/filesystem` provides deterministic static analysis over files inside `os.Root`:

```go
type HardLink struct {
    RelPath  string `json:"rel_path"`
    Relation string `json:"relation"` // direct_import | imported_by | paired_test | paired_contract | co_mutated
}

type SymbolAnalysis struct {
    Name       string   `json:"name"`
    Kind       string   `json:"kind"`      // func | method | type | const
    Signature  string   `json:"signature"`
    StartLine  int      `json:"start_line"`
    EndLine    int      `json:"end_line"`
    ParamCount int      `json:"param_count"`
    Complexity int      `json:"complexity"`
    Callers    []string `json:"callers,omitempty"` // file:line or symbol
    Callees    []string `json:"callees,omitempty"`
    Refs       []string `json:"refs,omitempty"`    // incoming/outgoing symbol cross-references
}

type FileAnalysis struct {
    RelPath   string           `json:"rel_path"`
    State     PathState        `json:"state"`
    HardLinks []HardLink       `json:"hard_links"` // for Edit Left Column
    Symbols   []SymbolAnalysis `json:"symbols"`    // for Edit Right Column
}
```

---

## 3. Kernel Engine Contract

```go
type TxResult struct {
    ID       string          `json:"id"`       // op_...
    Decision access.Decision `json:"decision"` // applied | denied | pending_pledge | halted_by_conflict
    Status   Status          `json:"status"`   // succeeded | failed | rolled_back | unresolved
    ReadSet  []PathState     `json:"read_set"`
    Stages   []Stage         `json:"stages"`
}

func Compile(reg *ToolRegistry, script string) (Plan, access.Decision, error)
func Execute(ctx context.Context, root *os.Root, dataDir string, plan Plan) (TxResult, error)
func Undo(ctx context.Context, root *os.Root, dataDir string, tx TxResult) (TxResult, error)
func AnalyzeFile(ctx context.Context, root *os.Root, relPath string) (FileAnalysis, error)
```
- Behavioral tests: **`[B-05]`..`[B-09]`** in [`ROADMAP.md`](../../ROADMAP.md).
