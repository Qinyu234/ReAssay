> **2026-10-29 后续（用户补充）**：cedarpy 因社区维护与绑定层风险，**撤出默认路径**；设计改为 naive 自研引擎（Cedar 形状子集，纯 Python）。本文件 §2 的 cedarpy 事实仍保留作证据，但不再是选型决定。见 [04-design.md](../04-design.md) §7.1。

---

# L4 Grant 判定引擎实证：Cedar / OPA / SpiceDB / Casbin / MCP

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**；本文件只找判定引擎（机制），不预设任何权限策略内容（01 §6.3）
**对应判据：** [02-architecture.md](../02-architecture.md) §8 登记规则、L4 Grant/I/O Gate；[01-requirements.md](../01-requirements.md) §6.3
**前提**：OS 层授权强制（AppContainer capability SID、CreateProcessInSandbox 声明式规格）是 L4 的**兜底 enforcement**，不是 Grant 判定引擎——判定引擎必然在用户空间，见 [windows-mechanisms.md](windows-mechanisms.md)。

---

## 0. 领域专家判定

- **通用策略引擎的专家 = OPA/Rego**：CNCF graduated（2021-02）、Cure53 第三方审计、2016 年起生产使用、`opa test`/Regal/playground 完整测试生态；**2026 官方文档新增 Agent Tool Calling 用例**（harness=PEP、OPA=PDP、逐工具调用返回 deny 理由 + decision logs）。
- **授权决策语言子领域的专家 = Cedar**：AWS 2023 开源、只做授权、默认 deny、schema 校验 + 形式化分析工具链。
- **进程内 Python/Windows 这一轴上 Cedar 反而最顺**（见 §2）。
- SpiceDB（服务形态）与 Casbin（弱治理）不作组装首选。

## 1. OPA / Rego

- **成熟度**：v1.21.4（2026-10-23，release 资产含 `opa_windows_amd64.exe`）；**Apache-2.0**；CNCF graduated。**一手**：GitHub releases API、repo LICENSE。
- **嵌入**：官方 Go SDK（进程内）+ REST + WASM；**无官方 Python SDK**（非 Go 语言走 REST）。Python 进程内现实路径 = `opa eval` 子进程或 WASM+wasmtime；PyPI `opa-python-client`（MIT，个人维护）只是 REST 客户端。Styra 的 rego-py 疑似下线（仓库 404，未核对）。
- **可照搬**：default-deny 语义、**PEP/PDP 分离形状**（I/O Gate=PEP、判定引擎=PDP）、`deny contains reasons`（拒绝带理由 = "越权有明确记录"的现成形状）、`opa test` 策略单测范式、bundle 热更新 + decision logs。
- **归类**：通用基础件。

## 2. Cedar

- **成熟度**：引擎 crate 4.14.0（2026-10-17）；**Apache-2.0**；预编译 CLI 含 Windows x64。**一手**：crates.io API、repo README。
- **Python/Windows 嵌入**：官方无 Python 绑定；社区 **cedarpy**（PyO3，Apache-2.0）wheel 覆盖 **Windows x86_64、CPython 3.10–3.14**；功能含批量授权、PolicySet/Schema 复用、**策略模板链接 `with_linked`/`with_linked_batch`/`without_linked`——一次链接 = 一次 grant，移除链接 = 撤销**；通过官方全部 59,696 条 corpus 用例。
- **表达力核对**：principal/action/resource/context 四要素；`when`/`unless` 条件；datetime 类型（有效期 = `when { context.now < ... }`）；**路径作用域无内建语义，靠 resource.path 属性 + like/前缀建模**——语义由建模者定，与 01 §6.3"框架不预设通用策略"相容。
- **可照搬**：permit/forbid 显式授权数据 + 默认 deny、schema 校验（≈Registry 注册期静态校验）、模板链接（可撤销授权的现成形状）、decision+reasons 诊断。
- **归类**：通用基础件（授权语言 + 嵌入式引擎）。

## 3. SpiceDB / Casbin（不作组装首选）

- **SpiceDB**：v1.57.0（2026-10-20），Apache-2.0；**gRPC 服务 + 外部 datastore**，不是进程内库——单机单进程过重。抄语义（ReBAC + caveats 条件授权），不照搬服务。Windows 发布物未直接目击（未核对）。
- **pycasbin**：2.8.0（2026-02-02），Apache-2.0，纯 Python 零门槛；但 matcher 是通用表达式求值器（无 schema 校验、无形式分析），且近 8 个月无发布。只作"最轻兜底"对照。

## 4. MCP 规范 2025-06-18 修订——对 Registry 的增量

- **Tool annotations**：`readOnlyHint / destructiveHint / idempotentHint / openWorldHint`——与"静态范围 + 逆元声明"同构（destructiveHint≈有副作用）；**效应声明进工具清单已被业界标准化**，我们的逆元可从"自研字段"降级为"对齐业界字段 + 加逆元"。
- **outputSchema**：工具输出声明 schema——Registry 输入/输出契约的现成形状。
- **elicitation**：与"部分授权应有请求更多权限的路径"同一交互形状（语义参考）。
- **OAuth 2.1 授权模型**：MCP server = OAuth Resource Server（RFC 9728/8414/7591/8707）——若未来跨进程，授权服务器发现有现成标准；单机进程内不需要全套。
- **归类**：通用基础件（协议）。规范文本许可证未核对。

## 5. 证据强度与未核对

| 项 | 等级 |
|---|---|
| OPA/Cedar/SpiceDB 版本与许可证 | 一手（GitHub API、crates.io、repo LICENSE） |
| cedarpy / opa-python-client | 一手（README、PyPI） |
| MCP changelog / authorization / tools 页 | 一手（官方规范页） |
| OPA 具体性能数字 | 未核对（仅二手认知） |
| SpiceDB Windows 发布物、authzed-py | 未核对 |
| MCP 规范文本许可证、Styra rego-py | 未核对 |
