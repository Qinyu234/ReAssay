# ADR-0018 Agent three blocks: compiler / model / mcp

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: the terminology for the three blocks (Compiler/Model/MCP) → 0045 governs: it corresponds to the user's triad (model server / context worker / `CommandCompiler`), and MCP's five meanings converge to "request surface"; post-processing of model returns uses the existing word `CommandCompiler`, with no new name.
> The three blocks are pipeline positions, not registration items.
> ADRs are after-the-fact decision records; the body remains as written.

Status: accepted

## Context

G1–G4, Non-goal 1/2/5/6; 0015–0017. The product agent ≠ the scripted surface; it needs compiler + model + MCP, attached to the [`0019`](0019-event-instruction-stream.md) stream. Two arms = the same `machine` script surface (0016). The user pinned down: FS/SQL = entity **primitives**; these three blocks = a **pre-built agent framework entity**, fully privileged by default and modifiable.

## Decision

1. **Positioning**: the Agent framework = an entity pre-built from FS·SQL primitives (not a second kernel); Caps are fully open by default and can be tightened/rewritten at runtime. ≠ the two-arm script surface (0016).  
2. **Three blocks** (pipeline; ≠ 0033 language pre-substitution)  
   - **Compiler**: FS message blocks→bounded context (0020); greedy single-conversation truncation; no network.  
   - **Model**: blocks in and out; outbound = event; completion double-sync (0020); replay refuses outbound. Sidecar `reassay-model`.  
   - **MCP**: message + **intercepting bash→reversible FS** (0022); no heavy `rmcp`.  
3. **Copying code**: copying protocols/envelopes/HTTP JSON is allowed; contracts alongside in `src/*.reuse/`; porting a second runtime is not allowed.  
4. **Repo**: core has zero dependencies; model dependencies do not flow back.  
5. **Non-goals**: a general framework product, plugin marketplace, ranking, diff dashboard; freezing the framework into an unmodifiable black box. The render layer has been deleted ([`0038`](0038-delete-render-layer.md)).

## Consequences

The three blocks are replaceable for G1's sake; bypassing `Engine` must be prevented. 0016 is downgraded to a fixture. Consistent with the [`0030`](0030-kernel-meta-registry.md) entity terminology.
