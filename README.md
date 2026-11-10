# Reassay

更新 2026-11-10。

从空主干重建。旧代码、UI、接口与规格已从工作树移除；`ROADMAP.md` 按当前口径重建为执行入口。查旧内容用 git 历史，不新建归档。

## 当前目标

轻量、可控、可回溯的工作系统实验环境：自由构建、组合与比较不同工作方式。G1 A/B 优先、G2 够用可逆、G3 最小核心、G4 受控复用。唯一口径见 [`docs/00-goal.md`](docs/00-goal.md)，审计见 [`docs/10-goal-audit.md`](docs/10-goal-audit.md)。

## 文件导航

仓库分层，从运行引擎到参考端口到文档：

- `src/`：唯一运行引擎，零依赖 Rust CLI。模块：`main`(CLI 入口) / `instruction`(12 指令注册表、逆元、编解码) / `engine`(执行门、tombstone 对象库、verify 重放) / `fs_workspace`(子树解析、world 快照) / `monitor`(append-only 事件与重放校验) / `record`(记录链落盘) / `feature`(功能提取与全 12 动词执行)。
- `tools/`：py3 拦截式 shim（源码变换）+ go/ts/java/c 参考端口 + `desktop/`（Wails+htmx 骨架），见 [`tools/README.md`](tools/README.md)；Rust 才是运行引擎，其余仅作对照或桥。
- `docs/`：目标 / PRD / 审计 / 方案 / ADR。索引 [`docs/README.md`](docs/README.md)，执行入口 [`ROADMAP.md`](ROADMAP.md)。
- 根文件：`Cargo.toml`(零依赖) / `README.md`(本文件) / `ROADMAP.md` / `LICENSE`。

## 启动与开发

环境：Rust 工具链（cargo）。单机、零外部依赖。`src/` 是运行引擎，`tools/` 是同契约参考端口（CI 不编译）。

```bash
cargo build      # 开发构建
cargo test       # 30 项全绿
cargo run -- <cmd> <root> [...]
```

CLI 子命令见 `src/main.rs`：`init|list|records|verify|tools <root>`、`read|remove <root> <path>`、`undo <root> <seq>`、`write <root> <path> <content>`、`event <root> external|outbound <contract> <payload>`、`feature <root> <manifest>`。

改动提交走 git 常规流程（`git add` / `git commit`），由用户提交；不自动建归档。

桌面端：历史上 `desktop/` 曾有三轮桌面壳（Electron→Tauri→Wails v3），工作树已移除，仅存 git 历史；旧 HTML 预览页也随桌面壳一并移除。现以 **Wails + htmx（无 SSR）** 重建骨架于 `tools/desktop/`：Go 后端仅作 Rust `reassay` CLI 的 sidecar 桥（Rust 仍是引擎，不引入第二套指令逻辑），前端用 htmx 片段交换。构建：`cd tools/desktop && wails build`（先 `go install github.com/wailsapp/wails/v3/cmd/wails@latest`，并 vendor `frontend/htmx.min.js`）。Electron 为研究门控 fallback。详见 [`docs/adr/0013-desktop-shell.md`](docs/adr/0013-desktop-shell.md)。

## 文档

入口：[`docs/README.md`](docs/README.md)；执行顺序与三个 gate：[`ROADMAP.md`](ROADMAP.md)。

- [`docs/00-goal.md`](docs/00-goal.md)：唯一目标
- [`docs/01-prd.md`](docs/01-prd.md)：PRD、术语、三个评审 gate
- [`docs/02-stack-audit.md`](docs/02-stack-audit.md)：Go + htmx 审计
- [`docs/03-mcp-audit.md`](docs/03-mcp-audit.md)：MCP 对照，原语优先
- [`docs/04-subtree.md`](docs/04-subtree.md)：子树方案、风险与 P0 验收
- [`docs/05-feature-extraction.md`](docs/05-feature-extraction.md)：功能提取方案、风险与验收（全 12 指令已落地）
- [`docs/adr/README.md`](docs/adr/README.md)：ADR 索引
- [`docs/README.md`](docs/README.md)：索引与硬限制

**硬限制**：每篇活跃 Markdown ≤ 4096 字节（含 `ROADMAP.md`）；检查命令写在文档索引里。

## 状态

Rust 引擎已落地全部 12 条注册指令（8 可变 + 4 只读观测），含 tombstone 对象库与 append-only 重放校验；`cargo test` 30 项全绿。5 种语言参考端口（py3/go/ts/java/c）镜像同一契约。内部原语优先，MCP 只在边缘参照（ADR-0008）；工作区是被指认的子树（ADR-0009）。当前执行项与 gate 状态见 `ROADMAP.md`。闭环没跑通前，不恢复旧模块、不扩文档层级、不增加新能力。

## 许可证

MIT，见 [`LICENSE`](LICENSE)。
