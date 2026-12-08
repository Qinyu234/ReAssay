# Engagement research: game-engine streaming, game paradigms, and Wuselfaktor

**Status:** long-term research note. Not law, not a selected direction, not an implementation plan. Owner review required. **Tags:** `[verified]` checked against the linked source on 2026-12-08; `[inferred]` is ReAssay reasoning, not a claim about the source; `[uncertain]` stays open.

**Scope.** This note collects material for `B3` only. It asks what ReAssay can learn from game engines and game design without weakening full visibility, canonical history, minimal substrate, or fail-closed behavior. It does **not** propose points, streaks, rewards, badges, leaderboards, loss aversion, artificial scarcity, hidden actions, or an invented game. Those remain out of bounds.

## 1. Why games are relevant at all

Games solve a problem ReAssay also has: a large, live, partly autonomous system must stay legible while it changes faster than a human can read. Games use three families of technique:

1. **Streaming and level of detail** decide what to load, when to load it, and how much detail to show, without pretending the unloaded world does not exist.
2. **Game feel** makes cause and effect immediate and trustworthy: input, response, and feedback are tightly coupled.
3. **Ambient systems** such as `Wuselfaktor` make many small agents legible as purposeful activity rather than noise.

Each has a direct ReAssay analogue and a direct failure mode. The failure mode is usually the same: a presentation layer starts implying facts the canonical record does not contain.

## 2. Game-engine-level streaming rendering

### 2.1 What the engines actually do

- **Unreal World Partition** stores a large world in one persistent level, splits it into grid cells, and loads or unloads cells based on distance from a streaming source such as the player. `World Partition` is automatic, distance-driven streaming, not manual sublevel loading. `[verified]` ([Epic documentation](https://dev.epicgames.com/documentation/unreal-engine/world-partition-in-unreal-engine), [streaming-source description](https://dev.epicgames.com/documentation/unreal-engine/world-partition-in-unreal-engine?application_version=5.5))
- **Cell size is a trade-off.** Small cells reduce memory but increase IO and streaming hitches; large cells reduce IO but inflate memory. The right value is found by profiling against movement speed and scene density, not by copying a default. `[verified]` ([UE5 World Partition guide](https://altheragames.com/en/blog/ue5-world-partition-guide))
- **Unity Texture Streaming** keeps mip levels within a memory budget and lowers resolution instead of refusing to render. `[verified]` ([Unity manual](https://docs.unity.cn/2019.1/Documentation/Manual/TextureStreaming.html))
- **Data Layers** can override a streamed cell. A cell can be near the player and still be unloaded because its layer is set to unloaded. `[verified]` ([Epic documentation](https://dev.epicgames.com/documentation/unreal-engine/world-partition-in-unreal-engine?application_version=5.5))

The common structure is: **stable identity, spatial or logical locality, bounded budget, explicit load state, prefetch, hysteresis, cancellation, and a stable placeholder.** The engine never claims the whole world is in memory. It knows which cells are loaded, loading, or unloaded.

### 2.2 Transfer to the ReAssay transcript

`[inferred]` The transcript is already a growing stream with stable keys (`context_id`, `seq`, `block_index`) and a natural locality: the viewport plus the recent tail. The engine analogy suggests:

| Engine idea | ReAssay analogue | Guardrail |
|---|---|---|
| Persistent level + streamable cells | One canonical transcript; the UI loads windows of rows | The canonical record is never partitioned or discarded |
| Loading range / prefetch | Prefetch rows just above and below the viewport, and the live tail | Prefetch must not imply rows were read by the model |
| Memory budget | Bounded DOM and decoded payload budget for large tool output | Budget affects rendering only; it never truncates the canonical record silently |
| Level of detail | Collapsed summaries for off-screen or inactive rows; full detail on expand | A collapsed row must say it is collapsed, not look complete |
| Load state | Explicit `loading`, `loaded`, `unavailable`, `error`, `gap` | No spinner that hides a permanent failure |
| Hysteresis | Keep recently visible rows briefly to avoid thrash | No fake rows to fill space |
| Cancellation | Cancel stale fetches when the cursor moves | Late responses must not overwrite a newer window |
| Stable placeholder | Reserve height for pending rows | No layout jump that moves the reader's anchor |

The last row matters most for trust. A virtualized list that silently recycles content can make an old event appear to change. ReAssay should virtualize **rendering**, not identity or history. If a row is not loaded, the UI should say so and offer the canonical read, not invent a plausible summary.

## 3. Game feel and feedback

`[verified]` Game feel is commonly described as real-time control, simulated space, and polish that reinforces cause and effect. "Juice" is the extra feedback layer, and coyote time and hit-stop are small timing aids that make control feel fair. ([game-feel overview](https://aplusgamesstudio.com/blog/what-is-game-feel), [GDC "Juice it or lose it" reference](https://aplusgamesstudio.com/blog/what-is-game-feel))

`[inferred]` ReAssay should borrow the **causal** part only:

- An action and its recorded consequence should be visibly adjacent: request, pending state, result, error, or approval.
- Timing feedback should explain waiting. A long tool call needs a truthful phase indicator, not a fake progress bar.
- Recovery should appear at the point of need: retry, inspect, or open the canonical event, not a modal detached from the failure.
- Motion should be short and causal. Decorative motion that hides a state transition is a bug, not polish.

This is compatible with the existing pinned UI guidance: causal motion in the 120-250 ms range, no spring, bounce, shimmer, or motion that hides history (`docs/engineering/ui_design.v3_draft_vscode_cursor_n8n.md`). It also matches the current "no invented reasoning" rule.

## 4. Wuselfaktor

### 4.1 What it means

`Wuselfaktor` is a German games-journalism term for the pleasant impression of many small figures busily moving around, carrying things, and keeping a simulated economy alive. It originated with games such as `Die Siedler` and is used for `Anno`, `Cities: Skylines`, `Tropico`, `Planet Zoo`, and factory or tycoon games. It describes the appeal of watching purposeful activity even when the player is not issuing orders. `[verified]` ([German Wikipedia](https://de.wikipedia.org/wiki/Wuselfaktor), [English sandbox summary](https://en.wikipedia.org/wiki/User:Dinosnap/sandbox))

It is **not** the same as points or rewards. It is an ambient legibility property: the world looks alive, and the activity is readable enough that the observer can infer what is happening.

`Factorio` is a useful adjacent case. Its core loop is observation, bottleneck discovery, and automation: the player builds simple components into repeatable production, then scales them. Wube's design guidance is often summarized as "the best strategy must be fun" and the factory's own blueprint system makes proven layouts reusable. `[verified for the game description and blueprint system]` ([Factorio blueprint research](https://arxiv.org/html/2310.01505)); `[community]` for the design-quote summary.

### 4.2 Transfer to ReAssay

`[inferred]` A ReAssay session already has `Wuselfaktor`-like material: many tool calls, subagents, reads, writes, approvals, and waits. Today most of it is visible only by scrolling a transcript. The research question is whether a calm ambient view can make that activity legible **without becoming decoration**.

Candidate reading:

- A live "factory floor" view of sessions, subagents, tools, and waits, where each moving or highlighted element is backed by a real recorded span or event.
- Aggregate activity that answers "what is happening now?" and "where is it stuck?" at a glance, with one click to the canonical event.
- Reuse and automation cues: repeated tool patterns, repeated failures, and reusable workflow shapes, presented as inspectable structure rather than a score.

Hard constraints:

1. **Every mark is evidence.** No ambient animation without a recorded event behind it. No fake busy-ness, fake progress, or simulated agents.
2. **Drill-down is always available.** The ambient view is a projection; the canonical transcript is one action away.
3. **No engagement extraction.** No points, streaks, leaderboards, daily rewards, loss framing, or variable-ratio feedback.
4. **Quiet by default.** The view must remain usable with motion reduced, and must not pull attention from a waiting human decision.
5. **No hidden state.** If the view cannot load or does not know, it shows `unavailable`, `unrecorded`, or `error`, not a plausible placeholder.

## 5. Candidate directions (not selected)

These are research candidates for the owner, not decisions.

| Candidate | What it would be | Strength | Risk |
|---|---|---|---|
| **A. Instrument panel** | Calm, dense telemetry: active sessions, waits, tool latency, approvals, failures, all drillable | Truthful, low novelty, fits existing UI | Can become a dashboard detached from the transcript |
| **B. Factory floor** | `Wuselfaktor`-style live map of agents, tools, and work items, with causal motion and drill-down | Makes concurrency and bottlenecks legible; uses existing span/event data | Easy to over-decorate; motion can imply activity that is not recorded |
| **C. Streamed viewport** | Game-engine-style virtualized transcript with prefetch, LOD, stable placeholders, and explicit load states | Scales to very long sessions without losing canonical truth | Mostly an engineering direction, not an engagement direction by itself |

A plausible long-term combination is **C as the substrate + A as the default surface + B as an optional lens**, but that is a hypothesis to test, not a decision.

## 6. Open questions for the owner

1. Should `B3` aim at a **calm instrument panel**, a **live factory-floor view**, or a **streamed transcript** first?
2. Is `Wuselfaktor` wanted as ambient observability, or is it too close to decoration for a tool whose primary value is truth?
3. Which activity should be ambient: subagents, tool calls, workspace mutations, approvals, or waits?
4. What is the acceptable cost in frame time, DOM size, and implementation complexity for a long session?
5. Does the answer change for a single-user local app versus a future multiplayer or multiagent deployment?

## 7. Sources

- Epic Games, *World Partition in Unreal Engine*: https://dev.epicgames.com/documentation/unreal-engine/world-partition-in-unreal-engine
- Epic Games, *World Partition* (5.5, streaming sources and data layers): https://dev.epicgames.com/documentation/unreal-engine/world-partition-in-unreal-engine?application_version=5.5
- Althera Games, *UE5 World Partition guide* (cell-size trade-off): https://altheragames.com/en/blog/ue5-world-partition-guide
- Unity, *Texture Streaming*: https://docs.unity.cn/2019.1/Documentation/Manual/TextureStreaming.html
- *What Is Game Feel?*: https://aplusgamesstudio.com/blog/what-is-game-feel
- German Wikipedia, *Wuselfaktor*: https://de.wikipedia.org/wiki/Wuselfaktor
- English summary of *Wuselfaktor*: https://en.wikipedia.org/wiki/User:Dinosnap/sandbox
- *Towards Automatic Design of Factorio Blueprints*: https://arxiv.org/html/2310.01505
