# F24 Design spec

| 依赖 | 相关 |
|---|---|
| F20、F01 | [`requirements/README.md`](../requirements/README.md) |

## 能力 · Capability

A project has its own requirement set, without editing the repository's documentation and
recompiling: at design time you write one FRETish sentence directly, and the kernel splits it into
four parts on the spot (scope / condition / component / behaviour); vague modals (`should` / "as far
as possible" …) and a missing final full stop are refused outright. An accepted sentence enters the
chain as a `spec/1` record, numbered `S01`…, replayable and diffable.

The acceptance criterion does not go into the sentence — it is the sentence itself: a sentence that
cannot be split cannot be written into the chain.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: `When a file is written, the kernel shall log a record.` → enters the chain, and `specs()` reads that sentence back.
- **Negative ②**: starts with `should` / no `shall` / two `shall` / does not end with a full stop → refused, and no record is written.
- **Negative ③**: the same sentence written twice → refused (duplication is not extra safety).
- **Positive ④**: rewrite the sentence after it entered the chain → the old one stays, and the new one gets another `S` number (history is not rewritten).

需求：[R24](../requirements/features.md)
