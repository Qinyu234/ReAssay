# CNL 实践困难与 trade-off

更新 2026-11-17。**外部调研归档，非决定、不排期。** [`cnl-and-formal-methods.md`](cnl-and-formal-methods.md) 答「CNL 是什么」，本篇答「落地哪里疼、换什么」。机制见 [`../contract.md`](../contract.md) §7，未决见 [`../open-questions.md`](../detail/open-questions.md) I 组。证据等级：一手＝规范/论文/官方页，二手＝博客/转述。

## 1. 六组困难

| # | 困难 | 证据（等级） | 本仓含义 |
|---|---|---|---|
| D1 效果证据薄 | Boeing 资助 CLAW'96：SE **无统一合规标准**；收益只在较复杂程序出现；写作时间、中文可翻译性**无显著差异**；「SE 是否优于优秀非 SE 写作」**仍开放** | 二手（[Semantic Anchors](https://llm-coding.github.io/Semantic-Anchors/anchor/simplified-technical-english)转述 CLAW'96） | 「降审计成本」不能当事实；支持 F13 零分/F07 缺失清单，不支持合规率门槛（I9） |
| D2 合规不可完全机器检查 | Boeing checker 自 1990 用，官方明言 *no checker can guarantee full compliance*；ASD/STEMG 不为「fully compliant」背书 | 二手（同上） | 检查器只当**地板**：语法封形状（F08），语义靠领域验证 |
| D3 采用成本真实 | Disborg 2007：约 **+20% 写作时间**，但定性、小样本、服务商委托 | 二手（同上），来源自陈局限 | 方向对、数字不可移植；+20% 不作本仓参数 |
| D4 词表是长期活资产 | STE 900 批准词+1200 未批准词、53 规则、2–4 年修订；Issue 9 无新规则却改 31 条+555 词条。Kuhn 2014、ACM 2025 SLR（133 篇）指词表弱、跨领域重写、多数缺验证 | 规范数字二手；Kuhn/SLR 一手 | 词典/文法是活资产。I2/I6 是主成本项 |
| D5 表达力 vs 可判定 | 太严表达不了复杂思想，太松退化回自然语言；词表与时序冲突妨碍真实场景 | 二手（[wikiprompt](https://www.wikiprompt.org/wiki/controlled-natural-language)、[probsee](https://probsee.com/p/Controlled_natural_language) 引 Kuhn 2014） | 印证本仓已选边：验证优先，借骨架不借 SBVR 最大表达力 |
| D6 严格合规打别的目标 | 严格 STE 损害搜索 **findability** | 二手（Semantic Anchors 引 TechScribe） | 印证不采纳「全部输出 CNL 化」 |

## 2. FRET/FRETISH：形式化路的人工关口

NASA FRET 更贴本仓「声明→可证命题」。困难不在写作，在每段都要人接（二手，[SpecVerify](https://tomesphere.com/paper/2507.04857)；③ 由 NASA 一手 [Ten Problems](https://ntrs.nasa.gov/api/citations/20200002241/downloads/20200002241.pdf) 互证）：

① NL→FRETISH 人工转换，会引入人为错误；② 抽象变量→系统变量人工映射；③ 历史依赖/结构约束/优化/事件计数表达不了，靠辅助变量绕过；④ FRET→Lustre→CoCoSim→Simulink→Kind2 每阶段人工。

NASA LaRC（一手，[链接](https://shemesh.larc.nasa.gov/fm/fm-techtrans.html)）：采纳要**哲学上的显著改变**，靠结对示范而非发标准；收益集中在传统方法无效的最难问题。

> 本仓对应：四关映射 open-questions **A1/A2/I3/I4**。「chain 即 trace」裁决绕开工具链断裂——检查落在 append 前。

## 3. trade-off 对照

| 换来 | 付出 | 本仓是否值得 |
|---|---|---|
| 歧义下降 | 词表维护 + 约 +20% 写作时间 | **只在声明性输出付**（I1/I8） |
| 机器可检查形状 | 只是地板（D2） | 值得，与 F08/F07 同形；不把合规率当门（I9） |
| 声明→可证命题 | 四道人工关口（§2） | **部分值得**：借形状不借工具链——链前缀检查省映射 |
| 跨语言翻译降本 | retrofit 触发再验证 | 单机无多语言发布 ⇒ **不适用** |
| 可判定性 | 例外/时序难写、跨领域重写 | 值得：验证优先 |

## 4. 边界

不改裁决（A/B 冻结、0017 三禁、0038 STOP、0045 前置）；**不消解 G1**；不设门槛、不算分、不引依赖；是什么见姐妹篇，未决见 open-questions I 组。
