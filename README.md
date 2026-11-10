# Reassay

更新 2026-11-11。

## 当前目标

轻量、可控、可回溯的工作系统实验环境：自由构建、组合与比较不同工作方式。G1 A/B 优先、G2 够用可逆、G3 最小核心、G4 受控复用。唯一口径见 [`docs/00-goal.md`](docs/00-goal.md)。

## 文件导航

- `src/`：零依赖 Rust CLI。`main`(入口) / `trial`(两臂比较) / `fs_workspace`(子树读取) / `engine` / `instruction` / `monitor` / `record`（后四个停止演进，见 ADR-0015）。
- `docs/`：目标 / PRD / 评价标准 / 调研 / ADR。索引 [`docs/README.md`](docs/README.md)，执行入口 [`ROADMAP.md`](ROADMAP.md)。
- 根文件：`Cargo.toml`(零依赖) / `README.md` / `ROADMAP.md` / `LICENSE`。

## 启动与开发

环境：Rust 工具链（cargo），单机、零外部依赖。

```bash
cargo build
cargo test
cargo run -- trial <left> <right>
```

CLI 子命令见 `src/main.rs`。改动走 git 常规流程（`git add` / `git commit`）。

## 文档

入口 [`docs/README.md`](docs/README.md)；目标 [`docs/00-goal.md`](docs/00-goal.md)；评价标准 [`docs/12-evaluation-criteria.md`](docs/12-evaluation-criteria.md)；决定 [`docs/adr/README.md`](docs/adr/README.md)。

**硬限制**：每篇活跃 Markdown ≤ 4096 字节，检查命令写在文档索引里。

## 状态

build / reuse 决定见 [`docs/adr/0015-build-or-reuse.md`](docs/adr/0015-build-or-reuse.md)：现有 12 指令引擎停止演进，新工作只在两臂比较线上继续。删除优先；删除前的快照为 `270c9df`。

## 许可证

MIT，见 [`LICENSE`](LICENSE)。
