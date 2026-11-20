# ReAssay

一个面向个人的开发环境：**把承诺当第一等公民**。模型在里面干活，每一笔写到文件或 SQL 的动作都进同一份可撤销的历史；被拒绝的请求不是异常，而是记录下来的一条事实。

先自己用，再开源。严肃开发和 vibe 都用得上。

**读这一篇就够：[`docs/00-intent.md`](docs/00-intent.md)。** 它是承诺的唯一入口；其余是证据。

## 要什么

- **更底层的控制**：撤销、重放、拒绝，落在 FS 与 SQL 的写这一层，而不是编辑器里的一个 undo 栈。
- **基于承诺开发**：先说守得住什么，再写代码；每条承诺都有判据，判据必须会失败。
- **模型是作者，不是旁路**：模型的工具集就是内核的写入口，所以它做的每一步都能撤回。
- **先个人，后开源**：单人单机是起点；能不能被别人用，由承诺决定，不由路线图决定。

## 不要什么

不做 IDE 竞品，不做 Agent 框架，不做插件生态，不做协作平台，不做多设备。具体见 [意图 §6](docs/00-intent.md)。

## 现在是什么状态

**文档，没有实现。** 2026-11-20 擦除了全部代码，完整实现保留在 git tag **`pre-erase`**（commit `93312b1`），可随时取回，但不打算维护。

重写从终端开始，用 Claude Code / Cursor，按承诺表（C1–C6）重来。

## 文档怎么读

| 想知道 | 去哪 |
|---|---|
| 这东西要什么、守什么承诺 | [`docs/00-intent.md`](docs/00-intent.md) |
| 规则明细（31 R + 17 P） | [`docs/requirements/`](docs/requirements/README.md) |
| 为什么这么决定 | [`docs/adr/`](docs/adr/README.md) |
| 机制真相 | [`docs/contract.md`](docs/contract.md) |
| 未定的事 | [`docs/detail/open-questions.md`](docs/detail/open-questions.md) |
| 被擦除前的实现说明 | [`docs/archive/provenance/`](docs/archive/provenance/) |

冲突时以 [`docs/00-intent.md`](docs/00-intent.md) 为准。

MIT.
