# Backend Module: `Boxfile` Environment, Toolchain Exemptions, and Quarantined `curl`

> **Module Boundary**
> - **Owns**: Dockerfile-style declarative environment specification (`Boxfile`), controlled **local** execution exemptions for `git`, compilers, test runners, and package managers, and the **Two-Room Quarantine** rules for `curl`.
> - **Delegates To**: [`filesystem.md`](filesystem.md) (snapshot staging hydration & post-run `sed/rm` commit), [`../systems/authority.md`](../systems/authority.md) (universal instruction gate enforcing exemption masks & Two-Room isolation), [`../frontend/interaction_and_session.md`](../frontend/interaction_and_session.md) (`YieldedTool` and `HumanGate` triage).

---

## 1. Declarative `Boxfile` & Local-Only Execution Tradeoff

Pure `Filesystem` instructions (`cat`, `ls`, `grep`, `diff`, `sed`, `rm`, `mv`, `mkdir`, `rmdir`) cover direct model edits, while real projects also require compilers, test suites, package managers, and `git`. To avoid premature distributed/cloud infrastructure complexity, **all `Boxfile` exemptions execute locally on the host machine** under bounded concurrency (accepting slower parallel throughput in exchange for simple, debuggable local execution):

- **On Native Linux Hosts**: Exempted toolchains run inside `bubblewrap` (`bwrap`) + kernel `OverlayFS` (`metacopy=off,redirect_dir=off`, immutable snapshot `lowerdir`, `unshare-net`).
- **On Local Windows Hosts (Zero WSL2)**: Exempted toolchains run inside an isolated, bounded-concurrency local staging directory materialized from `base_snap_id` with sanitized `PATH`/env, restricted outbound firewall/proxy rules, and disjoint scratch cache directories (`target/`, `node_modules/`, `.venv/`), diffing the staging manifest against `base_snap_id` on exit `0`.

---

## 2. Declarative `Boxfile` Specification (`reassay.box.toml`)

```toml
[environment]
toolchains = ["rust@1.85", "python@3.13", "uv@0.6", "node@24", "git@2.47"]
setup = ["cargo fetch --locked", "uv sync --frozen --no-install-project"]

[mounts]
# Scratch build caches excluded from snapshot commits:
scratch_caches = ["target", "node_modules", ".venv", ".gradle", ".lake/build"]

[exemptions.exec_offline]
# Runs locally with outbound network disabled
allow = [
  "cargo check", "cargo build", "cargo test", "cargo clippy", "rustfmt",
  "pytest", "python -m unittest",
  "tsc --noEmit", "npm test",
  "go build ./...", "go test ./...",
  "javac", "lean", "lake build"
]

[exemptions.pkg_registry]
# Outbound HTTP routed EXCLUSIVELY through local Registry Proxy (GET-only to listed hosts)
registries = ["crates.io", "static.crates.io", "pypi.org", "files.pythonhosted.org", "registry.npmjs.org", "proxy.golang.org"]
allow = ["cargo add", "cargo generate-lockfile", "uv add", "uv lock", "npm install --ignore-scripts", "go get"]
human_gate_on_manifest_change = true

[exemptions.git]
readonly = ["git status", "git log", "git show", "git blame", "git diff"]
boundary_human_gated = ["git fetch", "git push", "git export"]
```

---

## 3. Three Exemption Classes

1. **Class A — Offline Compilers, Tests & Verifiers (`exemptions.exec_offline`)**:
   - Outbound network is blocked; records `tree_root_sha256(base_snap_id)` in `ReadSet`.
   - **Probe commands** (`cargo test`, `pytest`, `tsc --noEmit`): discard staging writes on exit and return single-root-cause filtered diagnostics.
   - **Codegen / Formatter commands** (`rustfmt`, code generators): extract modified/deleted paths on exit `0` into standard `sed` / `rm` snapshot commits. Long local builds park the calling `Session` on `YieldedTool` (`PendingToolGate`) so the user or other ready branches are never frozen.
2. **Class B — Package Managers (`exemptions.pkg_registry`)**:
   - Outbound traffic routes strictly through a local **Registry Proxy** allowing `GET`/`HEAD` only to declared registry domains; lifecycle install hooks (`--ignore-scripts`) are disabled during fetch, and native crate builds run afterward inside offline `exec_offline`.
   - Lockfile updates commit to `Filesystem`, optionally parking on `BlockedHuman` (`HumanGate`) when new dependencies enter the manifest.
3. **Class C — Controlled `git` (`exemptions.git`)**:
   - Read-only inspection (`git status/log/show/blame/diff`) runs against a read-only `.git` view without network; remote or mutating boundary ops (`git fetch/push/export`) require explicit `HumanGate` approval.

---

## 4. Cautious `curl`: Threat Model and Two-Room Quarantine

Even restricted to `GET` / `HEAD`, **`curl` is NOT inherently safe** due to URL/query/DNS side-channel exfiltration (`cat secret -> curl ?q=<encoded>`), indirect prompt injection, and DNS-rebinding/redirect SSRF:
1. **Default-Offline**: `curl` is excluded from default `Preset`s (`net_domains = ∅`).
2. **Two-Room Information-Flow Rule** (enforced by [`../systems/authority.md`](../systems/authority.md)): any grant with non-empty `net_domains` must hold `wp_modes = NONE` on all private `Workplace` regions, writing sanitized plain-text/JSON captures solely into `QuarantineInbox`; downstream coding/synthesis sessions read `QuarantineInbox` completely **offline**.
3. **Transport Guards**: Dial-time IP pinning (blocking loopback/RFC1918/link-local/metadata CIDRs), zero cross-host redirects, `<= 2 MiB` response cap, HTML script stripping, and Aho-Corasick secret scrubbing.
