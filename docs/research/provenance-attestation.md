# 溯源 / 证明 / 可复现实证：H1 证据链的成熟零件

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**
**对应判据：** [01-requirements.md](../01-requirements.md) H1/H3、R-3.2、X-3/X-10；[02-architecture.md](../02-architecture.md) 验证平面

---

## 0. 领域专家判定

- **签名/溯源是一套标准栈的三个部件，不竞争**：格式 = SLSA provenance（谓词）+ in-toto attestation（Statement 骨架）+ **DSSE**（信封）；操作 = **sigstore**；时间戳 = **RFC 3161 生态**。
- 时间戳实现专家 = 系统自带 `openssl ts`（注意：**本机 Windows PATH 无 openssl**——Windows 上要用 Python 库 rfc3161ng）；服务专家 = freetsa.org（免费，2026-03 新证书至 2040-02）+ 商业 CA 免费端点。

## 1. sigstore-python — 三个调研项在一个包里闭环

- **成熟度**：PyPI **4.5.1**，**Apache-2.0**，Python ≥3.10，Production/Stable；**CI 矩阵含 windows-latest**；`verify identity --offline` 离线可验；依赖 `rfc3161-client`（时间戳验证是默认环节）。
- **bundle 概念**：产物哈希 + 签名 + 证书 + 日志条目 + 时间戳，一个文件——H1"每份产物带来源声明"的现成载体。
- **砍什么**：keyless OIDC（本地无 CI 身份时用显式密钥，或本地密钥 + freetsa 盖戳 + 本地追加日志）。
- **归类**：专用框架（签名/溯源领域的操作专家）。

## 2. DSSE / SLSA / in-toto（格式与语义层）

- **DSSE**：规范 v1.0.2，Apache-2.0；PAE + payloadType + payload + signatures；采用方 = in-toto/TUF/sigstore/gittuf/GUAC。"拒绝规范化"直接回应自研签名格式"重排字段验签失败"的经典坑。
- **SLSA provenance**：**v1.2 是当前版（Approved），v1.1 已 Retired**；字段 = subject+digest、buildDefinition（externalParameters/internalParameters/resolvedDependencies）、runDetails。**语义注意**：SLSA 的 builder.id 是信任集中点，Reassay 的 H1 要求证据独立于模型陈述——对应物是"签名者 ≠ 被证明的陈述者"。规范许可 Community Specification License 1.0。
- **in-toto**：PyPI 3.1.0（2026-04-25），Apache-2.0，Purdue/NYU/NJIT；**classifier 无 Windows**；发版慢（3.0.0 2024-05 → 3.1.0 2026-04）。**layout/link 与 R-3.2 同构度最高**（授权矩阵 + 独立签名证据条目 + 产物规则 CREATE/DELETE/MODIFY/ALLOW/DISALLOW/REQUIRE/MATCH）——抄语义，不装包。

## 3. RFC 3161 时间戳

- 协议 RFC 3161（2001，RFC 5816 更新）；Python 库 **rfc3161ng 2.1.3**（MIT，纯 pyasn1）；验证端 openssl ts 零依赖（Linux/macOS；Windows 需 rfc3161ng 或装 openssl）。
- **砍掉逐动作盖戳**：只对批量记录文件的哈希盖一次戳（freetsa 官方推荐聚合做法）；TSA 证书 pin 后离线可验。
- 信任模型：RFC 3161 给"第三方时钟锚定"，与自建 Merkle 日志互补——日志给"改一条即断链"，时间戳给"何时存在"。

## 4. 透明日志：Trillian 退居维护，接班人 Tessera

- **Trillian 已宣布 maintenance mode**（Apache-2.0，Go，需 MySQL/MariaDB）；官方推荐后继 **Tessera**（v1.0.4 2026-07-16，Apache-2.0，Go library，**有 POSIX 文件系统驱动** = 纯本地文件即可跑）。
- **整条线无官方 Python 客户端**（PyPI 的 `trillian` 是他人占位包 0.0.0）——若用，形态是"验证端自研、写入端 Go 旁挂"。抄三个语义：追加即固化、签名 checkpoint、证明离线可验。

## 5. 重放=重建的成熟语义（Bazel / Nix）

- **Bazel Remote Execution API**：结果键 = 全部输入的摘要（X-5 的现成形式）；cache hit 先于执行（"重放"= 哈希命中即取回）；协议被 10+ 构建系统实现（Buck2/Pants/Recc）。它把"执行过"与"结果可用"分开，与 H3 同构。
- **Nix derivation**：输入闭包显式化——漏一个输入就构建不出，把 X-3 全量寻址变成**机械性质**而非记录纪律（R-3.2 的现成参照）；同输入→同路径→免重建。

## 6. 计量与评测工具（补新信息）

- **OTel Python**：opentelemetry-api 1.45.1，Apache-2.0；**Traces 与 Metrics 均 Stable，Logs 仍是 Development**。单机先落 ConsoleExporter/文件，不引入 OTLP 服务端。
- **inspect_ai**：0.3.286，MIT，Py ≥3.11，周级发版（Windows 沙箱细节未核对）。
- **promptfoo**：npm 0.125.1，MIT；**npm 发布自带 SLSA provenance attestation**（评测工具自己的产物就在带来源声明）；依赖整组 @opentelemetry/*。

## 7. 证据强度与未核对

| 项 | 等级 |
|---|---|
| sigstore-python / in-toto / rfc3161ng 版本与许可证 | 一手（PyPI JSON、repo） |
| SLSA v1.2 / DSSE v1.0.2 / RFC 3161 | 一手（规范原文） |
| Trillian 维护模式 / Tessera | 一手（repo README、releases API） |
| Bazel REAPI / Nix derivation 语义 | 一手（repo、官方指南） |
| OTel / inspect_ai / promptfoo | 一手（PyPI/npm JSON、GitHub API） |
| `rfc3161-client` 自身元数据 | 未核对 |
| inspect_ai Windows 沙箱细节、promptfoo Windows 官方声明 | 未核对 |
