# Research archive: Warp Factories and the A/B·backtest path (v3 conclusions)

> **Historical research archive; no longer updated.** The current line is set by [`00-goal.md`](../00-goal.md) and [`adr/0045-projection-first.md`](../adr/0045-projection-first.md); search date 2026-11-14; archived 2026-11-15. Evidence levels: **A** = primary (arXiv / GitHub / official docs / in-project code and ADRs); **B** = credible secondary (named independent media, hands-on comparisons); **C** = doubtful (content farms, self-reported performance, unverifiable primary sources, unimplemented proposals). Mid-point forking is not landed, so it is not treated here as an existing capability; its freeze/order state is [`02-priority.md`](../02-priority.md)'s and [`0045`](../adr/0045-projection-first.md)'s.

---

## Conclusions

On the **A/B·backtest path** axis: Warp Factories and the ReAssay skeleton are **isomorphic, with Warp more mature**—both follow "history run → fix the start point → replay with swapped config → compare", and Warp has engineered this path and closed the loop on it (git rehydrate, schema-based start-point fixing, automatic task-set generation, matrix runs, immutable results, write-back to production). But four things are **opposite**:

| Dimension | Warp Factories | ReAssay |
|---|---|---|
| Observed value | scoring / pareto / router | first difference `(path, Option<bytes>)` + verify matched, zero score |
| Output action | Overall recommendation / automatic write-back to router / self-improvement PR | three prohibitions ([`0017`](../adr/0017-ab-target.md)); output is the difference |
| Replay mode | whole segment `from initial state` / `original state` | **mid-point forking** after prefix matching |
| Event grammar | fixed `factory.yaml` / `suite.yaml` (`v1alpha1` rejects unknown keys) | replaceable from scratch |

Warp's own stated boundaries (grade A): [WarpBench](https://www.warp.dev/factories/benchmarks/warpbench) "our benchmarks **only support retroactive measurements** of quality"; "A second improvement we are **exploring** is **A/B testing**"; [self-improvement loops](https://warp.dev/blog/agent-self-improving-software-factories) "... **don't provide true A/B testing** of different configurations". By Warp's own account it has not delivered paired A/B; all wording is whole-segment re-runs `from initial state`, and mid-point forking exists only in another subsystem (Conversation Forking, interactive context, which does not enter benchmarks and produces no two-arm diff).

---

## The one truly same-position line: replay path comparison (not trace→dataset→score)

| Product | Anchor | Nature |
|---|---|---|
| [Kitaru (ZenML)](https://docs.zenml.io/kitaru/core-concepts/replay) | **no verdict / no blended score**; unchanged replay = **faithful baseline**; fork = "exactly one thing different"; `OUTPUTS IDENTICAL 84/90 → 6 diverged` | Apache-2.0, active; but "Replays re-run the agent from the top, no partial mid-run cut point", bound to its own session schema, and the evaluation layer still scores |
| [Shadow](https://github.com/arnavsharmaa/shadow) | "**First divergence**", recorded-prefix replay from history + deterministic adapters, byte-identical output | literally hits first difference + verify matched; a personal project at v0.1.0, not productized |
| [Burr / Rewind](https://burr.dagworks.io/concepts/state-persistence/) | **the only true mid-point forking**: `initialize_from(fork_from_app_id, fork_from_sequence_id)`, unchanged branches keep the same content hash, zero tokens | single-variable debugging rather than two arms from the same start point; hard-bound to `@action` / `State` / DAG; output includes cost |
| [Temporal](https://temporal.io/blog/building-ai-agents-that-overcome-the-complexity-cliff) | "replay and backtest a large corpus of execution history", "**History branching** / replay-powered experimentation" | Activity-level rather than event/state-level; a capability claim at blog level, not a backtest product |
| Mainstream nine vendors (Braintrust / LangFuse / Arize Phoenix / W&B Weave / Galileo / Freeplay / Comet Opik / Judgment / AgentOps) | unified pipeline: production trace → filter/label → freeze dataset → baseline → change one variable → scorer → row-level diff → CI gate | **not path comparison**: what is compared is the output/score under the same input, not the historical execution path |

---

## The precise gap

Archive conclusion: what nobody outside truly occupies is the **conjunction of five**—① historical event stream as data source ② two arms from the same start point ③ first difference only, zero score, zero automatic action ④ event/instruction grammar replaceable from scratch ⑤ a (path, bytes) content model (not response lookup) to carry the divergence.

Each single point is already taken: ① Warp/Kitaru, ② Warp/Kitaru, ③ Kitaru/Shadow, mid-point forking Rewind/Temporal, A/A faithful baseline Kitaru. **The defense lies in the conjunction "replaceable grammar × mid-point forking × two arms × (path, bytes) content model", not in "no best-pick"**—the latter is easily eroded if Warp adds a no-score diff mode. (This is the historical archive conclusion; current ordering is [`02-priority.md`](../02-priority.md)'s.)

---

## Evidence reliability incidents (kept for the record)

- **Jukebox-OS**: the primary `github.com/socrates6969/jukebox-os` returned 404 twice; the WAL / Shadow Booth / FS+SQL dual-shadow descriptions all came from a grade-C cluster of secondary sites. v1 once listed it as the strongest same-position player on that basis; withdrawn.
- **`openllm.wavise.com`**: actually a Vietnamese LLM API gateway, unrelated to Shepherd; Shepherd primary = [arXiv:2605.10913](https://arxiv.org/abs/2605.10913).

---

## Maturity and independent-verification gaps

Early Access / closed beta; only the Warp Terminal client is AGPLv3 open source, the control plane is proprietary; the numbers are inconsistent (30–35% of tasks / 20–30% of PRs / 60% of PRs; 63% / 70% / 20% cost reduction; 718K / 800K / 1M developers), **an independent arithmetic check turns 63% into 62.5%**, and the chart's `$81.13→$19.06` differs in basis from the headline `$80→$30`; named Factories customer cases, independent production-outcome data, and original HN/Reddit discussion all come up empty; the category boundary is unsettled (a 1969 old term, two lists do not include Warp). But "more mature" holds for path engineering and cannot be avoided.

---

## Methodology candidates (names only, not expanded; nothing here is a decision)

- **point-in-time / walk-forward / purged+embargo**: leakage prevention and split discipline; the transferable part is "freeze the rules + no overlap between segments", not the optimization step.
- **OPE support and PDIS prefix truncation**: weights/verification truncate at the first-difference point so a new branch need not run to the end, supporting a self-chosen stopping depth; support violations report only "incomparable".
- **A/A fidelity up front** ([arXiv:2611.05650](https://arxiv.org/abs/2611.05650), 24/24): before each A/B, run a no-intervention empty replay and publish fidelity; this requires RNG position in the snapshot—state hashes alone are not enough.
- **mSPRT / confidence sequence**: handles data-dependent self-chosen stopping; the null is "whether a difference exists" rather than "A beats B", compatible with the three prohibitions.
- **TOST equivalence**: the claim is limited to "equivalent under the pre-registered Δ"; better/worse, win rate and leaderboard are outside it.
- **TigerBeetle step-by-step state hash chain**: first difference = the sequence number of the first event whose hash disagrees; verification and scoring are fully separated.
- **CTA** ([arXiv:2605.11946](https://arxiv.org/abs/2605.11946)): pass rate only **+0.3pp** yet **522 SIPs** flagged—when the outcome dimension carries no information, the process dimension still does, the strongest evidence for "take only the path difference".

---

## Primary-source index

**Warp**: [announcement post](https://warp.dev/blog/warp-factory-benchmarks) · [WarpBench](https://www.warp.dev/factories/benchmarks/warpbench) · [docs benchmarks](https://docs.warp.dev/factories/benchmarks/) · [self-improving](https://warp.dev/blog/agent-self-improving-software-factories)

**Same-position line**: [Kitaru replay](https://docs.zenml.io/kitaru/core-concepts/replay) · [Shadow](https://github.com/arnavsharmaa/shadow) · [Burr/Rewind](https://burr.dagworks.io/concepts/state-persistence/) · [Temporal](https://temporal.io/blog/building-ai-agents-that-overcome-the-complexity-cliff)

**Methodology / standards**: [Fowler ES 2005](https://martinfowler.com/eaaDev/EventSourcing.html) · [A/A 2611.05650](https://arxiv.org/abs/2611.05650) · [CTA 2605.11946](https://arxiv.org/abs/2605.11946) · [Shepherd 2605.10913](https://arxiv.org/abs/2605.10913)

---

## Search limitations

- LangSmith's new docs domain `docs.langchain.com/langsmith/backtesting` returned 404; the citation is taken from the official Chinese mirror, and the canonical URL is pending re-check.
- Kitaru's site saying "no blended score" is in tension with its built-in deterministic evaluators; the comparison layer and the evaluation layer are distinct.
- That GitHub Agent HQ / Cursor / Linear / Devin have no historical task-set backtesting is a **negative conclusion** after exhaustive search, not absolute proof; no census of open-source repositories was done, and a smaller personal project might hit the conjunction.
