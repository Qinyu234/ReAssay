# ADR-0033 Kernel zones and registrations

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: accepted

## Context

0030–0031. User diagram + compiler pre-substitution:

```
Kernel
  Registry / Auth / HLC
  Event / Reversibility
  Validation / Time Travel
         |
  +------+------+
  |             |
Protected    External
 FS · SQL   Emitter · Listener
 + rust/go/py/ts compilers (file/SQL instruction pre-substitution→FS/SQL)
 Full         Event Only
```

Aligned with 0031: FS/SQL = protected **primitives**; language compiler = pre-substitution **adapter**, not a separate world semantics.

## Decision

1. **Kernel**: unified control and validation of workspace state changes. Log append-only, ≠FS.  
2. **Protected**: **FS, SQL** (entity **primitives**) + **`compiler.{rust,go,py,ts}`** (adapters); contract **Full**.  
3. **Compiler pre-substitution** (`kernel/compilers.rs::pre_substitute`):  
   - All four languages: source file → `Write` (+ optional SQL sub-syntax); no exec of a real shell.  
   - **Rust only**: additionally `rustc` / `./NAME`.  
   - **Go / Py / Ts**: currently only drop source; if they must run, the External event accounts for it (caller side); do not pretend there is a host compile verb.  
4. **External**: **Emitter, Listener**; contract **Event Only**.  
5. **Registrations**: `register_protected` / `register_external`; `gate_instruction` / `emit_event`.  
6. **Agent framework**: pre-built entity (composition on top of primitives); full permissions by default, mutable — does not start a separate kernel. ≠ the two-arm script surface.  
7. **≠ pipeline compiler**: context/model/command (0029) are a different vocabulary; see the glossary in [`../01-prd.md`](../detail/01-prd.md).

## Acceptance (Kernel basics)

1. After a task, **forward/backward** can reconstruct at instruction level (`assert_instruction_rebuild`).  
2. After tampering with forward or backward, restore/replay must fail (`tamper_instruction` + `assert_restore_fails_after_tamper`).  
3. Pull by instruction **seq** and copy the workspace (`copy_workspace_at`).

## Consequences

- Landing: `src/kernel/{registry,compilers,timetravel,event,validation,…}` · `src/account`.  
- Euler_6 = sum-of-powers conjecture k=6; limit = 4032× extension + per-step dynamic modular sieve; profile lands in `user/accounts/<id>/profile/` (not a protected zone).  
- Render layer: deleted wholesale ([`0038`](0038-delete-render-layer.md)); schedule [`../../ROADMAP.md`](../../ROADMAP.md).  
- The pipeline compiler draft may still occupy only the Bus endpoint.
