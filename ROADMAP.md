# Roadmap

更新 2026-11-09。**`go/` 是唯一活跃主干**：单 exe、无 npm、无 Python、无构建步骤。标准库为主；**唯一允许的非标准库依赖**是对象压缩 `github.com/klauspost/compress/zstd`（vendor 进 `go/vendor/`，见 04）。
上一代实现（Python 内核、TS 前端、Electron/Wails 桌面壳、脚本）冻结在 `archive/*.tar.gz`，取回方式见 [`archive/MANIFEST.md`](archive/MANIFEST.md)；v0.6 的旧路线图归档为 [`docs/archive/2026-11-08-roadmap-v0.6.md`](docs/archive/2026-11-08-roadmap-v0.6.md)（其中 138 个契约测试、v2 存储、`web/` `desktop/` 在库等描述均已失效）。

## 已实现

| 面 | 落点 | 判据 |
|---|---|---|
| 历史 | `store.go`：`format.json`（v3）+ `journal.jsonl`（逐行 `seq` + `prev` 哈希链）+ `objects/<sha256>`（**zstd 载荷**，寻址=明文哈希；裸对象仍可读） | 断链即 `Verify` 报错；重开回放得到同一个世界；`store_object_test.go` 钉压缩与兼容 |
| 世界 | `world_disk.go`：`-world` 就是一棵真实目录（默认 `<exe>/user/<project>/`）；递归导入、按 `.gitignore` 过滤、跳过隐藏名与非文本；提交的帧写穿到磁盘 | `write` 之后磁盘上确实变了；`delete_path` 真的删掉；磁盘上的外部改动让 `write` 报 `conflict` 而不是被覆盖；`read` / 重放仍只读记录下来的字节 |
| 执行 | 自由 `exec` 拒绝；合法路径 `compile "<script>"` → `process "<artifact>" [@timeout=…]`（`cap_compile.go` / `cap_process.go`）：制品内容寻址，Process 用固定解释器跑文件路径（非 `bash -c`），效应 `External` 入史 | 会跑的原子显式声明 `External`：帧由 `commitObserved` 落库；超时被杀并说明；没有根目录时拒绝 |
| 模块 | `module.go`：五个方法的契约（Name / Validate / Snapshot / Apply / Digest）；fs 是第一个模块；中心只调契约，不认 `path`、不碰磁盘、不构造逆元 | `module_test.go`：相同状态摘要相同、改一步摘要就变；中心文件里搜不到 `checkWorldPath` / `filepath.` / `os.` / `.Inverse(`；逆元文本由能力产生、执行器只记录 |
| 变更 | 每帧 `forward` / `backward` 两列 diff + `backward_cmd`（可重放的逆元指令文本）；只有 seed 与 checkpoint 存全量 | `inverse_test.go`：9 个会改世界的原子、15 个场景，逐条「跑正向 → 从记录里取逆元文本 → 解析成指令 → 再跑 → 世界逐字节回到原样」 |
| 文法 | `command.go`：指令文本 → 调用的唯一解析器，外加唯一的门 `Admit`（引号/转义/`@key=value`/`@manifest=<id>`），编辑器的 undo 也靠它把 `backward_cmd` 送回执行器 | 解析不回来即 `bad_instruction`；拼错的 flag 被拒而不是被忽略；能指定的版本只有该词已有的那些，且照常按版本授权；系统自己写出的逆元文本也要过同一道门 |
| 能力 | `cap_*.go` 19 个 impl（6 个观察 + 3 个 read 臂 + 9 个改世界 + exec）；`registry_persist.go` 23 个 manifest | 会改世界的能力必须在注册时声明逆元，缺则启动失败；指令文法统一（pure translate / exec / inverse） |
| 执行 | `exec.go`：resolve → authorize → 记指令 → 记许可 → 执行 → 记帧 → 记结论；`permit/deny/fail/ok/closed` 五态 | 拒绝也进历史；失败按指数退避 + equal jitter 重试（5 次上限），每次尝试单独记录 |
| 并发 | 单写者 actor（`Server.run`）：读投影 → 算 delta → 追加 | `concurrency_test.go` 24 路并发仍严格线性 |
| 时间 | `hlc.go`：`(物理纳秒, 计数)` 混合逻辑时钟，id 形如 `2026-11-07T12:57:11.123456789Z-0001` | 时钟回拨、重启、同纳秒都不倒序；顺序只由 `seq` 决定 |
| 投递 | `broker.go`：`queued / in_flight / settled` 三态由尝试链推导，没有存储的计数器 | `/v1/pending` 列出未收尾的投递；`/v1/pending/abandon` 是死信动作，写 `closed/interrupted` 并保留原调用身份 |
| 入口 | `POST /v1/commands`：一条指令或一批（`instructions`）。先整批过门（大小 / 控制字符 / 参数个数 / `@flag` 是否声明 / 路径是否越出世界），再按序执行，**第一条不成立就停**，已提交的保留、不补偿 | 不是指令 → 400 且不记录；拒绝 → 200 且已入史；`stopped_at` 点名停在哪一步；`GET /v1/commands`（或 `help`）给出注册表生成的词表 |
| 范围 | `Grant.Paths` 真正参与判定：`**` 为全世界，普通项是前缀；能力用 `Targets` 说明它会碰哪些键（move/copy 两个） | `scope_test.go`：越界即 `scope` 拒绝，移动的目标名也在检查范围内 |
| 回合 | `Journal.Seek`：找最近检查点，双向就近回放 | `/ui/step?i=N` 只读，不写历史 |
| AB | `backtest.go`：同 checkpoint、同输入、只换一个变量、两臂都跑、输出 diff、输入钉住、divergence 四类 | `reassay -smoke` 一次跑完；`claim` 拒绝 `selection` |
| 反事实重放 | `replay.go`：取检查点之后记录的指令，两臂（原样 / 换一句）各在临时 journal 上重跑，每句过门、每步比模块摘要 | `/v1/replay`；报告带 `module` 与三个摘要，`reproduced` 说明原样臂的摘要等于记录里的摘要，`first_divergence` 指认第一处不同；不写历史 |
| UI | 三张脸 Assay / Edit / Brief，Go + htmx，`go:embed` 进单 exe，零手写 JS | `-smoke`；`ui_test.go` 钉住设计 token |

规模：27 个生产文件 10,081 行；41 个测试文件 11,476 行；345 个测试函数 + 9 个 fuzz + 2 个 bench + 27 个变异体；语句覆盖 **90.5%**。全量验证：`bash go/quality.sh`（格式/vet → 契约测试 → 覆盖 → fuzz → 变异 + 环复杂度）。

## 已落地的切片（2026-11-08 晚，2026-11-09 合流）

方向：外部 agent 通过 fs 指令改 Reassay → 用注册的 `compile` / `process` 构建与测试 → 内核用回放 / AB 给出证据。模型调用在外部；本仓库只提供可回放的执行面与内核。

状态：`GET /v1/at/{seq}` 只读时间旅行查询；`Capability.Class`（internal / external）与外部实体 `AuthRef`（缺身份启动失败，`exec`=`local:exec`、`process`=`local:process`、`model`=`network:model`）；`GET /v1/externals` 列出注册外部实体；组合 / plan 骨架已删；Brief 的模型位不再是 stub，`GET /ui/brief/model` 报 scripted / Network 当前形态。compiler / model 已并入同一注册面（见下表），下一步是 Agent 三条收口。

## 产品缺口（P0 / P1）— 以 `docs/00-product.md` 为准

| 级 | 项 | 目标 | 状态 |
|---|---|---|---|
| P0 | 禁自由 exec/bash | 禁止指令即 shell；合法路径＝FS 注册脚本→注册指令→Compiler→Process 跑二进制 | 本轮：Exec 拒绝 |
| P1 | Compiler + Process | 注册指令 `compile` / `process`：制品内容寻址；进程受控跑、效应入史 | 本轮：脚本制品 + bash 文件路径（非 `-c`） |
| P0 | Registration 入史 | 用户注册/墓碑写入 journal（`kind=register`），可回放看见 | 本轮 |
| P0 | 用户版本可回测 | 用户注册的、带已知 `impl` 的原子能力进入 AB 臂表 | 本轮 |
| P1 | Registry 可逆空间 | 注册表有 Digest/历史，不只是旁路 `registry.json` | 本轮：journal 为源 + 启动重放 |
| P1 | Mock 从历史 | 从历史 run 的钉住输入生成实验输入（非统计选优） | 本轮：`GET /v1/mock?run=` |
| P1 | Assay 四能力面 | 去掉 Task/Policy 产品 chrome | 本轮 |
| P1 | Network event（含 Model） | 出站效应 = 注册事件入史；`model` = Network（`REASSAY_MODEL_URL`） | 本轮：`cap_model.go` + agent model planner |
| P1 | 最小 agent | scripted / model planner → 注册指令 → 同一执行器门；`POST /v1/agent/runs` | 本轮：`agent.go`；Brief 可投递 scripted |
| P0 | Agent 三条（FS 足够） | ①可开发 ②基础指令解析 ③GUI 连上——载体只用 Filesystem，先做顺 | 骨架有；下一步收口 |
| P1 | 命名实体实例 | 可登记 `fs1`/`fs2`/…；指令与 grant 可寻址 | 原则已裁；**实现顺延**（不挡 FS-only） |
| P2 | DB Module = PostgreSQL | 只 PG；同步入史；实例如 `pg1` | 设计已裁；**晚于 FS agent 三条** |
| P2 | 分发安全 / 迁移说明 | 见下方「离可分发」 | 未做 |

## 明确不做 / 工程台账

| 缺口 | 现状 |
|---|---|
| 组合 / plan | **已裁定不做**（2026-11-08） |
| fork / 分叉树 | **不做**；临时 `/v1/replay` 两臂 |
| 自由 exec / bash -c | **产品禁止**（见 00）；合法替代是 `compile` + `process`，不是补一个 argv 壳 |
| 多 DB 方言 / 独立 Model 平面 / 内核 local 总线 | **已裁定不做**（2026-11-09，见 spaces-v1）：DB=PG only；Model⊂Network event；Local=UI |
| 无名字的第二世界 | **不做**——扩展必须是注册实体（`fs2`），禁止旁路偷挂目录 |
| AB「缺口搜索」 | 对照表已有；Gap 见证 + 异步搜索晚做 |
| 订阅派发（Bus） | pending 有，无从 seq 拉的订阅者 |
| 外来报文适配 | 门只收本系统文法 |
| 第二个进程服务 | 单 exe；第二个服务晚做 |
| 读取鉴权 / H5 / H6 证明 | stub |
| `tool.fetch`（http） | 仍 declared-only；出站优先走 `model` Network event |
| 独立 Model 平面 | **不做**——`model@v1` 即 Network |

## 离可分发还有多远

能分发的最小形态已经在：`bash go/build.sh` → 单个 exe，`-smoke` 自检，`-read` 只读查看状态根。还差的是**分发本身**。

1. **许可**：`LICENSE` 是 MIT 2026 Qinyu234，根 `README.md` 同步为 MIT。
2. ~~版本~~：已加 `-version`，输出 `reassay 0.8.0-pre · format 3 · contract <12位> · built <HLC> · sha256 <前12位>`——时间是二进制自身的链接时间，哈希是它自身的字节，契约是它自己那份词表，都不能靠改常量伪造。`/v1/health` 给同名的五个字段。**`/v1` 不是兼容性承诺**（不会有 `/v2`）：线格式要断就升 `format`、换指纹、按名字拒绝，客户端和服务端同一个 exe 一起换。
3. ~~CI~~：已加 `.github/workflows/quality.yml` —— ubuntu + windows 两个平台，推/Pull Request 跑格式、vet、测试+覆盖、9 个 fuzz、构建与 `-smoke`；`-smoke` 那步还断言「并发线性」与「seed→回测」两条，变异体在 main 与手动触发时跑。
4. **跨平台**：Windows 上手工验过；ubuntu 由 CI 覆盖（测试、fuzz、构建、`-smoke` 都跑过），**没有手工验**。本工具链无 cgo，`-race` 跑不了，所以并发靠不变量而非竞态检测。
5. **不会误伤别人**：无鉴权，只能绑 `127.0.0.1`（默认如此）；`-addr` 可以改成公网，没有任何东西拦。
6. **状态迁移**：v2 → v3 是硬断（旧状态根一律 `ErrFormat`）。第一次公开发布前必须写进升级说明，否则第一批用户的 `.reassay-go` 会打不开。

判据：1–3 已完成；4–6 是「敢让人用」的成本。

## 文档

判据只写一处，其余引用不复制规则：

- `docs/00-product.md` 定位与价值排序
- `docs/01-requirements.md` 判据层（H/X/R）
- `docs/03-kernel.md` 内核现状真值
- `docs/specs/registry-capability-design.md` registry 语义权威
- `docs/specs/spaces-v1.md` 可逆空间第二批裁决（PG / Network event / Local=UI / Model=Network）
- `docs/09-eval-contract.md` 统计口径与已剪除的决定
- `docs/refactor/2026-11-07-agent-runtime-v1.md` v0.7 实施依据（部分已落地，见该文顶部状态表）
- `docs/README.md` 索引
