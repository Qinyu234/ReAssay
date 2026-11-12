# Reassay

更新 2026-11-12。工作系统实验环境（G1–G4）：[`docs/00-goal.md`](docs/00-goal.md)。

## 布局（`src/` + `data/`）

| 树 | 含义 |
|---|---|
| `src/` | Kernel · FS/SQL 指令 · 四语言 compiler 预替换 · 用户布局 |
| `crates/` | `reassay-model` · `reassay-sql` |
| `data/fs/` | FS 工具 JSON（`tools/base`·`append`） |
| `data/sql/` | SQL schema |
| `docs/` | ADR |
| `user/` | 运行期（gitignore）：账户 · 工作区 · session |

## 三层（0031 / 0033）

| 层 | 含义 |
|---|---|
| **Kernel** | 工作区状态变化的统一控制与验证 |
| **Protected** | **FS · SQL** + **compiler.{rust,go,py,ts}**（文件/SQL **预替换**→安全指令）；Full Contract |
| **External** | **Emitter · Listener**；Event Only（event 必，log 按需） |

```
Kernel — Registry/Auth/HLC · Event/Reversibility · Validation/TimeTravel
         |
  +------+------+
  |             |
Protected    External
 FS·SQL      Emitter·Listener
 compilers*  
 Full          Event Only
```

\* `pre_substitute`：源文件（+可选 SQL）先换成 FS/SQL 叶子；rust 再挂 `rustc`/`runbin`。

Kernel 基础验收：forward/backward 指令重构 · 篡改后复原失败 · `copy_workspace_at(seq)` 时间点复制。

元注册 [`0030`](docs/adr/0030-kernel-meta-registry.md) · 分区 [`0033`](docs/adr/0033-kernel-zones-registry.md) · 复用边界 [`0032`](docs/adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md)。

## 开发

```bash
cargo test --workspace
powershell -File ./scripts/quality.ps1
cargo run -p reassay-model -- tools-list
```

文档 ≤4096B。索引 [`docs/README.md`](docs/README.md)。MIT。
