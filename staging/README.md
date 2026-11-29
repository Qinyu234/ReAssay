# Local Staging Verification

Staging is a repeatable, local-only verification harness. It does not replace
`docs/architecture/ACCEPTANCE.md`; it executes the automatable part and records
the result in a stable format.

## Rules

- Use the repository root as the working directory.
- Native Windows toolchain only. Do not use WSL or install toolchains here.
- Do not use real user data, real provider credentials, or a production data
  directory. Module-specific fixtures must use temp directories under the OS
  temp area or the ignored `.tmp/` directory.
- A blocked check is not a passed check. The script exits `2` when any check is
  blocked and no check failed, and `1` when any check fails.
- Generated reports are ignored by Git.

## Run

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File staging/verify.ps1
```

Outputs:

- human-readable lines to stdout;
- `staging/reports/latest.json`;
- a timestamped copy under `staging/reports/`.

## Check order

1. Toolchain inventory: Go version, OS, CGO state, race availability.
2. Linter: no code comments, Chinese only in `README_zh.md`.
3. `gofmt` check over tracked Go source, excluding ignored scratch and mirror dirs.
4. `go vet ./...`.
5. `test/run.ps1`, which rebuilds `test/src` from `test/unit` and runs tests in
   the mirror.
6. `test/run.ps1 -Race` when a native CGO toolchain is available; otherwise
   `BLOCKED` with the explicit reason.
7. Manual gates reminder from `docs/architecture/ACCEPTANCE.md`.

## Status semantics

| Status | Meaning |
|---|---|
| `PASS` | Command ran and succeeded. |
| `FAIL` | Command ran and failed. Must be fixed before integration. |
| `BLOCKED` | Required capability is unavailable in this environment. Never reported as pass. |
| `SKIP` | Intentionally outside the current stage; must have a documented reason. |

## Future stages

When the HTTP API and CLI exist, add:

- `staging/e2e.ps1`: seed temp Workspace/Project/Configuration/Session, run
  create → execute → undo → send → read → kill → restart replay;
- browser checks against the temporary loopback server;
- resource measurement for idle/peak memory, startup time, journal size, replay
  latency, and grep latency using the workload in `ACCEPTANCE.md`.

Each added script must write into the same report schema and preserve the
PASS/FAIL/BLOCKED semantics.
