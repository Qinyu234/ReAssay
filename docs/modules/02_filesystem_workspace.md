# Module 02: `filesystem` (Object 1) & `workspace` (Object 4)

Code packages: `internal/filesystem`, `internal/workspace`.
Host boundary: OS directory handle (`os.OpenRoot`), `.reassay/workspace-backups/`, `.reassay/workspace-quarantine/`.

---

## 1. Object 1: `File(system)` (`internal/filesystem`)

### 1.1 First-Principles Design
`File(system)` separates **Surface Command Grammar** (what users/models write) from **Minimal Reversible Atomic Calls** (what the kernel executes and records). Every state-changing command compiles to one or more of **4 minimal reversible atoms**, each requiring a verified pre-mutation `InverseWitness` before mutating the host OS.

### 1.2 Complete Pre-Registered Surface Grammar
1. **Parse-Time Virtual Navigation**: `pwd`, `cd <dir>` (resolved at compile time against virtual Workspace root `/<workspace>`; never mutates process CWD).
2. **Read & Inspection Verbs** (record `PathState.SHA256` into Read-Set Witness; zero mutation atoms):
   - `ls [-a] [-l|--long] [path]`
   - `cat <path...>`, `head [-n N] <path>`, `tail [-n N] <path>`, `wc [-l|-c|-w] <path>`
   - `nl <path> [start] [end]` / `read <path> [start] [end]` (1-based line-paginated read, 4 KiB / page cap)
   - `grep [-n] [-i] [-F] <pattern> [path]`
   - `find [path] -name <glob>`
   - `diff <pathA> <pathB>`, `du [-s] [path]`
3. **Reversible Mutation Verbs** (compiled to the 4 reversible atoms):
   - File content: `touch <path>`, `write <path> --text <text>`, `append <path> --text <text>`, `echo [-n] <text> > <path>`, `echo [-n] <text> >> <path>`, `tee [-a] <path...>`, `truncate -s <size> <path>`
   - Line-level editing: `sed -i '<addr>s/pat/rep/[g]' <path>`, `sed -i '<line>,<to>d' <path>`, `sed -i '<line>a <text>' <path>`, `sed -i '<line>i <text>' <path>`
   - Tree structure: `mkdir <path>`, `rmdir <path>`, `cp <src> <dst>`, `mv <src> <dst>`, `rm <path>`
4. **In-Memory Pipes & Redirects**:
   - `<read/echo source> | <grep|head|tail|wc|nl filter>... [> <path> | >> <path> | | tee [-a] <path...>]`.
   - Executed strictly in memory with an `8 MiB` stream ceiling; never spawns a subshell.
5. **Gated External Tool Adapters (`T0b`)**:
   - Pre-registered adapters (`git`, `cargo`, `go`, `uv`, `npm`, `javac`) gated by `exec_tool` permission.
   - Replaces host root paths with virtual `/<workspace>` paths in stdout/stderr.
   - Workspace-local build/format runs compute pre/post tree diff witnesses; external-egress commands (`git push`, network publish) classify as **Irreversible Pivot** actions.

### 1.3 The Four Minimal Reversible Atoms & `InverseWitness`

| Atom Kind | Forward Effect | Prepared `InverseWitness` (Inverse Atom) |
|---|---|---|
| **`splice`** | Replace byte range `[offset, offset+delete_len)` with `insert_bytes` (or create file if absent) | **`splice_restore`**: restores exact deleted byte slice (or unlinks newly created file) + verifies `Before.SHA256` and `After.SHA256` |
| **`unlink_quarantine`** | Move/copy regular file into `.reassay/workspace-quarantine/<op>/<atom>` and unlink from Workspace | **`restore_quarantine`**: moves quarantined bytes and mode back to original path |
| **`mkdir` / `rmdir`** | Create empty directory / remove empty directory | Opposite primitive (`rmdir` / `mkdir` with recorded mode) |
| **`rename`** | Move `<src>` to non-existent `<dst>` within Workspace | **`rename_back`**: move `<dst>` back to `<src>` |

### 1.4 Anti-Exponential Complexity Rule (Regex & Glob Safety)
- **`grep` and `sed -i`**:
  - MUST use Go's `regexp` package (**RE2 / Thompson NFA linear-time automaton**), guaranteeing `O(|pattern| × |input|)` worst-case time and zero exponential backtracking.
  - Backreferences (`\1` in regex pattern) and lookarounds are rejected at compile time.
  - Pattern length `<= 256` bytes; compiled NFA program size `<= 2,048` instructions; per-file input `<= 8 MiB`; total matched output `<= 1 MiB`.
  - `grep -F` uses fast literal substring search (`bytes.Index`).
- **`find -name <glob>`**:
  - Uses linear two-pointer segment glob matching (`O(|name|)`), never regex translation.

---

## 2. Object 4: `Workspace` (`internal/workspace`)

### 2.1 Responsibilities
- Register and address environments (`ws_...`, `Type: "filesystem"` or application adapter).
- Enforce `access.Evaluate` and `os.OpenRoot` confinement on every operation.
- Execute compiled atomic plans sequentially, record `Stage -> []Atom` evidence in `journal`, automatically roll back committed reversible atoms on mid-script failure, and execute conflict-checked `Undo`.
- Provide **Per-File Traceback** queries (ordered list of all committed atoms touching `<relPath>` with `Before`/`After` `PathState` and originating `turn_id`).

### 2.2 API Contract
```go
func New(st *journal.Store) (*Service, error)
func (s *Service) Register(ctx context.Context, caller access.Caller, name, kind, root string) (Workspace, error)
func (s *Service) Execute(ctx context.Context, caller access.Caller, workspaceID, script string) (Operation, error)
func (s *Service) Undo(ctx context.Context, caller access.Caller, operationID string) (Operation, error)
func (s *Service) FileTraceback(ctx context.Context, caller access.Caller, workspaceID, relPath string) ([]AtomTrace, error)
```

---

## 3. Acceptance Criteria & Behavioral Tests

- **[B-05] Splice Minimal Diff & Round-Trip Undo**: Execute `write`, `sed -i '2,4d'`, `sed -i 's/foo/bar/g'`, and `echo "tail" >>` on a file $\rightarrow$ each step records a `splice` atom with exact byte delta; `Undo` restores byte-for-byte `SHA256` parity at every step.
- **[B-06] Mid-Pipe / Composite Rollback**: Run a 3-stage script where Stage 1 (`sed -i`) and Stage 2 (`mv`) succeed and Stage 3 fails $\rightarrow$ Stage 2 and Stage 1 are undone in reverse order (`2 -> 1`), leaving Workspace identical to initial state (`status: rolled_back`).
- **[B-07] External Edit Conflict Detection**: Mutate `a.txt` via Workspace, then modify `a.txt` directly on the OS outside ReAssay $\rightarrow$ calling `Undo` detects `After.SHA256` mismatch during preflight and fails fast with `ErrConflict` without corrupting the file.
- **[B-08] Anti-ReDoS `grep` & `sed`**: Run `grep "(a+)+b"` and `sed -i 's/(a+)+b/c/g'` against a 1 MiB file of `"aaaa..."` $\rightarrow$ executes in linear time (`< 50ms`) with zero catastrophic backtracking stall.
- **[B-09] Symlink / `os.Root` Escape Rejection**: Place a symlink or Windows junction inside the Workspace pointing outside `root` $\rightarrow$ any read or write rejects with `ErrPathUnsafe`.
