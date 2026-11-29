# Journal Core Contract

Status: module 1 acceptance-revision contract. Read `FOUNDATION.md` first.

## 1. Clock API

```go
var ErrSaturated = errors.New("HLC saturated")

type Timestamp struct {
    WallMS  int64  `json:"wall_ms"`
    Counter uint64 `json:"counter"`
    Node    string `json:"node"`
}

func (t Timestamp) Validate() error
func (t Timestamp) After(other Timestamp) bool
func (t Timestamp) String() string
func (t Timestamp) UnmarshalJSON([]byte) error

type Clock struct { /* private */ }

func New(nodeID string) (*Clock, error)
func (c *Clock) Now() Timestamp
func (c *Clock) Observe(t Timestamp) error
func (c *Clock) Err() error
```

- `Timestamp.UnmarshalJSON` requires all three fields to be present and non-null.
  Missing fields are corruption, not zero values.
- `Validate` rejects negative wall time, empty/invalid node IDs, and the absolute
  unadvanceable pair `WallMS == MaxInt64 && Counter == MaxUint64`.
- `Now` advances physical time when possible, otherwise increments the logical
  counter, otherwise advances logical wall time by 1 ms. `WallMS == MaxInt64` is
  reserved as the terminal wall value: the next `Now` saturates and returns the
  zero timestamp even if counter values remain.
- `Observe` validates first, rejects an unadvanceable observation, and leaves the
  clock unchanged on error. Once saturated, later observations fail.
- `Err` is mutex-safe. Store must check it before calling `Now`.

## 2. Store API

```go
var (
    ErrClosed      = errors.New("store closed")
    ErrCorrupt     = errors.New("corrupt journal")
    ErrSequenceGap = errors.New("journal sequence gap")
    ErrFailed      = errors.New("store failed")
    ErrInUse       = errors.New("journal in use")
)

type Record struct { /* unchanged */ }
type Filter struct { /* unchanged */ }

type Store struct { /* private */ }

func Open(dir string) (*Store, error)
func (s *Store) Append(ctx context.Context, kind, aggregateType, aggregateID string, payload any) (Record, error)
func (s *Store) Read(ctx context.Context, filter Filter) ([]Record, error)
func (s *Store) LastSequence() uint64
func (s *Store) Close() error
func (s *Store) Path() string
func (s *Store) Clock() *clock.Clock
```

`Open(dir)` treats `dir` as the resolved data directory. The CLI passes `.reassay`
or a user-selected data directory; the store never appends another `.reassay`.

## 3. Open protocol

1. Resolve `dir` to an absolute canonical path, creating it if necessary.
2. Enforce owner-only permissions:
   - Unix: directory `0700`;
   - Windows: protected DACL granting full control to the current user only.
3. Create `<dir>/journal.lock` with `O_CREATE|O_EXCL`, owner-only permissions.
   If it already exists, return `ErrInUse`. Never auto-remove a stale lock.
4. Lstat `<dir>/events.jsonl` if it exists. Reject symlinks, junctions,
   directories, devices, FIFOs, and other non-regular files with `ErrCorrupt`.
5. Open/create the journal, verify the opened handle is a regular file and, when
   previously present, refers to the same file observed by Lstat.
6. Enforce journal permissions (`0600` on Unix, owner-only DACL on Windows).
7. Replay and validate every record. On any error, close handles and remove only
   the lock file created by this call. Never modify the journal.
8. Return the Store with an exclusive ownership lock held until `Close`.

Directory-entry durability after first journal creation should sync the parent
directory on platforms that support it. If a platform cannot provide that
operation, record the limitation rather than claiming power-loss durability.

## 4. Append protocol

- Reject canceled context, invalid identifiers, exhausted sequence, failed
  clock, closed store, or failed store.
- Marshal and bound the record before touching the journal.
- Under the Store write lock, assign sequence and HLC, append one newline-
  terminated JSON line, and `fsync`.
- A short write, write error, or sync error is an uncertain outcome:
  - set the Store failed state;
  - stop accepting all later appends with `ErrFailed`;
  - do not publish the uncertain record in memory;
  - preserve the underlying cause for `errors.Is`;
  - close the journal handle when practical, but retain the ownership lock until
    `Close`.
- Committed records remain readable after failure. `LastSequence` does not
  advance for an uncertain append.
- An uncertain append may nevertheless be present on disk. A later process may
  replay it if the bytes form a complete valid record; this is acceptable
  ambiguous evidence and must not be described as an acknowledged append.
- `Close` releases the handle and lock. A second close returns `ErrClosed`.

## 5. Strict replay

- Maximum line size is 16 MiB.
- Final record must be newline-terminated.
- JSON must be one UTF-8 object per line with no trailing value.
- Duplicate object keys are rejected recursively, including inside payloads.
- Sequence starts at 1 and is contiguous.
- Timestamp fields are all required; unknown semantic damage fails closed.
- Kind, aggregate type, aggregate ID, and payload are required.
- Observe each valid timestamp into the HLC. A saturated clock fails replay.

## 6. Diagnostics

Do not include absolute data-directory or journal paths in returned error text.
Unwrap `*os.PathError` to its underlying cause while preserving `errors.Is`
behavior. `Store.Path()` remains available to trusted local code that needs the
location.

## 7. Test seams and required tests

A narrow internal file interface for `Write`, `Sync`, and `Close` is permitted so
tests can deterministically inject short writes and sync failures. Do not expose
it publicly or introduce a general storage abstraction.

Tests must cover:

- short write and sync failure put the Store in `ErrFailed` and reject later
  appends without publishing the uncertain record;
- two simultaneous `Open` calls in one process and separate processes cannot
  own the same journal;
- stale lock fails closed and is not auto-removed;
- symlink/junction/non-regular journal rejection without modification;
- missing/null timestamp fields and duplicate JSON keys at top level and nested
  payload levels;
- HLC saturation and `Clock.Err`;
- Windows owner-only ACL and Unix mode enforcement where the platform permits;
- sanitized path errors preserve permission/not-exist sentinels;
- all previous replay, filter, copy, cancellation, close, and concurrency tests.
