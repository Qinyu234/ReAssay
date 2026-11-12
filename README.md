# Reassay

更新 2026-11-12。工作系统实验环境（G1–G4）：[`docs/00-goal.md`](docs/00-goal.md)。

## 布局（`src/` + `data/`）

| 树 | 含义 |
|---|---|
| `src/` | Kernel · FS/SQL 指令 · 语言 compiler 预替换 · 用户布局；REUSE 旁侧 `*.reuse/`（[`src/REUSE.md`](src/REUSE.md)，含落地/契约状态） |
| `crates/` | `reassay-model` · `reassay-sql` |
| `data/fs/` | FS 工具 JSON（`tools/base`·`append`） |
| `data/sql/` | SQL schema |
| `docs/` | ADR；术语消歧见 [`docs/01-prd.md`](docs/01-prd.md) |
| `user/` | 运行期（gitignore）：`accounts/<id>/{profile,projects}` |
| `web/` | Assay/Edit/Brief/Session；设计快照 `web/design/go-static/`（git `d5f4cf9`） |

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

UI：三脸 + Session；`cargo run -p reassay-model -- ui` → `:8787`。桌面＝Tauri 脚手架 [`desktop/`](desktop/)（0035）；距可安装包见 [`ROADMAP.md`](ROADMAP.md) **D1–D3**。

## 开发

```bash
cargo test --workspace
powershell -File ./scripts/quality.ps1
cargo run -p reassay-model -- ui
```

文档 ≤4096B。索引 [`docs/README.md`](docs/README.md)。MIT。
