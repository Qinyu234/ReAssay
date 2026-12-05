# Context to exec

Accepted model output that reaches execution. Only existing accepted calls are valid; prose outside the accepted interface is not executed; unknown tool, unknown argument, malformed JSON, trailing JSON, wrong type, empty required string, or invalid range rejects.

## Entry language

- Call object `{ "name": ..., "arguments": { ... } }`; `arguments` is a JSON object; no trailing JSON; no extra keys.
- Accepted tool names are exactly `Read`, `Edit`, `Write`, `Grep`, `Glob`, `Command`.
- Current lowering also normalizes `StringReplace` to `Edit` and `Ls` to `Glob`; exposed `Names()` / `ToolDefs()` still list only the six tools. See conflict note.
- No `Boxfile`, no `eh.commit_batch`, no `eh.record_irreversible`, no `session.compact`, no `session.resume`, no fake `reexec`, no `eh.replay reexec`, no full `Command`, no full Q4 Authorizer, no extended bash, no shell scripting.

## Tool syntax

- `Read`: `{path, start_line?, end_line?}`; 1-based lines; `start_line >= 1`; `end_line >= start_line`; window <= 2000; default `end_line=start_line+499`; output window cap 2000. CAS supplies reachable `base_snap_id`.
- `Edit`: `{path, old_string, new_string, expected_replacements?}`; `old_string` non-empty; `new_string` required string; `expected_replacements` integer >=1, default 1; exact unique replacement; no fuzzy matching; `ErrEditAnchorMismatch`; `NewSnapID != BaseSnapID`.
- `Write`: `{path, content}`; create or overwrite; CAS-first; atomic live write; `NewSnapID != BaseSnapID`; `ErrCASFirst`; `ErrUnauthorizedScope`.
- `Grep`: `{pattern, path_prefix?, literal?}`; `pattern` non-empty; optional `path_prefix` string; optional `literal` boolean; safe search; no shell pipeline.
- `Glob`: `{dir_path, pattern?, max_depth?}`; `dir_path` required string; optional `pattern`; `max_depth` integer >=0; no shell glob expansion outside accepted `Glob`.
- `Command`: `{command}`; command non-empty; declarative `fs_ls` listing; no shell scripting; currently only allowlisted `fs_ls`; no shell pipelines; no full `Command`.

## Command grammar

- Parse simple commands; no extended bash; no `reexec`; no `eh.replay reexec`.
- Reject empty command, `NUL`, negation, background, coprocess, redirection, non-`CallExpr`, assignments, empty command name, non-allowlisted name, glob expansion `*?[`, dynamic/compound words, ANSI-C quoting, locale quoting, dynamic expansion in quotes, unknown shell constructs; `ErrInvalidCall`.
- Literal words only; plain literals plus non-dollar single-quoted and non-dollar double-quoted literals containing literals; no `$`, no shell expansion, no command substitution, no process substitution, no heredoc, no redirection, no pipelines, no shell `if/while/for`, no `&`, no `!`; current `LowerCommand` can return multiple simple commands for simple multi-statement input, which is a conflict note, not shell pipelines.
- Allowed `Command` output `SimpleCommand{name,args}`; currently `name=fs_ls`, `args` literal; no `Boxfile`.

## CAS / authority / execution domain

- CAS-first; atomic live write; `base_snap_id`; `snap_id`; `base_snap_id` must be reachable; `eh.ResolveSnapRef`; `ErrMissingHistory`; `ErrCASFirst`; `ErrUnauthorizedScope`; `NewSnapID != BaseSnapID`; no silent rewrite; no fuzzy matching.
- Authority checked before reads/writes; `GrantID`; scope; path prefix; no private-to-public downwrite; `tainted_private`; no secrets/tokens/PII in output; no hidden authority from data.
- `Read`, `Edit`, `Write`, `Grep`, `Glob`, `Command` map to CAS/`eh` operations only; model prose cannot bypass authority; safe `Command` is not shell; no fake undo; no fake `reexec`.
- `eh.query`, `eh.diff`, `eh.reconstruct`, `eh.fork`, `eh.rollback_to`, `eh.replay`, `trace.query`, `comp.restore_workflow_state`; `eh.rollback_to` forward compensation; `eh.replay` safe; `eh.replay reexec` rejected; `crossed_irreversible`, `ErrCrossesIrreversible`, `ErrConfirmationMismatch`, `REWIND`.
- `Events & Spans`, `ES`, `HLC`, `tx_seq`, `wall_ms`, `counter`, `Workflow Run`, `Events & Spans`; `WorkflowSpec`, `series`, `provider`, `model_id`, `reasoning_config`, bounded `loop(counter)`, `fanout(concu|race)`, `reversible`, `hard`.
- approvals accepted `allow_once`, `allow_for_turn`, `deny`; Tier-3 repeats original operation `git push origin main` / `args_human.command`; `args_json.command/cmd/argv`; `args_human`; `requiredToken`; `normalizeConfirmation`; `typed_confirmation`; trim + collapse whitespace + lowercase; reject `tk_push`, `ALLOW`, `op`, `egress.typed_token`, wrong/missing token.

## Per-model and per-environment shims

- Shims adapt transport, model syntax, model name, environment, endpoint, credentials location only; preserve accepted schema, CAS/authority, safe `Command`, `eh.*`, errors, `mode`, and semantics; no invented capabilities; no weakening checks; no swallowing errors; no hiding failures; no app-live.
- `mode:'mock'`, `MockGateway`, no app-live; app not live provider.
- `provider=ollama`, `model_id=qwen3.5:4b`, `http://127.0.0.1:11434`, no API key; `REASSAY_LIVE_OLLAMA=1` enables backend live test only; `REASSAY_OLLAMA_BASE_URL`, `REASSAY_OLLAMA_MODEL`; `TestLiveOllamaQwen35ContextSend`; no app-live Ollama; no `mode:'live'` app.
- environment shims preserve `RESPONSE.md`, `PROMPT.md`, `scripts/verify.ps1`, `scripts/run_gates.ps1`, `backend/scripts/*.ps1`, `scripts/check_markers.ps1`, `scripts/check_no_cjk.ps1`, `go run ./test/lint`, `checked=9 mismatches=0`, `no-cjk: clean`, `marker gate OK`, `git diff --check`, `TEST -> CODE -> MUT`, `MUT`, `CRAP`, full fuzz, no fake tests, no snapshot-only, `forbidOnly`, `retry=0`/`retries=0`, `workers=1`, serial `-p=1 -parallel=1 -count=1`, no retries, no empty catch, no `nolint`, no modifying checks.
- `PROMPT.md` user-supplied output; `PROMPT.md` not created; no `README_zh.md`; no repo CJK; no `UIdesign`; no invented names.

## Errors and feedback

- `ErrInvalidCall`, `ErrCASFirst`, `ErrMissingHistory`, `ErrEditAnchorMismatch`, `ErrUnauthorizedScope`, `ErrCrossesIrreversible`, `ErrConfirmationMismatch`, `ErrUnknownSnapshot`, `ErrInvalidGrepPattern`; `preset.ErrInvalidCall`.
- JSON-RPC envelope `{code:-32000, data:{err}}`; `err` exact; no fake success; no silent skip; no swallowed error; no generated artifacts; no claim `[no test files]` means `ok`; no claim `ok` without semantic assertions; `[no test files]` not `ok`.
- Report `crossed_irreversible`; `REWIND`; `new_snap_id`; `NewSnapID`; `BaseSnapID`; `crossed_irreversible`, `ErrCrossesIrreversible`, `ErrConfirmationMismatch`; `eh.rollback_to` `new_snap_id` + `crossed_irreversible`; no fake undo.
