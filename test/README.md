# Test Layout

Unit tests are authoritative under `test/unit/<package>/`. Production source
stays under `internal/<package>/`. `test/src/` is a generated, ignored mirror
used to execute tests without mixing test files into the source tree.

Layout:

```text
test/
  unit/
    access/
    clock/
    id/
    project/
    store/
    workspace/
  src/            generated, ignored
    go.mod
    go.sum
    internal/
      <package>/
        production.go
        copied_test.go
  lint/
    main.go
  sync.ps1
  run.ps1
```

Rules:

- Edit tests only in `test/unit/`.
- Never edit `test/src/`; `sync.ps1` overwrites it.
- Build directives such as `//go:build` are compiler instructions, not comments.
- Comments are forbidden in code files. Chinese text is allowed only in
  `README_zh.md`. Run `go run ./test/lint` before staging verification.

Run:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File test/run.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File test/run.ps1 -Race
```

`run.ps1` rebuilds the mirror, copies each package's tests into the matching
mirror package, then runs `go test ./...` inside `test/src`.
