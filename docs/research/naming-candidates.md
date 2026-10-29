# 命名查重与候选（MyAgi 更名）

**版本：** 0.1
**日期：** 2026-10-29
**状态：** 检索记录 + 候选短名单；**已定名：reassay（用户 2026-10-29 确认）**，改名按 §6 执行
**上游：** 用户 2026-10-29 请求："MyAGI 作为暂名太 low，给出更合理 naming（例：Rehearsal、tabletop），注意 PyPI / GitHub / 商标注册查重，并把类似功能项目拉入考量。"

---

## 0. 结论摘要

1. **用户两个示例名都撞死**：`rehearsal`（PyPI 被 LAMDA 研究框架占用 + 两件美国活商标）、`tabletop`（PyPI 被占 + Berserk Games 有 "Tabletop Simulator" 商标）。
2. **语义方向保留，换成未被占的衍生词即可**。三族候选（彩排族 / 推演族 / 重来族）中，**彩排族的三全名（PyPI+GitHub+商标三空）最多**。（§8 已取代本节方向：现行推荐 `reassay`。）
3. **功能查重有一个真对手**：[kedge](https://github.com/nlj3/kedge)（Rust 确定性执行 harness：预览工具调用、逐步 journal、精确重放）与 04-design 的脊柱正面重叠，应拉入验证平面讨论（见 §4）。
4. **改名本身独立成立**：`MyAGI` 撞上 [Myagi](https://www.myagi.com)（零售培训平台，GitHub org 活跃），不只是"low"。
5. **用户 2026-10-29 更正：rehearsal 不准确**——彩排是"演出前练习"，而本项目跑的是**真实运行**，机制是**对照实验 + time travel**。正名见 §8。

---

## 1. 方法

| 检查面 | 查询方式 | 证据等级 |
|---|---|---|
| PyPI | `pypi.org/pypi/<name>/json` 与 `pypi.org/simple/<name>/`（2026-10-29 实时） | 一手（API） |
| GitHub 命名空间 | `api.github.com/users/<name>`、`search/repositories?q=<name>` | 一手（API） |
| 商标（美/欧/英） | web 检索 + 第三方聚合站（furm.com、corporationwiki、huski.ai）+ UK IPO 官方公报 | 二手，**定案前需复核** |
| 商标（中国） | **未查**——中国商标网为交互式查询，需专业渠道 | 未核对（见 §7） |
| 功能查重 | web 检索同名/同功能项目 | 一手（README/包元数据）+ 二手混合 |

> **诚实边界**：商标栏是**初步检索**，不是专业通关报告。选定 finalist 后应对其做一次 USPTO TSDR / EUIPO / 中国商标网的专业检索再注册。

---

## 2. MyAGI 本身的冲突

| 事实 | 来源 |
|---|---|
| `github.com/Myagi` 是活跃组织，简介"world's best training platform for retail sales associates"，指向 myagi.com | GitHub API，2026-10-29 |
| Myagi Ltd 为在营公司（零售培训 SaaS） | [getmyagi.com](https://www.getmyagi.com) |
| PyPI 上 `myagi` 反而**空着** | PyPI API（404） |
| `ohmyagi`（bemindlabs）、`MyAgent`（crabin，PI 分支）已占"My AGI"名字族 | GitHub |

**判定：无论选哪个新名，MyAGI 都不能留**——商业组织同名 + 名字族拥挤。

---

## 3. PyPI / GitHub / 商标 查重矩阵

> 候选来源：用户的 Rehearsal/tabletop 方向 + 剧场/桌游/电影/账本语义场扩展。全部在 2026-10-29 实时核过。

| 候选 | PyPI | GitHub 用户/组织 | GitHub 同名仓库 | 商标检索 | 判定 |
|---|---|---|---|---|---|
| myagi | ✅ 空 | ❌ Myagi 公司组织（活跃） | — | Myagi Ltd 在营 | ❌ |
| rehearsal | ❌ LAMDA 研究框架 v0.1.5（2026-05） | 休眠用户（2012） | — | 美商标×2（85862164、87349728）+ UK00915060734 | ❌ |
| tabletop | ❌ v0.0.1 占名包 | 休眠用户（2009） | — | "Tabletop Simulator"（Berserk Games） | ❌ |
| rehearse | ❌ 语音 agent 测试框架 v0.1.7（2026-01 活跃） | — | — | — | ❌ |
| rehearsal-kit | ❌ v0.1.3 | — | — | — | ❌ |
| groundhog / groundhogday | ❌ / ❌ | — | — | — | ❌ |
| daybook、annal、continuity、cuesheet、promptbook、curtaincall、dressrun、warmup、stagecraft、clapperboard、scripty、retake、dryrun、doover、reshoot、tableread、reprise、encore、palimpsest | ❌ 全部被占 | — | — | — | ❌ |
| taketwo | ✅ | 活跃用户（52 仓库） | — | Take-Two Interactive（游戏巨头） | ❌ |
| greenroom | ✅ | 休眠用户 | — | GREENROOM 98752371（2025 申请）+ Greenroom AI 产品在营 | ❌ |
| cuebook | ✅ | ❌ 活跃组织（Cuebook 数据公司） | — | — | ❌ |
| mulligan | ✅ | 休眠用户（2011，0 仓库） | unity-mulligan-renamer 594★；theelderbeever/mulligan 77★ 活跃；SML 调试器 | MULLIGAN 88824607；Mulligan's Eagle 高尔夫软件 | ⚠️ 可用但仓库空间拥挤 |
| dress-rehearsal | ✅ | ✅ 空 | 38 个零星仓库，无大项目 | DRESS REHEARSAL 73822371（服装类，1990）——类目不同、通用词 | ✅ |
| dressrehearsal | ✅ | 休眠用户（2018，0 仓库） | — | 同上 | ⚠️ |
| **techrehearsal** | ✅ | ✅ 空 | **0 个仓库** | 无 | ✅ |
| tech-rehearsal | ✅ | ✅ 空 | — | 无 | ✅ |
| **generalrehearsal** | ✅ | ✅ 空 | **0 个仓库** | 无 | ✅ |
| runthrough | ✅ | 休眠组织（RT，0 仓库） | 296 个零星仓库 | 无 | ✅ |
| papertech | ✅ | 休眠组织（2016） | — | **PT PAPER TECH（73659573，PAPERTECH, INC.）已注册** | ❌ |
| sitzprobe | ✅ | ✅ 空 | 1 个休眠仓库（Lightning 探针，13★，2019） | 无 | ✅（词冷僻） |
| secondtake | ✅ | 2026-08 新注册用户（1 仓库） | — | 未检出 | ⚠️ |
| takeback | ✅ | 休眠用户（2013） | — | "Take Back" 为政治运动泛用短语 | ⚠️ |
| drytech | ✅ | 休眠用户（2009） | — | **DRYTECH（76147960，Ericsson）+ DRYTECH 98517584** | ❌ |
| **reassay** | ✅ 空 | ✅ 空 | **0 个仓库** | 无（复合词，未检出） | ✅ |
| assay | ✅ 空 | 休眠组织（2016，3 仓库） | use-assay/Assay（Stellar 安全门，2026 活跃）；assayo 300★ | 无软件类命中；生物类目有 DYNEX ASSAY EDITOR 等 | ⚠️ 名好但仓库空间有活跃同名 |
| splice | ✅ 空 | ❌ Splice 组织（splice.com 音乐平台，67 仓库，活跃） | — | SPLICE 商标在案 | ❌ |
| essai | ❌ essAI（大小写同占） | 休眠组织（Essai AS） | — | — | ❌ |
| graft、crucible、cultivar、temper、tryout、kaizen、whatif、anneal、hone、fulcrum、titrate、tributary、manyworlds、everett、whetstone、aliquot | ❌ 全部被占 | — | — | — | ❌ |

**三全名（PyPI 空 + GitHub 命名空间空 + 商标未检出）共六个**：`techrehearsal`、`tech-rehearsal`、`generalrehearsal`、`sitzprobe`、`runthrough`（GitHub 组织休眠但可绕行）+ **§8 的 `reassay`**。本表的候选方向（剧场族）已被 §8 取代，保留作查重记录。

---

## 4. 功能查重：类似功能项目（拉入考量）

| 项目 | 是什么 | 与我们的重叠 | 来源 |
|---|---|---|---|
| **[kedge](https://github.com/nlj3/kedge)** | Rust 确定性执行 harness：工具调用前预览、逐步 journal、任意次精确重放 | **几乎就是 04-design 脊柱的 ②④**（fork 预览 + 重放不重算），还自带 `kedge-ledger` crate | GitHub README、docs.rs（一手） |
| [ai-agent-vcr](https://pypi.org/project/ai-agent-vcr/) | vcrpy 式 agent 重放（录制 wire 层重放） | ④重放（不重算）的现成实现 | PyPI v0.7.0 |
| [StateWeave](https://pypi.org/project/stateweave/) | agent 状态重放与溯源 | ④⑤的轻量实现 | PyPI v0.3.12 |
| [AgentOps Replay](https://ieeexplore.ieee.org/document/11465473) | 多 agent 合规监控与事件重放 | 观测面重放 | IEEE 论文 |
| [rehearse](https://pypi.org/project/rehearse/) | 语音 agent 测试框架（pytest 风格） | 验证面 | PyPI v0.1.7 |
| rehearsal（LAMDA） | "rehearsal learning"（AUF 决策任务）研究框架 | 无功能重叠，**纯撞名**（且该词在 ML 领域已被占用含义） | PyPI v0.1.5 |
| LangGraph time travel / Temporal replay | — | 已在 [time-travel-primitives.md](time-travel-primitives.md)、[durable-execution.md](durable-execution.md) 记录 | — |
| **[DSPy](https://pypi.org/project/dspy-ai/)** | "Programming—not prompting"：把 pipeline 当程序、对指标做编译级优化 | **定位最接近的同类**：优化循环（propose → evaluate → keep），但我们多"从任意历史点 fork + 全程记账 + 撤销" | PyPI v2.5.2 |
| [AB-Governance-Engine](https://github.com/artemxdata/AB-Governance-Engine) | 策略驱动的 A/B 测试决策引擎：治理信号 + 完整决策轨迹 | A/B 对比面 | GitHub |
| [SHEPHERD](https://export.arxiv.org/pdf/2605.10913) | 运行时基底："agent 与其环境**原子地一起 fork**"，形式化执行轨迹 | fork 语义几乎同句 | arXiv 2605.10913 |
| [WTB](https://pypi.org/project/wtb/) | Workflow Test Bench：agentic workflow 的测试台 | 评测面 | PyPI v0.2.4 |
| [Planarian](https://ar5iv.labs.arxiv.org/html/2609.35366) | 用 Statepoints 管理 agent 状态 | 状态快照面（04-design 已引其补偿日志） | arXiv 2609.35366 |

**判读**：kedge 是本次查重最重要发现——它证明"重放不重算"路线正被独立竞速，我们的差异点仍是 04-design 的**台账+授权+十步生长顺序**（多租户账本、Cedar、补偿），单进程重放并不构成设计推翻。它应作为验证平面（04-design §8）的对标物补一笔。

---

## 5. 候选短名单（三条路线）

> **2026-10-29 已取代**：本节三族（彩排/推演/重来）基于"rehearsal 语义"，已被用户否决（rehearsal 不准确）。现行推荐见 **§8（实验语义场，推荐 reassay）**。本节保留作查重记录。

### 路线一：彩排族（保留 Rehearsal 语义）

| 名字 | 语义 | 查重 | 备注 |
|---|---|---|---|
| **techrehearsal**（§8 前旧推荐） | 技术彩排：演员在场、逐条验证所有机制（cue/灯光/音效），**彩排的目的就是验证机制** | 三全空 | 与"机制默认抄成熟开源实现"逐字对应；重放不重算=没有演员也跑一遍机器。单词、无连字符、import 名 `techrehearsal` |
| generalrehearsal | 总彩排：开演前最后一遍完整排练 | 三全空 | 语义最好但 16 字符偏长 |
| dress-rehearsal | 带妆彩排 | PyPI+GitHub 空；商标为 1990 服装类旧标 | 连字符名（import `dress_rehearsal`） |
| runthrough | 连排 | 三全空（GitHub 组织休眠可绕行） | 最短，但语义偏弱 |

### 路线二：推演族（保留 Tabletop 语义）

| 名字 | 语义 | 查重 | 备注 |
|---|---|---|---|
| papertech | 纸面彩排：不开机，全组围桌把技术 cue 在纸面过一遍 | **商标已注册（PT PAPER TECH）→ 出局** | — |
| sitzprobe | 坐排：歌手+乐队首次完整过谱，不动舞台 | 三全空 | 词冷僻，中文用户拼读成本高 |
| mulligan | 高尔夫/牌局"重打一杆"：do-over | PyPI 空；仓库空间拥挤；有 MULLIGAN 商标 | 音形最好，但软件空间同名者多，搜索不可区分 |

### 路线三：重来族（time travel 语义）

| 名字 | 语义 | 查重 | 备注 |
|---|---|---|---|
| secondtake | 重拍第二条（电影术语） | PyPI 空；GitHub 用户 2026-08 新建 | 短语泛用 |
| takeback | 悔棋 / 收回 | PyPI 空；GitHub 休眠用户；政治运动短语泛用 | 与 ③撤销 对应，但品牌噪声大 |

---

## 6. 改名波及范围（工作区实测，与最终名字无关）

> 全仓 `(?i)myagi` 共 **431 处匹配**（grep 实测 2026-10-29）。按面分类：

| 面 | 位置 | 改名动作 |
|---|---|---|
| **PyPI 元数据** | `pyproject.toml`：`name = "myagi"`、description、authors、`packages = ["src/myagi"]`、mutmut paths | 改 4 处；**选定名字后第一时间注册 PyPI/GitHub 防抢注** |
| **Python 包** | `src/myagi/` 目录 + 全部 `from myagi...` import（tests 约 60 个文件） | 目录改名 + 全局 import 替换（机械替换，测试兜底） |
| **CLI 入口** | `python -m myagi.kernel.{cli,server,tui}`；`cli.py` 的 `prog="myagi-kernel"` | 三处入口 + prog 名 |
| **环境变量** | `MYAGI_TEST_PG_DSN`、`MYAGI_HTTP_LOG`、`MYAGI_STATE`、`MYAGI_PATHS`、`MYAGI_ROOT`；web 模板占位 `__MYAGI_TOKEN__`/`__MYAGI_CONTRACT__` | 7 个变量名 + 2 个模板占位；**旧名保留回退读，或接受破坏性迁移（发布前可接受）** |
| **持久化格式（兼容敏感）** | git commit trailer `MyAgi-Snapshot:`/`MyAgi-Snapshot-Data:`（`git_history.py`）、索引文件名 `myagi-commits.jsonl`、默认状态目录 `.myagi`、AppContainer 配置名 `MyAgi.Sandbox`、attestation `https://myagi.local/build/v1` + `builder_id="myagi.local"`、web meta 名 `myagi-token`/`myagi-contract` | **git trailer 已进历史**：`rebuild_index()` 需继续读旧 trailer 键（或明示放弃旧历史重扫）；`.myagi` 目录影响用户现有状态（本机存在真实状态）；AppContainer profile 需删旧建新 |
| **桌面壳** | `tauri.conf.json`：productName/identifier `dev.myagi.desktop`/title；`myagi-desktop.exe`；`desktop/package.json` name | 5 处 |
| **Web** | `web/package.json` name `myagi-web`、`index.html` title/brand、`api.ts` meta 选择器、`dist/` 构建产物 | 源 3 处 + 重新构建 dist |
| **文档（活文件）** | `docs/01/02/03/04`、`docs/README.md`、`src/README.md`、根 `README.md`、`docs/research/*` | 项目名替换；**`docs/archive/` 与 `docs/specs/` 冻结不动**（历史原文） |
| **脚本** | `scripts/`：`mutants/src/myagi` 路径、`myagi-wsl-venv`、survivors grep 模式 | 机械替换 |
| **skills** | `.dsh/skills/magi-*`：SKILL.md description 提及 "MyAgi"；**skill 前缀 `magi-` 本身**是暂名的衍生 | description 改；前缀是否跟随改名是**独立决定**（改前缀会伤 `skill` 工具的现用名，建议单列议题） |
| **测试** | 431 处中的测试引用（import、`workspace name="myagi"`、builder_id、trailer 断言） | 随包名机械替换，全量 pytest 验证 |

**顺序建议（选定名字后）**：①注册 PyPI/GitHub 名（防抢注）→ ②单 commit 改包名与 import → ③环境变量/状态目录加新名、旧名回退 → ④CLI/desktop/web → ⑤活文档 → ⑥全量测试 + mypy。**archive/specs 永不改。**

**已入库格式的兼容裁决（我的判断，待批准时确认）**：
- git trailer：**新名新键，`rebuild_index()` 同时读新旧两键**——违反"绝不静默替换"的是静默，双读是显式兼容，成本一行。
- `.myagi` 状态目录与 `MYAGI_*` 环境变量：发布前**破坏性切换**（只认新名），文档里写一行迁移说明即可；本机现有状态目录手工 rename 一次。

---

## 7. 未核对项

| 项 | 状态 |
|---|---|
| 中国商标网（CNIPA）对全部候选的检索 | **未做**（交互式站点），finalist 需专业检索 |
| USPTO TSDR 直接查询（本表商标经第三方聚合站） | 未做，finalist 需复核 |
| "TECH REHEARSAL" 检索中浮现的 WIPO 号 WO0000001840034 内容 | **待核**（UK IPO 页面有 Captcha，抓取 403）；techrehearsal 无同名软件商标命中，此号疑似无关条目 |
| 路由二商标补强结论（2026-10-29 第二轮检索） | **DRYTECH**（Ericsson 76147960 + 98517584）、**PT PAPER TECH**（73659573）已注册 → 两者出局，路线二只剩 sitzprobe/mulligan |
| reassay 单独商标检索（2026-10-29 第三轮） | **无注册命中**；唯一同类是 "ASSAY ON DEMAND"（86796459，复合标）；reassay 仅在生物/化学实验室语境作术语使用。软件类 9/42 干净（二手证据，注册前仍建议专业检索） |
| warmup 等占名包的活跃度/是否可交涉 | 未查 |
| `dress-rehearsal` 服装类旧标（73822371）是否已死 | 未确认（1989 申请，大概率死标，但需查 TSDR 状态） |
| kedge 的完整 README 与 `kedge-ledger` crate 细节 | 只读摘要，未读全 |

---

## 8. 正名：一句概括与实验语义场（2026-10-29 更正后）

### 8.1 用户更正

> "rehearsal 作为我的项目并不准确。"

**为什么准确不了**：彩排是**演出前的练习**，跑完不算数、不产生真实结果；本项目的运行**就是真实运行**，机制是**对照实验 + time travel**——每次运行全程记账，改动从历史任意点 fork 出来，与基线对比，赢了晋级、输了回滚。这更像**实验室**，不像剧场。

### 8.2 一句话概括（按此定名）

> **一台以可优化性为第一约束的实验机：agent 的每次运行全程记账、可指认、可回放、可撤销，任何策略改动都能从历史任意点 fork 一份、对着固定评测与基线对比，赢了晋级、输了回滚。**

### 8.3 新语义场查重结果（实验/检定/重测族）

| 名字 | PyPI | GitHub 命名空间 | GitHub 同名仓库 | 商标 | 判定 |
|---|---|---|---|---|---|
| **reassay** | ✅ 空 | ✅ 空 | **0 个仓库** | 未检出（第三轮专项检索：无同名注册；仅实验室术语用法如"reassay of hit compounds"） | ✅ 三全空 |
| assay | ✅ 空 | 休眠组织（2016） | 活跃同名（use-assay/Assay 区块链） | 无软件类命中 | ⚠️ |
| splice | ✅ 空 | ❌ Splice 音乐平台（活跃） | — | SPLICE 在案 | ❌ |
| essai | ❌ essAI 占 | 休眠组织 | — | — | ❌ |
| graft / crucible / cultivar / temper / tryout / kaizen / whatif / anneal / hone / fulcrum / titrate / tributary / manyworlds / everett / whetstone / aliquot | ❌ | — | — | — | ❌ |

### 8.4 推荐

**reassay**（re-assay，重新测定）：**✅ 2026-10-29 用户确认采用。**

- **语义逐字对应**：assay = 对照标准测定品质（固定评测+基线）；re- = 再来一次（time travel 的 fork/重放/重算/撤销都落在这个前缀上）。
- **三全空**：PyPI 空、GitHub 用户与仓库均空、商标未检出（复合词，天然弱显著性，注册软件类风险低）。
- **形态**：7 字符单词、无连字符、import 名 `reassay`、CLI 名 `reassay`；发音 "ree-ASS-ay"，中文语境可译"复测"。
- 与 kedge / DSPy / SHEPHERD 等同类项目**无名字面冲突**，且不与任何"彩排"词族纠缠。

**备选**：assay（更短更锐，但 GitHub 有活跃同名仓库 use-assay/Assay，搜索会被稀释）。
