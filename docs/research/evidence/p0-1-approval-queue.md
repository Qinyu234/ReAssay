# P0-1 待批准队列（approval / human-in-the-loop）

检索日期：2026-11-03。所有来源均为一手（官方文档 / 规范），无二手文章。
搜索 API（aisearch / search）本次返回 `insufficient balance`，全部改为直接抓取官方站点。

---

## 0. 结论

**业界没有一个 RFC 级的 approval 记录规范。** 但四处一手实现（polkit、Kubernetes CSR、GitHub Environments、GCP Access Approval）
在三点上完全一致：

1. **批准对象是一个持久化的"请求对象"**。请求先落盘，人再对它做决定。
2. **"申请"与"批准"是两个独立能力**，批准权绑定到具体资源/签名者，不跟着调用方走。
3. **决定一旦写入就不可撤销**（只能追加新的撤销事件），且终态互斥。

对我们（单机 Windows、本地回环、Python 3.11、零依赖、只追加、内容寻址、每个动作有逆指令）最贴合的是
**Kubernetes CSR 的形状**：请求对象 + `/approval` 子资源 + 独立 `approve` verb + 条件式终态。
Temporal / LangGraph 那种"进程内挂起等信号"的做法不适用：它们的恢复靠重跑节点，我们的恢复必须靠重放**已存盘的指令**。

---

## 1. 可直接抄的形状

### 1.1 事件（追加进 `approval.jsonl`，与 `forward.jsonl` 同构）

```jsonc
// 1) 请求
{"seq": 41, "prev": "sha256:9f1c...", "type": "approval.requested",
 "approval_id": "ap_01JB8Z...",            // ULID，全局可排序，人类可读
 "action_id": "act_01JB8Y...",             // 与幂等键同源，重放靠它去重
 "command_digest": "sha256:4d2a...",       // 规范化后的指令原文摘要，决定"重放哪一条"
 "capability": "fs.write",
 "targets": ["C:/proj/src/app.py"],        // 路径前缀或 blob 坐标
 "subject": {"kind": "principal", "id": "model:main"},   // 申请方：subject 取自申请记录，永不等于调用方
 "requested_at": "2026-11-03T12:40:11.238Z",
 "expires_at":   "2026-11-03T12:55:11.238Z",
 "policy_snapshot": "sha256:aa01...",      // 当时生效的 grants.jsonl 摘要
 "reason": "fs.write 未授权：C:/proj/src/app.py"}

// 2) 决定（不可修改，只能再追加）
{"seq": 42, "prev": "sha256:1b77...", "type": "approval.decided",
 "approval_id": "ap_01JB8Z...",
 "decision": "approved",                   // approved | denied | revoked | expired
 "decided_by": {"kind": "user", "id": "owner"},
 "decided_at": "2026-11-03T12:41:02.004Z",
 "comment": "本次允许",
 "policy_snapshot": "sha256:aa01..."}      // 与请求时一致才有效

// 3) 消费（重放成功后）
{"seq": 43, "prev": "sha256:2c03...", "type": "approval.consumed",
 "approval_id": "ap_01JB8Z...",
 "action_id": "act_01JB8Y...",
 "consumed_at": "2026-11-03T12:41:02.310Z",
 "forward_seq": 88,                        // 指向真正执行的那条 forward 记录
 "result": "ok"}
```

状态**不存字段，靠投影算**：`requested` 无 `decided` → pending；`decided=approved` 无 `consumed` → approved（可执行一次）；
有 `consumed` → 终态。这与现有"目录是投影"（06 §3.6）一致，不需要新增可变列。

### 1.2 状态机

```
            ┌────────── expired（sweep 时才发现，无需后台线程）──────────┐
            │                                                            ▼
 (无) ──► pending ──decide(approved)──► approved ──consume(一次)──► consumed(终)
            │                              │
            ├──decide(denied)──► denied(终) └──decide(revoked)──► revoked(终)
            └──cancel──────────► cancelled(终)
```

约束（照抄 CSR 与 GitHub 的三条硬规则）：

- `approved` / `denied` **互斥**，写入后不可移除；只允许追加 `revoked`（K8s CSR status.conditions 明文：
  "Approved and Denied conditions are mutually exclusive ... cannot be removed once added"）。
- **单次消费**：`approved` 只能用一次，消费后写入 `consumed`。第二次重放直接返回既有结果（幂等）。
- **过期在读取时判定**：`expires_at < now` 且无 `decided` → 视为 `expired`，不需要定时器。
- **决定必须绑定指令摘要**：执行前校验 `approval.command_digest == 当前指令 digest`，不一致即拒绝。
  这一条挡的是"批了 A，重放 B"。

### 1.3 权限：批准是独立能力，且禁止自我批准

K8s 用独立 RBAC verb 绑定到签名者：

```yaml
- apiGroups: ["certificates.k8s.io"]
  resources: ["signers"]
  resourceNames: ["example.com/my-signer-name"]   # 只对这个范围有批准权
  verbs: ["approve"]
- apiGroups: ["certificates.k8s.io"]
  resources: ["certificatesigningrequests/approval"]
  verbs: ["update"]
```

映射到我们的 Grant 行：新增 capability `approval.decide`，`paths` 填它能批准的能力前缀，
`expires` 与现有字段复用。**申请方（subject）不需要这条能力，批准方需要；两者不可能同时成立。**

K8s 的 RBAC 本身**没有**禁止自我批准（文档只在别处提醒风险）；GitHub 才有显式开关：

> "to prevent users from approving workflows runs that they triggered, select **Prevent self-review**"

所以我们要显式加一条校验：`decided_by.id != subject.id`，除非 policy 里显式给了 `break_glass`（见 1.5）。

### 1.4 审计字段（照 OPA decision log 的骨架）

OPA 每条决定都有：`decision_id`、`timestamp`、`requested_by`、`bundles[_].revision`（**当时用的是哪版策略**）、
`input`、`result`、`erased` / `masked`（被抹掉的字段路径）。

我们已经覆盖：`approval_id`≈decision_id、`decided_at`≈timestamp、`policy_snapshot`≈bundles.revision、
`subject`≈requested_by、`command_digest`+`targets`≈input、`decision`≈result。
缺的两个：**`erased`（哪些字段因机密被抹掉，供事后审计自证）**，以及 `trace_id` 式的整链关联号。

### 1.5 撤销与 break-glass

- **pending 阶段撤销** = `cancel`，终态 `cancelled`。（polkit 的 `CancelCheckAuthorization(cancellation_id)`，
  且 `cancellation_id` 重复会返回 `CancellationIdNotUnique` —— 说明业界确实把它当幂等键处理。）
- **approved 未消费阶段撤销** = `revoked`，终态。（polkit `RevokeTemporaryAuthorizationById`）
- **已消费后撤销** = **发逆指令**。这条边界必须写死在文档里，否则"撤销"会变成状态回退。
- **break-glass**：GCP Access Approval 是唯一给了完整词汇表的实现，终态共五种——
  `approved` / `denied` / `dismissed` / `revoked` / `expired`，另有 `auto approved`（
  "approval request may be automatically approved without the customer's action to address time-sensitive outages"，
  并明确记为 auto approved 状态）。请求还**带签名**（"cryptographically signed and verified"），
  且"Active access approval requests may be revoked at any time"。

### 1.6 如果坚持要"挂起"语义：只有两条可选，且都有代价

| 方案 | 恢复方式 | 代价 | 结论 |
|---|---|---|---|
| LangGraph `interrupt()` + `Command(resume=...)` | 检查点恢复后**从节点开头重跑** | 官方明说 "The node restarts from the beginning of the node where the interrupt() was called ... any code before the interrupt runs again" → 副作用必须先幂等 | **不采用**：等于重写指令，违背"重放原指令" |
| Temporal Signal | 工作流状态持久化，Signal 只改状态 | 恢复 = 重放事件历史；需要服务端 + 确定性约束 | **不采用**：单机零依赖装不下 |
| K8s CSR 式持久请求对象 | 执行器读请求 → 校验 → 执行 | 需要一个 sweep 处理过期 | **采用** |

Temporal 的 Signal / Update 区分值得抄进命名：**Signal = 异步、无返回**（批准这类"只改状态"的用它）；
**Update = 同步、有 validator，可在写入历史前拒绝**。我们的 `/v1/approvals/{id}/decide` 属于同步有返回值，
语义上更接近 Update，所以要在**写入 `approval.jsonl` 之前**做合法性校验（重复决定、已过期、无权批准），
校验失败不落盘。

---

## 2. 不要抄什么

- **polkit 的认证方式**：D-Bus + `setuid` helper（`AuthenticationAgentResponse2` 是修过安全问题的版本，
  0.114 起替代旧方法）。我们是本地回环 HTTP，不需要也不应该碰 setuid。
- **polkit 的 `CheckAuthorization` 阻塞模型**：`AllowUserInteraction` 会让调用同步阻塞到用户认证完成，
  还必须带 `cancellation_id` 才能取消。单进程同步阻塞会冻住我们的模型循环。
- **GitHub 的具体配额**：最多 6 个 reviewer、wait timer 分钟级、按 environment 分支规则。单机用户只有一个人。
- **OAuth 同意页 / 设备码全流程**：RFC 8628 的 `verification_uri` + `user_code` 是为"电视上没有输入设备"设计的，
  需要浏览器跳转。它有价值的部分只有错误码词汇：
  `authorization_pending` / `slow_down`（轮询间隔 +5s，且**后续所有请求**都要加）/ `access_denied` / `expired_token`，
  以及"除这两个错误码外一律停止轮询"。我们**不轮询**，但可以复用这四个终态词。
- **Kubernetes 的 GC 控制器**：CSR 的清理策略是 `Approved/Denied/Failed 1 小时删、Pending 24 小时删`。
  我们是只追加不删，改成"过期只是投影状态"，物理记录永久保留。
- **K8s `SubjectAccessReview` 的三值语义可以直接借，但不要当成"批准"**：
  `allowed=false` + `denied=false` = "授权器没有意见"，`evaluationError` 单独一栏。
  这条对我们是提醒：**"没意见"和"拒绝"必须分开**，否则 denied 会污染审批触发条件。

---

## 3. 与现有代码的接口差异（照 brief 判据自检）

判据要求：能画出"被拒 → 生成 approval 请求 → 人允许 → 重放原指令 → 成功"，且拒绝/超时/撤回都有终态。

- 当前 `Gateway.open` 在未授权时直接 `denied` 并结束 → 改为**返回 `Pending, approval_id`**，
  不再抛异常终止；模型侧拿到 `approval_id` 后可以选择等待或继续别的步骤。
- 现在缺的列（相对 `forward.jsonl`）：`approval_id`、`command_digest`、`policy_snapshot`。
  其中 `command_digest` 是硬需求——没有它，"重放原指令"无法与"重写一条新指令"区分。
- 现有 `Grant` 字段（subject/capability/version/paths/issued_by/expires/max_cost/snapshot）够用，
  只需新增 capability `approval.decide`，不必新增表。
- 悬空请求的收尾：`expires_at` 由生成时确定（建议 15 分钟，与 CSR 的 1 小时、GCP 的可撤销语义取中间），
  读取时判过期即可，无需后台线程 —— 但**必须**在 `approvals` 列表接口里把 `expired` 显式算出来，
  不能让调用方看到一堆"永远 pending"。

---

## 4. 一手来源

| 来源 | 关键内容 | 链接 | 备注 |
|---|---|---|---|
| polkit Authority D-Bus 接口 | `CheckAuthorization(subject, action_id, details, flags, cancellation_id) → {is_authorized, is_challenge, details}`；`details` 含 `polkit.temporary_authorization_id`、`polkit.retains_authorization_after_challenge`、`polkit.dismissed`；`TemporaryAuthorization{id, action_id, subject, time_obtained, time_expires}` | https://polkit.pages.freedesktop.org/polkit/eggdbus-interface-org.freedesktop.PolicyKit1.Authority.html | 一手；`AuthenticationAgentResponse2` 自 0.114 起 |
| polkit AuthenticationAgent 接口 | `BeginAuthentication(action_id, message, icon_name, details, cookie, identities)`；用户关闭对话框须返回 `Cancelled` | https://polkit.pages.freedesktop.org/polkit/eggdbus-interface-org.freedesktop.PolicyKit1.AuthenticationAgent.html | 一手 |
| Kubernetes CSR 文档 | 必须批准才签发；`Approved/Denied` 互斥且**写入后不可移除**；`/approval` 子资源；独立 `approve` verb 绑 `signers/<name>`；GC 1h/24h | https://kubernetes.io/docs/reference/access-authn-authz/certificate-signing-requests/ | 一手（v1.37 文档站） |
| Kubernetes CSR API 参考 | `conditions` 三种类型、`lastTransitionTime`/`lastUpdateTime`/`reason`/`message` 字段 | https://kubernetes.io/docs/reference/kubernetes-api/certificates/certificate-signing-request-v1/ | 一手 |
| Kubernetes SubjectAccessReview | `allowed` / `denied` / `evaluationError` / `reason` 三值语义 | https://kubernetes.io/docs/reference/kubernetes-api/authorization-resources/subject-access-review-v1/ | 一手，"没意见"≠"拒绝" |
| GitHub Environments | Required reviewers、**Prevent self-review**、wait timer、admin bypass；保护规则通过后才可读环境 secrets | https://docs.github.com/en/actions/managing-workflow-runs-and-deployments/managing-deployments/managing-environments-for-deployment | 一手 |
| GitHub pending deployments API | `GET /actions/runs/{id}/pending_deployments` 返 `{environment, wait_timer, wait_timer_started_at, current_user_can_approve, reviewers[]}`；`POST` 体 `{environment_ids[], state: approved\|rejected, comment}`；`GET /approvals` 返 `{state, comment, environments[], user}` | https://docs.github.com/en/rest/actions/workflow-runs | 一手；API 版本 `2026-03-10` |
| GitHub Deployments API | 状态枚举 `error / failure / pending / in_progress / queued / success`；`auto_inactive` | https://docs.github.com/en/rest/deployments/deployments | 一手 |
| Temporal 消息传递 | Signal=异步无返回；Update=同步可等待、带 validator 可在写历史前拒绝 | https://docs.temporal.io/encyclopedia/workflow-message-passing | 一手 |
| Temporal HITL cookbook | 用 Signal 传批准；durable timer 做超时；"等待期间不消耗计算资源" | https://docs.temporal.io/ai-cookbook/human-in-the-loop-python | 一手 |
| LangGraph interrupts | `interrupt()` 存检查点挂起；`Command(resume=...)`；**节点从开头重跑**；需同 `thread_id`；用 interrupt id 配对 | https://docs.langchain.com/oss/python/langgraph/interrupts | 一手；`response_schema` 需 `langgraph>=1.2.12` |
| OPA decision logs | `decision_id` / `timestamp` / `requested_by` / `bundles[_].revision` / `input` / `result` / `erased` / `masked` | https://www.openpolicyagent.org/docs/management-decision-logs | 一手；审计字段骨架 |
| RFC 8628（OAuth Device Grant） | `expires_in` / `interval`；`authorization_pending`、`slow_down`（间隔 +5s 且持续）、`access_denied`、`expired_token`；其他错误码必须停止轮询 | https://www.rfc-editor.org/rfc/rfc8628.txt | 一手规范，2019-08 |
| GCP Access Approval | 终态 `approved/denied/dismissed/revoked/expired` + `auto approved`；请求带签名；"Active access approval requests may be revoked at any time" | https://cloud.google.com/assured-workloads/access-approval/docs/overview | 一手；唯一的完整终态词汇表 |

---

## 5. 明确没有共识的地方

- **没有统一的 approval 记录 schema 或 RFC。** 五处实现各自发明字段名（`is_authorized` / `approved` / `state` / `decision`）。
  能对齐的只有语义层面的行为。
- **"过期后是否允许重新激活"没有共识。** K8s 直接删；GCP 停在 `expired`；RFC 8628 允许"发起新的 device authorization"。
  我们选**不允许**（重新申请生成新 `approval_id`），因为旧请求一旦能被激活，`policy_snapshot` 就会失真。
- **"批准人必须与申请人不同"这条约束缺乏普遍性。** K8s 靠 RBAC 不给权限；GitHub 给显式开关；polkit 靠认证身份。
  我们把它做成默认开启的校验，`break_glass` 显式豁免并单独记一条审计。
