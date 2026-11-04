# P0-7 远程 foundation 链：取什么、不取什么

**日期：** 2026-11-04
**来源：** `origin/cursor/{architecture-v01-foundation-2e04, s0-s1-fs-ops-865e, s3-bash-forward-backward-ff8b, s2-concurrency-pipeline-ff8b, docs-reorg-1546}`
**决定：** **不合并**；抽走可复用的两条资产，分支删除（人类 2026-11-04："不合并，抽走可复用的东西（ADR 结构 + bash 反向目录），然后删分支"）

---

## 1. 那条链是什么

2026-11-04 14:09 起的一串提交，`main` 之外独立成链：

```text
abbdfc2  Architecture Draft v0.1 Phase 0+1 substrate   (ADR 0001-0006 + src/reassay/foundation/)
  └─ cf2672d … d724d55  S3 bash forward/backward + S2 concurrency + model.request
  └─ 20b0506 …           docs: compress to Architecture v0.1 canon path（把 01-08 移进 archive）
```

代码量：`src/reassay/foundation/` 约 6,200 行（含 bash 子系统 12 个文件、pipeline 6 个文件）。

## 2. 为什么**不**合并

| 冲突 | 内容 |
|---|---|
| **定位相反** | `docs/architecture/minimal-system-spec.md` §8 把 **counterfactual replay engine** 明确写进 non-goal。而 [00-product](../../00-product.md) §4 把反事实回测列为**第 1 优先级**。两条线对"这个产品是什么"的回答不一样，合并不可能"两边都对"。 |
| **两套内核** | `foundation/` 自成一套（自己的 registry / permission / workspace），与 `kernel/` 不共享；同时存在就是仓库里第二个内核。 |
| **文档换血** | `docs-reorg` 把 01–08 整体移进 `archive/legacy-living-2026-11/`，以 698 行的单一草案取代。那是重写而不是修订，而 01 是本仓库的判据层。 |

**不是"它写得差"**：ADR 与 S3 的 bash 反向算子都写得很扎实。只是它回答的是另一个问题。

## 3. 取走的两条资产

### 3.1 ADR 结构（`docs/architecture/adrs/ADR-0001..0006`）

六个 ADR 的**写法**值得沿用：**Decision / What we reuse / What we do not adopt / Consequences**。
尤其"明确写出不取什么"这一栏——它让后人不必猜"为什么不选 X"。

其中两条结论与本仓库**一致**，可以作为先例引用：

- **ADR-0001（event sourcing）**：把事件溯源当作"不可变事实与可重建派生状态的**参照模型**"，
  **不是**"把每个领域对象塞进一条全局事件流"。→ 与 [00-product](../../00-product.md) §1 的
  `event-sourced` 是同一种读法：单条 forward/reverse 表 + 派生投影，不是全局总线。
- **ADR-0006（最小契约）**：`Command ≠ Event`—**"签发一条命令不能被记成一条成功事件"**。
  → 与 H1（提案不是事实）同源；我们的 `forward.jsonl` 也只记"真的改了世界"的那些。

其中一条结论与本仓库**相反**，不要引用：

- **ADR-0002** 把 counterfactual replay 放到 "Phase 3+ and only where side-effect barriers exist"。
  我们把它放在 MVP（[00-product](../../00-product.md) §6）。

### 3.2 bash 反向目录（`foundation/bash/catalog.py`）

33 条常见 Linux 命令，每条一个四分类：

| 类 | 含义 | 例子 | 对我们的用法 |
|---|---|---|---|
| `READONLY` | 无副作用 | `pwd` `ls` `cat` `grep` `find` `stat` `diff` `sha256sum` | 只读观察（`observes`），不产生逆元 |
| `REVERSIBLE` | 有逆元 | `cp` `mv` `rm` `mkdir` `touch` `sed -i` | 必须自带 `inverse(Mutation)`（06 §1） |
| `IRREVERSIBLE` | 逆元被拒 | 真副作用类 | 不进统一 I/O（01 §2.7） |
| `BUILTIN` | 子系统内建 | `cd` | 会话状态，不落版本表 |

**这条分类法值得抄**：它把"这个命令要不要逆元、逆元能不能有"变成**表里的一列**，
而不是执行时的推断——与 `tools/` 里"一个工具一个文件、注册期强制改世界必有逆元"同一个思路。

**不取的部分**：`foundation/bash/` 的实现把 bash 包成 `bash.run` 一个名义工具，
再由 catalog 分发。我们的落点不同——[06 §1](../../06-interface.md) 的前缀表里
**执行类现在零个工具**（`run_exec` 是设计稿，[00-product](../../00-product.md) §5
把"大而全的 tool 抽象"列为不做）。要做时从这里**取分类与命令清单**，不取它的分发实现。

## 4. 删除的分支

```text
cursor/architecture-v01-foundation-2e04
cursor/assay-framework-6c7f            （Assay 围绕四能力重构；与本仓库 2026-11-03 的 Assay 实现分叉）
cursor/docs-reorg-1546                 （01-08 移入 archive）
cursor/edit-brief-subtract-2624        （Edit/Brief 减法；已被 main 的 714f2b7 覆盖方向）
cursor/fs-centric-base-cc2d            （FS-primary 措辞）
cursor/s0-s1-fs-ops-865e
cursor/s2-concurrency-pipeline-ff8b
cursor/s3-bash-forward-backward-ff8b
```

删除前，本文件与 3.1 / 3.2 已把要留的东西记下。**ADR 原文**在删除后仍可用
`git show <sha>:path` 取到（父提交 `abbdfc2` 在 `main` 的历史之外，但仍在对象库里；
若要永久保留，把 ADR 正文抄进本文件即可——需要时再做）。

## 附录：六个 ADR 正文（原文保存）

# ADR-0001: Event Sourcing as history reference

**Status:** Accepted (Phase 0)  
**Date:** 2026-11-04  
**Context:** Architecture Draft v0.1 §7.1, §6

####  Decision

Treat Event Sourcing as the **reference model for immutable facts and reconstructable derived state**, not as a mandate to put every domain object behind a single global event stream.

####  What we reuse

- Commands request change; **events record what happened** (never conflate the two).
- Historical observations are **append-only and immutable**.
- State projections are derived; they may be rebuilt or replaced without rewriting facts.
- Distinguish observed facts from inferred / reconstructed information.

####  What we do not adopt

- A single global event bus as the owner of every subsystem event.
- Forcing non-file domains into “everything is an event-sourced aggregate.”
- Using Event Sourcing alone as a substitute for execution replay or counterfactual testing (Draft §7 table).

####  Consequences

- Phase 1 stores **structured execution records** and subsystem events as immutable append-only JSONL under the workspace state directory.
- Workspace/Main **subscribes / projects**; Local owns local event semantics.
- Phase 2 may introduce snapshots and retention without changing this decision.

---

# ADR-0002: Temporal durable-execution semantics (without Workflow mandate)

**Status:** Accepted (Phase 0)  
**Date:** 2026-11-04  
**Context:** Architecture Draft v0.1 §7.2, §8.2; prior research in `docs/research/durable-execution.md`

####  Decision

Reuse Temporal’s **separation of deterministic coordination from external Activities**, and its pattern of **reusing recorded external results during recovery replay** — without adopting Temporal Server or making Workflow the mandatory work granularity.

####  What we reuse

- Deterministic internal coordination vs recorded external side effects.
- Event history as the basis for **recovery / deterministic replay of eligible components**.
- Explicit timeouts, cancellation, and failure outcomes on executions.
- Standalone activity-like **execution identity** (not tied to a workflow tree).

####  What we do not adopt

- Temporal Server / SDK as a runtime dependency for Phase 1.
- Mandatory Task / Workflow product abstractions (Draft non-goal).
- Blind re-execution of recorded external side effects during replay.

####  Consequences

- Execution records carry enough fields to support later Activity-style result reuse.
- Phase 1 records outcomes (`accepted` / `rejected` / `failed` / `cancelled` / `unknown`) without requiring a workflow engine.
- Counterfactual replay remains Phase 3+ and only where side-effect barriers exist.

---

# ADR-0003: DVC experiment-versioning patterns (Assay later)

**Status:** Accepted (Phase 0)  
**Date:** 2026-11-04  
**Context:** Architecture Draft v0.1 §7.3, §6.4

####  Decision

Study and later reuse DVC’s **experiment association** model (source + parameters + inputs + metrics/results) for Assay experiment records. Do **not** adopt DVC as the Phase 1 runtime or as the primary execution history store.

####  What we reuse (design influence)

- Experiments are first-class variants with captured dependencies.
- Historical baselines stay immutable; experiments create **new** records that reference historical inputs.
- Comparison is over explicit metrics / evidence, not informal memory.

####  What we do not adopt

- DVC pipeline DAG as the work model.
- Dataset-centric organization as the only experiment shape.
- Replacing execution event history with DVC cache semantics.

####  Consequences

- Phase 1 focuses on **execution records**, not experiment UI.
- Phase 3+ experiment isolation and baseline comparison should map cleanly onto DVC-like association fields when introduced.

---

# ADR-0004: Filesystem versioning and dual stores

**Status:** Accepted (Phase 0) — provisional on Draft §11.3  
**Date:** 2026-11-04  
**Context:** Architecture Draft v0.1 §2.1, §6, §11.3

####  Decision

**Filesystem contents are the primary source of truth for file bytes.** A separate append-only **execution / event store** records commands, permission decisions, resource references, and outcomes. Content-addressed blobs (or later VCS/snapshot tools) version file contents without pretending the event store holds file bodies.

####  What we reuse

- Path as **locator**, not sole identity (Draft §4.1).
- Snapshots / content hashes for reconstructable file state.
- Atomic write patterns (temp + replace) for local mutations.

####  What we do not adopt

- “Everything is a file” for processes, models, or network resources.
- Making the event store the authoritative body of every file.
- Premature distributed FS or object-store mesh.

####  Open (Draft §11.3)

Whether a stronger “FS authority” policy (e.g. event store only holds hashes + metadata) needs refinement once snapshot semantics (§11.5) are fixed. Phase 1 records **path + optional content hash** on mutating operations.

####  Consequences

- Local subsystem performs I/O only after permission checks.
- Execution records reference resource identity, locator, and observed version/hash when available.
- Assay reconstruction will join event history with FS snapshots / hashes.

---

# ADR-0005: Process supervision ownership

**Status:** Accepted (Phase 0) — lifecycle policy still open (§11.4)  
**Date:** 2026-11-04  
**Context:** Architecture Draft v0.1 §4.2, §11.4

####  Decision

The **Local subsystem owns process-management semantics**. Workspace/Main holds **references** and issues **authorized instructions**; it does not implement process supervision itself.

####  What we reuse

- Explicit create / signal / terminate / inspect operations.
- Stable process **identity** distinct from reusable OS PIDs.
- Record unexpected exit, timeout, cancellation, and unknown outcomes.
- Declare ownership and cleanup policy at spawn time (even if Phase 1 only stubs process ops).

####  What we do not adopt (yet)

- Automatic “workspace exit ⇒ kill all children” as an implicit global rule.
- Treating PID as resource identity.
- Embedding a full supervisor framework before ownership rules are decided.

####  Open (Draft §11.4)

Cleanup and ownership rules when a workspace ends remain unresolved. Phase 1 records the **declared policy** on spawn-shaped commands once process ops land; until then, process APIs are registered as **non-executable stubs** with contracts only.

####  Consequences

- Module registration for process tools must declare lifecycle and failure semantics.
- Permission checks apply before spawn/signal/terminate I/O.
- Desktop/host process-tree cleanup (preference) remains a **host** concern, not a silent Workspace default.

---

# ADR-0006: Minimum execution and resource contracts

**Status:** Accepted (Phase 0)  
**Date:** 2026-11-04  
**Context:** Architecture Draft v0.1 §4, §5, §6.1, Phase 0 deliverable

####  Decision

Phase 1 implements the following **minimum contracts**. Anything not listed is deferred (Web/Model depth, Assay UI, planner/Task/Workflow product, HDL behavioral language).

####  Contracts

### 1. Command / Event / State

| Kind | Meaning |
|---|---|
| Command | Request to perform an operation (may be rejected) |
| Event | Immutable fact that something happened |
| State | Projection derived from resources + relevant events |

Issuing a command **must not** be recorded as a successful event.

### 2. Resource reference

`ResourceRef`: stable `identity`, current `locator`, optional `version` / content hash, `scope`.

### 3. Module registration

A module is executable only after registration declaring: identity, interface, behavior, dependencies, permissions, concurrency, lifecycle, failure semantics, compatibility, history requirements. Registration ≠ authorization.

### 4. Permission-before-I/O

`PermissionGate.check(actor, operation, resource, scope, policy_version)` runs **before** any FS (or later process/network) side effect. Deny ⇒ reject, no I/O.

### 5. Execution record

Every attempted command yields an `ExecutionRecord` with: execution id, actor, module id/version, command + params, permission decision, input/output refs, events, timing, outcome (`accepted`/`rejected`/`failed`/`cancelled`/`unknown`), causal parent ids when known.

### 6. Concurrency (minimal)

Per-locator exclusive locks for mutating Local FS ops in Phase 1. Richer conflict detection is Phase 2+.

### 7. Host path

VS Code–shaped host talks to Workspace/Main over a local HTTP JSON surface; English UI strings only. Host is not the owner of permissions or history.

####  Consequences

- Implemented under `src/reassay/foundation/`.
- Legacy kernel modules are non-authoritative when they conflict with these contracts.

---
