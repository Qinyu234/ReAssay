# 现行内核契约

更新 2026-11-15。本文是**当前生效机制的唯一真相**。从 ADR 中分化出来的机制、记录形状与边界集中在此；ADR 只记决定（见 [`adr/README.md`](adr/README.md)）。历史 ADR 正文不因本文改写；冲突以 [`adr/README.md`](adr/README.md) 的「当前权威链」为准。

本文**不是决定、不排期、不含实现计划**。未决与缺口见 [`open-questions.md`](open-questions.md)，标准对照与术语映射见 [`reference-es.md`](reference-es.md)，三视图设计稿见 [`views.md`](views.md)。

## 1. 三层抽象

来源：[`0045 §1`](adr/0045-projection-first.md)（结构权威）。

| 层 | 定义 | 性质 |
|---|---|---|
| **记录** | append-only 链（`instruction` / `event` / `denial`、`seq`、`prev_hash`、`hash`） | 唯一真相；不可变、不可丢 |
| **视图** | `V = fold(chain)`，从记录**复原**出来 | 纯函数、可丢、不落自身状态、可重算 |
| **操作** | 唯一能改变世界的东西 | **权限不是组件的静态属性，是 `can(op, V)` 的判定结果** |

推论：因 `V` 是纯函数，`can(op, V)` 也是纯函数 → **权限本身可重放、可 diff、可 A/B、可 backtest**。[`ADR-0044`](adr/0044-registration-is-a-role.md) 的 `Role`/`Rights` 退化为**入口身份检查**（防伪造来源），不再是权限来源；注册条件不必回答「组件属于什么」，只回答「这条操作能否由当前 `V` 判定」。三禁仍只在 [`0017`](adr/0017-ab-target.md) 靶心层，评分是可适配层。

三层即 **Event Sourcing + CQRS** 标准内核，不自造：写侧只接受能落链的操作（ES 的 event store＝write model＋唯一真相），读侧一律 `V = fold(chain)` 纯派生投影、不改数据（CQRS 的 read model / materialized view）；三视图是多个 read model。读写共享同一条链、投影同步折叠 ⇒ 不引入读写库分离的 eventual consistency / outbox 复杂度。唯一自造一格＝`denial` 入链 + `can(op,V)` 作链上一等投影。借 / 不借清单、一手依据与部件接线状态见 [`reference-es.md`](reference-es.md) §0 / §4；原「不借 CQRS 双模型（单机不需要）」已撤回。

`tip` ＝末条 `seq` + `hash`，作 revision / seal（≈ SpiceDB ZedToken）；**起点 seal 是 `tip` 而非 world 哈希**——两条不同链可有同一 world。

## 2. 三条底层事实

来源：[`05-entities.md`](05-entities.md) §三条底层事实。

1. **世界只有字节。** 世界＝有序的 `(相对路径, 字节)`；没有目录、没有 mode/owner/链接、没有 cwd、没有点开头路径。
2. **链只有记录。** 一条 append-only 记录流：`instruction` / `event` / `denial`（`read` 是 `EventKind` 的一种，不是 `Record.kind`；见 [`0047`](adr/0047-equivalence-and-observation.md)）。
3. **其余都是视图。** 时间旅行＝按链重建世界；验证＝重建的世界 == 盘上的世界。

**快照可丢；真相仍 append-only log。** 读也入链（`read/1`）：只记摘要与长度，不存字节，世界不变。

## 3. 回测单位与重放

来源：[`0048 §1`](adr/0048-command-level-replay.md)。

本仓回测单位是 `Command`。`apply(c, W)` / `apply(inverse(c), W)` 在链前缀上 backward 到分叉点、forward 走另一条臂；**不重新执行程序**。backtest 与 A/B 是同一台指令级重放机，差别只在分叉点前后缀；比较域仍是 `trial::first_difference` 的 world 字节首差（`ADR-0017`），三禁不变。换配置＝换指令序列本身，故另一条臂的序列必须可引用为链上对象（见 [`open-questions.md`](open-questions.md)）。

[`0047`](adr/0047-equivalence-and-observation.md) 的程序级回测分析由该文顶部口径限定为「本仓不取的路径」。

## 4. 记录形状：每步 before/after 片段快照

来源：[`0048 §2`](adr/0048-command-level-replay.md)。

链上每条 instruction 落的是 `(forward, inverse)` 一对：`src/engine.rs:107` 先 `inverse(&self.workspace)` 现算，`:114` `monitor.instruction(&command, &inverse)` 用 `encode_pair` 落链，`undo` 在 `:175-183` `decode_pair` 取逆元再 `execute`。`inverse` 的值里编进**旧字节**（`src/instruction.rs:719` `inverse_of_overwrite_restores_prior_bytes`：`redirect("a.bin", b"new")` 的逆是 `redirect("a.bin", vec![0,255,7])`），forward 带新字节。所以本质存的是 snapshots，但不是全量 world：是**每步的 before/after 片段快照**；`checkpoint::save` 的全量物化可丢。

**浪费是自足性的价款**：指令级重放不依赖 cargo / cwd / 网络，靠的就是字节自足。想省空间就得引入内容寻址或外部引用，恰好把自足性抵押出去。故当前不做增量/去重优化；`trial::World = BTreeMap<String, Vec<u8>>` 不变。

`undo` 是**追加补偿**，不是截断历史。

**唯一实质前置**：`inverse(&self, workspace)` 从**当下真实盘**读前像，不是 `fold(tip)` 派生世界；盘被 out-of-band 改过或并发下 world 与链不一致，算出的前像是错的，且会被写进链、验链也过。修法＝ append 时刻断言 `workspace.snapshot() == reconstruct_world_through(tip)`（`verify matched` 已有同类零件）。未排期，登记于 [`open-questions.md`](open-questions.md)。

## 5. 塌缩原子化

来源：[`0048 §3`](adr/0048-command-level-replay.md)。

非确定性（模型输出、外部工具、人的判定）**一步落成一个 fact**：world 字节，确定性、带 F/B；之后全部当作确定性事件。仓内实证 `src/complete.rs:114-131` 两次 `engine.event` 只记 `user_bytes=N` / `assistant_bytes=N` + `permission_id`（不含内容），`:137 message::append_block(..., Role::Assistant, assistant)` 把塌缩全文写进 dialogue 文件＝ world 字节，`:133 apply_assistant` 编译出的脚本全是确定性指令。

- 事件＝表面层：仍 append（[`0046`](adr/0046-three-views.md)「全部记录」不破），不进 `fold` / 比较域 / 判定域，不承担可复现契约。
- 并发＝表面层：只保留 `seq` 全序（append 序＝执行序）。
- 「够重放」只要塌缩结果；「够解释/归因」才需要 prompt/context hash、model id、参数、seed —— 按需追加的 B→A 搬运，不给每条记录强加字段（P6）。

**A/B 硬判据**：塌缩结果落链后不可重抽。两臂共享同一 assistant fact 才可比；各自重抽＝两个随机源，差异里混进抽签噪声 ⇒ `incomparable`。**分叉点必须在塌缩 fact 之后**。每次新的非确定性交互都必须再封一次，不是全局一步。塌缩 fact 无逆元且不需要（`0047` 的 `denial` / `irreversible` 一并收编）。

一处已知时序倒挂（不影响重放、影响归因）：`complete.rs:133` 先执行脚本、`:135-137` 才落对话文本；脚本执行失败走 `?` 提前返回时 assistant 全文根本不落盘，只剩 `assistant_bytes=N`。

## 6. 端口

来源：[`0048 §4`](adr/0048-command-level-replay.md)、[`0046 §4`](adr/0046-three-views.md)。

端口＝**触发条件与结束条件**，不是数据契约边界、不拥有数据；连线＝控制流条件边（上游结束条件满足 ⇒ 触发下游触发条件），不传递数据；子模块＝一组条件的嵌套，不是逆元作用域划分。逆元作用域仍由指令的 `path` 决定。图只是控制流表面，真相仍在 world 字节里。模型发送指令＝ trigger；评估性验收 / 效果处理完成＝ end。

故撤回「端口所有权」「依赖边由端口绑定给出」一类表述；「全部记录」记录的是条件与条件边，不是所有权。多入多出 ⇒ 有向图；节点是黑盒，它改动哪些 `path` 与图无关。

## 7. 语法层 / 准入层 / 事后层

来源：[`0049 §2`](adr/0049-grammar-and-proof.md)、[`0049 §7`](adr/0049-grammar-and-proof.md)。

| 层 | 判据 | 仓内 | 结论 |
|---|---|---|---|
| **语法层（不可表达）** | 形状 / 状态维度 | `Command` 11 变体、`KindSet::admits`、`FS_VERBS` 21 词、`world=(path,bytes)`、编译期预替换 | **唯一应承担限制** |
| **准入层（append 前）** | 状态 / 历史相关 | `can(op,V)`、`registry.rs::register` 三项校验、`expected_tip`（未接）、`0034` 五步 | 不能取消，但应**缩小**；它是 `V` 的纯函数，仍可重放 |
| **事后层（写完再查）** | 只能报错 / 补偿 / 重试 | `record.rs::verify_chain` 事后验链、`04b:22` 静态扫描、`client.rs:93-96` 自然语言 system prompt、`scripts/strip_comments.py --check` | **最差** |

**「最差」可证**：append-only ⇒ 错一旦落链删不掉，纠正只能追加补偿 ⇒ 链变长、分叉点被污染、A/B 两臂起点漂移。代价不是延迟，是把不可逆变成既成事实。语法层还让非法操作连 `denial` 都不产生 ⇒ [`0019`](adr/0019-event-instruction-stream.md)「拒入也入流」范围随之缩小，回测上更干净（被拒记录不会在新配置下变成被批准，历史不分叉）。

`can(op,V)` 的位置改为「语法层剩余部分的判定」——这是 [`00-goal.md`](00-goal.md) 结构段的正确读法，不是把 `0044` 的 `Role/Rights` 抬回权限来源。

**「agent 能借过」的精确含义**（[`0049 §3`](adr/0049-grammar-and-proof.md)）：语法限制的是**单步语义与状态维度**，不是**终态集合**。`chmod` 组合一万步也造不出 mode 位；任意最终字节都能靠 `echo/redirect/sed` 组合到达。Agent 借过的是**路径长度**（多写几步、多几次塌缩），不是**新的状态维度**。仓内实现＝`06-tools.md:35`「影子副本里跑真工具，差异合并成 `fs.*`」＋`02b:13` 预替换：复杂操作在影子里发生，其世界影响被重表达成受限语法的原语序列。语法不必会写 `cargo build`，只需会写它产生的字节。

> **语法定义状态空间，组合定义可达路径。**

**事后层不能全删的一格**：`record.rs:161,170 verify_chain` 检测的是链文件被外部篡改，不是本仓操作合法性；`strip_comments.py --check` 面对的也是外部输入。区分：**对内部产物做事后检查＝最差；对外部输入做完整性校验＝必要**。`04b:47-50`「只期待事后纠错」属 τ 排序观测域，不改世界、不追加记录，与正确性事后检查不同。

**语法 × 形式化证明**（[`0049 §4`](adr/0049-grammar-and-proof.md) 已确立部分）：语法封**可表达性**（correct by construction），形式化验证封**可达性**（状态相关性质、代数律、协议）；两者都须在编译期 / 准入前，**不得做成事后门禁**。对象只限本仓的核 `schema + append + fold`，不验被回放的程序（`0047` 已判程序等价性不可判定）。语法层越厚，证明的状态空间越小；模型检查的 counterexample 可回推成新的语法限制 ⇒ **证明 → 收紧语法 → 证明空间缩小**。两个方向的反例：① 证明不能替代语法——语法若允许自由 `argv`，运行时可注入未建模行为，证明模型与真实执行之间的 gap 只有语法层能封；② 语法不能替代证明——`expected_tip` 冲突、并发交错是状态函数，写出来也合法。具体机制未决，见 [`open-questions.md`](open-questions.md)。

## 8. 组件 / 工作流边界

来源：[`0049 §5`](adr/0049-grammar-and-proof.md)。

- 「加入组件」不是运行时一键加入。注册是**编译期／启动期静态准入**；运行时换定义须走带逆元指令并**绑定定义版本**，否则组件前后半程用不同定义而链上无标记 ⇒ 两臂不可比。
- `crates/reassay-model/src/mcp_tools.rs:1-2` 从 `data/fs/tools/{base,append}/*.json` 加载、base→append **同名覆盖**，丢个 JSON 即加入工具 ⇒ **不得算 kernel 注册**（与 `registry.rs` 静态白名单形态相反）。`00-goal.md:38`「不是插件生态」、`src/external/java.rs:43` 拒 `mvn/gradle` 的理由「plugins are arbitrary code」是同一裁决。
- 严格注册 ≠ 把 `0044` 的 `Role/Rights` 抬回权限来源。分工：`driver 契约`＝谁能被加载、能产哪些 kind、白名单、前像从哪来、是否引入塌缩源；`can(op,V)`＝这一次操作能不能做。
- 三类工作流按**塌缩源位置**分，不按前端／后端／graph（分析口径，非新增决定）：纯后端 loop（外部工具塌缩 + 判断型塌缩）、带前端（浏览器观察 + 人的美学判定）、agent graph（热拔插配置无新塌缩；RAG／Searching **每次调用都是新塌缩** ⇒ 两臂各自检索应判 `incomparable`，除非结果落成 fact 且分叉点在其后）。「与业务复杂度无关」不可判定，可判定的是「是否引入新的非确定性塌缩源」。
- **浏览器观察的接入方式**（用户 2026-11-15 口径：「浏览器给 computeruse 和 http 好像差不多」）：经 computer use（GUI 自动化）或经 HTTP 请求，在本仓边界上**等价**——两者都是外部**有界观察**（§2：读也入链，只记摘要与长度、不进世界、重放时不重新执行外部副作用），不因接入方式产生新的一等抽象、新的记录 kind 或新的塌缩源分类。差别只在「观察面怎么取到」，不在「真相怎么落下」。据此不设「浏览器专用」组件或协议。
- **第 4 类（多设备／携带云端开发）不排期、不预留接口**：用户明确「没有场景也没有设备」；预留接口即造一份静态稿式真相，正是 [`0038`](adr/0038-delete-render-layer.md) 删掉的东西。
- 内置 UI 设计原则／个人偏好：用户已说明成稿**不在本工作区**，本仓未检索到；作为外部资产按需按 fact 注入（版本可换、可直接当 A/B 臂），不恢复 git `40ea10b`、不沿用 0035/0036/0037 视觉口径。原则只能是人拍板的一条 fact，**不得做成自动 scorer**（破 `0017` 三禁、引入选优器）。

## 9. FS/SQL 默认保护与 git 连携

来源：用户 2026-11-15「FS/SQL 的默认保护，至少和 git 连携还是安装上吧（gitignore / attribute）」。**已安装**仓库根 `.gitattributes` / `.gitignore`；未改代码、未提交 git。

| 面 | 落点 | 规则 | 为什么 |
|---|---|---|---|
| **记录链** | `.gitattributes` | `**/events.jsonl binary -eol`（＝ `-text -diff -merge -eol`） | `seq` / `prev_hash` / `hash` 按**落盘字节**计算；CRLF→LF 规范化、文本 diff、三方合并都会改写字节，且 append-only 历史无法修复。原 `* text=auto eol=lf` 会把链当文本 |
| **脚本 / 工具定义 / 指令清单** | `.gitattributes` + `.gitignore` | 源码与脚本显式 `text eol=lf`；`!scripts/**`、`!data/commands.json`、`!data/fs/tools/**` | 「全脚本纳入 FS/SQL 保护」的前提是脚本本身可审计、在保护域内；不得被 ignore 规则吞掉，也不得因 auto 探测漂移成 binary |
| **运行期状态根（链 + world）** | `.gitignore` | `user/`、`.reassay/`、`*.reassay/`、`go/.world-*/` 等不入库 | 链与 world 是**运行期真相**，不是源码资产；git 根本不碰即保护。若为「备份」提交它们，checkout / merge 就成了第二份真相 |

**分工一句话**：git 只负责「**不改写链**」＋「**不吞掉脚本**」；world 是任意 `(path, bytes)`，无法用扩展名枚举，靠 `.gitignore` 排除、不交给 git 管理，**不是遗漏**。链的完整性 / appendonly 仍由 `verify_chain` 与 [`features.md`](features.md) F01 判定，git 不承担真相判定。

**task 注册时的三项检查**（设计，**待开发**）：全链路检查点是否如同声明一般存在、appendonly 保护、全脚本是否在 FS/SQL 保护域内 —— 可证伪判据见 [`features.md`](features.md) F15，机制未决见 [`open-questions.md`](open-questions.md) G 组。**本节的 git 规则不等于那三项检查**：git 是仓库层默认保护，F15 是注册入口的门禁校验，两者不互相替代。

**编译产物（未排期）**：C++ 等编译型 / 性能代码本轮不纳入保护；按用户口径，若不纳入就须**明确保留 IR 与二进制**，而不只是 `cmake` 版本与参数。登记于 [`open-questions.md`](open-questions.md) H 组，不预留接口、不改 world 模型。

## 10. 边界

A/B 策略性冻结；`0017` 三禁（禁评分 / 胜负 / 自动选优）只在 A/B 靶心层；`0038` STOP 与 `0029` 流水线三 compiler 冻结均未解除；`0045` 投影冷启动续跑验收仍是解封前置。功能排序只在 [`02-priority.md`](02-priority.md)，本文不排期、不改代码。

**业务语言 / 规约 / 策略工件不进机制层**：任何 CNL 声明、形式规约或策略集都**不得成为链外第二真相**——只能是派生 / 投影 / 编译中间物，判定仍须回到 `can(op, V)` 与链，版本与编译结果须可绑链。agent 输出 CNL 化、feature 验收判据的 CNL 化、「CNL 率」式的设计健康度审查、以及 spec 链 / SBVR 类型 CNL，均为**方向、未排期**，不进机制层、不设准入门槛、不计算连续分数；feature 是开发 / 验证 / 测试的**共同索引，不是进度表**（进度只在 `ROADMAP.md`），ADR 仍是**事后决定记录、不前置为规约**：外部核实与未决见 [`research/cnl-and-formal-methods.md`](research/cnl-and-formal-methods.md) §3.1–§3.2 与 [`open-questions.md`](open-questions.md) I 组（I1 / I8 / I9）；本轮不新增决定、不新增 feature、不引入依赖，[`features.md`](features.md) §1 的 15 项判据与其可证伪验收不变。
