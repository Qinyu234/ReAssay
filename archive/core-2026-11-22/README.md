# 归档：2026-11-22 的 core 文档

这里是从 `core/` 移出的旧文档，**只作历史，不再维护**。

它们被移出的原因不是内容全错，而是：

- 与新的设计主线重复（总览、分层、服务、API、界面各有多份）；
- 把「现状快照」「决议记录」「设计规范」混在一个目录里，读者无法判断权威；
- 术语与边界前后不一致（例如 Context 的层次、Assay 的职责、指令数量）。

当前设计见 [`../../core/README.md`](../../core/README.md)。**不要从本目录引用
任何结论来支持当前设计**；需要旧背景时，把它当史料，不当规范。

| 旧文档 | 现在读 |
|---|---|
| `OVERVIEW.md` | `core/DESIGN.md` + `core/FILESYSTEM.md` |
| `DESIGN.md` / `README-core.md` | `core/DESIGN.md` / `core/README.md`（旧版留档） |
| `LAYERS.md` | `core/DESIGN.md` §0 |
| `COUPLING.md` | `go/README.md`「结构债」 |
| `GAPS.md` / `ASSESSMENT.md` / `NEXT.md` | `go/README.md` |
| `DECISIONS.md` | `core/DESIGN.md` §7 + 各规范 |
| `SERVICES.md` / `SETUP-API.md` | `core/MODELSERVER.md` + `core/API.md` |
| `SEMANTICS.md` | `core/FILESYSTEM.md` |
| `EFFECTS.md` | `core/TOOLS.md` |
| `GUI.md` | `core/UI.md` |
| `HOST-API.md` | `core/API.md` |
| `WIRE-SPEC.md` | `core/MODELSERVER.md` §6（差异表） |
| `IGNORE.md` / `SHELL.md` | 未进入当前设计；需要时再提 |
