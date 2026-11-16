# 调研归档：Warp Factories 与 A/B·backtest 路径（v3 结论版）

> **历史调研归档，不再更新**。当前口径以 [`00-goal.md`](../00-goal.md)、[`adr/0045-projection-first.md`](../adr/0045-projection-first.md) 为准；检索日 2026-11-14；归档 2026-11-15。证据等级：**A**＝一手（arXiv / GitHub / 官方文档 / 项目内代码与 ADR）；**B**＝可信二手（具名独立媒体、实测横评）；**C**＝存疑（内容农场、性能自述、一手不可验证、未落地提案）。中间点分叉在投影通过冷启动续跑验收前冻结、尚未落地，不作为已具能力。

---

## 结论

按 **A/B·backtest 路径**轴：Warp Factories 与 ReAssay 骨架**同构且更成熟**——两者都走「历史 run → 固定起点 → 换配置重放 → 比较」，Warp 已把这条路径工程化并闭环交付（git rehydrate、schema 化起点固定、任务集自动生成、矩阵运行、结果不可变、写回生产）。但四项**相反**：

| 维度 | Warp Factories | ReAssay |
|---|---|---|
| 观察值 | 打分 / pareto / router | 首差 `(path, Option<bytes>)` + verify matched、零分数 |
| 输出动作 | Overall recommendation / 自动写回 router / self-improvement PR | 三禁（不评分 / 不判胜负 / 不自动选优），输出即差异 |
| 重放方式 | 整段 `from initial state` / `original state` | 前缀匹配后**中间点分叉** |
| 事件文法 | 固定 `factory.yaml` / `suite.yaml`（`v1alpha1` 拒未知键） | 可从零替换 |

Warp 自认边界（A 级）：[WarpBench](https://www.warp.dev/factories/benchmarks/warpbench)「our benchmarks **only support retroactive measurements** of quality」；「A second improvement we are **exploring** is **A/B testing**」；[self-improvement loops](https://warp.dev/blog/agent-self-improving-software-factories)「... **don't provide true A/B testing** of different configurations」。按 Warp 自己的口径，它未交付配对 A/B；全部措辞是整段 `from initial state` 重跑，中间点分叉只在另一子系统（Conversation Forking，交互式上下文，不进 benchmark、不产两臂 diff）。

---

## 真正同定位一支：replay 路径比较（非 trace→dataset→score）

| 产品 | 锚点 | 性质 |
|---|---|---|
| [Kitaru (ZenML)](https://docs.zenml.io/kitaru/core-concepts/replay) | **no verdict / no blended score**；unchanged replay＝**faithful baseline**；fork＝「exactly one thing different」；`OUTPUTS IDENTICAL 84/90 → 6 diverged` | Apache-2.0、活跃；但「Replays re-run the agent from the top，no partial mid-run cut point」，绑定自家 session schema、评估层仍给分 |
| [Shadow](https://github.com/arnavsharmaa/shadow) | 「**First divergence**」、recorded-prefix 从 history 重放 + deterministic adapters、byte-identical output | 字面命中首差 + verify matched；个人项目 v0.1.0，未产品化 |
| [Burr / Rewind](https://burr.dagworks.io/concepts/state-persistence/) | **唯一真·中间点分叉**：`initialize_from(fork_from_app_id, fork_from_sequence_id)`，未改分支 content hash 一致、零 token | 单变量调试而非同起点两臂；绑死 `@action` / `State` / DAG；输出含成本 |
| [Temporal](https://temporal.io/blog/building-ai-agents-that-overcome-the-complexity-cliff) | 「replay and backtest a large corpus of execution history」「**History branching** / replay-powered experimentation」 | Activity 级而非事件/状态级；博客层能力主张，非 backtest 产品 |
| 主流九家（Braintrust / LangFuse / Arize Phoenix / W&B Weave / Galileo / Freeplay / Comet Opik / Judgment / AgentOps） | 统一链路：生产 trace → 过滤/标注 → 冻结 dataset → baseline → 改一变量 → scorer → 行级 diff → CI gate | **不是路径比较**：被比较的是同一输入下的输出/分数，非历史执行路径 |

---

## 精确空白

归档结论：外部真正无人占据的是**五条合取**——① 历史事件流作数据源 ② 同起点两臂 ③ 仅首差、零分数、零自动动作 ④ 事件/指令文法可从零替换 ⑤ 用(path, bytes) 内容模型（非 response 查表）承接 divergence。

单点均已被占：① Warp/Kitaru、② Warp/Kitaru、③ Kitaru/Shadow、中间点分叉 Rewind/Temporal、A/A 忠实基线 Kitaru。**防御点在「文法可替换 × 中间分叉 × 两臂 × (path, bytes) 内容模型」的合取，不在「禁选优」**——后者易被 Warp 加一个 no-score diff mode 侵蚀。（此为历史归档结论；当前优先级为投影先行，见 [`adr/0045-projection-first.md`](../adr/0045-projection-first.md)。）

---

## 证据可靠性事故（保留备查）

- **Jukebox-OS**：一手 `github.com/socrates6969/jukebox-os` 两次 404；WAL / Shadow Booth / FS+SQL 双影子描述全来自 C 级二手站群。v1 曾据其列为最强同定位者，已撤回。
- **`openllm.wavise.com`**：实为越南 LLM API 网关，与 Shepherd 无关；Shepherd 一手＝[arXiv:2605.10913](https://arxiv.org/abs/2605.10913)。

---

## 成熟度与独立验证缺口

Early Access / 闭 beta；仅 Warp Terminal 客户端 AGPLv3 开源、control plane 专有；数字口径混乱（30–35% tasks / 20–30% PR / 60% PR；63% / 70% / 20% 降本；718K / 800K / 1M 开发者），**63% 独立算术复核为 62.5%** 且图表 `$81.13→$19.06` 与 headline `$80→$30` 口径不同；具名 Factories 客户案例、独立生产效果数据、HN/Reddit 原创讨论均零命中；品类边界未定型（1969 旧词、两份榜单不收 Warp）。但「更成熟」在路径工程上成立且不可回避。

---

## 方法论可借条目（只列名，不展开）

- **point-in-time / walk-forward / purged+embargo**：防泄漏与切分纪律，只借「冻结规则 + 段间不重叠」，不借优化环节。
- **OPE support 与 PDIS 前缀截断**：权重/校验在首差点截断，新分支不必跑到底，支撑 stopping depth 自定；support 违例只报「不可比」。
- **A/A fidelity 前置**（[arXiv:2611.05650](https://arxiv.org/abs/2611.05650)，24/24）：每次 A/B 前跑无干预空重放并公布 fidelity；RNG 位置须入快照，仅状态哈希不够。
- **mSPRT / confidence sequence**：应对数据依赖的自定停时，null 为「有无差异」而非「A 优于 B」，与三禁兼容。
- **TOST 等效性**：只说「在预登记 Δ 下等效」，不说优劣、胜率、leaderboard。
- **TigerBeetle 逐步状态哈希链**：首差＝第一个 hash 不一致的事件序号，校验与评分彻底分离。
- **CTA**（[arXiv:2605.11946](https://arxiv.org/abs/2605.11946)）：pass rate 仅 **+0.3pp** 却标出 **522 个 SIP**——结果维度不携带信息时过程维度仍携带，是「只取路径差异」的最强实证。

---

## 一手源索引

**Warp**：[发布文](https://warp.dev/blog/warp-factory-benchmarks) · [WarpBench](https://www.warp.dev/factories/benchmarks/warpbench) · [docs benchmarks](https://docs.warp.dev/factories/benchmarks/) · [self-improving](https://warp.dev/blog/agent-self-improving-software-factories)

**同定位一支**：[Kitaru replay](https://docs.zenml.io/kitaru/core-concepts/replay) · [Shadow](https://github.com/arnavsharmaa/shadow) · [Burr/Rewind](https://burr.dagworks.io/concepts/state-persistence/) · [Temporal](https://temporal.io/blog/building-ai-agents-that-overcome-the-complexity-cliff)

**方法论 / 标准**：[Fowler ES 2005](https://martinfowler.com/eaaDev/EventSourcing.html) · [A/A 2611.05650](https://arxiv.org/abs/2611.05650) · [CTA 2605.11946](https://arxiv.org/abs/2605.11946) · [Shepherd 2605.10913](https://arxiv.org/abs/2605.10913)

---

## 检索局限

- LangSmith 新文档域 `docs.langchain.com/langsmith/backtesting` 返回 404，引述取自官方中文镜像，规范 URL 待复核。
- Kitaru 官网「no blended score」与其自带 deterministic evaluators 存在口径张力，须区分比较层与评估层。
- GitHub Agent HQ / Cursor / Linear / Devin 无历史任务集回测是穷尽检索后的**负结论**非绝对证明；未做开源仓库普查，可能有更小个人项目命中合取。
