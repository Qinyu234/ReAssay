# `src/reassay/` — Python 包

**只有一套东西：`kernel/`。** 2026-10-26 的 v0.2 原型（`metronome` / `record` / `io_gate` /
`types` / `runners` / `sandbox` / `judgment`）连同它的 411 个测试一起删掉了（`fd0cfa9`）。

| 目录 | 是什么 | 测试 |
|---|---|---|
| [`kernel/`](kernel/README.md) | **唯一实现**：指令文本、心跳、授权、快照、台账、本地 HTTP、time travel | 317 |
| `__init__.py` | **空包**：所有入口按模块取，不重导出 | — |

```text
src/reassay/
├── __init__.py     空包（只写文档，不导名字）
└── kernel/         可运行的唯一内核
```

## 为什么删原型

- 它与 kernel 是**两套内核**，01 写明"不被复用"，两条路径从未接通；
- 唯一有独特能力的是 tick 语义——**已经搬进 `kernel/tick.py`**（起跳 / 落地，两次一组）；
- `EvidenceRuleMissing` 搬进了 `kernel/evidence.py`（语义核验"规则未定所以不判断"）；
- 删掉它顺带消掉一处冲突：原型 `runners.run_bash` 用 `shell=True`，与 01 §6.3 已定的
  "名义 bash、`shell=False`、只跑注册项"相反。

墓碑（曾经有什么、为什么不够）在 [05 §4.13](../../docs/05-module-map.md)。

入口：[`src/README.md`](../README.md) · [kernel](kernel/README.md) · [03 kernel 文档](../../docs/03-kernel.md) · [06 接口契约](../../docs/06-interface.md) · [01 需求](../../docs/01-requirements.md)。
