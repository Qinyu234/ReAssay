# can(op, V): one symbol, three meanings

Updated 2026-11-17. **Clarification page (wiki page)**: `can(op, V)` is used in the docs as three different things, and the mixing has long caused it to be misread as "an implemented mechanism". This document separates the three, names each, and states its status. The mechanism truth entry is [`../contract.md`](../contract.md); the projection mechanism is in [`../adr/0045-projection-first.md`](../adr/0045-projection-first.md) §4.

## Three meanings (originally sharing one symbol)

| # | Name | What it is | Status | Code correspondence |
|---|---|---|---|---|
| ① | **`can(op,V)` target state** | the ideal shape of permission decisions: decidable from the projection `V` + operation `op` alone, and because `V` is a pure function ⇒ decisions are replayable / diffable / A/B-able | **not implemented** (target state, not the current mechanism) | none |
| ② | **projection decidability** | what `model --json` outputs: "under the current `V`, each op is decidable / not decidable" | **implemented** (F06) | `src/projection.rs`, fields `verbs`/`denials` |
| ③ | **permission access point** | connect the decision to the Engine's pre-append gate, replacing/superimposing the current gate | **explicitly not done** (deferred) | none; 0045 §4 "decide later", features "still deferred" |

## What current permission decisions actually are

There is no `can(op,V)` function in the code. There are in fact three mutually disconnected decisions:

| Function | Inputs it reads | Does not read V |
|---|---|---|
| `acl.rs::path_op_allowed(permission_id, path, op)` | identity string + path + operation | ✅ |
| `capability.rs::Caps::allows(Capability)` | switches given at process start | ✅ |
| `secret.rs::may_use_plaintext(caps)` | `Confidential` switch + root | ✅ |

All three read **`caps` / `permission_id` stuffed in by the caller on the spot** (`caps` is created fresh per call, `permission_id` comes from the conversation message); none reads `V`, and none is on the chain ⇒ **replaying history cannot reproduce the decision made at the time**. This is exactly what meaning ① (target state) wants to solve and meaning ③ (access point) has not yet done.

## Why they must be separated

`00-goal` / `02-priority` / `contract` describe `can(op,V)` as the **current mechanism** that "decides permissions" (meaning ① as the status quo), while `0045` / `features` / `decision-plan` say "connecting the complete `can(op,V)` to the Engine is still deferred" (meaning ③ not done). The same symbol is both "current" and "incomplete"—the index signals cancel each other out, and the reader cannot tell whether it exists.

After separation, the reading is:
- seeing "permission = `can(op,V)`" → read it as the **target state** (meaning ①), not the status quo;
- seeing "`model --json` decidable/not decidable" → read it as the **implemented projection output** (meaning ②);
- seeing "connecting the Engine is deferred" → read it as **meaning ③ not done**.

## 4. Current: the single permission subject `user_id` (pass-through)

All three decisions above are **target state / to be connected**. Currently there is only one permission point, and **it does not block now**:

| Item | Now |
|---|---|
| Subject | `UserId` (`src/user.rs`, `u64`; `0` = kernel root, cannot be applied for) |
| Source | CLI `--user <u64>`, the desktop's `user_id` parameter per command, the MCP request field; by default the interface takes `0` |
| Default | **the kernel does not fill it in**: if not passed, execution is refused (`user_id required`); environment variables are not read |
| Permission table | **one protected file per user, `acl/<u64>`** (`src/permission.rs`): one of `write`／`remove`／`undo`／`exec` per line; empty or absent = zero permissions; `acl/` can be written only by the kernel (cannot be applied for) |
| Call sites | `Engine::execute`／`undo`／`exec_safe_sql`, `mcp::run_script` (script entry point) |
| Entering the chain | every record starts with an **HLC stamp** (`hlc=physical.logical.node`, the `Engine` ticks on each chain write); `instruction` also carries the actor `u<user_id>`; **writes to `acl/*` add one `t0=`** (start of modification), and the stamp that lands on the chain is "modification complete". Old records without a stamp can still be decoded |
| Undo | authorization is an ordinary stored event; `undo` reclaims it: the permission table returns field by field to before authorization |
| Views | carry no permissions; the UI only sends `user_id` to commands, with no per-view permits |

Reading: every execution passes through this one place, so changing policy = changing the body of `authorize`; call sites do not move; `action` (`write`／`remove`／`undo`／`exec`) is already in the signature, so a refusal can directly write a `denial`. The `permission_id` path of `acl::path_op_allowed` remains (tests use it), and the UI no longer produces `permission_id`; when the two numbering schemes merge into `can(op,V)` is still decided by D1/wiring.

**2026-11-18 user position (target shape)**: granting permission = **modifying a protected file**, so it is recorded, has an inverse, and is replayable; the permission table is therefore a projection of `fold(chain)`, and decisions (meaning ①) can start directly from `V`—exactly the mechanism registered as F19 ([`F19`](../features/F19-identity.md)). Concurrency correctness applies only at the **authorization instant**: **instructions already issued are not chased** (they are interpreted under the authorization in force when issued and complete as usual); **instructions not yet issued stop** and continue after the authorization write lands on the chain—not a global write stop, nor a re-decision after the fact. **After a privilege escalation the old id's permissions immediately drop to zero**, while history remains replayable under the old rights.

**First cut already landed (2026-11-18)**: `UserId` changed to `u64`, `acl/<u64>` table, `acl/` writable only by the kernel, revocation = `undo`. **Not done**: kernel issuing numbers (the `acl` table has no "next number" yet), silence/total order at authorization time, `user_id` written into the record body, automatic zeroing of old ids.

## Boundary

This document only clarifies, it does not implement: it does not connect meaning ① to the entry point (that needs the user to decide D1/wiring), does not change the current three decisions, adds no feature, and schedules nothing. Which meaning is meant is marked above; undecided mechanisms go to `open-questions.md`.
