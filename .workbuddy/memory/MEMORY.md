# 项目长期记忆 (MyAgi)

## 硬约束（用户立）
- **词汇**：`harness` 仅允许在 dsh（deepseek harness）语境出现；其余地点（含我们自己的系统/框架/核心自称）一律禁用。替代词：本框架 / 运行时 / runtime-core / 系统侧。历史 research/archive 文档中的泛用 harness 为第三方/通用术语引用，保留不动（用户 2026-11-06 裁定）。

## 当前主线：能力注册与分层执行规范
- 文档：`docs/specs/registry-capability-design.md`（v0.5，candidate）。
- T0–T3：T0 manifest(无代码,纯 schema+签名) / T1 工程抽象基底(graph+predicate type_guard+loops+ref，纯数据非语言) / T2 WASM沙箱(罕见兜底,默认关) / T3 事件模板(2通道: external web/api/git, local UI/fs_write[sql归此])。
- 安全底座：类型限制 + AOP 读写门控(非硬禁,失败记 deny 事件随 journal 重放)。
- 注册表两分：pre-registry(随代码不可改) + user-registry(append-only,改名=发新版/墓碑)。
- dsh 三问题：①上游攻击→T0/T1不执行代码,T2沙箱+能力白名单 ②接口漂移→contract versioning pin major+shim ③生态幻象→lingua franca+标准原子库,T3划自维护边界。
- 待拍板(§9)：T1基底语法细节 / automation触发器模型 / asset(system_prompt)注册 / ref contract / AOP清单 / T2是否首版需要 / cost不进契约 / 注册表存储格式。
