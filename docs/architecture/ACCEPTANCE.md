# Acceptance Gates

A module is complete only when every applicable gate below passes. "Tests pass"
alone is not acceptance.

## 1. Per-module gates

1. **Contract**: production API matches the module's architecture document.
2. **Independent tests**: tests were written against the contract, not copied
   from implementation assumptions.
3. **Static quality**: `gofmt`, `go vet`, and `go test` pass; frontend modules also require `tsc -p web/tsconfig.json` and generated-asset parity.
4. **Concurrency**: `go test -race` passes for packages with mutable state.
5. **Security**: authorization, path, input-size, secret-redaction, and
   append-only invariants have direct tests.
6. **Persistence**: restart/replay behavior is tested for stateful modules.
7. **Architecture audit**: run the `reassay-audit` skill and resolve all high or
   medium findings before integration.
8. **Integration**: the module composes with existing services and the journal.

## 2. Whole-system gates

### Automated

```powershell
tsc -p web/tsconfig.json
go run ./test/lint
go vet ./internal/... ./test/lint
powershell -NoProfile -ExecutionPolicy Bypass -File test/run.ps1
```

The canonical validation entrypoint is `staging/verify.ps1`. Unit tests live in
`test/unit/` and execute from the generated mirror `test/src/` via `test/run.ps1`.
Root-level `go vet ./...` and `go test ./...` do not include the mirror layout and
are not the acceptance commands.

`go test -race ./...` is required only where a native CGO toolchain is available.
On this machine it is unavailable; record that as a blocked environment limitation
and never mark it passed by substitution. TypeScript compilation is also BLOCKED
when `tsc` is unavailable; generated JavaScript must not be edited as a fallback.
Do not add a cross-environment workaround unless the user explicitly asks for one.

Additional end-to-end tests must prove:

- Workspace register -> restricted execute -> operation evidence -> undo ->
  restart replay;
- Project membership reference behavior and unavailable reporting;
- Configuration revision immutability and secret-name-only persistence;
- Session create -> append -> fixed-boundary send -> distinct response events ->
  grep -> archive -> read-only queries -> restart replay;
- stale append/send rejection under concurrency;
- idempotent provider retry and delivery-unknown timeout evidence;
- model Workspace tool calls route through Workspace service;
- API authentication, Host validation, strict JSON, and error-code mapping;
- no token, credential, prompt, file content, command source, or host path in
  traces or routine diagnostics.

### Manual browser

- No console errors or failed same-origin requests.
- Keyboard-only navigation and native dialog focus behavior.
- Create/append/send/read Session with a mock Configuration.
- Workspace browse/preview/execute/undo.
- Project unavailable member and Configuration revision flows.
- Desktop and phone layouts have no page-level horizontal overflow; desktop
  200% zoom and reduced motion are checked.
- Static and real-data visual passes are reviewed before full interaction
  polish by HungerG, Hy4 flash, and DeepSeek V4.1 Flash. Each independently
  scores at least 9/10 with no high/medium findings; no averaging or majority
  vote.

### Resource target

Measure a representative workload with:

- one local server process;
- ten Workspaces;
- ten Sessions with at least 1,000 events each;
- repeated reads and mock sends;
- browser open on the Session screen.

Record idle and peak ReAssay-owned memory, startup time, and journal size.
Target: peak ReAssay-owned memory below 1 GB. External model providers are
reported separately. If the frontend is measured in a separate browser process,
state that scope explicitly.

## 3. Security review checklist

- No general-purpose shell invocation exists in production code.
- No handler or provider accesses a Workspace root directly.
- No mutation can run without durable prepared inverse evidence.
- No public Session operation edits or deletes history.
- No send includes events beyond its fixed committed boundary.
- No provider timeout is reported as not-sent.
- No retry hides an ambiguous provider outcome.
- No comments in code files; Chinese only in `README_zh.md` (enforced by
  `go run ./test/lint`). Compiler directives are exempt.
- No secret value enters journal, trace, API, UI, or model context.
- No remote bind or unauthenticated API is reachable by default.
- No untrusted content is rendered with `innerHTML`.

## 4. Completion record

Each module completion records:

- implemented files;
- tests added and commands run;
- audit findings and resolutions;
- known limitations that are explicitly out of scope;
- restart/concurrency/security evidence;
- next module.

A limitation is not a passing gate. It must be visible in the final summary.
