# Reassay

更新 2026-11-11。工作系统实验环境（G1–G4）：[`docs/00-goal.md`](docs/00-goal.md)。

## 布局

- `src/`：零依赖核心（Engine / Log / FS 消息块 / 拦截式 bash MCP / trial / AB 夹具）
- `crates/reassay-model/`：model 边车（计价、greedy、HTTP）
- `docs/` · [`ROADMAP.md`](ROADMAP.md) · `scripts/quality.ps1`

## 开发

```bash
cargo test --workspace
powershell -File ./scripts/quality.ps1   # cov≥70% · CRAP Risk · fuzz · 变异击杀
cargo run -- init work
cargo run -- mcp-run work script.sm      # echo >/cat/rm/… → 可逆 FS
cargo run -p reassay-model -- catalog
```

MCP：bash 句法、拦截自实现；拒真 shell；无 sql/git/api 假动词。块路径 `ctx/<dialogue>/<seq>.<role>`。

文档 ≤4096B。索引 [`docs/README.md`](docs/README.md)。MIT。
