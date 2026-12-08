# authority

Permissions form a parent-child tree. A child can hold at most the parent's permissions: grants may narrow, but never widen.

Read access does not contend: concurrent readers are allowed.

Write access contends: one writer holds a scope at a time. Transfer, release, and takeover are explicit. Takeover shows the current holder and scope, revokes the previous claim, is recorded, and makes the previous holder's later writes fail closed; it never widens the new holder's scope.

Exec access is registration-based. Only registered commands may run. When a command is registered, a reversible command needs no human approval by default; an irreversible command requires an approval mode of `once`, `session`, or `all`. Exec contention is part of each script registration: the script declares its own conflict and concurrency rule, and authority does not impose one shared mode.

## Script registration

Script registration belongs to `authority`. `workflow` and `experiment` reference registered scripts; they never register a script or grant execution rights.

A registered script declares:

- id, version, language profile, and entrypoint
- source hash and validated AST hash
- pinned toolchain, artifacts, and required Windows shim set
- input/output schema
- required capabilities
- reversibility and approval mode (`once`, `session`, `all`)
- exec contention rule
- timeout and budget

Registration declares capabilities. It does not grant them to a session or workflow.

A registered script is auto-granted silently in the background when it is reversible and its declared capabilities fit the session scope. No approval prompt is shown. An irreversible script still requires an explicit approval mode of `once`, `session`, or `all`.

A failed execution is recorded and surfaced as a human-visible event. The human may approve a retry, deny it, or stop the run; that decision is scoped to the request and recorded. Failure never silently widens the script's authority.

### Language, AST, and shims

Accepted source is a **restricted Python subset**, parsed by the Rust core with a Rust-side Python parser such as `rustpython-parser`. The AST, not the raw source, is the executable contract.

- Dynamic evaluation, dynamic import, reflection, ambient environment access, and unknown calls are rejected.
- Calls that would invoke a host shell, such as `subprocess.*`, `os.system`, `os.popen`, or `os.exec*`, are rewritten to the corresponding ReAssay instruction.
- Unknown libraries, imports, and calls fail registration. There is no fallback to a host shell.
- All external effects must be expressed through ReAssay instructions such as `filesystem` or registered exec.
- The Windows shim implements only the accepted command subset and path/line-ending conventions. It cannot widen the AST allowlist.
- A shim is versioned and pinned in the registration. Updating it creates a new script registration.

| Instruction | Contract |
|---|---|
| `authority.register_script <script:file>` | Validate source and AST, pin hashes, and register one script version. Returns `script_id`. |
| `authority.read_script <script_id:char+>` | Read the declaration, validation result, and pinned shim set. |
| `authority.revoke_script <script_id:char+>` | Stop new executions. Existing traces remain readable. |






