# 项目长期记忆 (MyAgi)

## 硬约束（用户立）
- **词汇**：`harness` 仅允许在 dsh（deepseek harness）语境出现；其余地点（含我们自己的系统/框架/核心自称）一律禁用。替代词：本框架 / 运行时 / runtime-core / 系统侧。历史 research/archive 文档中的泛用 harness 为第三方/通用术语引用，保留不动（用户 2026-11-06 裁定）。
- **代码内禁止注释**：注释不应存在于代码；若需解释，写进层级文档（如 spec），否则不写。禁止「代码是外语、注释当翻译」式逐行中文注解。实现理由统一收归 `docs/specs/registry-capability-design.md`（唯一权威文档），代码保持自解释、零注释（用户 2026-11-06 裁定）。
- **统一文档**：设计只写一处——spec 为权威；archive/ 为冻结历史、research/ 为被引用选型参考，均非当前文档，不与之重复。
- **并发架构（用户 2026-11-07 确认）**：不采用异步架构 / 多服务。保持同步单写者（Journal.Append 锁内写盘+索引、cmdCh actor、Registry.update clone-and-swap）+ 不可变快照读侧无锁；UI=human call 是权限增长唯一入口，后台 worker 属无人在环只减不增。理由：L0 回溯完整性要求 记录序=决策序=回放序；反事实 replay 需确定性；cost 非目标。扩展方向是按 run/thread 分区，每分区仍单写者。详见 spec §5.5 / §5.6。

## 当前主线：能力注册与分层执行规范
- 文档：`docs/specs/registry-capability-design.md`（v0.6.20，candidate）。#1–#6 backlog 全部落地。
- T0–T3：T0 manifest(无代码,纯 schema+签名) / T1 工程抽象基底(graph+predicate type_guard+loops+ref，纯数据非语言) / T2 WASM沙箱(罕见兜底,默认关) / T3 事件模板(2通道: external web/api/git, local UI/fs_write[sql归此])。
- 安全底座：类型限制 + AOP 读写门控(非硬禁,失败记 deny 事件随 journal 重放)。
- 注册表两分：pre-registry(随代码不可改) + user-registry(append-only,改名=发新版/墓碑)。
- **注册表存储格式（§9 已拍板）**：`<state-root>/registry.json`，纯 JSON 数组（user manifests），无 JSONL；pre 项随代码 seed，不落盘；LoadUser 容错跳过撞 pre/同名项，绝不静默替换。
- **注册表 UI（缺口 1）已落地于 assay 面**：混合操作——读 pre∪user 合并视图 + 向 user 表追加；表单 casual（params 任意 `key=value` 行、abstraction 自由文本，不强制 schema）；撞 pre / 同名 user 原样报错。落地文件：`registry_persist.go`(seed+持久化)、`registry_ui.go`(handlers)、`static/registry.html`(模板)、`main.go` Server 挂 Registry。
- dsh 三问题：①上游攻击→T0/T1不执行代码,T2沙箱+能力白名单 ②接口漂移→contract versioning pin major+shim ③生态幻象→lingua franca+标准原子库,T3划自维护边界。
- **checkpoint = 信任锚（用户 2026-11-07 裁定，spec v0.6.18）**：checkpoint 的意义是防篡改，需「致信 + 重建」；不是重放缓存，更不是可凭空重置世界的权威点（v0.6.17 该裁定已推翻）。`Files` 必须等于按 `Forward` 重建的世界，帧 ID 必须等于内容承诺，`Rebuild()` 是只读正交路径。链内 sha256 无秘密 → 整体重算不可检出，链外信任根待拍板。
- **活跃/冻结边界（用户 2026-11-07 裁定，spec v0.6.19）**：唯一活跃主干 = `go/`；唯一权威设计 = `docs/specs/registry-capability-design.md`。上一代实现按块冻结到 `archive/*.tar.gz`（4 块 + `MANIFEST.md` 含 SHA256，不可变、不参与构建、非设计依据），原 `src/` `tests/` `web/` `desktop/` `scripts/` 与 Python 配置已移走。冻结是边界声明，不做运行时实现 fingerprint；`research/` 是外部下载参考码、`docs/archive` 是冻结历史，均不动。
- **统一时效（用户 2026-11-07 裁定，spec v0.6.20）**：A 类不确定等待统一 **5min**，单一常量、不按层分类配置；超界 / 取不到时钟或配置一律 fail-closed；因果 pin 同享该时效，过期判 `superseded`，不降级为未带 pin 兼容语义；B 类确定性写路径不套时限。口径已裁定、**运行时未落地**，实现属独立解禁（另需收紧未带 pin 旧 API）。详见 spec §5.7。
- 待拍板(§9)：链外信任根形态（human-confirm 锚 / 独立 anchor 文件 / 外部签名或 WORM）；T1基底语法细节 / automation触发器模型 / asset(system_prompt)注册 / ref contract / AOP清单 / T2是否首版需要 / cost不进契约。
