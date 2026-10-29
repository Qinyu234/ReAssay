# 最小工具契约（参数级）

**版本：** 0.4（2026-10-30 补：`todo` 入集、模型视角的调用形态移到 [tool-environment.md](tool-environment.md)）
**状态：** 候选契约。**先定参数，再写实现。**
**上游：** [minimal-tools-audit.md](minimal-tools-audit.md)（为什么是这些工具）、[01 §3/§4/§6.3](../01-requirements.md)（H1–H6、X-5/X-6/X-13）
**配套：** [tool-environment.md](tool-environment.md)（**模型怎么"用"这些工具**：调用形态、命令文法、可逆指令清单、虚/实边界）
**用户要求（2026-10-30）：** ①"给出 read, write, edit 等工具的全部参数"；②"我不可能让模型直接操作 bash，只是让它名义上调用 bash，我自己再解析一遍，只允许我注册的工具执行"；③"我只要在模型这边，给他包装一个环境……实际是什么不还是我说了算"。

> **0.4 的两处改动**：
> 1. **补上 `todo`**——审计表把它漏了。一次只做一件事的框架必须让模型记"还剩什么"，否则长任务在上下文压缩后必丢。它是**纯虚**工具（不是文件、不进快照、不产生完成信号）。
> 2. **两份文件分工**：本文件管**字段与返回**；[tool-environment](tool-environment.md) 管**模型看到的形态**（怎么发指令、命令文法、可逆清单、哪些是虚的）。

---

## 0. 读这份契约前必须知道的四件事

1. **参数写在 JSON 里，不写在命令行里。** 用户举例 `edit fileA.md line 1-50 "BBB"` 是**形状**（哪个文件、哪一段、换成什么），不是语法。命令行的 `line 1-50` 换成结构化字段，见 §3.3 的 `edits[]`。
2. **每个工具都隐式携带 `snapshot`。** 01 X-5：操作必须指认快照。它不是"可选的额外参数"，是**内核在调用边界加进去的**（`Instruction.snapshot` 已经在 kernel v1 里），模型不该也不能自己编一个。
3. **参数里没有 `path` 之外的"授权"字段。** 模型不能说"我有权限"。授权在工具之外判定（H2）。
4. **参数里没有"完成"字段。** 没有任何工具能声明任务完成（H1 + 审计表 §3.4）。

---

## 1. 参照的一手契约（及位置）

| 来源 | 一手位置 | 取到的是什么 |
|---|---|---|
| **Pi 参数** | `packages/coding-agent/src/core/tools/{read,write,edit,bash}.ts`（raw 源文件，2026-10-30 取） | 字段名、类型、描述原文 |
| **Pi 返回** | 同上文件的 `execute()` 与 `details` | **模型看到的文本**与**程序拿到的结构**（见 §2） |
| **Pi 匹配** | `.../tools/edit-diff.ts` 的 `fuzzyFindText` / `normalizeForFuzzyMatch` / `countOccurrences` | 模糊匹配的真实规则（见 §3.3.3） |
| **Pi 截断** | `.../tools/truncate.ts` | `DEFAULT_MAX_LINES = 2000`、`DEFAULT_MAX_BYTES = 50 * 1024`；`truncateHead` 用于读、`truncateTail` 用于 bash |
| **Pi 路径** | `.../tools/path-utils.ts` 的调用点 | `read` 用 `resolveReadPathAsync`、写用 `resolveToCwd` |
| **mini-swe-agent** | `src/minisweagent/models/utils/actions_toolcall.py`（本地） | `bash` 只有一个 `command` 字段；**没有 cwd、没有 timeout** |
| **mini-swe-agent** | `src/minisweagent/config/mini.yaml`（本地） | `timeout: 30` 在**环境配置**里，不在工具参数里 |
| **Codex 环境擦除** | `openai/codex` `docs/config.md` 的 `shell_environment_policy`（固定 commit `4f46360a`，一手） | 默认删名称含 `KEY`/`SECRET`/`TOKEN` 的变量；可 `inherit = "core"` / `"none"`（§3.4.2 要用） |

> **Pi 的 `edit` 没有行号参数。** 源文件 schema 只有 `path` + `edits[]{oldText,newText}`。用户举的 `line 1-50` **不是 Pi 的形态**——§3.3.2 解释为什么我们**也不加行号**。

---

## 2. 参照的原始契约 + 真实返回（全部一手）

### 2.1 Pi `read`

```ts
// 参数
{ path: string, offset?: number, limit?: number }   // offset 1-indexed
```

**对模型说的那句话**（`execute` 返回的 `content[0].text`）：**直接就是文件内容**，没有包裹、没有成功提示。
**`details`**：`{ truncation?: TruncationResult }`，其中

```ts
{ content, truncated, truncatedBy: "lines"|"bytes"|null, totalLines, totalBytes,
  outputLines, outputBytes, lastLinePartial, firstLineExceedsLimit, maxLines, maxBytes }
```

**失败**：`throw`——`Operation aborted` / `需要可读` 的 fs 错误。**模型看到的是错误字符串，不是一个错误码。**

### 2.2 Pi `write`

```ts
// 参数
{ path: string, content: string }
```

**对模型说的那句话**：

```text
Successfully wrote to <path>
```

**`details`**：`undefined`。
**失败**：`throw`（`Operation aborted` 或 fs 错误）。

### 2.3 Pi `edit`

```ts
// 参数
{ path: string, edits: [{ oldText: string, newText: string }] }
```

**对模型说的那句话**：

```text
Successfully replaced <N> block(s) in <path>.
```

**`details`**：

```ts
{ diff: string, patch: string, firstChangedLine?: number }
```

- `diff`：带行号的展示串（`generateDiffString`，4 行上下文）；
- `patch`：标准 unified patch（`generateUnifiedPatch`，`context: 4`）；
- `firstChangedLine`：新文件里第一处改动的行号（给编辑器跳转用）。
- **注意**：`diff` 与 `patch` **不在模型看到的文本里**，模型只拿到那一句话；完整改动要从 `details` 取（UI/日志用）。

**失败是 `throw`，错误文案区分得很细**（一手原文）：

| 情形 | 文案 |
|---|---|
| 找不到 | `Could not find the exact text in {path}. The old text must match exactly including all whitespace and newlines.` |
| 不唯一 | `Found {n} occurrences of the text in {path}. The text must be unique. Please provide more context to make it unique.` |
| 重叠 | `edits[{i}] and edits[{j}] overlap in {path}. Merge them into one edit or target disjoint regions.` |
| 空片段 | `oldText must not be empty in {path}.` |
| 无改动 | `No changes made to {path}. The replacement produced identical content.` |

多片段时文案变成 `Could not find edits[{i}] in …`、`Found {n} occurrences of edits[{i}] in …`。

### 2.4 Pi `bash`

```ts
// 参数
{ command: string, timeout?: number }   // timeout 秒，可选，无默认
```

**对模型说的那句话**：合并后的 stdout+stderr（截断后）。**没有成功提示。**
**`details`**：`{ truncation?, fullOutputPath? }`；程序侧另有

```ts
{ output, truncated, full_output_path?, exit_code, wall_time_seconds }
```

**非零退出码也 resolve**（不是 throw）——"是不是失败"由调用方判断，不是工具判断。

### 2.5 mini-swe-agent `bash`

```ts
{ command: string }
```

**观察文本**（`observation_template`，一手）：不是裸输出，而是一段 JSON——

```json
{ "returncode": 0, "output": "...", "exception_info": "" }
```

超长时改成 `output_head` / `output_tail` / `elided_chars` 三段，并给 `"warning": "Output too long."`。
**格式错误走另一条路**：`FormatError` 抛给 agent，由 `format_error_template` 渲染成一条**用户消息**喂回模型，连续 3 次就退出（`max_consecutive_format_errors`）。

---

## 3. 我们的契约

### 3.0 共同部分

| 项 | 规定 | 依据 |
|---|---|---|
| **传输形态** | JSON object，字段名 `snake_case`，与 `Instruction` 现有字段风格一致 | `interface.py` 的 `Instruction` |
| **隐式参数 `snapshot`** | 由内核在 `Instruction.snapshot` 上填；模型看不到、传不进 | X-5 |
| **隐式参数 `subject` / `capability`** | 同上，由调用方身份与工具声明决定 | H2 |
| **路径语义** | **相对工作区根**，先规范化（反斜杠统一、`..` 逃出根即拒绝），再判前缀 | `state.normalize_path` |
| **绝对路径** | **接受**，但必须在工作区根内；根外一律拒绝 | X-5 + 工作区冻结 |
| **失败统一成结构**，不用裸字符串 | `{ ok:false, error:{ code, message, retryable } }` | 见 §3.0.1 |
| **每个结果都写一条 OBSERVATION** | 工具结果进事实链；`EXECUTION` 不因它成立 | H1 |

#### 3.0.1 为什么我们的返回比 Pi 多一层结构

Pi 把成功信息写成人话（`Successfully wrote to …`），把失败写成**抛出的字符串**。这对人友好，对**记录**不友好：H1 要求事实可核验，而"一句自然语言"没法被代码判定。

所以我们的返回固定三段：

```jsonc
{
  "ok": true,
  "text": "……",              // 给模型看的（尽量简短，不必是 JSON）
  "data": { },                // 给程序/记录用的结构（含 truncation、diff、exit_code…）
  "snapshot_after": "……",
  "error": null
}
```

失败时 `ok:false`、`text` 是同一句话给模型看、`error` 是结构化的 `{ code, message, retryable }`。
**两者内容必须一致**：不允许 `text` 说成功而 `error` 非空。

### 3.1 `read`

```jsonc
{ "path": "docs/a.md", "offset": 1, "limit": 200 }
```

| 字段 | 类型 | 必填 | 缺省 | 语义 | 参照 / 改动 |
|---|---|---|---|---|---|
| `path` | string | 是 | — | 快照内路径 | 照搬 Pi |
| `offset` | integer ≥ 1 | 否 | 1 | 起始行，**1-based** | 照搬 Pi |
| `limit` | integer ≥ 1 | 否 | 2000 | 最多行数 | 照搬 Pi |

硬上限（不可通过参数放大）：`max_lines: 2000`、`max_bytes: 51200`。

**成功返回**

```jsonc
{
  "ok": true,
  "text": "<文件内容>",          // 与 Pi 一致：裸内容，不加"读取成功"
  "data": {
    "truncation": { "truncated": false, "truncated_by": null, "total_lines": 120,
                    "total_bytes": 4096, "output_lines": 120, "output_bytes": 4096,
                    "first_line_exceeds_limit": false }
  }
}
```

**失败码**：`not_found` / `out_of_scope` / `denied` / `secret` / `binary_unsupported`。
`first_line_exceeds_limit = true` 时 `text` 为空并明说——**与 Pi 一致，不返回半行**。

### 3.2 `write`

```jsonc
{ "path": "docs/a.md", "content": "……", "expected_sha256": null }
```

| 字段 | 类型 | 必填 | 语义 | 参照 / 改动 |
|---|---|---|---|---|
| `path` | string | 是 | 父目录不存在时**创建** | 照搬 Pi |
| `content` | string | 是 | 整份内容 | 照搬 Pi |
| `expected_sha256` | string \| null | **是（可空）** | CAS 基线：`null` = 期望不存在 | **改**：Pi 直接覆盖；X-6 要求不符即 `superseded` |

**成功返回**：`text: "Successfully wrote to <path>"`（照搬 Pi 的措辞），`data: { bytes_written, created }`。
**失败码**：`superseded`（带 `current_sha256` 以便重试）/ `out_of_scope` / `denied` / `secret`。

> **不抄 Pi 的 `withFileMutationQueue`。** 它在进程内把同一路径串行化；我们的 CAS 已在快照层解决并发（旧值不符即 `superseded`），再加一把进程内锁会**掩盖**真实竞争。

### 3.3 `edit`

```jsonc
{
  "path": "fileA.md",
  "expected_sha256": "……",
  "edits": [{ "old_text": "BBB", "new_text": "CCC" }]
}
```

| 字段 | 类型 | 必填 | 语义 | 参照 / 改动 |
|---|---|---|---|---|
| `path` | string | 是 | 目标文件 | 照搬 Pi |
| `edits` | array ≥ 1 | 是 | 一组互不重叠的替换 | 照搬 Pi |
| `edits[].old_text` | string，非空 | 是 | 在**原文件**里**唯一**且互不重叠 | 照搬 Pi |
| `edits[].new_text` | string | 是 | 替换文本 | 照搬 Pi |
| `expected_sha256` | string | **是** | CAS 基线 | **改**（同 `write`） |

#### 3.3.1 成功/失败返回

**成功**：`text: "Successfully replaced <N> block(s) in <path>."`（照搬 Pi 措辞）；
`data: { diff, patch, first_changed_line }`（照搬 Pi 的 `EditToolDetails` 三件）。

**失败码**（每一类都必须**可区分**，否则模型无法自愈）：

| 错误码 | 条件 | 可重试 |
|---|---|---|
| `not_found` | 文件不存在 | 否 |
| `stale_snapshot` | `snapshot` 不是当前快照 | 是（重读后重试） |
| `superseded` | `expected_sha256` 不符 | 是（带当前指纹） |
| `edit_no_match` | 某条 `old_text` 在原文件找不到 | 是（重读后重试） |
| `edit_not_unique` | 某条 `old_text` 出现 >1 次 | 是（要更长的片段） |
| `edit_overlap` | 多条匹配区间重叠/嵌套 | 否（调用格式错误） |
| `edit_no_change` | 新内容与原内容完全相同 | 否 |
| `edit_empty_old_text` | `old_text` 为空 | 否 |
| `out_of_scope` / `denied` / `secret` | 见 §3.0 | 否 |

语义要点（照搬 Pi）：每条 `old_text` 都对**原文件**匹配，不是对前面替换后的结果；替换**不改动其余字节**（含行尾与 BOM）。

#### 3.3.2 为什么没有行号参数（回答用户的 `line 1-50`）

1. **行号会漂移。** 模型读到的第 1–50 行，和它写入时文件的第 1–50 行不一定是同一段。这不是理论：mini-swe-agent 的 observation 模板在输出超长时保留 `[:5000]` + `[-5000:]`、**丢掉中间**，行号立刻对不上。
2. **行号无法判唯一。** `old_text` 自带两个必要条件——这段文本**确实存在**、且**只出现一次**。`line 1-50` 只说"在范围内"，不说"这段内容确实是我以为的那段"，而后者正是 X-6 要挡的。
3. **Pi 也不做。** 源文件 schema 无行号字段，且其 issue 分类把 "fuzzy edit matching 的愿望" 列为 **"Usually not worth opening"**。

#### 3.3.3 Pi 的匹配其实是"精确优先、模糊兜底"——这改变了我们的取舍

一手（`edit-diff.ts::fuzzyFindText`）：

```ts
const exactIndex = content.indexOf(oldText);
if (exactIndex !== -1) { return { found: true, usedFuzzyMatch: false, ... }; }
// 否则在 normalizeForFuzzyMatch(content) 里找
```

`normalizeForFuzzyMatch` 对**两边**做同一套归一：NFKC、**每行裁掉行尾空白**、弯引号→直引号、各种破折号→`-`、特殊空格→普通空格。**不**忽略行首缩进、**不**忽略大小写。
`countOccurrences` 也在这套归一上数——所以"是否唯一"也是模糊口径。

**后果：contract 里那句"必须精确匹配"是错的。** 实测对照（把归一规则写在纸上推出来的，不是跑出来的）：

| 原文件片段 | 模型给的 `old_text` | Pi 的结果 | 我们的取舍 |
|---|---|---|---|
| `const a = "x";` | `const a = "x";` | 精确命中 | 一致 |
| `const a = "x";` （行尾有两个空格） | `const a = "x";` | **模糊命中**（行尾被裁） | **必须一致**——否则笔记本里带尾空格的文件会不停地 `edit_no_match` |
| `const a = "x";` | `const a = "y";` | `edit_no_match` | 一致 |
| `a  =  1;` | `a = 1;` | **匹配失败**（归一不碰行内空白） | 一致，报 `edit_no_match` 并提示"行内空白也要一致" |
| `const A = "x";` | `const a = "x";` | 失败（不忽略大小写） | 一致 |
| `  return 1;` | `return 1;` | 失败（不忽略行首缩进） | 一致 |

**我读代码发现的一个真问题（Pi 的，值得我们改）**：`countOccurrences` 是在**归一后的全文**上数 `old_text`；而 `normalizeForFuzzyMatch` 会把 `—`（em dash）归一成 `-`、把 `“”` 归一成 `""`。于是——**原文里 `a` 与 `b` 不同，归一后却相同**时，唯一性判断会把它们算成两次出现，返回 `Found 2 occurrences`，而模型看到的原文里明明只有一处。

具体例子：文件里同时有 `x = "a"` 和 `x = 'a'`（正是混用引号的 Markdown/代码），模型精确给出 `x = "a"` → 归一后两者都变成 `x = "a"` → **被判为不唯一，拒绝编辑**，尽管精确匹配的位置是唯一的。

**所以我们的规则要加一条**（记入 §4 未答项）：**先按精确口径判唯一，精确命中唯一就直接改；只有精确找不到时才走模糊，并在模糊口径下重新判唯一。** 这既保留"行尾尾空格不挡人"的好处，又不让归一吃掉唯一的精确命中原。

#### 3.3.4 顺带：模糊匹配也是"静默替换"的一种

X-6 说"绝不静默替换"。**模糊匹配改的是模型可能没看过的字节**（行尾空格、弯引号）。
所以：**模糊命中时，返回里必须带一条 `matched_fuzzily: true`**（放进 `data`），并且 `text` 里明说"这次是按归一文本匹配的"。不做这一点，模糊匹配就是 H1/X-6 的一个洞。

### 3.4 `bash`：**名义工具**（用户 2026-10-30 的新约束）

**用户原话**："我不可能让模型直接操作 bash，只是让它名义上调用 bash，我自己再解析一遍，只允许我注册的工具执行。"

这把 `bash` 从"执行器"降级成"**声明**"：

```jsonc
{ "command": "pytest -q" }
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `command` | string | 是 | 模型以为自己在调用 shell 的字符串。**这个字符串永远不会到达 OS** |
| `timeout_seconds` | integer ≥ 1 | 否 | 模型只能**缩短**；上限由注册表项定 |

#### 3.4.1 流水线（顺序是判据，不能调）

```text
模型 → bash(command)              ← 名义
   → ① 解析 command               ← 纯函数，不执行，不碰盘
   → ② 查注册表：程序在不在、参数是否在允许集
   → ③ 授权判定（H2，输入不含目标文本）
   → ④ 执行**注册表里那一条**：argv 数组，不经过 shell
   → ⑤ 结果入 OBSERVATION（H1），exit_code 不是"成功"
```

**四条硬规则**：

1. **解析失败不是错误提示，是拒绝。** 解析不出来（`$(...)`、管道、重定向、`&&`、`;`、引号未闭合、`~`、`*` 通配）→ `denied` + `parse_unresolved`，**不猜、不兜底到 shell**。这与 01 §6.3"缺策略不能被解释成已获授权"同构。
2. **执行的是注册项，不是模型给的字符串。** 找到注册项后，**用注册表里的 argv 模板 + 解析出的参数重新拼 argv**，然后 `subprocess` 用**数组**调用（`shell=False`）。模型的字符串只提供参数值，不提供程序路径、不提供标志位顺序。
3. **注册表是唯一白名单。** 表里没有的程序 → `denied` + `not_registered`。注册表**不是动态的**（用户对"动态注册表"有明确反感，见 [external-practice.md](external-practice.md) §2），是随代码版本走的静态文件，改动要过测试。
4. **`bash` 的"解析器"不解析 shell 语义。** 它只认**有限文法**：`prog arg arg...`，参数要么是裸词，要么是单/双引号串。任何超出这个文法的字符都是 `parse_unresolved`。

#### 3.4.2 环境变量也必须擦（H5 的执行侧，参照 Codex 的一手规则）

即使命令在注册表里，子进程**继承环境**仍会把 `*_TOKEN`、`*SECRET*`、`*_KEY` 带进去，模型一条 `env`（或任何注册表里恰好会打印环境的程序）就能读出来。

Codex 的一手做法（`shell_environment_policy`）：默认**删掉名称含 `KEY` / `SECRET` / `TOKEN` 的变量**（大小写不敏感），再按 `exclude` glob 删，`include_only` 只留白名单；`inherit` 可选 `all` / `core` / `none`。

**我们的取值**：`inherit = "core"`（只给 `HOME`/`PATH`/`USER` 一类）+ 默认敏感名过滤 + 注册项可追加白名单。`set` 留给需要注入凭据的场景——但那是**人类**的事，模型不能触发。

#### 3.4.3 返回

```jsonc
{
  "ok": true,
  "text": "<合并后的 stdout+stderr，截断后>",
  "data": {
    "exit_code": 0,
    "truncated": false,
    "full_output_path": null,
    "wall_time_seconds": 3.2,
    "parsed": { "shape": "single", "program": "pytest", "args": ["-q"], "matched_fuzzily": false }
  }
}
```

- 截断**保留尾部**（错误信息在末尾），与 Pi 一致；
- `exit_code` 非 0 **不算工具错误**（`ok` 仍 `true`）——是不是失败由 H1 那边判；
- `parsed` 是**给审计看的**：事后能说清"模型写了什么、我们解析成了什么"。

**没有注册表项时**：返回 `denied` + `not_registered` 是**唯一**的结果。

### 3.5 `todo`

**参数**

```jsonc
{ "items": [
    { "id": "1", "text": "读登录模块", "status": "done" },
    { "id": "2", "text": "修复空指针", "status": "in_progress" }
] }
```

| 字段 | 类型 | 必填 | 约束 |
|---|---|---|---|
| `items` | array ≤ 20 | 是 | **整份替换**，不是增量 |
| `items[].id` | string | 是 | 调用方自定，重复即拒绝 |
| `items[].text` | string | 是 | 非空，≤ 200 字符 |
| `items[].status` | enum | 是 | `todo` / `doing` / `done`，且**至多一个 `doing`** |

**成功返回**：`text` 是三列对齐的清单；`data: { counts: { todo, doing, done } }`。
**失败码**：`todo_too_many`（>20）/ `todo_duplicate_id` / `todo_multiple_doing` / `todo_empty_text`。

**关键语义**：

- `done` **只表示模型的自我声明**，不是系统判定完成（H1）。它不能改变 task 状态。
- `todo` **不进工作区快照**，不产生文件，不占用写权限（只写一条会话内的事实）。
- 它是"虚"得最彻底的**一个**：模型以为在管理任务，实际我们只存了一条记录，用来在上下文压缩后提醒它。

---

## 4. 还没答案的参数级问题

| # | 问题 | 影响 |
|---|---|---|
| 1 | `read` 的 `offset`/`limit` 会不会把机密边界切开？看整个文件还是只看返回片段？ | 只看片段 → `offset` 是绕过 H5 的后门；看整文件 → 有密钥的文件整体不可读（可能对，但要确认） |
| 2 | `edit` 的 `old_text` 本身会不会把机密抄进记录？ | H5 + X-13 |
| 3 | **`bash` 解析器该按程序分派还是按形状分派？** 例：`grep pattern file`、`git status`、`rm -rf x` 三种形状完全不同的授权语义，注册表项怎么表达 | 决定注册表 schema（下一步） |
| 4 | **前缀路径怎么办？** `ls sub/` 这类命令的路径参数属于读权限，还是执行权限？ | 01 §6.3 三类权限的边界 |
| 5 | 精确优先/模糊兜底的新规则（§3.3.3 末）要不要直接改 Pi 的口径 | 影响 §3.3 的错误码分布 |

---

## 5. 与 kernel v1 的差距（实现缺口，不是设计缺口）

| 契约要求 | kernel 现状 |
|---|---|
| `Instruction.capability` + `target` + `snapshot` + `expected_blob` | **已有** |
| `expected_sha256` vs `expected_blob` | **语义不同源**（一个原始字节 sha256，一个 git blob id）。**落地前必须二选一，不能都留** |
| `edit` / `edits[]` | **完全没有** |
| `read` 的 `offset` / `limit` | **没有**（只返回全文） |
| `bash` 名义工具 + 解析器 + 注册表 | **全都没有**；`session.py` 只登记 `read`/`write` |
| 结构化错误码 | 只有 `denied` 系列与 `superseded`；`edit_*` / `secret` / `binary_unsupported` / `parse_unresolved` / `not_registered` **都不存在** |

---

## 6. 这张契约的地位

候选契约，用于下一步实现与测试的输入。两件事**必须先定**才能开工：§5 的 `expected_sha256` / `expected_blob` 取舍、§4 第 3 项（注册表按什么分派）。其余按本表实现，不自行加字段。
