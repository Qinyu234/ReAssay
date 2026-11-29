# Mutation harness

`go run ./test/mut` copies the repository to a temporary directory, applies one
mutation per run to that copy, rebuilds `test/src` with `test/sync.ps1`, and
executes `go test -json -count=1 ./internal/hybrid/...` there. The original
source tree is never modified.

Run from the repository root:

```powershell
go run ./test/mut
go run ./test/mut -tree A
go run ./test/mut -tree B
go run ./test/mut -scope all
go run ./test/mut -keep
```

`-scope all` changes the command to `go test -json -count=1 ./...`.
Baseline failures are recorded first; a mutant is killed when it introduces a
new failing test name or fails to build, and survives otherwise.

## Manifest

| ID | Tree | File | Token to replace | Replacement |
| --- | --- | --- | --- | --- |
| A-HOST-GUARD | A | internal/user/api/api_middleware.go | `if !allowedHost(r.Host) {` | `if allowedHost(r.Host) {` |
| A-TOKEN-EQUAL | A | internal/user/api/api_middleware.go | `return matched == 1` | `return matched != 1` |
| A-BODY-LIMIT | A | internal/user/api/api_json.go | `if len(data) > maxRequestBodyBytes {` | `if len(data) < maxRequestBodyBytes {` |
| A-STALE-SEQ | A | internal/kernel/tape/session_service.go | `if in.ExpectedSeq != state.session.NextSeq-1 {` | `if in.ExpectedSeq == state.session.NextSeq-1 {` |
| A-SHA-LENGTH | A | internal/user/workspace/host.go | `a.SHA256 == b.SHA256` | `len(a.SHA256) == len(b.SHA256)` |
| A-NO-ROLLBACK | A | internal/user/workspace/execute.go | `h.applyInverse(opID, ca.ID, ca.Inverse)` | `func() error { return nil }()` |
| A-NO-FAILCLOSED | A | internal/kernel/journal/store.go | `return nil, 0, fmt.Errorf("%w: final record is not newline-terminated", ErrCorrupt)` | `_ = line` |
| B-HOST-GUARD | B | internal/alt/user/api/server.go | `if !allowedHost(r.Host) {` | `if allowedHost(r.Host) {` |
| B-TOKEN-EQUAL | B | internal/alt/user/api/server.go | `return bearerToken != "" && constantTimeEqual(bearerToken, s.token)` | `return bearerToken != "" || constantTimeEqual(bearerToken, s.token)` |
| B-BODY-LIMIT | B | internal/alt/user/api/json.go | `const maxJSONBytes = 1 << 20` | `const maxJSONBytes = 1 << 30` |
| B-STALE-SEQ | B | internal/alt/kernel/tape/service.go | `if input.ExpectedSeq != current.Session.NextSeq {` | `if input.ExpectedSeq == current.Session.NextSeq {` |
| B-SHA-LENGTH | B | internal/alt/kernel/filesystem/path.go | `return left == right` in `stateEqual` | compare fields without SHA256 |
| B-NO-ROLLBACK | B | internal/alt/kernel/filesystem/engine.go | `return e.failAndRollback(ctx, &result, committed, stageIndex, failure, outcome)` | `_ = outcome; result.Status = StatusFailed; result.Failure = &failure; return result, stageErr` |
| B-NO-FAILCLOSED | B | internal/alt/kernel/journal/store.go | `if record.Checksum != "" && !strings.EqualFold(record.Checksum, checksum(record)) {` | prefix condition with `false &&` |
