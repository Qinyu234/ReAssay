# research/ — 参考代码库

**更新：** 2026-10-29

> **这些代码库是作为参考下载的，不是基线，不参与构建。**
>
> 用户 2026-10-25：**"我只是参照了 PI 的设计和语言，具体还是我自己的设计为主。"**

**关键原则**：**参考库只出现在"我们从中参照了什么"的位置，不出现在"我们的结构是什么"的位置。**

对照调研（不克隆进本目录）：[PenguinHarness](../docs/research/penguin-harness.md) — Trace/三接口/审批；不搬 Electron/TS 运行时。

---

## 三个代码库

| 目录 | 规模 | 形态 | 参照什么 |
|---|---|---|---|
| [pi-docs/pi-mono/](pi-docs/pi-mono/) | 139 文件 / 2.2 MB | **文档**（非源码） | 九条接缝、durable 的不可变条目、env 的进程契约、codemode 的导入表 |
| [cordis/](cordis/) | 154 文件 / 0.6 MB | 完整仓库（含 `.git`） | 可逆副作用；**可优化单元是实例，不是模块** |
| [mini-swe-agent/](mini-swe-agent/) | 221 文件 / 1.5 MB | 完整仓库（含 `.git`） | **最小形态的下限**——少到什么程度还能工作 |

---

## 各自的包结构（注意：这是它们的，不是我们的）

**`pi-docs/pi-mono/packages/`**：`agent` `ai` `chord` `codemode` `coding-agent` `durable` `env` `evals` `mcp` `telemetry` `tui`

**`cordis/packages/`**：`core` `create` `group` `hmr` `include` `loader` `logger-console` `timer`

**`mini-swe-agent/src/minisweagent/`**：`agents` `models` `environments` `run` `utils`

> **曾经犯过的错**：把这几个包的层次拼成"我们的结构"（Scion → `durable` → `chord` 三层）。**已作废。**
> **我们的模块划分见** [`docs/02-architecture.md`](../docs/02-architecture.md)。

---

## 已读 / 未读

| 代码库 | 已读 | 未读 |
|---|---|---|
| Pi | `agent/README`、`durable/README` + `spec.md`（部分）、`chord/docs/spec.md`、`env/docs/protocol.md`、`codemode/README`、`coding-agent/docs/how-pi-works.md` | `durable/spec.md` §3–9、`chord/docs/guide.md`、`env/docs/semantics.md` |
| Cordis | `core` 的 context/fiber/service/registry/reflect/events/utils、`include` 的 patch/journal | — |
| mini-swe-agent | 已读 | — |

**读到的结论见** [`docs/research/external-practice.md`](../docs/research/external-practice.md)。

---

## 两条使用规则

1. **标证据等级**——一手（官方规范/源码）vs 二手（技术剖析）。
2. **过期即改**——外部事实会过期，发现矛盾时先改我们的文档，不迁就参考库。

---

## 说明

本目录**不入版本库**（见根目录 `.gitignore`）。它们是外部下载物，不是本项目的产物。
