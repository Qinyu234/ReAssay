# ADR-0030 Kernel meta-registry: Log≠FS · HLC · authorization templates · reversibility detection

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

Status: accepted

## Context

[`0025`](0025-append-only-log-epov.md), [`0029`](0029-kernel-compilers-draft.md). User rulings: ① **Kernel = meta-registry**, owning timetravel, the **HLC hub**, microservice/module communication management, reversibility detection (event stream forward/backward), and **authorization module templates** (parameters supplied by submodules); ② module communication and layering must be explicit — the Kernel defaults to **log = append-only**, **the log itself is not managed by the FS**, and it is the substrate of timetravel.

## Decision

### Layering

```
Kernel (meta-registry)
├── Append-only Log + HLC hub              ← not FS; ordering · replay · timetravel
├── Auth template (Caps/Permission shape)  ← parameters injected by submodules
├── Danger authorization (five destruction steps; see [`0034`](0034-dangerous-operation-auth.md))
├── Bus (module/microservice communication)
├── Reversibility (instruction forward/inverse detection)
├── Worlds / Entities
│   ├── primitives: FS · SQL            ← entity operation primitives (data/fs · data/sql)
│   └── pre-built: Agent framework      ← entity pre-built from primitives; full rights by default, modifiable
└── Compilers (side path, enter Kernel via Bus; not world)
    ├── context · model · command
```

### Pinned

1. **Log ⊥ FS**: the state root `.reassay` / SQL `log_record` belong to the Kernel Log surface; the log's actual body must not be rewritten with FS instructions; FS is merely one rewindable **world**.  
2. **HLC**: cross-module messages and Kernel events carry HLC; **instruction total order still follows Monitor seq** (jsonl/`log_record`) — HLC coexists on the Bus envelope and does not replace seq replay.  
3. **Authorization templates**: the Kernel only defines "which Cap / permission_id shapes are required"; concrete table/path parameters are provided by FS·SQL and other submodules and then instantiated.  
4. **Reversibility**: an instruction must have forward+inverse; before entering the stream and during replay, check inverse∘forward≈id (the existing replay check is promoted to a Kernel service). event/denial are irreversible and are only accounted for.  
5. **Timetravel**: at the same level as authorization, both through the Kernel; the substrate = the append-only log, not an FS snapshot impersonating it.  
6. **Communication**: `Engine` embeds `Kernel`; `execute` / `exec_safe_sql` first `gate_instruction` (fs/sql), then `Bus.send` (carrying HLC), then enter the world and the log (ROADMAP P4). machine/MCP going through `Engine::execute` pass the same gate. A standalone `Kernel` (e.g. Euler6) can still be opened separately.  
7. **Three-layer wording** ([`0031`](0031-two-worlds-event-mandatory.md) / [`0033`](0033-kernel-zones-registry.md)): Kernel = control and verification; FS/SQL = protected primitives; language compiler = pre-substitution adapter; external = on demand (event mandatory, log on demand).  
8. **Entity**: primitives = **FS + SQL**; **Agent framework** = a pre-built entity (pipeline compiler/model/mcp), with **full permissions** by default and **modifiable** — ≠ the two-arm script surface, ≠ a second kernel.  
9. **Dangerous destruction**: must go through the [`0034`](0034-dangerous-operation-auth.md) five steps; current code = `Kernel::danger_execute` (wipe + audit event).

## Consequences

- The meta layer and the world layer are separated; the Engine main path already passes the Kernel gate (P4).  
- Placement: `src/kernel/`; `monitor`/`record` = one implementation of Log.
