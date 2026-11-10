# ROADMAP

更新 2026-11-10。执行顺序与 gate 状态唯一入口。目标见 [`docs/00-goal.md`](docs/00-goal.md)，术语与 gate 见 [`docs/01-prd.md`](docs/01-prd.md)。

## 当前目标

以 **swe-mini 的 agent 能力**为目标，在 FS 子树工作区实现功能；子树非整棵文件树（ADR-0009）；注册功能经提取，文件操作换指令，禁直接 bash（ADR-0010）。

## 三个 gate（硬门槛）

| gate | 输出物 | 本轮 |
|---|---|---|
| 需求评审 | 验收标准、优先级、排期结论 | 通过，见下 |
| 设计评审 | 方案/风险/工期/ADR | 通过，见 05 / ADR-0010 |
| 交付评审 | 测试验收结论、Bug 清单、回滚方案 | 有条件通过，见下 |

未通过不得进入下一阶段；设计评审无 ADR 视为方案未被记录。排期只写顺序与依赖，不写估时。

## 需求评审：SWE-mini 提取层（S0）

允许被注册的功能类别：

| 类别 | 允许值 |
|---|---|
| 语言工具链 | py3(uv) / rust / go / TypeScript / Java / C |
| 数据库 | sqlite / pgsql |

本轮只做「注册声明 → 提取 → 文件操作指令化 → 唯一执行门 → 记录链」；真实编译器与数据库进程不启动（外部效应，未过需求评审）。

验收标准：

1. 白名单外的 provider 与未知动词一律拒绝。
2. 声明含 `bash` / `sh -c` / `shell` / `exec` / `cmd` / `powershell` 等自由执行一律拒绝，且拒绝入链。
3. 提取出的可变操作全部变成注册指令，经唯一门执行、带逆元、入记录链；只读观测变成观测事件，零外发。
4. 先全量提取再执行；提取失败不得留下部分世界改动。
5. 功能执行后 `verify` 仍 `matched=true`；带外篡改 `matched=false`；`cargo test` 全绿。
6. 注册指令集已裁定采纳 Python `tools/fixed` + `tools/append`（ADR-0011）；Rust 引擎已实现全部 12 条指令（8 可变 + 4 只读），并附 5 种同契约参考端口（py3/go/ts/java/c，见 `tools/`）。

优先级：S0 提取层；S1 真实工具进程 + 外部事件 + 契约钉住；S2 A/B backtest；S3 形式化验证与极限负载标定。

排期结论：本轮只做 S0。**继承上一轮阻断**：04 的 Bug ①–④ 未关闭；本轮不依赖它们（不并发、不启动真实进程），重排期需用户裁定。S1–S3 不排期、不预写实现。

## 执行顺序

S0：需求评审 → 设计评审（05 + 风险清单 + ADR-0010）→ 实现（白名单 / 行协议 / shell 拒绝 / 指令化）→ 测试 → 冒烟 → 交付评审。

S1 起每项重走三个 gate；新增能力先过 A/B backtest（ADR-0005）。

## 交付评审：S0

- 验收：见 05 与 `cargo test`；冒烟覆盖白名单、shell 拒绝、指令链与零外发比对、带外篡改检测。
- 实现状态（2026-11-10）：全部 12 条指令已在 Rust 引擎落地（`src/` 各模块），含 tombstone 对象库；`cargo test` 30 项全绿。声明文件提取失败/成功均消费（不污染 verify）。另附 go/ts/java/c 参考端口与 py3 拦截式 shim。
- Bug 清单：继承 04 的 ①–④；新增 ⑤ 真实工具进程未接（S1）⑥ 能力增长未过 A/B backtest（ADR-0005）⑦ 源码变换提取已落地 py3 PoC（ADR-0012）；go/ts/java/c 待重构。
- 结论与回滚：S0 通过；未提交、未建归档；回滚＝git checkout 回到 S0 前提交。

## 边界

不新建归档；旧内容只从 git 历史查。保持 `Cargo.toml` 零依赖。不把未过 gate 的项写成进行中；没实现的东西不写成已完成；未决项保持未决。

## 新增能力（已设计，部分落地）

S0 后裁定两项新能力，均出 ADR：源码变换提取（ADR-0012，accepted）；桌面壳 Wails + htmx（ADR-0013，accepted）。落地：py3 端口已重构为拦截式 shim（`execute` 门 + `transform_source` 编译前替换，测试通过）；Wails 骨架落 `tools/desktop/`（Go 薄桥调 Rust CLI sidecar，htmx 无 SSR）。go/ts/java/c 待同类重构；桌面壳待 `wails build` 验证。
