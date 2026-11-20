# ADR-0032 Reuse boundaries: YoloFS · DB WAL · FS snapshots · OS sandbox

Status: accepted

## Context

0015 (REUSE/BUILD), 0030–0031. Investigating the **reuse boundaries** of four kinds of existing mechanism against ReAssay's three layers (Kernel control and validation · FS/SQL protected services · external on demand) — what can be borrowed, what cannot be replaced. Sources: YoloFS public material ([site](https://yolofs.github.io/), [paper](https://arxiv.org/html/2604.13536)); PostgreSQL WAL / event sourcing practice; ZFS·Btrfs·APFS snapshot docs; bubblewrap and other sandbox descriptions.

## Decision (boundary table)

| Mechanism | Official/measured promise (summary) | **Can REUSE** | **Cannot replace (needs own protocol)** | Suggested landing |
|---|---|---|---|---|
| **YoloFS** | Linux stackable FS: staging, per-command snapshot/travel, path allow/deny/ask; mediates the real syscalls of an agent | Design inspiration: staging≠commit, journal separate from current state, per-path gating; **do not** bring in its kernel module as a second runtime (violates the STOP spirit of 0006/0015) | Kernel's instruction forward/inverse, cross-service HLC, SQL same protocol, Windows main development surface | Borrow concepts; implementation stays `fs_workspace`+graph SM |
| **DB WAL** (PG/SQLite) | **Storage engine** log for crash recovery, replication, PITR/CDC; not a stable business event contract | Durability and in-database recovery; optional CDC→external event; table-level event store can be built on PG | **Cannot** be the Kernel truth: no forward/inverse semantics, no unified cross-FS+SQL protocol, format/retention policy is engine-private | SQL service uses DB WAL to stay alive; Kernel Log / `event` still self-managed |
| **FS snapshots** (ZFS/Btrfs/APFS) | Block-level point in time; ZFS rollback usually needs unmount and can destroy newer snapshots; APFS revert permissions extremely strict; **not** application-consistent (DBs/buffers separate) | Ops backup, coarse-grained trial comparison, disaster recovery | **Cannot** be instruction-level timetravel; no safe bash/SQL instruction set; cross-platform capability uneven | `checkpoint`/`trial::snapshot` may drop materialization; truth is in append-only |
| **OS sandbox** (bwrap/seccomp/Landlock/Seatbelt…) | Isolates the visible surface and syscalls; whether bubblewrap **is a security boundary depends on its parameters**; escape prevention ≠ reversibility | **Fence** for external/dangerous execution (rustc/./NAME, on-demand external) | Does **not** produce event/instruction; does not verify forward/inverse; does not replace path-level protected semantics | Optional hardening of the Execution Boundary; protocol still in Kernel |

### Aligned with 0031

1. **Kernel**: unified control and validation → own append-only + HLC + reversibility check; may **borrow** the YoloFS journal/staging narrative, not its kernel.  
2. **FS / SQL**: independent operation semantics + **unified event/recovery protocol** → build the protocol ourselves; WAL/OS snapshots are only in-service durability or fencing.  
3. **External**: on demand; **events mandatory**; sandbox/WAL/snapshot all cannot exempt events.

### Explicit STOP (against the four mechanisms)

Embedding the YoloFS kernel module, using PG WAL as the product event store, using ZFS/APFS rollback as agent undo, using "it is in a sandbox" in place of the auth template.

## Consequences

- Benefit: 0015's justification has landing points; avoids mistaking ops primitives for a protected service protocol.  
- Cost: cross-platform still relies on our own FS/SQL instruction set; cannot "install a YoloFS and be done".  
- Escalation: if some platform forces reliance on one snapshot/sandbox, open a separate ADR for the adaptation; do not promote it to the truth layer.
