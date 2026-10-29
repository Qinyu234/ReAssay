# `src/reassay/` — Python 包

两套东西并存，**不要混用**：

| 目录 | 是什么 | 测试 |
|---|---|---|
| [`kernel/`](kernel/README.md) | **kernel v1**：L6 接入、授权、快照、台账、HTTP、time travel | 287 |
| 本层其余模块 | **v0.2 原型**：metronome + I/O 文件 + 两段式记录 | 411 |

## kernel 与原型的关系

- `kernel/` 是 02 纵向切片与 04 步骤 1–6、8–10 的实现；
- 原型模块（`metronome.py` / `record.py` / `io_gate.py` / `types.py` / `judgment.py` 等）**不被 kernel 复用**，也暂不迁移；
- 原型的 tick 语义是“I/O 文件变了或时钟到点才走下一步”，它不是 kernel 的 scheduler；UI 里的“tick 时间线”是展示概念，先由 `/preview` 的 mock 承载。

```text
src/reassay/
├── kernel/         可运行的 v1 内核
├── metronome.py    原型节拍器（tick）
├── io_gate.py      原型 I/O 文件面
├── record.py       原型两段式记录
├── types.py        原型值类型
├── judgment.py     行为判定：只有拒绝
├── sandbox.py      原型第二层边界
└── runners.py      原型外部程序执行
```

入口：[`src/README.md`](../README.md) · [kernel](kernel/README.md) · [03 kernel 文档](../../docs/03-kernel.md) · [01 需求](../../docs/01-requirements.md)。
