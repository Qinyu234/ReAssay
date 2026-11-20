# CNL adoption difficulties and trade-offs

Updated 2026-11-17. **External research archive; not a decision, not scheduled.** [`cnl-and-formal-methods.md`](cnl-and-formal-methods.md) answers "what CNL is"; this document answers "where adoption hurts and what you trade for it". Mechanism: [`../detail/contract-grammar.md`](../detail/contract-grammar.md) §2 and [`../contract.md`](../contract.md) §10; open items: [`../detail/open-questions.md`](../detail/open-questions.md) group I. Evidence levels: primary = specification/paper/official page; secondary = blog/paraphrase.

## 1. Six groups of difficulties

| # | Difficulty | Evidence (level) | Where it bears on this repo |
|---|---|---|---|
| D1 Thin effectiveness evidence | Boeing-funded CLAW'96: SE **has no unified compliance standard**; benefits appear only in more complex programs; writing time and translatability into Chinese show **no significant difference**; "whether SE beats good non-SE writing" is **still open** | Secondary ([Semantic Anchors](https://llm-coding.github.io/Semantic-Anchors/anchor/simplified-technical-english) paraphrasing CLAW'96) | "Lower audit cost" is not established as fact; relevant in-repo shapes are F13 zero score / F07 missing list, and the threshold question is registered as I9 |
| D2 Compliance cannot be fully machine-checked | Boeing checker in use since 1990; the official text states *no checker can guarantee full compliance*; ASD/STEMG does not endorse "fully compliant" | Secondary (same as above) | The checker is only a **floor**; the shape/content boundary it meets is [`contract-grammar`](../detail/contract-grammar.md) §2 (F08 grammar layer, domain validation beyond it) |
| D3 Adoption cost is real | Disborg 2007: about **+20% writing time**, but qualitative, small sample, commissioned by a vendor | Secondary (same as above), the source states its own limits | Right direction, non-transferable number; it is not registered as an in-repo parameter (no threshold/score: I9) |
| D4 The lexicon is a long-lived asset | STE: the lexicon and rule set are revised every 2–4 years (size and rule counts: companion §2); Issue 9 added no new rules yet changed 31 rules + 555 entries. Kuhn 2014 and the ACM 2025 SLR (133 papers) find the lexicon weak, cross-domain rewriting, and most work lacking validation | Spec numbers secondary; Kuhn/SLR primary | Dictionary/grammar are living assets; who bears that cost is I2/I6 |
| D5 Expressiveness vs. decidability | Too strict cannot express complex ideas; too loose degrades back to natural language; lexicon-versus-timing conflicts block real scenarios | Secondary ([wikiprompt](https://www.wikiprompt.org/wiki/controlled-natural-language), [probsee](https://probsee.com/p/Controlled_natural_language) citing Kuhn 2014) | The side this repo took is [`I11`](../detail/open-questions.md) (borrow the semantic skeleton, not maximal expressiveness) |
| D6 Strict compliance hits other goals | Strict STE harms search **findability** | Secondary (Semantic Anchors citing TechScribe) | Object-scope narrowing for "CNL-ize output" is [`I1`](../detail/open-questions.md) |

## 2. FRET/FRETISH: the human gates on the formalization path

NASA FRET is closer to this repo's "declaration → provable proposition" (pipeline: [`fret-pipeline.md`](fret-pipeline.md)). The difficulty is not writing but that every stage needs a human to bridge it (secondary, [SpecVerify](https://tomesphere.com/paper/2507.04857); ③ corroborated by NASA's primary [Ten Problems](https://ntrs.nasa.gov/api/citations/20200002241/downloads/20200002241.pdf)):

① NL→FRETISH manual conversion, which introduces human error; ② abstract variables→system variables manual mapping; ③ historical dependency / structural constraints / optimization / event counting cannot be expressed and are worked around with auxiliary variables; ④ FRET→Lustre→CoCoSim→Simulink→Kind2, manual at every stage.

NASA LaRC (primary, [link](https://shemesh.larc.nasa.gov/fm/fm-techtrans.html)): adoption requires **a significant philosophical change**, driven by paired demonstration rather than issuing standards; benefits concentrate on the hardest problems where traditional methods fail.

> Corresponding here: the four gates map to open-questions **A1/A2/I3/I4**. Where the check sits is [`contract-grammar`](../detail/contract-grammar.md) §2's; "the chain is the trace" is registered as I4.

## 3. Trade-off comparison

| Gained | Paid | Where it is registered |
|---|---|---|
| Less ambiguity | Lexicon maintenance + ~+20% writing time | Scope of the payment → I1 / I8 |
| Machine-checkable shape | Only a floor (D2) | F08/F07 shape; gate question → I9 |
| Declaration→provable proposition | Four human gates (§2) | Borrow scope → I2; chain-prefix check → [`contract-grammar`](../detail/contract-grammar.md) §2 |
| Cheaper cross-language translation | Retrofit triggers re-verification | Not applicable in-repo (single machine, no multi-language release) |
| Decidability | Exceptions/timing hard to write, cross-domain rewriting | Side already chosen → [`I11`](../detail/open-questions.md) |

## 4. Boundaries

Touches no decision: the A/B freeze, [`0017`](../adr/0017-ab-target.md)'s three prohibitions, [`0038`](../adr/0038-delete-render-layer.md)'s STOP and [`0045`](../adr/0045-projection-first.md)'s prerequisite are as recorded in those pages and ordered only in [`02-priority.md`](../02-priority.md); **does not resolve G1**; sets no threshold, computes no score, introduces no dependency; for what CNL is see the companion document, for open items [`open-questions`](../detail/open-questions.md) group I.
