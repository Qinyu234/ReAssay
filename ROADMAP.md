# Roadmap

更新 2026-11-05。**以 Go 重写、快速开发为主**。Python 实现、前端与 138 个契约测试冻结为语义参考，不删除、不再维护；`go/` 是唯一活跃主干。

## 主干：三个界面，按此顺序

| # | 阶段 | 完成判据 |
|---|---|---|
| 1 | **Assay（优先）** | 基础 AB 测试可跑：同 checkpoint、同输入、只换一个变量、两臂都跑、输出 diff；输入钉住；不可复现显式报出；`claim` 拒绝 `selection` —— **已完成**，见下 |
| 2 | **Edit（VS Code 形态）** | 打开 / 编辑 / 保存；每次保存 = 一条可指认的新快照；手势编译成指令文本 |
| 3 | **Brief** | 最小委派界面 |

差异化只有 Assay，所以先做它。Edit 负责产生历史，Brief 最后。

## 实现约束

| 项 | 处置 |
|---|---|
| 界面 | 只有 Edit / Brief / Assay；其余脸与 legacy 台退场 |
| 内核 | 指令文本进、执行记录出；不新增第二套方言或写入口 |
| time travel | **只读回放**：给 snapshot id 看那一帧的文件与事件，不产生拍、不写世界 |
| 搜索 / 回滚 / 撤销 / 从历史继续写 | 追加功能，后置 |
| 统计选优 / PASS / 多 seed / CIEL | 不做。架构只提供**基础 AB 测试**，不给结论 |
| 本地优先 | 工程约束，不强调、不作为差异化 |
| 读取鉴权 / 机密带（H5 / H6） | **留空 stub**，显式标注，不假装已实现 |
| 出网 | 当前确无出网操作；不写成硬判据 |
| 数据可带走 | 工程事实：快照与记录有版本号、可独立读出；不写进价值排序 |
| 交付 | 单 exe / 一条命令，运行时依赖最少 |

## 阶段 1 现状（2026-11-05 完成）

`go/` 共 9 个文件、约 2,000 行（含注释），纯标准库，单 exe + `go:embed` UI，`bash go/build.sh` 构建。

| 要求的四块 | 落点 | 怎么验 |
|---|---|---|
| **F4 输入钉住** | `backtest.go` 的 `InputSet.Origin` + `Mode.Origin()`；`PinnedInputs` 只从事实臂记录取，`World.Acquire` 只现取 | `Origin` 与 `Mode` 不符即 `mixed_input`；`-smoke` 两模式各跑一次 |
| **F8 不可复现显式报出** | `Backtest.reproduce()` 逐条查四种 `Divergence`：`world_drift` / `output_mismatch` / `missing_input` / `missing_recorded_output` | replay 一旦有差异：`reproducibility=diverged`、`conclusion` 为空、`warning` 写明不归因 |
| **持久化 + 格式版本号** | `store.go`：`format.json`（`format_version`）+ `journal.jsonl`（每行自带 `v`/`kind`）+ `objects/<sha256>` | `reassay -read <state>` 只用 `encoding/json` 读，不启动运行时 |
| **变体表** | `variants.go`：代码常量闭表 `read@1` / `read@2` / `read@3` | 表外名字 → `unknown_variant`；HTTP 只收名字，不收实现 |

阶段 1 的完成判据（同 checkpoint / 同输入 / 只换一个变量 / 两臂都跑 / 输出 diff / 输入钉住 / 不可复现报出 / `claim` 拒绝 `selection`）由 `reassay -smoke` 一次跑完，任一不成立即非零退出。

三处刻意的取舍：

- **replay 的事实臂不重跑**：它直接沿用记录里的产出，报告里 `executed=false` 是明示，不是遗漏。
- **explore 不声称可复现**：`reproducibility` 是三态，explore 落到 `not_claimed`——把它写成 `true` 等于在一件没检查的事情上点头。
- **H5 / H6 是显式 stub**：`stub.go` 里那两条会出现在 `/v1/health`，`H5Redact` 一律报错而不是原样返回。

## UI 栈（全 Go）

**Go + htmx**：没有 TypeScript、没有 npm、没有构建步骤。htmx 2.0.11（0BSD，许可证见 `go/static/htmx.LICENSE`）vendored 在 `go/static/htmx.min.js`，随 `go:embed` 进单 exe。服务端 `html/template` 只渲染 `report` / `state` / `step` 片段，`hx-post` / `hx-get` 做异步局部交换，`hx-boost` 管三张脸导航；零手写 JS。

- **Assay**：三栏 composition —— 左 checkpoint chain / 闭变体表 / stubs，中只读逐步回放 + 配对测试 + 报告，右状态 inspector。
- **只读逐步回放**：`/ui/step?i=N` 返回片段；`STEP i / N`、`CHANGED PATHS`（与父帧按 blob id 真实比较）、`EVIDENCE`（该帧的 run / grant / conclusion）、scrubber（◀ ▶ / range / step strip / ←→ 键）。全部是 htmx 异步片段交换，**不写历史**。
- **Edit / Brief**：明确标注阶段 2 / 3 的占位页，不假装已实现。

当前只有 1 帧快照是**真实状态**：历史由阶段 2 的 Edit（每次保存一拍）产生，不为了填满时间轴造假数据。

**视觉设计系统是既有资产，不是随手写 CSS**：唯一来源是 `docs/design/assets/tokens/tokens.json`（2026-11-02 验收，light-first warm paper、signal 深青绿 `#0E6B5C`、禁紫/靛渐变、禁 chrome 用 pill），组件参考 `web/src/assay/style.css` 与 `docs/design/prototypes/assay.html`。`go/static/style.css` 是这套系统在 Go + htmx 下的移植，改用系统字体栈以免单 exe 依赖 CDN。改动视觉前先读 token；`go/ui_test.go:TestUIHonoursDesignSystem` 钉住不该退化的 token。

**旧三张脸前端没有丢**：完整 TS 实现在 `web/src/{assay,edit,brief}/` 与 `web/src/style.css`，成品截图在 `.screenshots/{assay,edit,brief,picker}.png`（2026-11-03/04），是上述 composition 与逐步回放的参照。`.trae-html-share-packages/docs/design-space.html.zip` 与 `docs/design-space.html` 是更早的**设计空间文档页**（深色、中文），不是三张脸界面；`docs/design/assets/` 是验收过的 token 设计包。

桌面壳已从 Electron 换成 **Wails v3**（`desktop/wails/`，独立 Go module、18MB exe；Windows WebView2、无 CGO / npm）。`web/`（TS）、旧 Electron 文件与 Python `src/` 冻结保留，**不删除、不再维护**；交付与验证只走 `bash go/build.sh` / `bash scripts/go_quality.sh`，桌面版另走 `bash desktop/wails/build.sh`，均不依赖 Node / npm / uv。

## 分支细节

- `docs/00-product.md` 保留定位、用户、价值排序、MVP 硬指标与「犹豫时问一句」；演进路线以本文件为准。
- `docs/09-eval-contract.md` 记统计层为何剪除；基础 AB 测试的边界见本文件阶段 1。
- `src/reassay/`、`web/`、`tests/` 冻结保留，**不删除**；等 Go 侧覆盖到同等能力再决定处置。
- 测试由另一路协作方维护，均不碰主代码：`go/contract_test.go`（不变量）、`go/fuzz_test.go`（5 个原生 fuzz）、`go/http_test.go`（10 个 HTTP 黑盒）。验证入口：`bash scripts/go_quality.sh`（契约 + fuzz + 9 个变异体 + CC 报告）、`bash go/build.sh`（测试门禁 + 单 exe）。已实测：`-smoke` 全通过、真实进程 HTTP 全端点、`-read` 纯 JSON 读取、`go:embed` UI 在 exe 内。
