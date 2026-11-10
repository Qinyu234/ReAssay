# 同定位系统与方向（2026-11-10）

**这份答什么**：外面已经把「agent 可重放」做到哪一步、我们真正的位置在哪、下一步该做什么。
**判据对齐**：[00](../00-product.md) 的定位与 MVP 硬指标、[01](../01-requirements.md) 的 H1 / H3 / H6。
**证据规则**：沿用 [README](README.md) 的「一手 / 二手 / 未验证」；每条外部事实带日期。

---

## 结论（先看这四条）

1. **「能重放、能分叉」已经商品化**。四层里每一层都有人做，且都做到了「好用」：观测平台、重放调试器、durable execution、沙箱 fork。把 Reassay 做成其中任何一个的平替，是必输的打法。
2. **「可核验的比较」没有被占住**。现有系统要么给你看得见的 trace（人来判断），要么给你字节一致的 replay（证明没变），要么给你恢复语义（保证不重跑）。**没有一家把「同一检查点、只换一个变量、两臂逐步比世界、差异归因到第一处」当成契约来交付。**这正是我们已有的东西。
3. **我们最大的证据缺口是归因本身没被证伪过**。别人的归因靠统计（flip-rate + 置信区间）并且用注入故障自证；我们的归因是结构性的（首个摘要不一致的步），但只有单例 swap 测试，没有「已知根因 → 命中率」的验证。**没有这一步，"归因"只是主张。**
4. **最大的商业风险是接入成本，不是技术**。竞品都寄生在 Python 框架的 SDK 缝里，用户不改 agent 就能接；我们要求调用方改成发注册指令，且门只收本系统文法。没有入口适配，平台只能给自己用。

---

## 一、项目现状（合并后）

单 exe，Go 标准库为主（唯一 vendored 依赖：zstd），`go:embed` 三张脸。31 个生产文件 10,083 行；46 个测试文件 10,984 行。

| 已成立 | 位置 |
|---|---|
| 指令文本是唯一入口，一道门（`Admit`），契约指纹 | `command.go`；`GET /v1/commands` |
| 每步 resolve → authorize → 记指令 → 记许可 → 执行 → 记帧 → 记结论 | `exec.go` |
| append-only journal + 逐行 `prev` 哈希链 + 只读 `Verify` | `store.go` |
| 帧 = `forward` / `backward` 两列；逆元是同一文法的指令文本 | `store.go`；`inverse_test.go` |
| 反事实重放：检查点 + 其后指令，最多换一句，两臂逐步比模块摘要 | `replay.go`；`POST /v1/replay` |
| 只读时间旅行投影 / 外部实体清单 / 能力分级 | `GET /v1/at/{seq}`、`GET /v1/externals`、`Capability.Class` |
| 禁自由 exec：FS 脚本 → `compile` → 制品 → `process` | `cap_compile.go`、`cap_process.go` |
| 最小 agent（scripted / model planner）走同一道门 | `agent.go`；`POST /v1/agent/runs` |
| 投递三态由尝试链推导 | `broker.go`、`/v1/pending` |

| 未成立（照实写） | 现状 |
|---|---|
| MVP 硬指标里的「fork」 | 是**临时重放**（跑完即弃、不写历史），不是可继续写的分支。README 已加注，但这个词与竞品的 fork 语义撞车 |
| 归因的可证伪性 | 只有 `replay_test.go` 的单例 swap；无注入故障语料、无命中率、无负对照 |
| 接入面 | 门只收本系统文法；没有「外来 trace / 报文 → 指令行」的适配层 |
| H5 / H6 / X-14 | H5 是 stub；H6 只有 `Verify`，无「不存在绕过路径」的测试；X-14 反向（冲突直接回发起方） |
| 多实体 | 单 `fs` 世界；`fs1`/`fs2` 只有原则，没有表 |

---

## 二、同定位系统：四层

### 第 1 层｜录制/重放调试器（重放对象＝LLM / 工具字节）

这一年最拥挤的一层，且已经细分成「记录 → 重放 → 分叉 → 归因」的完整链条。

| 系统 | 日期 | 做到什么 | 停在哪 |
|---|---|---|---|
| **tracefork** 1.0.0 | 2026-10-29 | 在 provider HTTP 缝把每次调用 tee 进内容寻址 tape；sha256 逐请求校验，replay 是「证出来的」不是「声称的」；任意步换入别的应答后同 agent 前进；按 flip-rate + Wilson 区间排序 blame；`validate` 用 5 类已知根因注入，top-1 = 1.00，负对照 0.00；`bench` 竞争根因 10/11 | 重放的是**字节**，不是世界；没有授权、没有逆元；归因是统计的，不是结构的 |
| **kinescope** | 2026-10-10 | 记录「非确定性前沿」（LLM、工具、时钟、RNG/UUID、检索）；任意 run 确定性重放；任意步 fork 后**恢复实时** | 同上；fork 出去的分支靠 live 重跑 |
| **causal-agent-replay** | 2026-11-02 | 干预一步再前进，用「改它能改结果、改后面不能」定位因果点 | 单一方法，无状态语义 |
| **langgraph-replay** | 2026-11-01 | 单个 SQLite 存全部历史；替换记录下来的 LLM + 工具应答；零 API 调用重执行；路由变了就指出分叉点 | 绑定 LangGraph；重放对象仍是调用 |
| **timewarp-llm** | 2026-10-14 | 给 agent 框架加事件溯源日志 + 确定性重放 + REPL 逐步调试与 what-if | 同上 |
| **AgentCheck** | 2026-10-29 | 把 MCP server 变成干预面：记录真实工具应答，12 类故障注入扰动，命中缓存的重放、之后转 live | 工具面，不是状态面 |
| **AgentDesk** | 2026-07-17 | 失败 run → 可点、可重放的证据包；失败步重放**保留**原始失败事件 | 证据展示为主 |
| **AgenTracer**（ICLR 2026） | 2026 | 反事实重放 + 程序化故障注入造标注集，训 8B 失败追踪模型；指出 SOTA 大模型做归因准确率 <10% | 训练法，不是运行时 |

**读法**：这一层已经把「内容寻址、字节一致、任意步 fork、注入验证」全部做完，而且都开源、都便宜。**谁再做一层 tape + fork 的 UI，没有增量。**

### 第 2 层｜观测与评测平台（重放对象＝几乎无，只看不跑）

Langfuse / LangSmith / Braintrust / Arize Phoenix / AgentOps / Maxim / Helicone（对照页与选型文 2026-06 ~ 2026-11-08，二手）。
共同形态：trace 采集 + prompt 版本 + 数据集 + 实验（在**数据集**上重跑，不是重放记录）+ 成本与告警。
学术侧在推可移植契约（**ECP**，arXiv 2608.19263，2026）：把「输出、工具调用、可审计上下文」做成 JSON-RPC 暴露，供各框架统一判分——仍是 WIP。
**读法**：卖的是「人看得见 + 团队协作」，不是「比较结果可核验」。

### 第 3 层｜durable execution（重放对象＝状态机 history，承诺＝恢复）

Temporal（2026-10-15 官方定位：agent 之下的可靠性层）、Restate（Series A 2000 万美元，2026-09-30）、DBOS、Inngest、Trigger.dev（二手综述 2026-10-12）。
它们的「replay」是为**恢复**：崩溃后从 history 重放到最后一个完成步，副作用靠幂等与 exactly-once 兜。
关键旁证：**《Resume Means Resume》**（arXiv 2608.03836，2026）给 checkpoint / interrupt / resume 定了六条性质（prefix continuation、effect exactly-once、**fork determinism**、checkpoint validity、consume-once、recovery determinism），实测 LangGraph 1.2.9 违反 fork determinism、SIGKILL 后重跑已记录的工作，CrewAI 1.15.2 重跑已完成的副作用方法，**五个框架没有两个共享同一份 conformance profile**。
**读法**：这是「重放语义」第一次被写成可机械检查的清单，而现有实现普遍不合格。**这是我们最该借的势。**

### 第 4 层｜沙箱快照与 fork（重放对象＝整机内存 + 盘，承诺＝状态可复制）

E2B（snapshot / fork，2026-07-23、08-03）、Daytona（persistence / fork + fork lineage，2026-10-26）、Modal、Morph（选型文 2026-08-04、2026-10-20，二手）。
它们把「fork 一个世界」做成基础设施：原地快照整机状态，新沙箱从该快照起跑，原沙箱不受影响。
**读法**：fork 的能力在它们那里是**免费的副产品**；但它们给你一个状态，不给你「这一步该不该发生、能不能撤、差异归到哪一步」。

---

## 三、我们真正的位置

横轴＝重放粒度的语义层级；纵轴＝给出的承诺强度（看见 → 恢复 → 可核验的比较）。

```mermaid
flowchart TB
    subgraph SEE["承诺：人看得见"]
        L1["重放调试器<br/>tracefork · kinescope<br/>langgraph-replay · timewarp<br/>对象＝LLM/工具字节"]
        L2["观测与评测平台<br/>Langfuse · LangSmith<br/>Braintrust · Phoenix<br/>对象＝trace"]
    end
    subgraph REC["承诺：状态能恢复"]
        L3["durable execution<br/>Temporal · Restate<br/>DBOS · Inngest<br/>对象＝状态机 history"]
        L4["沙箱 fork<br/>E2B · Daytona · Modal<br/>对象＝整机内存+盘"]
    end
    R["ReAssay<br/>对象＝受管指令 + 世界摘要<br/>承诺＝授权/逆元/首个差异可核验"]
    SEE --> X1["差异：靠人判断"]
    REC --> X2["差异：不回答「换工具会不会更好」"]
    R --> Y["唯一交付物：<br/>同检查点 · 只换一个变量 · 两臂比世界<br/>归因到首处 · 拒绝选优"]
```

| 维度 | 竞品典型 | Reassay |
|---|---|---|
| 重放什么 | LLM 请求/响应字节；或整机内存 | **注册指令序列 + 世界（文件表）摘要** |
| 一致的保证 | 逐请求 sha256；或恢复语义 | **每步过门 + 模块 `Digest` 逐步比较 + 首个差异指认** |
| 每步的资格 | 无授权概念 | **grant = 能力 + 版本 + 时间段 + 路径范围，默认拒绝** |
| 每步的逆 | 无 | **注册时声明逆元，且是同一文法指令文本，重放要重新过门** |
| fork | 分支状态 / VM 快照 | **临时两臂重放；跑完即弃、不写历史** |
| 结论 | 统计 flip-rate + CI；或人看 | **只给 `attribution`，`selection` 直接拒绝** |
| 证据链 | OTel / trace 存储 | **append-only journal + `prev` 哈希链 + 独立 `Verify`** |

**可防御性来自三处，且都不是「更快的重放」**：① 每步有资格（授权）；② 每步可撤（逆元是同一文法的指令）；③ 比较是配对且指认的（首个差异 + 拒绝选优）。这三条同时成立，才叫「证据」，否则只是「日志 + 重放」。

**已商品化、不要进场的三处**：trace 面板与 LLM tape、provider / 框架适配的 SDK 广度、VM 级快照 fork。

---

## 四、方向

### 动作 1｜把「归因」变成可证伪的（先做，最便宜）

别人给归因配了考场，我们没有。按他们同一套办法给自己出题：

- 固定一组已知根因的失败语料（至少：写错路径、换错版本、越界被拒、顺序错、输入陈旧），每条只在一处出错；
- 跑 `/v1/replay` 与 `/v1/backtests`，检查 `first_divergence` 是否**正好**指向那一处（top-1）；
- 加负对照：不该有差异的语料，第二个臂摘要必须相同（差异率必须 0）；
- 结果写进 ROADMAP，作为对外可引用的数字。

判据对齐：H1（证据独立于产生它的执行）、H3（状态可指认）。**这一条不做，其余都只是主张。**

### 动作 2｜借 conformance 的势，把「重放语义」做成对外主张

arXiv 2608.03836 证明了「五个框架没有两个共享同一份 resume/fork 语义」。我们恰好把它当纪律写进了内核（journal 单线、`seq` 唯一序、帧双列、逆元重过门、CAS `Base`）。

- 把六条性质翻成一页可跑的测试（能过的写 PASS，过不了的写 KNOWN-GAP，不藏）；
- 同一套测试对 LangGraph / CrewAI 的公开行为做对照（只作对照，不抄结构，遵守 [README](README.md) 的 X-8）；
- 对外一句话：「重放语义可以被机械检查，我们公开自己的分数」。

这比「又一个 time-travel debugger」更难被替代，也更符合 00 的「诚实定位」。

### 动作 3｜补入口适配，否则没有第二个用户

门只收本系统文法是对的（`Admit` 是唯一的门，不另开壳层特权）。缺的是**外面进来的一次执行怎么变成指令行**：

- 一次性导入：把现有 trace 里的 LLM / 工具事件映射成注册指令序列（`compile` / `process` / `model` 已经能承接外部效应）；
- 导入后就地变成「可重放的世界」，不承诺语义等价，只承诺「从此这条线可被重放与比较」；
- 明确写进文档：导入是**单向的入口**，不是第二套方言。

### 顺带一句：把「fork」这个词换掉

README / 00 都注明「fork 是临时重放」，但竞品的 fork 是持久分支（LangGraph）或 VM 快照（E2B / Daytona）。同一个词、三套语义，评审时最先被挑。建议对外统一叫 **replay arm / 反事实两臂**，`fork` 只留在内部讨论。

### 不做（保持既有裁决）

- 不做 trace viewer / LLM tape 赛道（第 1 层已商品化）；
- 不做 provider、框架 SDK 的广度竞争；
- 不恢复统计选优层（09 已剪除）；
- 不提前做 PG Module、多实体 `fs1/fs2`（04 已顺延，且不挡 FS-only）；
- 不做独立 Model 平面（Model ⊂ Network event）。

### 两个风险（照实写）

1. **接入成本**：要求调用方改自己的 agent 是最大的漏斗损失；动作 3 是唯一解。
2. **单人 + 单机**：10k 行、无 CI 之外的托管、无鉴权只能绑 `127.0.0.1`。分发前必须补「状态迁移说明」（`format` 硬断已存在），否则第一批用户的旧状态根会打不开。

---

## 五、证据与等级

| 事实 | 来源 | 日期 | 等级 |
|---|---|---|---|
| tracefork 的 tape / 校验 / fork / blame / validate 1.00 / bench 10/11 | PyPI 项目页 | 2026-10-29 | 一手（发布者自述） |
| kinescope / causal-agent-replay / langgraph-replay / timewarp-llm 的能力 | PyPI 项目页 | 2026-10 ~ 11 | 一手（发布者自述） |
| AgentCheck 的 MCP 干预面、12 类故障 | arXiv 2607.11098 | 2026-10-29 | 一手（论文） |
| AgenTracer 归因准确率 <10% 的现状陈述 | ICLR 2026 论文 | 2026 | 一手 |
| 六条并发/重放性质与五个框架的实测违反 | arXiv 2608.03836 | 2026 | 一手 |
| ECP 的可移植评测契约（WIP） | arXiv 2608.19263 | 2026 | 一手（自述 WIP） |
| E2B / Daytona 的 snapshot、fork、fork lineage | 官方文档 | 2026-07-23 / 08-03 / 10-26 | 一手 |
| Temporal / Restate / DBOS / Inngest 的定位与分工 | 官方页 + 综述 | 2026-09 ~ 10 | 二手 |
| Langfuse / LangSmith / Braintrust / Phoenix / AgentOps / Maxim 的能力对比 | 厂商对照页 + 选型文 | 2026-06 ~ 11-08 | 二手（厂商自述，有立场） |

未验证：各家的「确定性」在并发、跨主机、真实 SIGKILL 下是否仍成立——只有 2608.03836 做过这类实测，其余均为发布者自述。
