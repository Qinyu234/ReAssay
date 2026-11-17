# ADR-0049 语法层限制、形式化验证与组件边界

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：接受（设计约束）；**「语法 × 形式化证明」互补机制未决**（用户 2026-11-15 21:11 明确「具体机制没有写好」，本文不编造机制）

**分化（2026-11-15）**：本文只保留决定与边界；现行机制见 [`../contract.md`](../contract.md) §7–§8，未决与缺口登记见 [`../open-questions.md`](../detail/open-questions.md) §A、§E。原节号保留为指针，历史引用仍然有效。

## 背景

用户裁定「事后检查是最差的，语法层面的限制才是合理的；表达能力的限制现在 agent 可以很好地借过」，随后补充「语法限制我的想法是和形式化证明一起，作为互补操作，不过具体机制没有写好」。本文把 2026-11-15 后半段散在工作日志里的结论收拢为现行口径；记录形状与回测口径见 [`../contract.md`](../contract.md) §3–§5。

## 1. 这条原则已在权威文档里，不是新决定

`docs/02b-t0b-external-tools.md:13`「准入＝编译期预替换，不是交互式审批…替换不合法就拒该条」、`:16`「审核被折叠进预替换；合法判据只有一条——这条命令的全部世界影响能否写成已注册的 `Command`，写不出来就是非法」；`02-priority.md` A1 首条「拒绝在入口」；`03-fs-command-map.md:24` 拒 `chmod`/`chown`/`ln`/`stat` 的理由逐字是 `not representable: the world is (path, bytes)`；`02b:44`「判据用结构，不用内容扫描」，点名 denylist 等价 `langrun` 能被 `getattr` 绕过。

## 2–3. 三层重排与「agent 能借过」（已分化）

语法层封可表达性、准入层缩小、事后层最差（含「最差」可证、`can(op,V)` 的位置）、「语法定义状态空间，组合定义可达路径」、事后层不能全删的一格：全文见 [`../contract.md`](../contract.md) §7。

**直接后果（决定）**：`crates/reassay-model/src/client.rs:93-96` 硬编码 system message（"No pipes, no &&/||, no cargo/curl/python"）是自然语言禁令、靠模型服从、每请求重复注入，属事后层最坏形态（不是检查得晚，是根本没检查、只请求对方别做）。按本原则应**真删**而非改写或加强；拦截语法本身已是唯一可表达形状。未排期，登记于 [`../open-questions.md`](../detail/open-questions.md) §E。

## 4. 语法 × 形式化证明：互补边界（已分化）

**决定**：语法封**可表达性**（correct by construction），形式化验证封**可达性**（状态相关性质、代数律、协议）；对象只限本仓的核 `schema + append + fold`，不验被回放的程序；两者都须在编译期 / 准入前，**不得做成事后门禁**。表格、「证明 → 收紧语法 → 证明空间缩小」、不能验的对象与两个方向的反例见 [`../contract.md`](../contract.md) §7。

**五条未决**（语法层如何产出可证命题、证明产物的链内外归属、语法变更后旧证明失效、失败时拒 append 还是编译期失败、TLA+ / Lean 引入顺序）：见 [`../open-questions.md`](../detail/open-questions.md) §A。不排期、不建 `specs/`。

## 5. 组件 / 工作流边界（已分化）

静态注册、绑定定义版本、`mcp_tools.rs` 不得算 kernel 注册、driver 契约 vs `can(op,V)` 的分工、三类工作流按塌缩源位置分、第 4 类不排期不预留接口、外部 UI 原则不得做成自动 scorer：全文见 [`../contract.md`](../contract.md) §8。

## 6. 已知缺口登记（已分化）

「语法只封动词不封参数」「上下文非绝对控制」「本地推理只能伪装」「放宽的方向」与候选动作全文见 [`../open-questions.md`](../detail/open-questions.md) §E。仅登记，不排期。

## 7. 事后层不能全删的一格（已分化）

见 [`../contract.md`](../contract.md) §7：对内部产物做事后检查＝最差；对外部输入做完整性校验＝必要。

## 8. 边界

不排期、不改代码。A/B 策略性冻结、[`0017`](0017-ab-target.md) 三禁、[`0038`](0038-delete-render-layer.md) STOP、[`0029`](0029-kernel-compilers-draft.md) 流水线三 compiler 冻结均未解除；[`0045`](0045-projection-first.md) 投影验收仍是解封前置。本文只收拢已确立口径与已知缺口；「语法 × 形式化证明」的具体机制留作未决，不预设方案。
