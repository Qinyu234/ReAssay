# 0044 Registration = declaring a role

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: `Role`/`Rights` are downgraded from "source of permissions" → only an "entry identity check" (prevent forged sources); the real permission = `can(op,V)`, and "what a component belongs to / what the registration conditions are" need not be answered.
> The current state where `write_world` has zero runtime consumers and `source_id` is hard-coded is left unchanged (implementation layer).
> An ADR is an after-the-fact decision record; the body stays as is.
> **Supplemented by [0049](0049-grammar-and-proof.md) (2026-11-15)**: the boundary of strict registration is the `driver contract` (who can be loaded, which kinds it can produce, the whitelist, where the preimage comes from, whether it introduces a collapsing source); `can(op,V)` governs "can this operation be done this time"; neither lifts `Role/Rights` back to a permission source. JSON loading + same-name override in `crates/reassay-model/src/mcp_tools.rs` **must not count as kernel registration**.

- Status: accepted
- Date: 2026-11-14
- Related: [`0030`](0030-kernel-meta-registry.md) · [`0033`](0033-kernel-zones-registry.md) · [`05-entities`](../detail/05-entities.md)

## Problem

"Registration" in the code means at least two unrelated things, and neither defines **what is being registered**:

- `instruction::Registry` is essentially a whitelist of 11 kind strings;
- `kernel::MetaRegistry` is a `ModuleReg` data row whose only use is one boolean, `allows_instruction(id)`.

Meanwhile the three enum sets `Zone` / `ModuleClass` / `ContractPolicy` all describe "who can do what", mutually implying each other yet freely combinable; `caps` can be filled with anything. So `compiler.*` is marked Protected + Full (meaning it can issue instructions and must be reversible) while no code path uses them for admission — **what gets registered is a name, not a capability**.

## Decision

1. **Only four roles can be registered**: `Kernel` (itself, unique), `Primitive` (can write the world), `Adapter` (turns external actions into primitive operations), `Endpoint` (can only emit events).
2. **Role alone determines rights**: `Rights { write_world, emit_instruction, emit_event }` is derived from `Role::rights()`; **free combination is not allowed**.
3. **The registration product is a declaration** (`Service`); the entry does three checks only: id is unique, `caps` must belong to that role's whitelist, `Kernel` can only be one. Failure rejects; nothing is silently dropped.
4. **The gate for writing `instruction` = `role.rights().emit_instruction`**, no longer any "contract" string.
5. **No trait for now**: the kernel has no place that needs to "call the registrant" — primitives go through `Engine`, adapters through `pre_substitute`, endpoints only emit events. Introduce one when the same role has two implementations with different behavior (T0b's git / cargo adapters). Abstraction first is forbidden by Non-goals item 5 of [`00-goal`](../00-goal.md).

## Deleted

- the 14-line decoration table `instruction::REGISTERED`: it has **no runtime effect** (`standard()` hard-codes the kind list itself) and contains four dead rows (`stat`/`ls`/`sed`/`rm_restore`) that can never be admitted;
- `validate_registry()`: its return value is discarded by `let _ = ... .expect(...)`;
- the three enums `Zone` / `ModuleClass` / `ContractPolicy`, replaced by `Role`;
- `instruction::Registry` renamed to `KindSet` — it is a kind whitelist, and the name should tell the truth.

## Corollaries

- A new role must supply both **write rights** and a **capability whitelist**; if you cannot state them, do not register.
- T0b external tools (git / cargo) register as `Adapter`: `write_world = false`. Their effects are merged through the shadow into `fs.*` instructions and still executed by `Primitive` (fs) — **an adapter never gets write rights**.
