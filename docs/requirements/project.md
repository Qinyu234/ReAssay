# Project-layer requirements (P table)

2026-11-19. **Every rule in the active documents is here, one FRETish sentence per row.** Active documents have only two kinds of sentences left: descriptive sentences,
and sentences pointing here (`[P##]`/`[R##]`). This rule itself is P13.

Division of labor with [`features.md`](features.md): the R table says what the **runtime** should do (component `kernel`/`interface`,
most with monitors); the P table says what the **artifacts and process** should do (component `project` = the document, table, and gate subsystem,
whose executors are tests). The two tables share the same sentence form, the same vocabulary, and the same parser; the ID prefixes are separate.

Column reading is the same as the R table; only the `Feature` column changes meaning: for a P row this column is **the document that owns this rule**.
So the two ends point at each other: table → document (this column), document → table (the `[P##]` in the document). If either end breaks, it goes red.

| ID | 需求（FRETish） | 组件 | 范围 | 时序 | V&V | Feature | 代码 | 见证 |
|---|---|---|---|---|---|---|---|---|
| P01 | When an active document is written, the project shall keep it under four kilobytes. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::active_docs_stay_under_four_kilobytes | tests/doc_code.rs |
| P02 | When a document links to a file, the project shall keep the link resolvable. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::docs_links_resolve | tests/doc_code.rs |
| P03 | When a document cites a decision, the project shall keep the cited decision present. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::adr_references_exist | tests/doc_code.rs |
| P04 | When a feature page is written, the project shall give it a capability section and a falsifiable acceptance section. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::feature_wiki_is_a_checked_graph | tests/doc_code.rs |
| P05 | When a script verb is documented, the project shall keep the parser and the verb table in agreement. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::commands_table_matches_the_parser | tests/doc_code.rs |
| P06 | When a git subcommand is documented, the project shall keep the admitting code in agreement. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::git_table_matches_the_admitting_code | tests/doc_code.rs |
| P07 | When a requirement is written, the project shall parse it into four fields. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/requirements_fret.rs::every_requirement_parses_into_the_fret_fields | tests/requirements_fret.rs |
| P08 | When requirement ids are assigned, the project shall keep the ids unique and contiguous. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/requirements_fret.rs::requirement_ids_are_unique_and_contiguous | tests/requirements_fret.rs |
| P09 | When a requirement sentence changes, the project shall regenerate the semantics file byte by byte. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/requirements_fret.rs::semantics_are_derived_and_the_file_matches | tests/requirements_fret.rs |
| P10 | When a requirement is monitored, the project shall pair it with exactly one monitor. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/requirements_fret.rs::every_monitored_requirement_has_exactly_one_monitor | tests/requirements_fret.rs |
| P11 | When a requirement is written, the project shall name an existing feature page, a code symbol, and a test. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/requirements_fret.rs::every_requirement_points_at_existing_feature_code_and_test | tests/requirements_fret.rs |
| P12 | When a requirement set changes, the project shall mark the recorded check stale. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/requirements_fret.rs::the_ledger_records_object_level_verdicts_and_detects_staleness | tests/requirements_fret.rs |
| P13 | When an active document states a rule, the project shall cite a requirement id. | project | When | 不变式 | 测试 | docs/README.md | tests/doc_code.rs::active_docs_cite_requirements | tests/doc_code.rs |
| P14 | While the kernel builds, the kernel shall depend on no external crate. | kernel | While | 不变式 | 测试 | docs/00-goal.md | tests/scope.rs::no_external_crate | tests/scope.rs |
| P15 | While fixtures are kept, the project shall not include a C or C++ translation unit. | project | While | 不变式 | 测试 | docs/00-goal.md | tests/scope.rs::no_c_cpp_translation_unit | tests/scope.rs |
| P16 | When a feature page is written, the project shall cite its requirement id. | project | When | 不变式 | 测试 | docs/features/README.md | tests/doc_code.rs::every_feature_page_cites_its_requirement | tests/doc_code.rs |
| P17 | When a project requirement is written, the project shall name a test that exists. | project | When | 不变式 | 测试 | docs/requirements/README.md | tests/doc_code.rs::project_rows_name_existing_tests | tests/doc_code.rs |

## Three boundaries that P rows cannot prove about themselves

- **P13 is a meta-rule**: it does not prove that any P row is correct, only that "the rules are all in the table". Judging correctness is still up to review and ADRs.
- **P14/P15 are scope constraints**, not capabilities: they only falsify "one more dependency / one more translation unit", not prove sufficiency.
- **All P rows are `测试`, none has a monitor**: they describe the shape of the repository itself, while a monitor's input is session evidence (`Evidence`),
  and the session cannot see "how big this document is". So P rows deliberately stay out of the ten in `req check`, and `req status` coverage counts only R rows.
