# CLI and Process Contract

Status: module 7 implementation contract. The CLI is a thin composition root and
human/scripting transport over the same services used by HTTP.

## 1. Commands

```text
reassay serve [--addr 127.0.0.1:8787] [--data .reassay]
reassay version

reassay workspace register --name <name> --root <absolute-path>
reassay workspace list
reassay workspace get <id>
reassay workspace exec <id> --source <text> | --source-file <path|-
reassay workspace operations <id> [--limit 50]
reassay workspace undo <operation-id>

reassay project create --name <name> [--description <text>]
reassay project list
reassay project get <id>
reassay project update <id> --name <name> [--description <text>]
reassay project add <id> --workspace <id> [--position <n>]
reassay project remove <id> --workspace <id>

reassay config create --name <name> --provider mock --model mock
reassay config create --name <name> --provider openai --model <model> \
  --base-url <https-url> --api-key-env <ENV_NAME> \
  [--system-prompt <text>] [--system-prompt-file <path|->] \
  [--temperature <n>] [--max-tokens <n>] \
  [--workspace-tools] [--max-tool-rounds <n>]
reassay config list
reassay config get <id>
reassay config revise <id> [same revision flags as create]

reassay session create --title <title> [--project <id>] [--workspace <id>]
reassay session list
reassay session get <id>
reassay session append <id> --kind message.user|note|context --text <text> | --text-file <path|->
reassay session send <id> --config <id> --revision <n> --text <text> | --text-file <path|->
reassay session read <id> [--after <n>] [--limit 100]
reassay session grep <id> --query <text> [--limit 100]
reassay session archive <id>
```

## 2. Composition root

`cmd/reassay` owns:

- flag parsing and command dispatch;
- data-directory resolution and token lifecycle;
- opening the journal and constructing services in dependency order;
- signal-aware context for `serve`;
- JSON output and process exit codes.

No business rule is implemented in `main`. Command functions call services with
`access.Owner("local-cli")`.

Successful command output is indented JSON to stdout. Diagnostics go to stderr.
Exit codes: 0 success, 2 usage/validation, 1 runtime failure. Domain conflict
errors remain machine-readable as `{"error":{"code":"...","message":"..."}}`.

## 3. Token lifecycle

- Default data directory is `.reassay` under the current working directory.
- `Open` creates the data directory and journal before token creation.
- If `.reassay/token` is absent, create it atomically with `O_EXCL`, mode 0600,
  and at least 32 random bytes encoded as hex.
- If present, read, trim, and require 64..256 characters. Never print the token
  during normal commands.
- `serve` prints the local URL, not the token. The locally served page receives
  the token through the controlled placeholder replacement.

## 4. Serve lifecycle

- Construct all services before listening.
- Bind only loopback in the foundation release. Reject non-loopback `--addr`
  with a clear usage error.
- Use `http.Server` with read-header timeout, read timeout, write timeout, and
  idle timeout. Session send uses request context; the write timeout must be
  long enough for configured provider calls and is reported in diagnostics.
- Handle SIGINT/SIGTERM with a bounded graceful shutdown.
- Startup/shutdown logs contain no prompts, file contents, tokens, or provider
  credentials.

## 5. Input safety

- `--source-file -` and `--text-file -` read stdin with the same size limits as
  service inputs.
- The CLI never interpolates command text into a shell.
- Provider settings accept an environment-variable name only. No flag accepts a
  provider key value.
- File input is bounded before service invocation.

## 6. Required tests

- Command parsing for required flags, mutually exclusive input sources, and
  bounded stdin.
- Composition against a temporary data directory using mock provider.
- End-to-end CLI flow: register Workspace, execute/undo, create Project and
  Configuration, create/append/send/read/grep/archive Session, restart and replay.
- Token creation permissions and reuse; missing token never silently disables
  authentication.
- Non-loopback serve rejection.
- JSON stdout and stable error codes; no secrets in diagnostics.
