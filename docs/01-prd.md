# PRD

更新 2026-11-11。目标只在 [`00-goal.md`](00-goal.md)（G1–G4）。本文：背景、范围、术语、gate。

## 背景

**Fast · Trial and Error · From Zero。** Feature Restraint＝抑制规则（非 Non-goal）；评价 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)；取舍 [`adr/0015-build-or-reuse.md`](adr/0015-build-or-reuse.md)。

1. 工作方式可实验、可比较、可撤。  
2. provider 漂移 → 扩展边界可控（G4）。  
3. 熵增移出可见区优先（G2）。  
4. 缺 A/B 的扩张是错误（G1）。

排除：多机/云；外效应冒充内部状态；无对照扩面；第二运行时。

## 范围

1. A/B 优先（0014 / 0017）。  
2. 够用可逆。  
3. 最小核心；REUSE 契约；不搬第二运行时（0006 / 0015）。  
4. 单机；桌面/多语言 STOP（`270c9df`）。  
5. 冻结指令引擎；scripted agent＝AB 夹具；产品＝compiler + model + MCP（0018）；MCP＝拦截式 bash→可逆 FS（0022）。

## 术语

**两臂**：同条件左右方案；世界＝子树 `(路径,字节)`；首差不评分。  
**事件 / 指令**：外效应 vs Engine 变更；同序一流 → 模式（0019）。  
**EPOV**：Equivalence / Permission / Ordering / Verification（0025）。  
**七模块**：FS / Event Log / Snapshot / Reconstruction / External Adapter / Registry(Caps) / Execution Boundary（0026）。  
**消息块**：FS 可交换单位；完成双同步（0020）。  
**子树 / 可见区**：0009；熵增移出优先。

## Gate

需求 → 设计（ADR）→ 交付。无 ADR＝设计未记。排期 [`../ROADMAP.md`](../ROADMAP.md)。
