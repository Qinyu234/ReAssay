# Reassay

更新 2026-11-13。工作系统实验环境（G1–G4）：[`docs/00-goal.md`](docs/00-goal.md)。**现在在做什么：[`docs/02-priority.md`](docs/02-priority.md)。**

## 唯一的尺子

**可逆性优先；在这个前提下，bash 能力尽量还原；目前只做 FS 相关命令。** 任一操作答不出正逆配对就拒在入口，不为"像 bash"让步。在它满足之前，别的功能都是噪声。

## 布局（`src/` + `data/`）

| 树 | 含义 |
|---|---|
| `src/` | Kernel · FS/SQL 指令 · 语言 compiler 预替换 · 用户布局；REUSE 旁侧 `*.reuse/`（[`src/REUSE.md`](src/REUSE.md)，含落地/契约状态） |
| `crates/` | `reassay-model` · `reassay-sql`（冻结） |
| `data/fs/` | FS 工具 JSON（`tools/base`·`append`） |
| `data/sql/` | SQL schema |
| `docs/` | 目标/优先级/评价/ADR；索引 [`docs/README.md`](docs/README.md) |
| `user/` | 运行期（gitignore）：`accounts/<id>/{profile,projects}` |

## 三层（0031 / 0033）

| 层 | 含义 |
|---|---|
| **Kernel** | 工作区状态变化的统一控制与验证 |
| **Protected** | **FS · SQL**（基元）+ **语言 compiler 预替换适配器**；Full |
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

\* `pre_substitute`：源→FS/SQL；**仅 rust** 挂 `rustc`/`runbin`；go/py/ts 落源 + `external_run` event。Engine 主路径经 Kernel 门+Bus/HLC（0030）。

Kernel 验收：forward/backward 重构 · 篡改后复原失败 · `copy_workspace_at(seq)`。

Euler_6：k=6；4032 步；profile 非保护区。

UI、桌面壳、设计稿已删（2026-11-13）：无可比实验结果之前，渲染层不构成主干能力。

## 开发

```bash
cargo test --workspace
powershell -File ./scripts/quality.ps1
```

两臂实验（同一 bash 面脚本，不另设夹具语法）：

```bash
reassay agent <left-root> arm.sh
reassay agent <right-root> arm.sh
reassay trial <left-root> <right-root>
```

文档 ≤4096B。索引 [`docs/README.md`](docs/README.md)。MIT。
