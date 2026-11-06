# 冻结代码归档

冻结于 2026-11-07。以下是 `go/` 之前的上一代实现与实验脚本：**不参与构建、不是权威设计文档**。
活跃主干只有 `go/`；唯一权威设计是 `docs/specs/registry-capability-design.md`（§5.10）。

| 块 | 来源 | 文件数 | 包大小 | SHA256 |
|---|---|---|---|---|
| `python-kernel.tar.gz` | `src/`, `tests/`, `pyproject.toml`, `uv.lock` | 75 | 316 KiB | `3d7ad9b29db2cbe536bf6d41289f7bdfa03bd370e4a490d2519cf05b068fedf8` |
| `web-prototype.tar.gz` | `web/`（排除 `node_modules/`，含 `dist/`） | 75 | 418 KiB | `84a0d59cf4c1666106223331709be8616c297085a2df0303c838d1d1993c0d1c` |
| `desktop-prototype.tar.gz` | `desktop/`（排除 `node_modules/`、`dist/`、`.exe`） | 12 | 17 KiB | `bf9783295f73875efb5e8c76119fcb4fe3d342e7272503cce81723828bfd1693` |
| `dev-scripts.tar.gz` | `scripts/` | 13 | 17 KiB | `21a3cf9185153cacdda8dd454ae43c2ccaf42d066c06b062606f8ad56244414f` |

包内只有文件、无目录条目；`__pycache__` / `*.pyc` / `node_modules` / 构建产物 / `.exe` 未归档。
取回（仓库根执行）：`tar -xzf archive/<block>.tar.gz`，路径按原样还原。
校验：`sha256sum archive/*.tar.gz` 对照上表。

**不可变**：包一旦生成不再修改；后续变更只能新增块并追加本表一行，不覆盖已有包。
历史文档中指向 `src/` / `web/` / `tests/` 的相对链接在冻结后失效；取回对应块即恢复，或按冻结历史对待。
仓库根仍在但不属本归档的内容：`research/`（外部下载参考码）、`.venv/` 与各类缓存目录（均已 ignore）、`docs/`（自有 archive / research / specs 分层）、`ROADMAP.md`。
