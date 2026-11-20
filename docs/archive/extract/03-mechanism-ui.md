# ReAssay 机制与界面承诺（owner 承诺提取）

来源：`docs/contract.md`、`docs/detail/`（约 30 篇）、`docs/views.md`、`docs/detail/feedback-form.md`、`desktop/README.md`、`shared/UI/*`（截至 2026-11-19 文档）
判读口径：**[已实现]** = 文档给出代码路径与可执行见证；**[仅设计]** = 已裁决未接线；**[冻结]** = 明确 STOP；**[含糊]** = 文档未表态或自相矛盾。

## 1. 机制承诺

- **链为唯一真相**：stored event / observation / denial 一条仅追加流，不可变、永不丢失（`docs/contract.md` §1–2）——理由：唯一可重放的确定性来源。
- **投影派生**：`V = fold(chain)`，纯函数、可丢弃、可重算；UI 零本地真相（`docs/contract.md` §1、`docs/views.md` §2）——理由：视图一旦有自己状态就会与链静默分叉。
- **命令路径唯一写入口**：只有带 (forward, inverse) 的意图路径能写受保护 FS+SQL（`docs/contract.md` §1、`docs/detail/03-fs-command-map.md`）——[已实现]。
- **逆元与 undo**：每条写指令存 forward/inverse 对，`undo` 是追加补偿、不是截断历史（`docs/detail/contract-replay.md` §2、`docs/detail/04b-evidence-and-gates.md` §21）——[已实现]。
- **逆元按内容锚定**：行编辑逆元是 `fs.sed_restore`，带 post 块定位、行号只作 tie-break；块消失则走 denial（ADR-0051、`docs/detail/roadmap-history.md`）——理由：行号是位置不是身份。
- **denial**：入口拒绝也入链，含被拒尝试与理由（`docs/contract.md`、`docs/detail/06-tools.md`）——理由：静默拒绝会让读日志的人以为脚本什么都没做。
- **语法层/准入层/事后层三分**：约束只加在语法层；事后检查对内部产物"最差"（`docs/detail/contract-grammar.md` §2）——理由：仅追加 ⇒ 落链错误删不掉，只能补偿并污染分叉点。
- **CAS**：内容寻址对象 `<state>/objects/{blobs,links}`，`objects-grep` 是独立检索面，不等于"全局历史" grep（`docs/detail/03-fs-command-map.md`、`docs/detail/project-guide.md`）——[已实现]。
- **verify**：重建快照与磁盘**严格相等**而非包含；只对"有记录区间"判定，缺口显式说明"只有快照"（`docs/contract.md` §2、`docs/detail/04b` §20）——[已实现]。
- **投影冷启动续跑**：只带四字段投影继续，最终 `(path,bytes)` 逐字节相同（ADR-0045、F06）——[已实现]，且是解冻 A/B 的前提。
- **checkpoint/restore/fork**：checkpoint 只是比对与回滚的支点且可丢弃；restore 走 `rm_undo`；中点 fork [冻结]（F12/F14 未实现，`docs/detail/features-modules.md` §5.1）。
- **revision** = 最后 `seq`+`hash`，是起点封印，不是内容快照哈希（`docs/contract.md` §1）——[已实现]。
- **读也入链**：`read/1` 只记摘要+长度，不记字节（`docs/detail/04b` §18）——[已实现]。
- **"事实坍缩"叙事被明令废除**：端到端是概率的，比较/回测前由人选监控点（`docs/detail/decision-plan-build-reuse.md`）——所以 F11 是措辞纠正，不是能力缺口。
- **磁盘改动信任 OS 内核拦截**：不做 tip/disk 一致性断言，也不当架构缺口（B2 STOP，`docs/detail/decision-plan-build-reuse.md`）——[明确不做]。

## 2. 权限模型 can(op,V)

- 主体只有 `user_id`（u64，`0`=内核 root 不可申请），由接口逐条命令传入；缺失即拒绝，内核不读环境变量（`docs/contract.md` §1、`docs/detail/can-op-v.md` §4）——[已实现]。
- 能做的：每用户一张受保护文件 `acl/<u64>`，`write`/`remove`/`undo`/`exec` 各一行；空或缺失=零权限；`acl/` 仅内核可写（`docs/detail/can-op-v.md` §4）——[已实现]。
- 授权=改受保护文件，因此有记录、有逆元、可重放；权限表本身是 `fold(chain)` 的投影（`docs/detail/can-op-v.md` §4、F19）——[仅设计，第一刀已落]。
- 不能做的：视图不携带权限、不做每视图许可；ADR-0044 的 `Role/Rights` 只降为入口身份检查，不是权限来源（`docs/detail/05-entities.md`、`docs/contract.md` §1）——[已实现]。
- **`can(op,V)` 函数本身不存在**：①目标态未实现 ②`model --json` 的"可判定/不可判定"已实现 ③接 Engine 明确未做（`docs/detail/can-op-v.md` §1）——**含糊**：索引层曾把它写成"现行机制"。
- 现实是三个互不相连的判断（`acl.rs::path_op_allowed` / `Caps::allows` / `secret::may_use_plaintext`），都读 caller 当场塞的 caps/permission_id、都不读 `V` ⇒ 历史无法复现当时的决策（同文件）。
- 提权并发只守**授权瞬间**：已下发指令不追、未下发指令停等；提权后旧 id 权限立刻归零，历史仍可按旧权限重放（`docs/detail/can-op-v.md` §4）——[仅设计]。
- **trust OS 的边界**：影子只提供"可观察差异"，不是写隔离——进程仍可写绝对路径、起子进程；真隔离只有 OS（容器）能给（`docs/detail/02b-t0b-external-tools.md`、`docs/detail/06-tools.md`）——所以可逆性只在模型内成立。
- 模型外（子树外写、时钟、环境变量、网络出站、进程启动）只记事件、不保证可逆，需 0034 五步授权（`docs/detail/05-entities.md` 不变量 9、`docs/detail/02b` 三档副作用）。
- 不做的：多设备/随身云不排期、不预留接口；`vacuum` 搁置（唯一真删除且无逆元）（`docs/02-priority.md` T3、`ROADMAP.md`）。

## 3. 三视图（Edit / Assay / Brief）

| 视图 | 职责 | 消费的可恢复信息子集 |
|---|---|---|
| **Edit** | 沉浸式生产，人操作；唯一常规写受保护内容入口 | 路径字节、`can(op,V)`、逆元清单、行坐标、注解事实 |
| **Assay** | 审计/实验/方向辩论；只读证据流 | 两链同名 fold、`first_difference`、`Incomparable(Missing[])`、denial、tip |
| **Brief** | build 设计 + run 阻塞定位；点 blocker 开卡 | 任务/模块端口图、条件边、blocker 与 retry、plan/call/τ |

- owner 明确"哪个视图放什么"：脚本只放 Brief 的 run 卡；Edit 底部脚本小窗（Run script/Plan/Verify/能力勾选）整块删除（`docs/detail/roadmap-history.md` UI v2）——[已实现]。
- Edit：三栏（路径树/正文/边栏注），主区干净、无堆叠边框与工具条噪音，注解在边栏；Marginalia 只借"正文+边栏"与锚定形状（`docs/detail/views-design.md` §2.1、`docs/detail/ui-user-preferences.md` §2）。
- Assay：单栏证据流居中、icon+文字；`incomparable` 是流里的一行状态，不是弹窗惊吓（`docs/detail/ui-user-preferences.md` §2、`docs/views.md` §5）。
- Brief：中央画布+左右参数/操作；build 像"做瓶/模块/架构/硬件设计"，在 n8n 点阵上画；run 用同一画布高亮卡住的位置（`docs/detail/views-design.md` §4.1）——[shell 已实现，节点线性排布 ⚠️]。
- 三视图差别是"消费的信息子集 + 允许操作"，不是"谁在看"；按视图锁功能被 owner 判为**头号设计错误**（`docs/research/ui-feature-audit.md` §0）——**文档冲突未改**：`docs/views.md` §2 的 "Allowed ops" 列仍是旧措辞。
- 无视图读另一视图状态；没有"真"视图；空就直说"链里没有"，不用占位图遮（`shared/UI/02-layout.md`）——[部分]。
- 状态必须诚实：blocker 只能由 fold 产生；曾按最后一步位置画 "blocked" 徽章属假实现，2026-11-18 起不显示（`docs/research/ui-feature-audit.md` B3）。
- 待定：Brief "advance" 是否写受保护内容（D1）；`Incomparable` 与四字段投影合并（D3）（`docs/detail/open-questions.md` D）。

## 4. 界面口味（taste）

- 布局克制：更少分区/列/装饰框，一屏一件事，不堆 dashboard 碎片（`docs/detail/ui-user-preferences.md` §1）。
- 颜色：默认近中性，只在需要区分/强调时加色，且每次加色要能说出为什么；禁默认紫/靛渐变、米色+赤陶、到处发光/多层阴影/圆角药丸堆（同文件 §1/§3）。
- 调色板：夜色单套（`#12151a` 底、`#ff6d5a` 暖信号、`#04a9b5` 主操作、`#5ad67d`/`#ff6d5a` 裁决色），"两个强调色+两个裁决色就是全部预算"（`shared/UI/04-visual-language.md`）。
- 动效：只用在"必须被看见的变化"（进入焦点、阻塞、选择切换），不做装饰循环；两个时长 140ms 颜色/160ms 位移；`@keyframes`/`animation:` 禁用并有测试扫描（`shared/UI/04`、`docs/detail/ui-user-preferences.md`）。
- 光敏性硬规则（写进 R29/F29 并由 `tests/ui_motion.rs` 看守）：颜色变化至少淡入 ~140ms、无闪烁、无自播放；减动效时**保留**淡变（去掉淡变等于把软切换变回硬切）（`shared/UI/04`）。
- 信息密度：树/列表行高 22px、每级缩进 8px、正文 13–14px、标签 11–12px 大写+字距；路径/哈希/ID 一律 mono；分栏用 1px 发丝线不用阴影（`shared/UI/02-layout.md`）。
- 层级：一屏一个主焦点，次要信息靠低对比/小字号/无边框后退；选择/焦点必须比旁边装饰更显眼（`docs/detail/ui-user-preferences.md` §1）。
- 卡片而非弹窗：一次一张、覆盖右栏不重排、`role=dialog`+`aria-modal=false`、380px、Esc 关闭、关闭后焦点回到触发者（`shared/UI/02`、`shared/UI/03`）。
- 不美化失败：拒绝原样打印 denial 理由，不转译成"出了点问题"——"界面没有自己的失败词汇"（`shared/UI/03-interaction.md`）。
- 不乐观渲染：写完重读 fold，卡片显示新的 `seq`；不显示成功动画，不自造"自动保存"提示（`shared/UI/01-principles.md`、`shared/UI/03`）。
- 评论/注解放哪：Edit 边栏 rail，且注解**必须进链**作为 Edit→Assay 数据合同，否则"为什么改这几行"成为不可复现信息（`docs/detail/views-design.md` §3）——**未实现**（E4/R3 ⚠️/⬜，rail 现在放的是 denial/记录摘要）。
- 对话/会话放哪：每条消息一个文件 `{CTX_ROOT}/{dialogue}/{seq}.{role}`，作为受保护字节进链（`docs/detail/open-questions.md` F）；但项目会话目前只有脚本框、无多轮对话（`docs/detail/roadmap-history.md`）——[部分]。
- 是否抄 Cursor：**没有把 Cursor 当参照**；只登记两个参考源 shadcn.io（Assay 证据面板形状）与 Marginalia（Edit 正文+边栏、句级锚定），均只借形状、不作依赖/真相（`docs/detail/views-design.md` §2.1）。
- 明确拒绝抄：不保留 0037 的"Claude Code 表面语言"外观——理由是"把门面交给另一个产品的调色板，不是这个系统的性格"（`docs/views.md` §1、ADR-0038）。
- 明确抄交互：路径树"完全照 VS Code"——真实层级、文件夹优先排序、22px 行、roving tabindex、↑↓←→/Home/End/Enter/Space；理由："用户已经会了，每次偏离都是每次会话交的小税"（`shared/UI/03-interaction.md`）。
- **含糊**：`ui-user-preferences.md` 的 "Cursor emphasises selection" 指文本光标/选择反馈，不是 Cursor 编辑器；文档从未表态"是否学 Cursor 的产品形态"。
- 内部复杂度是否上桌面：**含糊但偏"上"**——卡片直接显示 `seq 27`、拒绝理由原文；blocker 明确来自链上 design gate / landing gate / acl / denial / 最后一次 `verify/1`；没有"把机制藏起来"的裁决。
- 反模式清单（owner 口味的反面）：卡片化一切、渐变 hero、报纸式密度、发光堆叠、拒绝用 toast、无理由 disabled、骨架屏循环、客户端自造保存指示（`shared/UI/01-principles.md`）。

## 5. 智能体参与开发与业务

- 模型写代码的路径：assistant 文本 → CommandCompiler 编译成已注册原语序列（stored event），可整段拒绝；不是模型直接落盘（`docs/detail/seam-three-blocks.md` §2.3）。
- 上下文 append-only：对话按 `(path, bytes)` 进链，模型整段文本落成对话文件事实；摘要/日志只记 `user_bytes`/`assistant_bytes`，不记内容（`docs/detail/contract-replay.md` §3）。
- 上下文不是绝对可控——**已登记缺陷**：硬编码 system message、`greedy_choice` 自动 Reuse/Fresh、按预算丢块、按 endpoint 重写消息；文档判定这属事后层最差形态，应删而非加强（`docs/detail/open-questions.md` §E）。
- 工具执行回灌：外部观察只记摘要+长度、不重放副作用；能力门拒绝也留 denial（`docs/detail/04b` §18/§24；ADR-0047）。
- 记忆不做第四层：记忆住在 L0 文件里，一条 ≤4KB，只在压缩边界写，写入是普通可逆指令，落盘前给人看一次——"记忆是承诺，不是日志"（`docs/adr/0040-agent-memory.md`）——[仅设计]。
- **fork 子代理 / todo 放进上下文：文档没有这条承诺**；`docs/detail/` 与 ADR 中检索不到 subagent/todo 相关表述——**含糊/未写**（不要替 owner 补）。
- 人仍是判断者：A/B 由人喂证据、人选监控点；界面不得排名/选优/评分（`shared/UI/01-principles.md` P6、`docs/detail/decision-plan-build-reuse.md`）。
- 三条禁令只在 A/B 靶心层：不评分、不判胜负、不自动选择；不得外推到系统定位（`docs/detail/12-evaluation-criteria.md`）。

## 6. 密钥与保密

- 口径：密钥的要害是**内核管理**，不是"agent 自己拒文件名"（`docs/detail/decision-plan-build-reuse.md`）。
- `.env` 类密文是受保护内容里的对象，带 project 级 secret 权限类型；借 NT 对象 ACL 的叙事，不借 SID/SDDL 实现（`docs/detail/secrets-kernel.md`）。
- 过程替换（in-process substitution）：中间观察、脚本展开、模型上下文、投影字段默认只见替换后的字节；禁止把明文写进 observation 正文（同文件）。
- 明文只到两处：持 secret 权限的授权用户；或直传不可能时的"最后一跳"，由内核注入发送（同文件）——直传判据 **STOP**（S3）。
- 现状 [已实现]：`Capability::Confidential`（`confidential`/`secret`）、工作区允许密文点路径、读替换为 `«secret:path»`、写需 Confidential 或 root、grep/glob 跳过密文（`docs/detail/secrets-kernel.md` 过渡落地）。
- root 可碰密文路径是运维逃生口；目标态下 root 是否也走 secret 权/审计**未裁决**（S5）（同文件）。
- 未做 [冻结]：S1 项目设置载体、S2 替换物形状（placeholder/handle/hash）、S3 最后一跳直传判据（`docs/detail/open-questions.md` §S）。
- 防侧漏的连带承诺：`curl` 拒 `-u/-H/-b/--netrc`、npm 不读 `~/.npmrc`、依赖树不进受保护内容（`docs/detail/06-tools.md`）。

## 7. 发布与承诺阶梯

- 通道 ≠ 承诺：`dist/alpha` 只是发布槽位，stage 才是构建承诺（`-Stage`，默认 `pre-alpha`）；现构建每次启动重注册，所以诚实说法是 `channel: alpha, stage: pre-alpha, promise: none`——"文件夹名不是声明"（`desktop/README.md`）。
- 阶梯：`pre-alpha` 无承诺（世界每次重建）；`alpha` 沙箱可重置、无兼容承诺；`beta` 账号与链跨重启/原地升级存活；`rc` 冻结（无新事件 kind、签名原地升级、降级拒绝）（同文件）。
- 打包：`pwsh -File scripts/dist.ps1` → `dist/<channel>/reassay.cmd`（GUI + kernel CLI + manifest）；`dist/` gitignore 且从源码重建——"是产物，不是可编辑处"（`docs/detail/project-guide.md`、`desktop/README.md`）。
- `manifest.json` 字段：channel、stage、promise、kernel/desktop 版本、commit、dirty 标记、逐文件 sha256（`desktop/README.md`）。
- 反馈表把承诺变成分类判据：`promise` 决定 defect 是否存在；`promise: none` + `class: defect` 自相矛盾——"没有承诺就没有可违反的东西"（`docs/detail/feedback-form.md`）。
- 阶梯对应的"算缺陷"：pre-alpha=起不来/写不了链/verify 与磁盘不一致；alpha=沙箱世界无法重置或被静默保留；beta=账号或链不过重启/原地升级；rc=出现新事件 kind 或旧构建不拒新链（同文件）。
- 三类去向：defect→先写红见证再改码；decision→两种形状带成本与可逆性由人选；freeze→登记 W## 与解冻条件（同文件）。
- 新增 `StoredEvent` 变体永不是 defect 形状：rc 禁止，beta 只允许带迁移见证（同文件）。
- 被拒的反馈形状：无复现的"优化一下"、`actual` 里塞修复方案、一块多件事、无 `did` 的截图（同文件）。
