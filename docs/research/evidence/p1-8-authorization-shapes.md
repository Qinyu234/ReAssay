# P1-8 授权管理的成熟形状（API + UI）

检索日期：2026-11-03。来源：OpenFGA 概念文档、SpiceDB（schema / relationships / consistency）、Casbin（函数与 Management API），全部一手。

---

## 0. 结论

**我们的 `Grant` 与 ReBAC 系（OpenFGA / SpiceDB）最大的差异在"资源"这一维：它们用对象 id，我们用路径前缀。这一维已有成熟表达（Casbin 的 `keyMatch` 系列），其余字段大多能找到同构物，真正缺的是"解释为什么允许"的接口与 UI。**

字段级对照的净结论：

| 我们的字段 | 对应物 | 判断 |
|---|---|---|
| `subject` | FGA `user` / SpiceDB subject | 同构；它们支持 userset（组）继承，我们暂时没有 |
| `capability` | FGA `relation` / SpiceDB `permission` | 同构；它们是"关系名"，我们是"能力名 + 版本" |
| `version` | 无直接对应（它们版本化 **schema**，不版本化单条关系） | 我们独有，且合理：老 grant 不应因能力定义升级而获得新语义 |
| `paths` | Casbin `obj` + `keyMatch*` | 表达力等价，语义需要写死（见 §3） |
| `issued_by` | 无（FGA/SpiceDB 的 tuple 不带签发者） | 我们独有，审计价值高 |
| `expires` | SpiceDB caveat（条件关系，检查时求值） | 同族；caveat 更通用，我们只需要时间一项 |
| `max_cost` | 无 | 我们独有 |
| `snapshot` | Zanzibar zookie / SpiceDB ZedToken | **同构**，且我们独立落到了同一个概念上 |

`snapshot` 这条最值得记一笔：SpiceDB 的一致性 API 就用一个不透明 token 表达"这次判定基于哪个时点"，
并提供 `at_least_as_fresh` 与 `at_exact_snapshot` 两档。我们的 `snapshot` 字段天然可选 `at_exact_snapshot` 语义——
"这条 grant 的意思，是它签发那一刻的状态"，这正是可审计授权应有的读法。

---

## 1. 三家模型的最小对照

| | OpenFGA | SpiceDB | Casbin |
|---|---|---|---|
| 基本单元 | tuple `user:anne` + `member` + `team:eng` | relationship `document:readme#editor@user:emilia` | policy 行 `(sub, obj, act, eft)` |
| 资源标识 | 类型 + id（`repository:auth0/express-jwt` 这类字符串 id） | 类型 + id，`#relation` 后缀 | 任意字符串，交给 matcher |
| 条件 | 模型内条件（依版本） | **caveat**：可命名表达式，如 `ip_allowlist(user_ip, cidr)`，检查时求值 | matcher 里写表达式 |
| 组/继承 | userset：`organization:org_x#members` | userset：同样的 `#relation` 形式 | 角色继承需自己建模（`g` 规则） |
| 一致性 | 读时按 store/模型版本 | **ZedToken**：`minimize_latency` / `at_least_as_fresh` / `at_exact_snapshot` / `fully_consistent` | 本地策略，无此概念 |
| 管理接口 | REST：按 store 写/删 tuple，check/read/expand | gRPC/REST：`WriteRelationships`、`CheckPermission`、`ExpandPermissionTree` | **库级 API**：`AddPolicy` / `RemovePolicy` / `Enforce`，无标准 REST |

三家共同点：**判定与存储分离**。写入的是"关系/策略行"，查询的是"能不能"，中间由模型定义。
我们的 `grant` 行 + 能力判定是同一个结构，方向一致。

---

## 2. 表结构：需要补的两处

```sql
CREATE TABLE grants (
  grant_id     TEXT PRIMARY KEY,
  subject      TEXT NOT NULL,          -- "user:owner" / "token:rt_..." / "tool:exec"
  capability   TEXT NOT NULL,          -- "fs.read" / "exec"
  version      INTEGER NOT NULL,       -- 能力定义版本
  resource_kind TEXT NOT NULL,         -- 'path' 目前唯一值，留扩展位
  resource_op  TEXT NOT NULL,          -- 'exact' | 'prefix'（新增，见 §3）
  paths        TEXT NOT NULL,          -- JSON 数组，规范化后的路径
  issued_by    TEXT NOT NULL,
  issued_at    TEXT NOT NULL,
  expires_at   TEXT,
  max_cost     INTEGER,
  snapshot     TEXT,                   -- 签发时的状态摘要（≈ ZedToken）
  revoke_of    TEXT                    -- 撤销事件指向被撤销的 grant_id
);
```

两处新增：

- **`resource_kind` / `resource_op`**：把"路径前缀"这件事从隐含约定变成数据。
  今天的 `paths` 一列同时承担"精确文件"与"前缀"两种语义，读代码才能分辨，UI 也无法如实展示。
- **`revoke_of`**：FGA 用"删除 tuple"，SpiceDB 用 `DeleteRelationships`，Casbin 用 `RemovePolicy`——
  它们都是**销毁式**的。我们只追加，所以撤销必须是一条新行指向旧行，判定时"存在未撤销的 grant"才算数。

维持不变的部分（与三家一致）：**没有 deny 规则**。FGA 的 check 是"关系是否存在"，SpiceDB 是"权限是否可计算"，
Casbin 的 `eft` 虽然是显式字段，但它的 deny 需要 `priority` 与匹配顺序才谈得上正确，属于最容易被写错的部分。
我们的 grant 表天然是 allow-only，撤销即失效，语义闭合。

---

## 3. 资源维度：路径前缀该怎么定死

这是 brief 特别点名的一维。Casbin 把"资源是路径"做成了内置函数族，且刻意区分了五种匹配：

| 函数 | 模式 | 匹配对象 |
|---|---|---|
| `keyMatch` | `/alice_data/*` | URL 路径 + `*` |
| `keyMatch2` | `/alice_data/:resource` | 路径 + `:参数` |
| `keyMatch3` | `/alice_data/{resource}` | 路径 + `{}` 占位 |
| `keyMatch4` | `/parent/{id}/child/{id}` | 同名占位必须相同值 |
| `keyMatch5` | `/alice_data/{id}/*` | 允许 query string |

这组函数说明一件事：**"路径前缀"至少有"按字符"与"按路径段"两种读法**，而且两者行为不同：

- 字符前缀：`/src` 会匹配 `/src2/app.py`。
- 段前缀：`/src` 只匹配 `/src/...`。

我们的 `paths` 必须选一种并写进文档。建议**段前缀**（`keyMatch2` 的形态），理由是它不会意外跨目录，
且与"目录是投影"（brief 里 06 §3.6）一致——授权作用在目录树上，就该按段比较。

配套的三条规范化规则，缺一条就会出现"看起来授了权、实际没生效"或"越权"：

1. 分隔符统一为 `/`（Windows 的 `\` 在入库前转换）。
2. 大小写：Windows 文件系统默认不区分，比较时统一小写；记录时保留原样。
3. 解析 `..` 与符号链接：入库前 `realpath`，`..` 已消解。

---

## 4. REST 命名

| 系统 | 风格 | 关键端点 |
|---|---|---|
| OpenFGA | 资源 + 动作 | 按 store 的 write / check / read / **expand** |
| SpiceDB | 动词式 RPC | `WriteRelationships`、`CheckPermission`、**`ExpandPermissionTree`** |
| Casbin | 无标准 REST | 库方法 `AddPolicy` / `RemovePolicy` / `Enforce` |
| 我们 | `/v1/grants` + `/v1/tokens` + `/authority` 页 | 已有 |

两个可以直接借的端点，补上就够：

- **`POST /v1/grants/check`**：dry-run 判定，入参 `{subject, capability, path, snapshot?}`，出参 `{allowed, matched_grant_id, reason}`。
  FGA 的 `check` 就是这个形状，且它必须能回答"为什么"——否则 UI 上"他为什么能读"只能靠人肉翻列表。
- **`GET /v1/grants/{id}/explain`**：SpiceDB 的 `ExpandPermissionTree` 对应物。
  我们的模型没有组继承，展开树退化为一层，输出就是"命中的那条 grant + 它的签发者/有效期/snapshot"。
  名字用 `explain`：我们的输出是一句话，`expand` 暗示的是一棵树。

不借的部分：FGA 的"store"划分。它是多租户隔离单位，我们单机单工作区，多一层 store 只会让 URL 变长。

---

## 5. UI 信息架构

**业界没有标准**：OpenFGA 与 SpiceDB 都提供 Playground / 控制台用于**建模调试**，面向的是集成开发者；
Zanzibar 论文不涉及 UI。真正可参照的是云 IAM 的策略编辑器，而那套的复杂度来自"策略语言"，我们不采用。

按我们的字段与判定模型，最小可用的三块：

1. **列表**：`subject × capability × resource` 三列 + 状态（有效 / 已过期 / 已撤销）。
   状态是推导值，由 `expires_at` / `revoke_of` 实时算出，避免三处不同步。
2. **解释**：从"某个 subject 想读某个路径"出发，回答"允许/拒绝 + 命中的 grant + 依据哪条 policy"。
   这一块必须有，因为它是 P0-1 审批页的直接依赖——审批人要知道"这条请求补上了哪个缺口"。
3. **即将过期**：按 `expires_at` 排序的下周视图。过期是静默失败（昨天能读、今天不能），
   没有这块，用户只会看到"突然坏了"。

---

## 6. 不要抄什么

- **Zanzibar 的 userset 重写规则**（`viewer = direct | editor | parent->viewer`）：
  它解决的是"权限沿对象图传播"，我们只有扁平 subject + 路径前缀，引入重写引擎会把判定变成一个小型解释器。
- **SpiceDB 的 caveat 表达式语言**：`ip_allowlist(user_ip, cidr)` 这类表达式需要一套求值器与类型检查；
  我们只需要"时间 + 成本"两个条件，用列表达即可。
- **Casbin 的 `model.conf` + `policy.csv`**：策略即文件、可被编辑器改动、不经过授权闸门，
  与"权限是数据、只追加、可审计"直接冲突。
- **`eft` 的 deny 规则**：理由见 §2 末尾——没有优先级机制时，deny 与 allow 的先后是未定义行为。
- **FGA 的多 store**：单机场景下是纯粹的 URL 噪音。
- **销毁式的 `RemovePolicy` / `DeleteRelationships`**：与只追加冲突，撤销必须是新事件。

---

## 7. 没有共识 / 需自定的部分

- **授权管理 UI 没有权威形态**：OpenFGA/SpiceDB 的界面服务建模者，云 IAM 的界面服务策略编写者，
  两者服务的目标是让建模者与策略编写者调试，面向"给普通人看谁被允许做什么"的界面没有先例。本文给的三块（列表 / 解释 / 即将过期）是工程取舍。
- **路径前缀的语义没有标准**：Casbin 提供了五种函数却不说哪种"对"，因为它取决于被保护的对象是 URL 还是文件。
  我们按文件系统选段前缀，需要在文档里明确写死，否则每个调用点都可能自行解释。
- **要不要组继承**：FGA/SpiceDB 都以 userset 为核心，我们没有。加入的代价是判定要处理环、要缓存展开结果。
  当前 `subject` 直接写 `token:` / `tool:` / `user:` 够用；等到出现"团队"这个概念再评估。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| OpenFGA · Concepts | tuple 由 user / relation / object 构成；object = type + identifier（如 `repository:auth0/express-jwt`）；user 可为 userset `organization:org_x#members`；store 是隔离单位，模型可多版本 | https://openfga.dev/docs/concepts |
| SpiceDB · Schema | `definition` 定义对象类型；`relation` 定义关系；**caveat** 是"expressions that can return true or false"，附在关系上，`CheckPermission` 时求值 | https://authzed.com/docs/spicedb/concepts/schema |
| SpiceDB · Relationships | 关系语法 `document:readme#editor@user:emilia`；写入用 `WriteRelationships`，配合数据库事务做两阶段提交 | https://authzed.com/docs/spicedb/concepts/relationships |
| SpiceDB · Consistency | 四档一致性；`at_least_as_fresh` / `at_exact_snapshot` 用 ZedToken 指定时点；`at_exact_snapshot` 可能因 GC 返回 Snapshot Expired | https://authzed.com/docs/spicedb/concepts/consistency |
| Casbin · Functions | `keyMatch`（`*`）、`keyMatch2`（`:`）、`keyMatch3`（`{}`）、`keyMatch4`（同名占位同值）、`keyMatch5`（允许 query） | https://casbin.org/docs/function |
| Casbin · Management API | `AddPolicy / RemovePolicy / GetPolicy / Enforce(sub, obj, act)`；"If the rule already exists, the function returns false and the rule will not be added"（天然幂等） | https://casbin.org/docs/management-api |

---

## 9. 判据自检

brief 要求：核对表结构、REST 命名、UI 信息架构；重点是 `Grant` 字段与它们的差异，尤其是"资源"维。

- 字段差异：§0 表格逐字段给出对应物与判断（`snapshot` ↔ ZedToken、`expires` ↔ caveat、`version`/`issued_by`/`max_cost` 为我们独有）。
- 资源维度：§3，Casbin 五种 `keyMatch` 的差异说明"按字符 vs 按路径段"是必须选定的语义，建议段前缀 + 三条规范化。
- 表结构：§2，补 `resource_kind` / `resource_op` / `revoke_of`；维持 allow-only。
- REST：§4，补 `check`（dry-run）与 `explain`；不借 store 划分。
- UI：§5。业界无标准，明确说明，并给出三块最小结构。
