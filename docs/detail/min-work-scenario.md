# 最小工作情景

更新 2026-11-16。**基础工作**定义与验收指针。强制判决见 [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md)「最小工作情景」。

## 一句话

五门语言各做 **2** 个**单语言**任务（共 **5×2**）：① 该语甜点区小项目；② 能构建最小 agent 工具（`read`／`grep`／`glob`／`write` + 拒 `.env` 等）。**混合跨语／C ABI 调用延后**，本情景不实现。

| 语言 | 甜点任务 | Agent 构建任务 |
|---|---|---|
| Python（ML） | 纯 Python 小拟合／数据步 | `py/agent/tools.py` |
| Go（web／敏捷） | 最小 HTTP 应答 | `go/agent` |
| TS（现代界面） | 页面模型／渲染串 | `ts/agent/tools.js` |
| Rust（性能次要） | 小计算热路径 | `rs/agent/tools.rs` |
| Java（GC／OOP／旧系） | 小类层次跑通 | `jvm/agent/Tools.java` |

夹具根：[`fixtures/lang-tasks/`](../../fixtures/lang-tasks/)。

## 仓内 agent 底盘（另一条线，不混进 5×2）

| 块 | 落点 |
|---|---|
| Memory | `src/memory.rs`（0040） |
| Context／Model／Command | 既有三块；streaming／截断延后 |
| 主机密文 | **过渡已接线**：`Capability::Confidential`＋`secret::read_process`（`«secret:path»`）；**目标**仍见 [`secrets-kernel.md`](secrets-kernel.md)（S1–S5 wire 未裁） |

## 验证工具（比夹具更重要）

每语开发重心＝**验证工具构建**（共性 + 分语适配）。mut／fuzz／CRAP、形式化、bit、staging、lint 纪律、注册脚本预编译、**基础检查点≈性能（与机制同形）**——判决见 [`lang-verify-toolkit.md`](lang-verify-toolkit.md)。本情景**只定形**：主机门 REUSE；分语执行器／F15 wire／五语预编译补全 **不开工**。

## 验收

- `tests/min_work_scenario.rs`：记忆／ABI 符号／command 路由（ABI＝已有薄面，**不做混合调用**）。
- `tests/polyglot_lang_tasks.rs`：5×2 写入＋准入；有工具链则各跑一步；各语 agent 夹具自拒 `.env`。
- `tests/secret_kernel.rs`：主机过程替换／Confidential 明文。
