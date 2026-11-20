# Tools: classification and instruction sets

Updated 2026-11-14. Ordering in [`02-priority.md`](../02-priority.md); mechanism in [`02b-t0b-external-tools.md`](02b-t0b-external-tools.md).

## Three layers, not one

Instructions live in three places; do not mix them:

| Surface | Owner | What is in it |
|---|---|---|
| **FS** | kernel primitive, protected | `cat`/`ls`/`rm`/`cp`/`mv`/`grep`/…, world = (path, bytes). **fs-related words only** |
| **SQL** | kernel primitive, protected | `sql` subgrammar |
| **Registrable instruction set** | [`ServiceTable`](../../src/kernel/registry.rs) | language toolchains, package managers, browsers, network. **Adapters** registered one by one |

Toolchains are not in the FS surface. They are not fs instructions but registration entries; `Role::Adapter`—can produce instructions, does not write protected content.
One table, **shared by the model server and the human server, with no one getting an extra copy or a smaller one**.

These tools are **pre-built in the first round**: their own files are also FS+SQL, so there is a meta-build cycle—to write FS you first need the tools, and the tools can only be built by writing FS. So the first round does not enter protected content; they are present first as registered adapters; building the tools themselves is a later matter.

## The protected part

Only the **protected part** deserves instruction-by-instruction recording: it is the world, the scope covered by `verify` and `undo`. Things outside protection—memory, caches, build outputs, dependency trees, toolchains, network, interface—are not snapshotted; only events are written to the append-only log.

This is not an optimization, it is the recording boundary. The cost of recording everything is immediately visible: one `cargo build` is thousands of instructions plus pre-images, and one model call becomes a full snapshot. append-only is **event I/O**, not a time machine for the whole world.

The declaration is at `<state>/surface`, one per line, `#` starts a comment, `!` means reverse retention; **line order is priority**, the last match wins. A tool's derived surface (`cargo`＝`target/`, `python`＝`__pycache__/`) is ordered before file rules, so a `!` in a file can turn it back. Empty directories are not in the (path, bytes) content model; `!` can only keep things that have bytes—to hold a place you need a file, same as `.gitkeep`; do not invent markers.

## Three dispositions

| Disposition | Approach | Cost | When to use |
|---|---|---|---|
| **Implement ourselves** | use existing `fs.*` primitives and the chain directly | O(affected surface) | the effect of this command already has an equivalent primitive |
| **Intercept + use** | run the real tool in a copy of the world, merge differences into `fs.*` | one O(protected tree) copy | the effect is "add/change/delete files in the working tree", but we should not rewrite the algorithm |
| **Refuse** | refuse at the entry point, write denial | — | no accounting exit; effect not in the world; would start processes that cannot be closed |

**"Refuse" and "ran but failed" are not the same**: the former is an entry-point refusal (writes `denial`, stops the script); the latter was admitted and the process exited non-zero on its own (say an agent refusing ciphertext by path name), recording only the failed step and exit code, and **not** entering the `denial` stream. Otherwise the same thing would half-enter and half-not in five languages (`python` tolerates failure, `go`／`node`／`java` do not)—this is what the 5×2 real run exposed; `denial` should only record "refused at the door".

The criterion asks four questions in order:

1. **Does its effect have an accounting exit?** Writes protected content → persist as `fs.*`; outbound → persist as an `external` event. Neither exit → refuse.
2. **Is its influence on protected content "add/change/delete files in the working tree"?** No → record events only, not guaranteed.
3. **Do we already have a primitive for this command's effect?** Yes → implement it ourselves; do not take a detour to mimic it.
4. None of the above → intercept + use.

Question 1 is the only hard gate, and it **does not prohibit network**—network has an exit (events), so it passes. What it prohibits is effects without an exit: starting a process whose boundary we cannot see, writing a place whose path we do not know, connecting to an environment whose peer we cannot name.

Question 3 is the one most easily skipped: some functionality in external tools is something our chain already handles.

## git

### A structural fact

`.git` cannot enter the world (the world refuses dot-prefixed path segments) and cannot be pulled (network is refused). So git's object store **can only contain what we ourselves wrote**—it is a derived view of the chain, not an independent source of history.

Corollaries:

- the commits visible in `git log` / `git show` are all made by our own `commit`;
- the content retrieved by `git checkout <sha>` already has a pre-image in the chain;
- therefore git **does not carry the history responsibility**. History is in the chain; `records`/`undo`/`copy_workspace_at` are history.

So git has no "implement ourselves" entry: its semantics are tied to the index and object store, and implementing it ourselves would mean rewriting git; and the one part worth implementing ourselves (history) is already not on it.

### Surfaces that must be closed when intercepting

Host system configs commonly have `core.autocrlf=true`, so the bytes git stores and the bytes it checks out are not the same, diffs gain phantom changes, and "exactly restore the pre-image" fails on the spot. So these switches are not optional:

| Surface | How to close | Why |
|---|---|---|
| Hooks | `-c core.hooksPath=` pointing to an empty directory | hooks are arbitrary processes |
| Line-ending conversion | `-c core.autocrlf=false -c core.safecrlf=false -c core.eol=lf` | stored bytes ≠ checked-out bytes |
| Filters / LFS | `GIT_CONFIG_NOSYSTEM=1`, `GIT_CONFIG_GLOBAL` pointing to an empty file | filters are arbitrary processes |
| Pager / editor | `--no-pager`, `GIT_PAGER=cat`, `EDITOR=true` | would start processes |
| Credentials / protocols | `GIT_TERMINAL_PROMPT=0`, `GIT_ASKPASS=`, `GIT_ALLOW_PROTOCOL=https:git:file`, `-c protocol.ext.allow=never`, `-c credential.helper=` | network and interaction |
| Commit identity | `GIT_AUTHOR_*` / `GIT_COMMITTER_*` fixed | the same world produces the same bytes |
| Global options | callers must not pass `-c`, `-C`, `--git-dir`, `--work-tree`, `--exec-path`, `--upload-pack`, `--receive-pack`, `--config-env` | must not swap the repository directory or the executable |

The repository directory is fixed at `<state>/vcs/`, and the working tree is always the shadow; the wrapper hardcodes these two locations, and callers cannot change them.

### 命令集

| Command | What it writes | Disposition | Notes |
|---|---|---|---|
| `status` `diff` `log` `show` `grep` `blame` `describe` `rev-parse` `rev-list` `ls-files` `ls-tree` `cat-file` `show-ref` `merge-base` `reflog` | none | 拦截+使用 | read-only; produce no instructions, only text |
| `checkout -- <path>` `restore` `clean` | working tree | 拦截+使用 | pure write/pure delete; the diff is the inverse |
| `reset --hard` `checkout <branch>` `switch` `merge` `stash` `rebase` `cherry-pick` `revert` `apply` | working tree + index/refs | 拦截+使用 | the working-tree half is reversible; the rest is git's own state |
| `rm` `mv` | working tree + index | 拦截+使用 | delete/rename is `fs.rm`/`fs.mv`; index updates belong to git |
| `add` `commit` `branch` `tag` `hash-object` `update-index` `write-tree` `read-tree` `commit-tree` `update-ref` `symbolic-ref` | index/objects/refs | 拦截+使用 | protected content unchanged, merge is usually empty; `commit` only advances git's own state |
| `format-patch` `checkout-index` `merge-file` | working tree | 拦截+使用 | new files, or single-file three-way merge |
| `init` | `.git` skeleton | 拦截+使用 | creates the repo only, protected content unchanged |
| `gc` `prune` `repack` `fsck` | object store | 拒 | only touches git's own store, no world benefit; `prune` is also irreversible |
| `worktree` `submodule` | a second working tree / nested repo | 拒 | the world has only one working tree; submodules need a nested repo with a gitlink |
| `difftool` `mergetool` `gui` `help` `bisect run` `rebase --exec` | starts arbitrary processes | 拒 | what starts is decided by config; we cannot close it |
| `clone` | a whole working tree | 拦截+使用 | requires `Net`; the effect on protected content is a batch of `fs.redirect` |
| `fetch` `ls-remote` | object store / none | 拦截+使用 | requires `Net`; protected content unchanged, outbound only |
| `pull` | working tree + object store | 拦截+使用 | requires `Net`; outbound accounting + merge diff |
| `push` | remote | 拦截+使用 | requires `Net`, and passes 0034 five steps: the consequence is on the remote |
| `remote` `submodule` `lfs` `send-email` `imap-send` | config / nested repo | 拒 | the effect on protected content is not in the "working-tree add/delete/modify" tier |

### Where the code is

`src/surface.rs`: parsing and deciding the protection surface (`Surface::protects`).

`src/external/`: `mod.rs` is the shared mechanism—admission skeleton (`classify_*`), shadow (`Shadow`), diff (`merge`), entry (`run_in_shadow`); `git.rs`, `cargo.rs`, `go.rs`, `node.rs`, `python.rs`, `java.rs` each manage one tool's verb table and switches; `curl.rs` is the sole network exit; `browser.rs` is `start URL`.

Two round trips that already work:

- git: `init → add → commit → checkout -- <path>`, every merged instruction can be `undo`ne back.
- cargo: `cargo build --offline` merges only `Cargo.lock`, and `target/` does not enter protected content.

## External and approval

Network and interface are both obviously external, and both are needed. Trust by default; no need to prove every time.

Approval has three layers, from loose to strict:

| Layer | Form | Used for |
|---|---|---|
| **One-time grant** | `Caps` opens one capability: `Fs`·`Exec`·`Rust`·`Sql`·`Model`·`Net`·`Confidential` | normal external: writing protected content, running scripts, compiling, outbound calls, interface |
| **Single confirmation** | 0034 five steps (risk list + human commitment) | still dangerous after opening a hole: `push --force`, deleting remote refs, `vacuum`, truncating history |
| **Refuse** | refuse at the entry point, write denial | effects with no exit |

Network falls in the first layer: grant `Net` once, then each call records one `external` event (target, digest, length), **not recording content**, the same principle as `read/1`. `git push` falls in the second layer because its consequence is on the remote and cannot be closed by switches.

A grant needs a **place where it can be typed**, otherwise "one-time grant" is just a piece of paper:

```bash
reassay mcp-run <root> script.sh            # only Fs + Exec (default)
reassay mcp-run <root> script.sh net        # plus Net
reassay mcp-run <root> script.sh net,rust   # plus Rust
```

**The point is not to block the network, but to be able to say what happened every time.** That is why a capability-gate refusal also writes a denial: a silent refusal would make people reading the log think the script did nothing.

### The network has only one exit: `curl`

`curl` accepts a **read-only subset**: GET/HEAD, exactly one http/https URL. The shapes refused are those where "the effect has no accounting exit":

| What is refused | Why |
|---|---|
| `-d` `--data*` `-F` `-T` `-X` | upload: what the remote received has no record on our side |
| `-u` `-H` `-b` `-c` `--netrc` | credentials and sessions: carry the host's identity out, and the log would have to record ciphertext |
| `-k` `--cacert` `--cert` `--key` | changing TLS decisions: who we are connecting to becomes unspeakable |
| `--proxy` `--resolve` `--connect-to` `--unix-socket` | changing the peer: the target is no longer the one written in the URL |
| `-K` `--config` | reading a config file: the command line no longer equals the actual request |

Allowed shapes only affect output (`-s` `-S` `-f` `-L` `-i` `-I` `--compressed`) or destination (`-o FILE`, `-O`). `-o` writes the shadow, and differences are still merged into `fs.*`—the downloaded file is reversible protected content.

### Interface: `start URL`

The interface is equally external and goes through the same layer (`Caps` + events), not back into the core. What 0038 deleted was the in-repo render layer, not "the interface can only be internal".

`start URL` hands the URL to the default browser: requires `Cap::Exec` (it starts a process), records one `ui/open` event, writes no protected content. The verb does not invent a new word—Windows' shell builtin is `start`, Linux's is `xdg-open`, macOS's is `open`.

Approval is divided by **target**, not by URL form:

| Target | What it requires | Why |
|---|---|---|
| Loopback (`localhost`, `127/8`, `[::1]`) | `Exec` | local development: start a dev server and open your own page, no network exit |
| Other hosts | `Exec` + `Net` | the machine really sends DNS and requests; the same act as `curl` |

If it cannot be determined, treat it as external (any `user@host` shape counts as external); better to ask for one more authorization than let outbound leak through a corner.

Two hard limits: only http/https is accepted (it is not a file opener, nor a command launcher), and the URL must not contain shell metacharacters (`&` `|` `^` `%` `!` quotes whitespace)—`cmd /c start` reassembles arguments into one command line, and an `&` spliced in becomes a second command.

One thing that must be said clearly: **after the browser takes over, subrequests inside the page (CDN fonts, external APIs) are invisible to us and cannot be blocked**. So "loopback does not touch the network" is only usually true, not guaranteed—the browser is an external surface we acknowledge, and its interior is not our world. The log records "who opened which address when"; page content belongs to the `read` tier: reading does not require outbound handling.

## Languages

Six languages ask the same set of questions: build, run, format, dependencies. **Classification does not equal availability**; first record local facts (measured on 2026-11-14):

| Language | Local situation |
|---|---|
| Rust | `cargo`/`rustc`/`rustfmt` present; `clippy` component not installed |
| Go | `go`/`gofmt` present |
| Python | `python`/`py`/`pip` on PATH are all broken (Store aliases, exit code 9009); only uv-managed 3.12 and the repo's `.venv` work |
| JS/TS | `node`/`npm`/`pnpm` present; `tsc` absent; `vite` 8.3.8 already installed in the host global (2026-11-14) |
| Java | `javac`/`jar`/`java` present; `mvn`/`gradle` absent |
| C/C++ | `clang`/`cmake`/`ninja` only inside msys, not on PATH; `make`/`gcc` absent; `cl.exe` needs vcvars |

### Three shared rules

1. **The derived surface does not enter the protection surface.** Each tool first declares where it writes: `cargo`＝`target/`, `python`＝`__pycache__/`, `javac -d`＝output directory, `clang`＝`.o` and executables; `npm` goes further—the whole dependency tree does not enter protected content and lands in `<state>/deps` (see "The dependency tree is a toolchain cache" below). Differences inside the declared surface are not merged and do not enter the chain; only one `external` event is recorded. **No name blacklists**—that is guessing; a declaration is determinate.
2. **Byte consistency relies on switches.** By default none are consistent; measured: two Rust release builds differ by 20 bytes (not localized); `jar` carries entry timestamps (`--date` can fix); `clang` linking carries a PE timestamp (`-Wl,--no-insert-timestamp` can fix); `.pyc` embeds mtime by default (`compileall --invalidation-mode checked-hash` can fix). `go build`, `javac`, `clang -c` are measured byte-identical.
3. **Builds that start subprocesses go through single confirmation.** `build.rs`, proc-macros, `go generate`, npm install hooks, `make`, annotation processors—what runs is decided by the source, and we cannot see the boundary. Criterion question 1: no exit → five steps.

### Per language

| Language | Build | Run | Format | Dependencies |
|---|---|---|---|---|
| Rust | `cargo build` | `cargo run` | `cargo fmt` (`rustfmt` is not connected separately) | `cargo add` inbound: grant + lock |
| Go | `go build` | `go run .` | `go fmt` (`gofmt` is another program, not connected) | `go get`/`go mod tidy` inbound: `go.sum` |
| Python | no build step | `python FILE`; locally use `uv run python FILE` | `ruff` not connected | `pip`/`uv` inbound: grant + lock; `uv python find`/`pin` accepted, `install` refused |
| JS/TS | `vite build` (`node node_modules/vite/bin/vite.js build`) | `node FILE` | `prettier` not connected | `npm install`/`ci` inbound: only the manifest is written back to the world, the dependency tree goes to the toolchain cache (see below) |
| Java | `javac` | `java -cp` | — | `mvn`/`gradle` refused: plugins are arbitrary code |
| C/C++ | **forbidden to include** ([`ROADMAP`](../../ROADMAP.md)) | — | — | — |

"Not connected" is not an omission: those programs are not on this machine either (`tsc`, `ruff`, `prettier`, `clang` are all absent from PATH). Connecting one would mean connecting a command that cannot run.

The Python row needs spelling out: `python`/`python3`/`py` on this machine's PATH are all 0-byte Store aliases (exit code 9009); **what actually runs is uv-managed 3.12**. So `uv` is not optional decoration: `uv python find` is the only answer to "where is the interpreter", and `uv run python FILE` is the only form that actually runs. Both have integration tests that really run.

### The dependency tree is a toolchain cache, not protected content

`npm install` does not run in the shadow; it runs in `<state>/deps`:

```
package.json + lockfile  →  world (truth, enters chain, reversible)
node_modules             →  <state>/deps (cache, uniquely determined by the manifest, does not enter chain)
```

The reasoning is the same tier as `cargo`'s registry and `target/`: **a Dockerfile with only `RUN npm ci` has no copy of the manifest in the image**—the manifest is the declaration, the tree is the declaration's product. So:

- Only two files enter protected content: `package.json`, `package-lock.json` (`install --save-dev` changes the former, `install` writes the latter). Each is one `fs.*`, with a pre-image, and can be `undo`ne.
- The tree is connected into the shadow only when running: `<shadow>/work/node_modules` is a junction pointing to the cache. `collect` skips links, so at merge time it is neither an addition nor a deletion.
- The host's `~/.npmrc` is not read (registry and credentials), and the cache does not land in `%LOCALAPPDATA%`—the same reason `curl` refuses `-u/-H`.

This also incidentally unties the old dead knot: the (path, bytes) content model does not accept dot-prefixed path segments, and `node_modules/.bin` and `.package-lock.json` are exactly dot-prefixed—previously `npm install` would always fail to merge. Now the dependency tree does not enter protected content at all, so that conflict does not exist.

Measured (2026-11-14): `npm install --save-dev vite` runs 98s in the cache, and the world gains only `package-lock.json` and a modified `package.json` (`merged=2`); then `node node_modules/vite/bin/vite.js build` produces `dist/` in 84ms, two `dist/` entries enter protected content, and `node_modules` contributes none.

Scripts that enter protected content must be scanned for escape APIs; **those in the cache are not scanned** (tens of thousands of files, changing on every install, and no pre-image to compare). If the world itself wrote a same-named file under `node_modules/`, it is still scanned—that is not cache, that is protected content.

Refused: `make`, `go generate` (start arbitrary commands), `node --test` (lets node discover files itself; the one to scan cannot be named); `npx`, `pnpm` (download and run lifecycles); `mvn`, `gradle` (plugins + network); `gofmt` (another program; use `go fmt`). `npm run` is accepted only when it can be table-expanded into **one** argv: those with shell syntax, environment assignments, or that stay resident after expansion (`dev`/`serve`/`watch`/`preview`) are refused.

## Gaps: common in real work, absent from this surface

Listed by "what a model would really type", not by the bash manual. **Absent** = refused at parse time (writes denial), not a silent failure.

| Surface | What is missing | Currently only |
|---|---|---|
| FS read | `awk`, `xargs`, `printf`, `head -f`, `stat` (the world has no mode/owner/timestamps) | `find [DIR] -name`, `grep -rn`/`-v` (the workspace is recursive), `cat a b`, `cat f \| sort/uniq/cut`, `sed -n p`, `glob` |
| FS write | `sed` regex addresses and `y`/`r`/`w`, `tee` in the middle of a pipeline | `mkdir -p`, `tee [-a] a b` (multiple targets), `sed -i` (`s`/`d`/`c`/`a`/`i`, addressed by `N` or the range `N,M`; `-e` chains commands, `;` only up to a text command), `echo >>` |
| Variables and config | `export`, `$VAR` expansion, `source`, `which`/`command -v`, `env` | none (`echo $HOME` prints `$HOME` literally) |
| SQL | **real CLIs** such as `sqlite3`, `psql`, `mysql` | only the `sql` allowlisted verbs, and `reassay-sql` sidecar must be attached to the EventStore |
| Frontend | `tsc`, `next build`, `npm run dev` (resident process), headless browser/screenshots | `vite build` (via `node node_modules/vite/bin/vite.js`), `node`, `npm` (including table-expanded `npm run`), `curl` to fetch HTML, `start URL` to open a browser |
| Package management | `yarn`, `pnpm`, `npx`, `pip`'s remote index switches | `npm` (`ls`/`view`/`install`/`ci`/`add`/`publish`/`update`), `uv`, `go get`, `cargo add` |
| git | `remote`, `config`, `worktree`, `submodule`, `gc`, `bisect`, interactive `rebase -i` | the other ~40 subcommands, see the table above |
| Environment | `.venv` and `node_modules` **products** do not enter protected content (by design), but `export PATH=` and the like are entirely unavailable | `uv venv` (`.venv` is a derived surface), `npm install` |

"Variables are not expanded" is deliberate, not an omission: expanding `$VAR` means letting the script read the host environment, and that path has no accounting exit. To pass values, write them into a file.

## docker

docker has two identities; do not mix them:

1. **A command the user can type**—same class as git; it can only be accounted, not write protected content.
2. **Our own isolation pad**—if the shadow runs in a container, the process-escape hole is really closed.

### Common commands and effects

| Command | Common use | What it writes | Network | World |
|---|---|---|---|---|
| `build` | `docker build -t app .` | image layers into daemon storage; reads the build context | yes (base images) | writes no protected content; inbound locks digests |
| `run` | `docker run --rm -v $PWD:/w -w /w app cmd` | the container filesystem is ephemeral; **writes to the mount point land on the host** | as needed | only writes to the mount point can come back |
| `exec` | `docker exec -it c sh` | same as `run`, interactive | no | same as above |
| `cp` | `docker cp c:/a ./b` | container → one host path | no | **mergeable**: an ordinary external write |
| `pull` / `push` | | images | yes | inbound / outbound, accounted |
| `ps` / `images` / `logs` / `inspect` | | none | no | read-only |
| `compose up` | `docker compose up -d` | a group of containers + volumes | yes | a set of `run`s |
| `volume` | | volumes in daemon storage | no | outside the world |
| `system prune` | | deletes images/volumes/networks | no | irreversible, and outside the world |

### Build or use

**Use. Do not build.** Three reasons:

1. A container runtime is namespaces/cgroups/union filesystems; building one yourself means building an OS—exactly the kind of wheel this repo explicitly does not build.
2. What we want is its **boundary**, not its features.
3. Its boundary exactly covers the one hole in [`0043`](../adr/0043-reversibility-model-boundary.md) that cannot be closed.

Item 3 is the key and deserves clarity: right now the shadow is only **observation**; a process can still write outside it. If the shadow runs in a container with only the shadow directory mounted, then all writes by the container to the mount point land inside the shadow directory, and **differences remain visible**; other paths inside the container (`/tmp`, `/root`) are invisible, but those were never in the model anyway. Thus "process escape" goes from "cannot be closed" to "can be closed"—this is docker's only truly important value to this project, far more useful than its own commands.

Costs and counterexamples:

- docker on Windows must go through the WSL2 or Hyper-V backend, and the daemon is a privileged surface. Mounting `docker.sock`, `--privileged`, `--pid=host`, `--network=host`—any one of them punches through this boundary again.
- Running builds in a container means installing the toolchain into the image too; the image itself is an inbound dependency to be locked (digest).
- The clock, randomness, and network inside the container are still not in the model and are still only accounted.

So: `docker` commands, by the criterion, can only be "event + approval"; **using docker to host the shadow** is another matter, a runtime choice, to be touched only when the shadow path is really proven.


