# Workspace Filesystem Primitive Contract

Status: module 2b1 implementation contract. Read `WORKSPACE.md` first.

This module implements the package-private filesystem primitive used by the
Workspace service. It is not an HTTP API and has no authorization checks; the
service owns those checks and passes only trusted IDs and parsed commands.

## 1. Scope

Create files under `internal/workspace` that define:

```go
type host struct {
    root    *os.Root
    rootDir string
    dataDir string
}

func openHost(rootDir, dataDir string) (*host, error)
func (h *host) close() error
func (h *host) fingerprint(rel string) (PathState, error)
func (h *host) prepareInverse(operationID, atomID string, command Command, before PathState) (Inverse, error)
func (h *host) apply(command Command) (json.RawMessage, PathState, error)
func (h *host) applyInverse(operationID, atomID string, inverse Inverse) error
func (h *host) verifyAfter(inverse Inverse) error
```

Service code may add helpers, but these operations remain package-private and
are the only direct host-filesystem boundary in `internal/workspace`.

## 2. Opening and path safety

- `rootDir` must be an existing directory. Canonicalize it once with
  `EvalSymlinks` and open it with `os.OpenRoot`.
- `dataDir` is the journal data directory used for backups/quarantine. It must
  be absolute or made absolute by the caller.
- All relative paths come from `parser.Parse`; revalidate them before use.
- Reject symlinks, junctions, reparse points, devices, FIFOs, sockets, and any
  `Kind == "other"` result from `fingerprint`.
- Use `os.Root` for every path beneath the registered root. Do not use plain
  `os.Open`/`os.Remove` on host workspace paths.
- Windows reserved names are already rejected by the parser; `os.Root` remains
  the final authority.

## 3. Fingerprint and limits

`fingerprint(rel)` returns:

- `PathState{Exists:false, Kind:"absent"}` when missing;
- regular file: `Kind:"file"`, `Size`, `Mode` (permission bits), `SHA256` as
  lowercase hex of file bytes;
- directory: `Kind:"dir"`, `Mode` permission bits;
- anything else: `Kind:"other"` plus an `ErrPathUnsafe` error.

File hashing streams and stops above 8 MiB with `ErrTooLarge`. Symlinks are
reported as `other`/unsafe via `Lstat`, never followed.

## 4. Prepared inverse evidence

`prepareInverse` is called before any visible mutation. It verifies
preconditions and writes durable evidence under:

```text
<dataDir>/workspace-backups/<operationID>/<atomID>
<dataDir>/workspace-quarantine/<operationID>/<atomID>
```

Directories are owner-only; files are owner-only. IDs are server-generated and
safe path components.

Per command:

| Command | Preconditions | Inverse |
|---|---|---|
| `mkdir` | target absent; parent exists | remove new empty directory |
| `write` | target absent or regular; parent exists; new bytes <=8 MiB | restore previous bytes/mode, or remove new file |
| `append` | target regular; current+text <=8 MiB; text nonempty | truncate to previous length |
| `rm` | target regular | restore from quarantine with recorded mode |
| `mv` | source regular; target absent; target parent exists | rename target back to source |
| `cp` | source regular and <=8 MiB; target absent; target parent exists | remove copied target |

`write` backup copies prior bytes and records mode/size/hash. `rm` quarantine
copies bytes durably; the source is removed only in `apply`. Backup/quarantine
paths are stored in `Inverse.Backup`, relative to `dataDir`, never as host paths.

If evidence cannot be prepared durably, return an error and do not mutate.

## 5. Apply

`apply(command)` performs exactly one registered atomic operation and returns a
bounded JSON result plus the resulting `PathState`.

Results:

```json
{"entries":[{"name":"a.txt","kind":"file","size":3,"mode":420}]}
{"text":"...","bytes":3}
{"state":{"exists":true,"kind":"file","size":3,"mode":420,"sha256":"..."}}
{"path":"a.txt","bytes":3}
```

- `ls` sorts entries by name and rejects symlink/other entries for `stat`
  purposes but may list them with kind `other`.
- `cat` requires regular file, valid UTF-8, <=8 MiB.
- `stat` returns `PathState`.
- Mutations use the preconditions already checked by `prepareInverse`.
- Replacements are written to a unique temporary file in the same parent,
  fsynced, then renamed. Set the intended mode at creation; do not use
  path-based `Chmod` after rename.
- `append` writes with `O_APPEND`, fsyncs, and on a partial write attempts to
  truncate back to the recorded length. If recovery cannot be confirmed,
  return `ErrUnresolved`.
- No recursive directory deletion.

## 6. Undo primitives

- `verifyAfter(inverse)` re-fingerprints every affected path and requires it to
  match `inverse.After`. A difference is `ErrConflict`.
- `applyInverse` verifies its own preconditions, applies the inverse atomically,
  then verifies the path state equals `inverse.Before`. On mismatch return
  `ErrUnresolved`.
- Successful `applyInverse` consumes and removes its backup/quarantine file.
  Failed undo retains evidence.
- `applyInverse` accepts `operationID`/`atomID` because they locate evidence.
  IDs must match `id.IsValid`.

## 7. Error sentinels

Use the service sentinels from `WORKSPACE.md`: `ErrPathUnsafe`, `ErrTooLarge`,
`ErrUnsupported`, `ErrConflict`, `ErrUnresolved`. Add no broader filesystem
abstraction and no public interface.

## 8. Required tests

- `os.OpenRoot` escape attempts, absolute/backslash/`..` paths, symlink and
  junction targets, Windows reserved names, Unix sockets.
- Fingerprint correctness for absent/file/dir/other, size limit, SHA-256.
- Every command's precondition, apply result, and inverse evidence.
- Atomic replacement preserves mode; append truncation restores prior content;
  rm quarantine restores bytes/mode; mv/cp no-overwrite; mkdir removes empty dir.
- `verifyAfter` conflict detection for changed content, mode, size, and
  replacement type.
- `applyInverse` order independence at the primitive level, evidence cleanup on
  success, evidence retention on failure.
- Concurrent hosts on different roots; one host is not required to be goroutine
  safe because the service serializes per Workspace.
