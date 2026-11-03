# P1-6 机密在间接读取上的挡法

检索日期：2026-11-03。来源：GitHub / GitLab 官方文档（掩码机制的明确局限）、gitleaks 官方仓库、Microsoft AppContainer 文档，全部一手。

> 注：brief 提到的 `secrets.UNBLOCKABLE_SURFACES` 在当前工作区不存在（工作区只有 `.git`、`.gitignore`、`search-brief.md`、`evidence/`），
> 因此本文 §5 的三类"挡不住"是按机制推出来的候选，需要与那份清单逐条对齐后再定稿。

---

## 0. 结论

**默认在执行层挡（沙箱 + 机密不进工作区），输出层只做兜底补丁。**

判断依据是一条不对称性：

- 执行层挡不住的后果是**命令失败**（`PermissionError`），失败可见、可审计、不泄露。
- 输出层挡不住的后果是**机密静默泄漏**，而泄漏一旦发生就不可召回。

所以让"默认失败"发生在执行层，输出层排在第二道。

两条一手事实支撑这个排序：

1. GitLab 文档明说：掩码只在**原样输出**时有效，"If a process outputs the value in a slightly modified way, the value can't be masked"，
   并且挂上了硬条件：单行、无空格、至少 8 字符。一次 `json.dumps`、一次 URL 编码、一次 `base64`，掩码就失效。
2. GitHub 文档对同类机制给出的是"be careful"，并明确"GitHub does not redact secrets that are printed in logs"的那条路径——
   这类机制本质上依赖"事先知道这个字符串是机密"。

输出层能挡的是"已知字符串的原样出现"，其余全部落在执行层的职责里。

---

## 1. 两种挡法的机制与代价

| | 执行层（沙箱 / ACL / 不入环境） | 输出层（扫描 + 替换） |
|---|---|---|
| 生效时机 | `open()` / `CreateFile()` 那一刻，内核判定 | 子进程已经读完、把内容写进管道之后 |
| 挡什么 | 按**路径**的访问 | 按**内容**的匹配 |
| 需要知道机密值吗 | 不需要 | 需要（精确匹配），或需要规则/熵（近似匹配） |
| 失败模式 | 命令报错，目标数据未读到 | 数据已流出，拦不住就是拦不住 |
| 主要成本 | ACL/AppContainer 配置、部分工具找不到 profile/证书而失败 | 每次输出 O(bytes) 扫描、需要维护规则、误报导致正常输出被吃掉 |
| 覆盖边界 | 机密在**允许读的路径里**时无效 | 机密被**变换/编码/分片**时无效 |
| 与"只追加"的关系 | 不产生额外状态 | 需要记录"发生了替换"，否则审计读到的和实际输出的不一致 |

两条边界必须同时承认：执行层管不住"允许读的目录里恰好有机密"，输出层管不住"变形后的机密"。
任何单一方案都会留下一个洞，所以组合是必须的，顺序才是选择。

---

## 2. 推荐的组合（四层，从外到内）

**第 1 层：让机密不出现在工作区。**
令牌、API key、凭据放 `state/secrets.db`（工作区之外），工作区里只有 `secret_ref`（一个不透明 id）。
间接读取的前提是"读得到"，这一层直接消灭大部分场景。

**第 2 层：能力判定（P1-8 的 grant）。**
工具层的读入口（H5 已挡单文件）与 exec 的 `read_scope` 都走同一套 capability 检查。
这一层负责"这次动作有没有资格读这个前缀"，包括 `grep -r`、`pytest`、`python -c` 等一切会读文件的动作。

**第 3 层：沙箱兑现（真正挡住 `grep -r`）。**
路径级检查对"程序内部自己遍历目录"无能为力，真正兑现靠 ACL：
给 AppContainer 的 Package SID 只授权工作区的公开区，`state/` 与用户配置目录在 ACL 上不给权限。
Microsoft 文档给出的模型是双主体求交集——"the permitted access is the intersection of that granted by the user/group SIDs and AppContainer SIDs"——
所以即使用户本身对这些文件有完全控制权，AppContainer 进程依然读不到。

**第 4 层：输出兜底。**
对仍可能出现在输出里的机密（远程服务返回的一次性令牌、用户贴进来的内容）做替换，
并在日志里记录"替换了 N 处"，不记录被替换的内容。

---

## 3. 第 4 层的具体形状

```python
class Redactor:
    def __init__(self, secrets: list[str], min_len=8):
        self.secrets = sorted(secrets, key=len, reverse=True)
        self.overlap = max(len(s) for s in self.secrets) - 1 if self.secrets else 0
        self.tail = ""            # 跨 chunk 的残留

    def feed(self, chunk: bytes) -> tuple[bytes, int]:
        data = self.tail + chunk.decode("utf-8", "surrogateescape")
        hits = 0
        for s in self.secrets:
            n = data.count(s)
            if n:
                data = data.replace(s, "[REDACTED]")
                hits += n
        # 保留末尾 overlap 个字符，防止机密跨 chunk 被切断
        self.tail, out = data[-self.overlap:], data[:-self.overlap]
        return out.encode("utf-8", "surrogateescape"), hits

    def flush(self) -> bytes:
        return self.tail.encode("utf-8", "surrogateescape")
```

四个非显然的点：

- **跨 chunk 边界**：流式替换必须保留 `len(最长机密)-1` 个字符的尾巴，否则一个 40 字节的令牌在 32 KB 边界处被切开就漏了。
  这是"输出层"最容易被漏掉的实现细节。
- **顺序：先替换、再截断**。先截断会把半个机密留在缓冲区里，替换逻辑再也匹配不上它。
- **记录数量，不记录内容**：`redactions: 3` 进日志；被替换的值不进日志、不进 blob。
- **不做反向替换**：一旦输出落盘，就按替换后的形态审计；不提供"查看原文"的入口。

对**未知**机密的近似检测（规则 + 熵，即 gitleaks 的做法：官方描述自己的引擎是 regex 加可选 entropy 校验）
只能作为告警，不能作为拦截依据。原因是它同时有假阴（没见过的格式）与假阳（随机 hex 串），
把它放在"拒绝输出"的位置会让正常结果变得不可用。

---

## 4. 为什么输出层不能当第一道

| 变形 | 原样匹配还能命中吗 |
|---|---|
| `json.dumps(token)` | 能（引号不影响子串） |
| `urllib.parse.quote(token)` | 不能（`/`、`+`、`=` 被编码） |
| `base64.b64encode(token)` | 不能 |
| `hashlib.sha256(token)` | 不能（这一般是安全的） |
| 拼成多行 / 中间插空格 | 不能 |
| 被 `zip` 或压缩后再输出 | 不能 |
| 只输出前 12 个字符（"预览"） | 不能，但已经泄露了足够用于碰撞/枚举的前缀 |

GitLab 的"稍微变形就失效"是这整张表的官方注脚；`quote()` 这类变形在日志里出现得极频繁（URL、JSON、shell 转义）。

还有一个更隐蔽的问题：**输出层的判定依赖"这个字符串是机密"这个前提**。
一旦机密是运行时才算出来的（例如远程服务返回的短期 token），它不在 `secrets` 列表里，
输出层完全没有机会命中——这条只能靠"不给网络、不打印响应全文"在执行层解决。

---

## 5. 明确挡不住的面（待与 `secrets.UNBLOCKABLE_SURFACES` 对齐）

按机制推出的四类，每一类都超出"再加一层"能解决的范围：

1. **侧信道**：退出码、耗时、文件是否存在、"文件大小变了"这类信息可以一比特一比特地把机密问出来。
   沙箱能阻止直接读，不能阻止"用行为回答是/否"——除非连这些动作一起禁止。
2. **用户主动提供**：人把机密贴进对话、贴进注释、写进 README。系统只能事后识别，不能事前阻止。
3. **允许路径内的机密**：机密本身放在工作区（`.env`、测试夹具、示例配置），而工作区是业务要读的。
   执行层按路径放行，输出层按值匹配，两者都不构成"结构性"保证。
4. **合法读取后的编码外传**：程序读到允许读的数据，把它编码进另一个文件或写进网络请求。
   无网络 + 只写工作区能把"外传"压到最小，但文件内容本身仍可能是敏感数据。

第 1 条与第 3 条可能对应 `UNBLOCKABLE_SURFACES` 里的条目，需要逐条比对确认覆盖面。

---

## 6. 不要抄什么

- **把"日志脱敏"当成安全边界**：GitHub / GitLab 的掩码都是尽力而为，官方文档自己就这么写。
- **只做正则 + 熵检测就当拦截**：gitleaks 的定位是"检测"（扫描仓库与文件），它输出的是一份报告；
  把报告机制放到在线路径上做拒绝，会把正常内容也拒掉。
- **给机密目录加"读保护"却仍把机密放进工作区**：路径检查对 `grep -r` 有效，对"程序已经把内容读进内存"无效，
  而后者恰恰是最常见的间接读取。
- **在 UI 层做脱敏**：UI 层看到的已经是从存储里读出的内容，存储与日志都已经泄漏过了。
- **把"替换了几处"做成可查询的明细**：那本身就是一份"机密在哪些输出里出现"的索引。

---

## 7. 没有共识 / 需自定的部分

- **"机密是否允许进工作区"没有通用答案**：有的产品（`.env` 工作流）默认允许，有的（Secrets Manager 注入）默认拒绝。
  本文建议默认拒绝，因为目标系统的整个设计是"状态即文件"，机密一旦成为文件就进入了事实链。
  这条需要用户明确确认，属于产品决策。
- **输出替换的记录粒度**：记录"发生了几处"是共识的下限；记录"在哪个工具的哪段输出"则会形成元数据泄漏面。
  没有权威做法，本文取最小记录。
- **近似检测是否上线**：没有共识。本文建议只在"导出/分享"这类显式动作上跑一次告警，日常执行路径不跑。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| GitLab 文档 · CI/CD variables | 掩码要求：单行、无空格、≥8 字符、限定字符集；"If a process outputs the value in a slightly modified way, the value can't be masked" 并给出 shell 转义导致失配的例子 | https://docs.gitlab.com/ci/variables/ |
| GitHub 文档 · Using secrets in GitHub Actions | 非 secret 的敏感值需 `::add-mask::VALUE` 才会被抹除；某些路径下"GitHub does not redact secrets that are printed in logs" | https://docs.github.com/en/actions/security-for-github-actions/security-guides/using-secrets-in-github-actions |
| gitleaks · README | 定位是检测仓库/文件/stdin 中的机密；规则以正则为主，可选 entropy 校验 | https://github.com/gitleaks/gitleaks |
| Microsoft Learn · Implementing an AppContainer | 双主体模型：有效权限是用户 SID 与 AppContainer SID 授权之交；AppContainer 位于 Low IL；需显式授予资源访问 | https://learn.microsoft.com/en-us/windows/win32/secauthz/implementing-an-appcontainer |
| Microsoft Learn · AppContainer isolation | 文件/注册表/网络/设备/进程/窗口隔离；"Read-only access is less restricted"，读写需按资源显式开启 | https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation |

---

## 9. 判据自检

brief 要求：两种挡法的代价对比 + 一条推荐 + 明确"哪一面挡不住"。

- 代价对比：§1 表格，按生效时机、挡的对象、失败模式、成本、覆盖边界五列对齐。
- 推荐：§0 + §2，执行层为默认、输出层兜底，四层顺序给出；理由是不对称的失败模式。
- 挡不住的面：§5 四类（侧信道、用户主动提供、允许路径内的机密、编码外传），并标注需与 `UNBLOCKABLE_SURFACES` 对齐——该文件不在工作区，无法核对原三条。
- 附带：§3 的流式替换代码（含跨 chunk 重叠、先替换后截断、只记数量）。
