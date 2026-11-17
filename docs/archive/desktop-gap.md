# Desktop 使用差距（相对 views／偏好／内核）

更新 2026-11-16。**盘点，不排期、不偷决 D1／F15／A/B。**  
对照：[`views.md`](../views.md)、[`ui-user-preferences.md`](../detail/ui-user-preferences.md)、[`ui-modern-web.md`](../detail/ui-modern-web.md)；实现：[`../desktop/src/main.ts`](../../desktop/src/main.ts)、[`../desktop/src-tauri/src/lib.rs`](../../src/lib.rs)。

**一句话**：R1／R2 已可用；**R3（脚本→PortGraph 预览）已接线**。长期缺口仍是 Edit 行锚定、Brief 真编辑写盘（D1）、阻塞／重试与 A/B。

## 最近使用场景（先做、可验收）

面向「今天就能靠桌面干活」的最小闭环，**不**等 D1／锚定／A/B：

| # | 场景 | 用户动作 | 完成判据 |
|---|---|---|---|
| R1 | 工作区读写跑脚本 | Open／Init → 编辑路径 → Save／Run／Verify | 已基本可用 |
| R2 | Assay 投影与两臂比较 | Projection／Compare／Trial | 已基本可用 |
| R3 | **看脚本的端口图** | Edit 写脚本 → Plan；Brief 刷新（带脚本） | **已接线**：`plan_script` 附 `render_port_graph`；`brief_snapshot(script)`／`port_graph_json`；Brief 画 PortGraph 边 |
| R4 | CAS／tool-map／permission_id 暴露 | 接线即可 | **已接线**：permission_id／confidential；Assay `objects_grep`／`tool_map_list` |

**最近不包含**：拖拽改图写链、推进／重试、逻辑行批注、完整 `can(op,V)` UI。

## 长期开发缺口（后做、或未裁）

| # | 缺口 | 卡住什么 |
|---|---|---|
| L1 | Edit 逻辑行锚定＋批注入链 | views §3「全部记录」；无行级坐标 |
| L2 | Brief 真构建：拖模块／定端口／条件边并持久 | **D1** 推进写不写盘未裁 |
| L3 | 运行态真实阻塞／重试模型 | 阻塞语义＋是否写链未裁 |
| L4 | shadcn 源码积木／偏好系统化抛光 | 无机制未决，量大 |
| L5 | F15／A/B／接缝实现验收 | 策略冻结或 wire 未闭合 |

## 0. 刻度

| 级 | 含义 |
|---|---|
| **可用** | 桌面已接内核，普通人能完成该动作 |
| **半可用** | 有 UI／命令，但相对 views 缺关键形状或假实现 |
| **缺失** | views／偏好要求有、桌面没有或仅 disabled 占位 |
| **阻塞于未裁** | 机制未决（open-questions），做了就偷决 |

---

## 1. Edit（沉浸生产）

| 要求（views） | 级 | 证据 |
|---|---|---|
| 打开／初始化工作区 | **可用** | `workspace_open`／`workspace_init`；顶栏 Open／Init |
| 列路径、读、写（入链）、删、undo tip | **可用** | `list_paths`／`read_path`／`write_path`／`remove_path`／`undo_seq` |
| 跑脚本 + caps 勾选 | **可用** | `run_script` + net／rust／sql／model／**confidential**；**permission_id** 输入（空＝root） |
| 线性 plan 预览 | **可用** | `plan_script` → `plan::compile`＋`render`（**不是** PortGraph） |
| verify | **可用** | `verify_workspace` |
| Marginalia 双栏 | **半可用** | 左树／中编辑／右 `margin-rail` 有布局；右栏填的是 denial／记录摘要（`refreshMargin`），**不是**逻辑行锚定批注 |
| 逻辑行锚定 | **缺失** | 无行级坐标、无链上批注 fact；textarea 整文件编辑 |
| 主区无工具栏噪音 | **半可用** | 编辑区下方仍挂大块 script bar（跑脚本／plan） |
| 展示 `can(op,V)`／逆元清单 | **缺失** | 投影 JSON 可在 Assay 看；Edit 面无判定／逆元 UI |
| F09 non-root 权限 | **可用** | Edit 脚本栏 `permission_id`＋`confidential`；默认空＝root |

## 2. Assay（审计／比较）

| 要求 | 级 | 证据 |
|---|---|---|
| 投影／records／verify | **可用** | `projection_json`／`list_records`／`verify_workspace` → evidence stream |
| 两根比较（F07） | **可用** | `compare_roots` |
| 首差 trial | **可用** | `trial_diff` |
| 无分数／无胜负 | **可用** | 文案与输出均为 restorable／incomparable／path |
| `incomparable` 一等行 | **半可用** | 整段 JSON／文本推进流；非独立状态行组件 |
| Nord＋SMUI／shadcn 源码积木 | **缺失** | 纯手写 HTML／CSS；未进仓组件 |
| 浏览器中置证据审美 | **半可用** | 单列 stream 有；视觉未按偏好「柔和／少焦点」系统化 |

## 3. Brief（构建／运行）

| 要求 | 级 | 证据 |
|---|---|---|
| 构建／运行双态切换 | **半可用** | UI 双按钮＋`data-mode`；运行态「阻塞」＝**假装**标最后一个非 tip 节点（`renderBriefCanvas`），非真实阻塞模型 |
| 中央点阵网格＋左右轨 | **半可用** | 布局有（`.brief-shell`／`.n8n-canvas`）；节点来自 `brief_snapshot` 链记录线性铺开 |
| 端口图（plan 权威形状） | **半可用** | R3：脚本 → `PortGraph` 预览已接；仍不可编辑持久化（D1） |
| 构建态：摆模块／定端口／条件边 | **缺失** | 只能预览脚本图；无拖拽、无加边写链 |
| 运行态：真实阻塞／重试 | **阻塞于未裁** | 重试按钮 disabled；阻塞高亮是占位 |
| 推进是否写盘 | **阻塞于未裁** | D1；推进按钮 disabled |
| 适应画布 | **缺失** | `btn-brief-fit` disabled |

## 4. 内核已有、桌面未接线

| 能力 | CLI／库 | 桌面 |
|---|---|---|
| `objects-grep` | 有 | **无** command |
| `tool-map` | 有 | **无** |
| `PortGraph` | `plan::compile_port_graph` | **已接** Plan 文本＋Brief 预览；无编辑写盘 |
| `complete`／dialogue／context | 有 | **无**（无对话回合 UI） |
| checkpoint／restore | 有 | **无** |
| F09 `permission_id` | Caps 已支持 | Edit 脚本栏已暴露（+ `confidential` 授予）；默认空＝root |
| ACL／deny 可读解释 | machine 已记 denial | Margin 可显示一部分；无独立权限面板 |

## 5. 相对用户偏好（全仓）

| 偏好 | 桌面现状 |
|---|---|
| 布局克制 | 三视图壳尚可；Edit 脚本条＋Brief 双轨偏满 |
| 页面柔和 | 夜间主题固定；对比偏硬，未系统化 |
| 色克制 | 有限 accent；Assay／Brief 状态色仍多 |
| 重点极少 | 顶栏＋多 action 行；首屏信息偏多 |
| 光标／选中强调 | Brief 节点 `.selected` 有；Edit 路径选中弱 |
| 动效指路 | 几乎无进入／阻塞动效（MWG 也未在桌面任务里跑） |

## 6. 差距结论（怎么用这句话）

若「使用」＝**改受保护内容 + 跑脚本 + 验链 + 看投影／比两臂**：

→ **已基本可用**（Edit＋Assay 接线够日常 CLI 替代的一大半）。

若「使用」＝**按 views 做 Brief 模块设计／看真阻塞／Edit 行级批注 Assays**：

→ **不可用**：Brief 是演示壳；Edit 锚定缺失；端口图未进 UI。

**量级（非排期）**：

1. **接线刀**（小）：PortGraph／permission_id／confidential／objects-grep／tool-map（**已做**）。  
2. **Edit 锚定刀**（中）：行级坐标＋批注入链（依赖「全部记录」契约，形状需对齐 views §3）。  
3. **Brief 真画布刀**（大）：端口图编辑；阻塞模型；**卡在 D1／推进写盘未裁** 的部分不能偷做。  
4. **偏好抛光**（中）：按 `ui-user-preferences`＋MWG 收敛视觉／焦点／动效。

未裁项（做了就违规）：D1 推进写盘、F15 wire、A/B 解封、完整 `can(op,V)` 投影门。
