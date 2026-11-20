# `auth.reuse` — alongside `kernel/auth.rs`

**REUSE**: the authorization predicate landing point — `actorId` / `objectId` / `authorityChain` on entries + an **injected** resolver.  
**NOT REUSE**: the other product's approval UI, hard-coded action vocabularies.

The original contract text is alongside at `../record.reuse/evidence-ledger.ts` (`AuthorityResolver`, `AuditEntry.authorityChain`).  
This directory keeps only field excerpts, to avoid duplicating large files.

Our landing point: `AuthTemplate` + the submodule `AuthParams`; denials go into `Monitor`; the five dangerous steps are in ADR-0034.
