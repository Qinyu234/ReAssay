# research/ — 证据层

**更新：** 2026-11-10（新增「同定位系统与方向」一节的索引行；正文其余仍是 2026-10-30 的口径）

> **这一层回答：凭什么这么说。**
>
> **关键约束（用户 2026-10-25）**：**"这些代码库都是作为参考下载的。"**
> **参考库只出现在"我们从中参照了什么"的位置，不出现在"我们的结构是什么"的位置。**（`X-8`）

---

## 二十二份汇总

| 文件 | 内容 |
|---|---|
| **[external-design-dandelion.md](external-design-dandelion.md)** | **外部设计对照（docs/A.md 评审，2026-11-01）**：kimi 2.6 + opencode 的 dandelion 设计逐条分类——已同构 / 建议吸收（冻结分级 hard/soft/float、统计纪律、三种重试形态、写类后置状态、对账闸、删除路径、step_id）/ 仅参考 / 不取 / 我们独有；每条带落到 01/02/04 的位置 |
| **[beat-mechanism.md](beat-mechanism.md)** | **心跳的推进机制**（2026-11-01）：监听器 + 指针 + 两个 +1。参照 Pi `durable` 的 cursor 扫描 / Temporal 的事件序号 / Cordis 的事件总线边界；**更正**：指针是一个单调序号（`beat_seq`），"已处理到第几条"属于消费者，内核不维护；**中央处理** `Signal`（`gateway.pulse()`）收到任何转变就跳一拍，不分辨来源、不合并；**重复与空拍都不写日志**（判在起跳之前，指纹由监听器给） |
| **[reversible-buffer.md](reversible-buffer.md)** | **可逆 buffer**（2026-10-30）：只保留参数的**一段有期限的暂存**，过期即丢；不做录取/拒绝/提交；`run_exec` 不进 |
| **[compiler-layer.md](compiler-layer.md)** | **编译层**（2026-10-30）：输出解析 → compiler 展开成**原子操作** → 授权 → 执行；命令是 macro（只是标注）；一套解析器管所有前缀；九个原子操作目录；macro 展开示例；语言范围 |
| **[tool-environment.md](tool-environment.md)** | **工具环境（"给模型包一层"）**（2026-10-30）：模型怎么发指令、命令文法、命令到原子操作的展开与权限归类、**虚与实的边界**（哪些可以"我说了算"、哪些必须为真） |
| **[minimal-tools-contract.md](minimal-tools-contract.md)** | **最小工具契约（参数级）**（2026-10-30，v0.4）：read / write / edit / bash / todo 的字段与**真实返回**（Pi 源码原文）、`edit` 模糊匹配的实测边界、`bash` 作为**名义工具 + 解析器 + 静态注册表**的流水线；错误码与可重试性 |
| **[minimal-tools-audit.md](minimal-tools-audit.md)** | **最小工具审计**（2026-10-30）：Pi 默认四工具 / mini-swe-agent 单 bash / DSH 两层边界的一手事实；判据 → 工具的逐行表；结论是四个工具与三条未答问题 |
| **[external-practice.md](external-practice.md)** | 合并原五份调研：Pi / Cordis / mini-swe-agent / Scion / C 端框架 / CC-OpenCode-AMP / SWE 明星 / 议题四五文献；**§9.5 沙箱调研** |
| **[module-mapping.md](module-mapping.md)** | 我们的模块 ← 参照了谁；**§9.5 与 DSH 沙箱栈的逐条对照** |
| **[sandbox-options.md](sandbox-options.md)** | **市面沙箱选型**：bwrap / Landlock / Seatbelt / 受限令牌 / gVisor / E2B，哪些能复用 |
| **[windows-mechanisms.md](windows-mechanisms.md)** | **02 §8 候选的 Windows 侧实证**：AppContainer / CreateProcessInSandbox / USN / ReFS block cloning / dulwich / CRIU 缺位 |
| **[vcs-and-replay.md](vcs-and-replay.md)** | **time travel 四问的 VCS/重放实证**：jj op-log / git worktrees / Fossil / Nix derivation / DVC / lakeFS 换证 |
| **[durable-execution.md](durable-execution.md)** | **L3 pending 收敛与批语义实证**：Temporal 5 条语义 / SKIP LOCKED / arq / Batch API 状态词汇 |
| **[storage-engines.md](storage-engines.md)** | **L5 台账底座实证**：PostgreSQL / PGlite / SQLite 暗礁 / Redis AOF manifest / Kafka segment / DuckDB |
| **[policy-engines.md](policy-engines.md)** | **L4 Grant 判定引擎实证**：OPA / Cedar（模板链接=可撤销授权）/ SpiceDB / Casbin / MCP 新修订 |
| **[provenance-attestation.md](provenance-attestation.md)** | **H1 证据链零件实证**：sigstore / DSSE / SLSA v1.2 / in-toto / RFC 3161 / Tessera |
| **[time-travel-primitives.md](time-travel-primitives.md)** | **time travel 脊柱实证**：7 原语 × 成熟机制 × Windows；重放与推理确定性无关 |
| **[evidence/](evidence/README.md)** | **检索回来的一手材料（2026-11-03）**：16 份回应 `search-brief.md`（审批队列 / FTS5 搜索 / 事件溯源重建 / HLC 拍号 / 最小执行 / 机密间接读取 / 编辑器逆操作 / 授权形状 / 令牌存储 / Merkle / 幂等 / 打包 / 评测 / 熔断 / Windows 监控 / 回滚语义）。每份标来源与日期；**决定与「还没被回答的」写在目录 README 里** |
| **[search-brief.md](search-brief.md)** | **待检索清单（2026-11-03，不是证据）**：16 个还要外部查证的问题——P0 待批准队列 / 内容搜索 / 从 forward 表重建 / 拍号全局；P1 执行类工具、机密间接读取、编辑器逆操作、授权管理形状、令牌存储；P2 Merkle 日志、幂等、打包、评测、熔断、Windows 监控、回滚语义。每条带「卡在哪 / 要什么形状 / 英文搜索词 / 够了的判据」，并列出**已经查过不用再查**的七条 |
| **[naming-candidates.md](naming-candidates.md)** | **改名查重（MyAgi→Reassay，已定案）**：PyPI/GitHub/商标矩阵、功能查重（kedge 等）、§8 定名与 §6 波及范围 |
| **[tool-registry-reference.md](tool-registry-reference.md)** | **注册选型参考**：TigerFS（能力=路径命名空间，零运行时注册表）与 Pi（chord 不可变注册表/两版本规则/reload 六阶段）逐条取证；§4 可取/不取表 |
| **[2026-11-10-landscape-and-direction.md](2026-11-10-landscape-and-direction.md)** | **同定位系统与方向**（2026-11-10）：四层竞品（录制/重放调试器、观测评测平台、durable execution、沙箱 fork）各自做到哪、停在哪；我们真正的位置（受管指令 + 世界摘要 + 配对比较，拒绝选优）；三个动作（归因可证伪 / conformance 契约 / 入口适配）与不做清单 |

**为什么合并**：原本是 `pi-analysis` / `cape-frameworks-analysis` / `external-practice-reversals` / `topic4-5-industry-practice` / `swe-skills-practice` 五份，互相重复引用 Pi 和 Claude Code。合并后只有一处陈述。

---

## 章节导航

| 想知道 | 读 |
|---|---|
| **可逆性怎么实现：只保留一段时间的参数 buffer** | [reversible-buffer.md](reversible-buffer.md) |
| **心跳由谁推、指针怎么做** | [beat-mechanism.md](beat-mechanism.md) |
| **模型输出怎么变成内核能执行的原子操作** | [compiler-layer.md](compiler-layer.md) |
| **模型怎么用这些工具、能写哪些命令、哪些是虚的** | [tool-environment.md](tool-environment.md) |
| **五个工具各自有哪些参数、错误码、可不可重试** | [minimal-tools-contract.md](minimal-tools-contract.md) |
| **最小工具集该有哪几个、每个缺了违反哪条判据** | [minimal-tools-audit.md](minimal-tools-audit.md) |
| Pi 的九条接缝、`durable` 八条不变量 | external-practice §1 |
| `chord` 是两件事（两版本规则 / 权限解析） | external-practice §1.4 |
| 能力 = 导入表 | external-practice §1.6 |
| Scion 的形态（节拍系统的参考） | external-practice §4 |
| 为什么"遗忘"不是可优化性的必要设计 | external-practice §5.2 |
| God Object 判据是**粒度**不是大小 | external-practice §5.5 |
| Claude Code / OpenCode / AMP 推翻了什么 | external-practice §6 |
| TDFlow 的硬数据、superpowers 的实测缺陷 | external-practice §7 |
| 议题四/五的文献（结论：帮助有限） | external-practice §8 |
| **DSH 沙箱栈与我们逐条对照** | [module-mapping.md](module-mapping.md) §9.5 |
| **哪些沙箱能直接复用** | [sandbox-options.md](sandbox-options.md) |
| **02 §8 哪些 Windows 机制有实证、能候选转正** | [windows-mechanisms.md](windows-mechanisms.md) |
| **time travel 四问：谁中 fork / 撤销 / 重放** | [vcs-and-replay.md](vcs-and-replay.md) |
| **L3 pending 收敛抄谁、批状态词汇抄谁** | [durable-execution.md](durable-execution.md) |
| **L5 台账底座：PG / PGlite / SQLite 各有什么坑** | [storage-engines.md](storage-engines.md) |
| **L4 Grant 判定引擎：Cedar 还是 OPA** | [policy-engines.md](policy-engines.md) |
| **H1 证据链：sigstore / 时间戳 / 透明日志** | [provenance-attestation.md](provenance-attestation.md) |
| **time travel 7 原语：每个抄谁** | [time-travel-primitives.md](time-travel-primitives.md) |
| **改名查重与定名（MyAgi→Reassay）** | [naming-candidates.md](naming-candidates.md) |
| **工具注册选型：TigerFS 与 Pi 各可取什么** | [tool-registry-reference.md](tool-registry-reference.md) |
| **外部设计对照：dandelion 哪些能吸收** | [external-design-dandelion.md](external-design-dandelion.md) |
| **下一步该查什么（可直接贴给别的窗口）** | [search-brief.md](search-brief.md) |
| **检索回来的 16 份一手材料与决定** | [evidence/README.md](evidence/README.md) |
| **我们独有的四条** | [module-mapping.md](module-mapping.md) §10 |
| **同定位系统做到哪、我们该做什么** | [2026-11-10-landscape-and-direction.md](2026-11-10-landscape-and-direction.md) |

---

## 证据等级

| 等级 | 含义 |
|---|---|
| **一手** | 官方文档、规范、论文原文、经核验的 API 数据 |
| **二手** | 官方文档 + 技术剖析 + 源码 wiki 的组合 |
| **未验证** | 单一来源、未见方法 |

**未验证清单见 [external-practice.md](external-practice.md) §10。**

---

## 本仓库的参考代码（只读，不参与构建）

`research/` 目录（仓库根）下的三个代码库：

| 目录 | 规模 | 地位 |
|---|---|---|
| `research/pi-docs/pi-mono/` | 139 文件 / 2.2 MB | 文档，参考设计语言 |
| `research/cordis/` | 154 文件 / 0.6 MB | 源码，可逆副作用 |
| `research/mini-swe-agent/` | 221 文件 / 1.5 MB | 源码，最小形态下限 |

---

## 使用规则

1. **标一手/二手**——不要把二手当一手用。
2. **不把文献当答案**——它们回答的是它们自己的问题。
3. **不借包名当结构**——曾误把 Scion→durable→chord 搭成三层，已作废。
4. **过期即改**——外部事实会过期，发现矛盾时先改这里。
5. **加一行之前先问**：这次改动对应哪条判据（[01-requirements.md](../01-requirements.md)），或哪次真实发生的失败？**答不出来就不该改。**
6. **外部事实带日期与等级**——每条外部事实标日期与"一手/二手/未验证"（对齐 docs/A.md 附录 A 的 A-D 写法）；跨设计对照时引用对方的章节，不复制正文。
