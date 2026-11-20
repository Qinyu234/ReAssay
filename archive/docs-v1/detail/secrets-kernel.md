# Ciphertext / Secrets: Kernel Management (design ruling)

Updated 2026-11-16. The user's framing: the key to `.env`-style ciphertext is **kernel management**; a project can set a **secret permission type** (suggested: follow the **Windows NT** permission / object ACL narrative); while processing, the content is **directly substituted** by the kernel; plaintext reaches only the **final recipient** (when a direct pass is impossible, sent by it) or an **authorised user**.

Cross-references: [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md), F09 / [`acl.rs`](../../src/acl.rs), [`contract.md`](../contract.md) (`can(op,V)`), [`0044`](../adr/0044-registration-is-a-role.md) (Rights ≠ permission source), [`open-questions.md`](open-questions.md) group S.

## Target shape (ruled principles)

```text
project settings ──► secret permission type (NT-inspired)
                      │
ciphertext objects in protected contents ──► held / gated by the Kernel
                      │
intermediate steps (agent / tools / logs / projection) ──► kernel **substitutes** (placeholder / handle / digest)
                      │
         ┌────────────┴────────────┐
         ▼                         ▼
  authorised user (plaintext usable)   final recipient (if no direct pass, plaintext sent only here)
```

1. **Truth stays in the chain / protected contents**; ciphertext is not a second world, but it is an **object carrying a secret right**.  
2. **The permission source** still runs through `can(op,V)` (0045); what NT inspires is the **object ACL / permission-type shape** and "who may see plaintext", **not** raising `0044` Rights back to a permission source.  
3. **In-process substitution**: intermediate observations, script expansion, model context, and projection fields see the **post-substitution** bytes by default; writing plaintext into an observation body is forbidden.  
4. **Disclosure surface**:  
   - **authorised user**: holds the project secret right (or equivalent) → may read / use plaintext;  
   - **final recipient**: when the pipeline cannot pass key material straight through, only the last hop is injected and sent by the kernel; intermediate hops see only the substitute.

## NT: borrowed / not borrowed

| Borrowed (narrative / shape) | Not borrowed |
|---|---|
| object-level DACL idea: ciphertext = protected object + explicit ACE | the whole Windows security descriptor / SID implementation |
| "permission type" configurable (project settings) | LSASS / DPAPI / Credential Manager as this repo's truth |
| impersonation / delegation intuition: intermediate processes hold no plaintext | kernel drivers, impersonation token APIs |

## Relation to the current transitional gate

| Current | Role |
|---|---|
| `acl::is_secret_path` + `secret::read_process` | **coarse gate / transitional**: read → substitute (no Confidential); write requires the right; **not** the target shape |
| the five-language agent fixtures "reject `.env`" | language-side self-discipline; should eventually become "go through the kernel substitution API"; this cut does not change fixture semantics to run ahead |
| root may touch ciphertext paths | operational escape hatch; under the target shape root should also go through the secret right / audit, **whether the escape hatch is cancelled is not ruled** |

Once the target lands: the coarse gate can be kept as "dotfiles not registered as secret objects are still rejected"; once registered as secret, the substitution channel is used instead of blanket rejection.

## BUILD / REUSE / STOP

| Item | Ruling | Note |
|---|---|---|
| principle: kernel manages ciphertext + in-process substitution + final-hop / authorised disclosure | **ruled (design)** | this document |
| project "secret" permission type (NT-inspired) | **BUILD (shape not ruled)** | attaches to project settings; how it merges with `permission_id` / F09 → group S |
| substitute wire (placeholder / handle / hash) | **STOP, no secret decision** | fields not given |
| final-hop injection / direct-pass criterion | **STOP, no secret decision** | the "cannot go straight through" criterion is not given |
| complete `can(op,V)` including the secret right | **deferred** (same gate as the complete F09 entrance) | the path×op coarse gate continues |

## Transitional landing (2026-11-16 follow-up cut)

| Item | Status |
|---|---|
| `Capability::Confidential` (grant names `confidential` / `secret`) | **landed** |
| workspace allows ciphertext dot paths (`.env` etc.) | **landed** (other dot segments still rejected) |
| in-process read `secret::read_process` → without plaintext right, sees `«secret:path»` | **transitional substitute** (S2 still open) |
| in-process write of ciphertext requires Confidential or root | **landed** |
| grep / glob scans skip ciphertext (without plaintext right) | **landed** |
| project settings persisting secret rights; final-hop direct pass; final wire | **still STOP (S1 / S3 / S2)** |

Acceptance: `tests/secret_kernel.rs`; unit `secret::tests`.

## This round

**Delivery**: this document's principles + the transitional implementation in the table above.  
**Not done**: S1 project settings file format, S2 final substitute, S3 final-hop direct pass, cancelling the root escape hatch (S5).
