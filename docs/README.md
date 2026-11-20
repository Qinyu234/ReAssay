# Docs index

2026-11-19. Read three files: [`00-goal`](00-goal.md) (why) · [`02-priority`](02-priority.md) + [`ROADMAP`](../ROADMAP.md) (what/progress) · [`contract`](contract.md) (mechanism). Rules in [`requirements/`](requirements/README.md). Dev/test need [`features`](detail/features.md); desktop see [`views`](views.md).

## Responsibility split

| Content type | Home | Elsewhere |
|---|---|---|
| Goals/constraints/non-goals | [`00-goal`](00-goal.md) | others |
| Spec sentences (what to do) | [`requirements/`](requirements/README.md) · [`P table`](requirements/project.md) · [`R table`](requirements/features.md) | any ordinary doc |
| Feature ordering | [`02-priority`](02-priority.md) | ADR/contract/features |
| Progress/gate | [`ROADMAP`](../ROADMAP.md) | others |
| Mechanism and contract | [`contract`](contract.md) | ADR keeps decisions + pointers |
| Implementation base: feature wiki + graph / BUILD·REUSE·STOP / modules | [`features/`](features/README.md) · [`features-build-reuse`](detail/features-build-reuse.md) · [`features-modules`](detail/features-modules.md) | ordering, ADR, progress |
| ES+CQRS mapping / banned words / borrow·lend | [`reference-es.md`](detail/reference-es.md) | `contract.md`, ADR |
| Term disambiguation | [`01-prd.md`](detail/01-prd.md) §Terms | above wins |
| Open items/gaps | [`open-questions`](detail/open-questions.md) | ADR/contract/02 |
| BUILD/REUSE decision plan | [`decision-plan-build-reuse`](detail/decision-plan-build-reuse.md) | sneaking decisions |
| Per-language verification toolkit | [`lang-verify-toolkit.md`](detail/lang-verify-toolkit.md) · [`min-work-scenario.md`](detail/min-work-scenario.md) | sneaking F15/executor |
| Ciphertext/secrets (NT-inspired) | [`secrets-kernel.md`](detail/secrets-kernel.md) | sneaking wire code |
| 5×2 language fixtures | [`fixtures/lang-tasks/`](../fixtures/lang-tasks/) | mixed C ABI |
| Three-block seam emits/records | [`seam-three-blocks.md`](detail/seam-three-blocks.md) | sneaking A/B unfreeze |
| Three views + desktop basis | [`views.md`](views.md) · [`desktop`](../desktop/README.md) | UI is no chain truth |
| UI reference features / audit | [`ui-reference-features`](research/ui-reference-features.md) · [`ui-feature-audit`](research/ui-feature-audit.md) | scheduling, sneaking conflicts |
| Desktop gap inventory | [`desktop-gap.md`](archive/desktop-gap.md) | inventory only |
| UI user preferences | [`ui-user-preferences.md`](detail/ui-user-preferences.md) | views keeps mechanism only |
| Modern frontend (MWG) | [`ui-modern-web.md`](detail/ui-modern-web.md) · [`skill`](../.agents/skills/modern-web-guidance/) | user preference, `contract.md` |
| Decisions (after the fact) | [`adr/README.md`](adr/README.md) | scheduling, mechanism |
| Evaluation criteria | [`12-evaluation-criteria.md`](detail/12-evaluation-criteria.md) | — |
| Entities and interaction | [`05-entities.md`](detail/05-entities.md) | — |
| Tool surface/command set | [`06-tools.md`](detail/06-tools.md) · [`03-fs-command-map.md`](detail/03-fs-command-map.md) | — |
| Per-command list (sole source) | [`data/commands.json`](data/commands.json) | any Markdown |
| Implementation and gates | [`04-implementation-notes`](archive/04-implementation-notes.md) · [`04b-evidence-and-gates`](detail/04b-evidence-and-gates.md) | — |
| Research archive (external, not decisions) | [`research/`](research/) · [`04c-memory-survey.md`](archive/04c-memory-survey.md) | `contract.md`, scheduling |

This page owns rules [P01][P02][P03][P04][P05][P06][P13]: active-doc size, links, ADR references, feature-page shape, verb/git-table agreement, and "active docs describe and point only". The §Responsibility split table anchors those rules; no separate rule prose—prose rules have no executor and `active_docs_cite_requirements` cannot read them.

Quality gate: [`check.ps1`](../scripts/check.ps1).

## Authority chain

Decision order in [`adr/README.md`](adr/README.md); **the sole mechanism truth is [`contract.md`](contract.md)**; the ADR chain shows only sequence and corrections.
