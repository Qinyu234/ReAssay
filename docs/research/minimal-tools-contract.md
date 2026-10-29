# 最小工具契约（参数级）

**版本：** 0.1
**日期：** 2026-10-30
**状态：** 候选契约。**先定参数，再写实现。**
**上游：** [minimal-tools-audit.md](minimal-tools-audit.md)（为什么是这四个工具）、[01 §3/§4/§6.3](../01-requirements.md)（H1–H6、X-5/X-6/X-13）
**用户要求（2026-10-30）：** **"希望你给出 read, write, edit 等工具的全部参数。"**

---

## 0. 读这份契约前必须知道的四件事

1. **参数写在 JSON 里，不写在命令行里。** 用户举例 `edit fileA.md line 1-50 "BBB"` 是**形状**（哪个文件、哪一段、换成什么），不是语法。命令行的 `line 1-50` 换成结构化字段，见 §3.2 的 `edits[]`。
2. **每个工具都隐式携带 `snapshot`。** 01 X-5：操作必须指认快照。它不是"可选的额外参数"，是**内核在调用边界加进去的**（`Instruction.snapshot` 已经在 kernel v1 里），模型不该也不能自己编一个。
3. **参数里没有 `path` 之外的"授权"字段。** 模型不能说"我有权限"。授权在工具之外判定（H2）。
4. **参数里没有"完成"字段。** 没有任何工具能声明任务完成（H1 + 审计表 §3.4）。

---

## 1. 参照的四份一手契约（及位置）

| 来源 | 一手位置 | 关键结论 |
|---|---|---|
| **Pi** | `packages/coding-agent/src/core/tools/{read,write,edit,bash}.ts`（raw 源文件，2026-10-30 取） | 四个工具的**字段名与语义**，见 §2 |
| **Pi 截断** | `.../tools/truncate.ts` | `DEFAULT_MAX_LINES = 2000`、`DEFAULT_MAX_BYTES = 50 * 1024`；`truncateHead` 用于读、`truncateTail` 用于 bash；**截断元数据完整**（`truncatedBy` / `totalLines` / `totalBytes` / `lastLinePartial`） |
| **Pi 路径** | `.../tools/path-utils.ts` 的调用点 | `read` 用 `resolveReadPathAsync`、写用 `resolveToCwd`——**读与写走两个不同的解析函数** |
| **mini-swe-agent** | `src/minisweagent/models/utils/actions_toolcall.py`（本地） | `bash` 只有一个 `command` 字段；**没有 cwd、没有 timeout** |
| **mini-swe-agent** | `src/minisweagent/config/mini.yaml`（本地） | `timeout: 30` 在**环境配置**里，不在工具参数里 |

> **Pi 的 `edit` 没有行号参数。** 一手源文件的 schema 只有 `path` + `edits[]{oldText,newText}`。用户举的 `line 1-50` **不是 Pi 的形态**——下面 §3.2 会解释为什么我们**也不加行号**。

---

## 2. 参照的原始 schema（照抄下来，便于对照）

```ts
// Pi read
{ path: string, offset?: number, limit?: number }   // offset 1-indexed

// Pi write
{ path: string, content: string }

// Pi edit
{ path: string, edits: [{ oldText: string, newText: string }] }
// 描述原文：oldText "must be unique in the original file and must not overlap
// with any other edits[].oldText in the same call."

// Pi bash
{ command: string, timeout?: number }               // timeout 秒，可选，无默认

// mini-swe-agent bash
{ command: string }                                  // timeout 在环境配置，固定 30s
```

---

## 3. 我们的契约

### 3.0 共同部分

| 项 | 规定 | 依据 |
|---|---|---|
| **传输形态** | JSON object，字段名 `snake_case`，与 `Instruction` 现有字段风格一致 | `interface.py` 的 `Instruction` |
| **隐式参数 `snapshot`** | 由内核在 `Instruction.snapshot` 上填；模型看不到、传不进 | X-5 |
| **隐式参数 `subject` / `capability`** | 同上，由调用方身份与工具声明决定 | H2 |
| **路径语义** | **相对工作区根**，先规范化（反斜杠统一、`..` 逃出根即拒绝），再判前缀 | `state.normalize_path` |
| **绝对路径** | **接受**，但必须在工作区根内；根外一律拒绝（不是"改成相对路径"） | X-5 + 工作区冻结 |
| **读取失败与权限失败分开** | 存在但无权 → `denied`；不存在 → `not_found`；越界 → `out_of_scope`；命中机密 → `secret` | 01 §6.3「越权有明确记录，不是静默失败」 |
| **结果分三类字段** | `ok: true` 或 `ok: false` + `error.code` + `error.message`；任何情况下都带 `snapshot_after`（读工具是同一个） | H3 执行与结果分开 |
| **每个结果都写一条 OBSERVATION** | 工具结果进事实链，`EXECUTION` 不因它成立 | H1 |

### 3.1 `read`

```jsonc
{
  "path":   "docs/a.md",   // 必填，见 3.0 路径语义
  "offset": 1,             // 可选，1-based 起始行；缺省 = 1
  "limit":  200            // 可选，最多读几行；缺省 = 2000
}
```

| 字段 | 类型 | 必填 | 语义 | 参照 / 改动 |
|---|---|---|---|---|
| `path` | string | 是 | 快照内路径 | **照搬 Pi** |
| `offset` | integer ≥ 1 | 否 | 起始行（1-based） | **照搬 Pi**（Pi 注释即 "Line number to start reading from (1-indexed)"） |
| `limit` | integer ≥ 1 | 否 | 最多行数 | **照搬 Pi** |

**硬上限**（不可通过参数放大，只能分次读）：

```jsonc
{ "max_lines": 2000, "max_bytes": 51200 }
```

**输出**（成功）：

```jsonc
{
  "ok": true,
  "content": "...",                 // 文本；二进制/图片这一版不支持
  "snapshot_after": "sha1:...",
  "truncation": {
    "truncated": false,
    "truncated_by": null,           // "lines" | "bytes"
    "total_lines": 120,
    "total_bytes": 4096,
    "output_lines": 120,
    "output_bytes": 4096,
    "first_line_exceeds_limit": false
  }
}
```

**失败**：`not_found` / `out_of_scope` / `denied` / `secret` / `binary_unsupported`。
**致命错误**：`first_line_exceeds_limit = true` 且 `content` 为空——与 Pi 一致：**首行超过字节上限时返回空内容并明说**，不静默截断半行。

### 3.2 `write`

```jsonc
{
  "path": "docs/a.md",      // 必填
  "content": "……",          // 必填，整份内容
  "expected_sha256": null   // 必填可空：null = 期望文件不存在；字符串 = 期望旧内容指纹
}
```

| 字段 | 类型 | 必填 | 语义 | 参照 / 改动 |
|---|---|---|---|---|
| `path` | string | 是 | 目标路径，父目录不存在时**创建** | **照搬 Pi**（"Creates the file if it doesn't exist, overwrites if it does. Automatically creates parent directories."） |
| `content` | string | 是 | 整份内容 | **照搬 Pi** |
| `expected_sha256` | string \| null | **是**（可空） | CAS 基线 | **改**。Pi 直接覆盖；X-6 要求不符即 `superseded`。**必填可空**是为了让"我以为是新建"与"我忘了带基线"可分辨——后者是格式错误 |

**输出**：`{ ok: true, snapshot_after, bytes_written, created: bool }`
**失败**：`superseded`（基线不符，**可重试**，返回当前指纹以供重试）、`out_of_scope`、`denied`、`secret`（写入机密范围一律拒绝）。

> **并发语义**：Pi 用 `withFileMutationQueue` 把同一路径的读-改-写串行化。我们**不抄这个队列**——内核的 CAS 已经在快照层解决（旧值不符即 `superseded`），多一层进程内锁会掩盖真实的竞争。

### 3.3 `edit`

**这是用户点名要的那个工具。** 我们的形态：

```jsonc
{
  "path": "fileA.md",
  "expected_sha256": "……",
  "edits": [
    { "old_text": "旧片段", "new_text": "新片段" }
  ]
}
```

| 字段 | 类型 | 必填 | 语义 | 参照 / 改动 |
|---|---|---|---|---|
| `path` | string | 是 | 目标文件 | **照搬 Pi** |
| `edits` | array ≥ 1 | 是 | 一组**互不重叠**的替换 | **照搬 Pi** |
| `edits[].old_text` | string | 是 | 必须在**原文件**里**唯一**且**互不重叠** | **照搬 Pi**（含原文约束） |
| `edits[].new_text` | string | 是 | 替换后的文本 | **照搬 Pi** |
| `expected_sha256` | string | **是** | CAS 基线 | **改**（同 `write`） |

**关于行号（用户举例的 `line 1-50`）：我们不提供行号参数。** 理由有三条，按重要性排序：

1. **行号在所有上游语言里都会漂移。** 模型读到的第 1–50 行，和它写入时文件的第 1–50 行不一定还是同一段。这不是理论：mini-swe-agent 的 `observation_template` 会**截断超长输出**（`output[:5000]` + `output[-5000:]`），被截断后行号就对不上了。
2. **行号版本无法判唯一。** `old_text` 的形状自带两个必要条件：这段文本要存在，且只出现一次。`line 1-50` 只有"在范围内"，**没有"这段内容确实是我以为的那段"**——这正好是 X-6 要挡的静默替换。
3. **Pi 也不做。** 一手源文件的 schema 里没有行号字段，且 `scripts/issues/categories/tools.md` 明确把"fuzzy edit matching 的愿望"列为 **"Usually not worth opening"**。

**替代方案（如果将来证明需要按范围操作）**：用 `old_text` 里包含足够的上下文让片段唯一，而不是加行号。这也是 Pi 的 prompt guideline 原文："Keep edits[].oldText as small as possible while still being unique in the file."

**失败语义**（每一类都必须**可区分**，否则模型无法自愈）：

| 错误码 | 条件 | 可重试 |
|---|---|---|
| `not_found` | 文件不存在 | 否 |
| `stale_snapshot` | `snapshot` 不是当前快照 | 是（重读后重试） |
| `superseded` | `expected_sha256` 不符 | 是（带当前指纹返回） |
| `edit_no_match` | 某个 `old_text` 在原文件中找不到 | 是（重读后重试） |
| `edit_not_unique` | 某个 `old_text` 在原文件中出现 >1 次 | 是（要求更长的片段） |
| `edit_overlap` | 多个 `edits[]` 的匹配区间重叠或嵌套 | 否（这是调用格式错误） |
| `out_of_scope` / `denied` / `secret` | 见 3.0 | 否 |

**语义要点（照抄 Pi 的原文约束，逐条对应）**：

- 每条 `old_text` 都对**原文件**匹配，**不是**对前面替换后的结果（Pi原文："Each edit is matched against the original file, not incrementally"）；
- 不允许重叠或嵌套，相邻改动应合并成一条；
- 替换**不改变文件其余字节**（包括行尾；Pi 用 `detectLineEnding` + `normalizeToLF` + `restoreLineEndings` 保证这一点）；
- BOM 单独记录、写回时保留（Pi 用 `splitBom`）。

**输出**：`{ ok: true, snapshot_after, diff, patch, first_changed_line }`（Pi 的 `EditToolDetails` 就是这三样：`diff` / `patch` / `firstChangedLine`）。

### 3.4 `bash`

```jsonc
{
  "command": "pytest -q",
  "timeout_seconds": 30
}
```

| 字段 | 类型 | 必填 | 语义 | 参照 / 改动 |
|---|---|---|---|---|
| `command` | string | 是 | shell 命令 | **照搬 Pi 与 mini-swe-agent**（两边都只有这一个必填字段） |
| `timeout_seconds` | integer ≥ 1 | 否 | 超时；缺省取**策略配置**，不取工具默认值 | **改**。Pi 是"可选、无默认"；mini-swe-agent 是环境固定 30s。我们让模型能缩短、但**不能超过策略上限** |
| `cwd` | — | **不给** | 工作目录固定为工作区根 | **改**。Pi 用进程 cwd；我们固定根，避免"cwd 漂移"造成同一条命令在不同快照下结果不同 |

**输出**（合并 stdout/stderr，与两边一致）：

```jsonc
{
  "ok": true,
  "exit_code": 0,
  "output": "...",
  "truncated": false,
  "full_output_path": null,       // 截断时给全量的路径
  "wall_time_seconds": 3.2,
  "truncation": { "truncated_by": null, "total_lines": 120, "output_lines": 120, "...": "..." }
}
```

**截断规则**：**保留尾部**（`truncateTail` 语义），因为 bash 的错误信息在末尾；与 `read` 保留头部相反。**这与 Pi 一致**（一手：`read` 用 `truncateHead`、bash 用 `truncateTail`）。

**失败语义**：

| 错误码 | 条件 | 可重试 |
|---|---|---|
| `timeout` | 超过 `timeout_seconds` | 是。**必须杀整个进程组**（mini-swe-agent 的 `killpg`、Pi 的 `killProcessTree`） |
| `sandbox_unavailable` | 无可用 OS 后端 | 否。**缺后端即拒绝，不降级**（DSH 的 `SANDBOX_UNAVAILABLE`） |
| `denied` | 无执行授权 | 否 |
| `secret_in_output` | 输出命中机密范围 | 否（见 §4 的未答项） |

**`exit_code` 不为 0 不是工具错误。** 与 Pi 一致：结果里带 `exit_code`，`ok` 仍为 `true`（Pi 的 `bash` 对非零退出码也 resolve）。是不是"失败"由谁判，是 H1 的问题（见审计表 §3.4：完成信号不是工具）。

---

## 4. 四个工具都还没解决的参数级问题

| # | 问题 | 影响哪个参数 |
|---|---|---|
| 1 | **`read` 的 `offset`/`limit` 会不会把机密范围的边界切开？** 机密判定必须看**整个文件**还是只看**返回的片段**？ | 若只看片段，`offset` 就能绕过 H5；若看整文件，那么"文件里有密钥"会导致整个文件不可读——这可能是对的，但要人类确认 |
| 2 | **`edit` 的 `old_text` 本身会不会泄漏机密？** 模型写出 `old_text` 时可能已经把机密抄进了参数，参数也会进记录 | H5 + X-13 |
| 3 | **`bash` 的 `timeout_seconds` 上限归谁定？** 策略还是调用方 | 01 §8.12 |
| 4 | **二进制与图片读不读。** Pi 的 `read` 支持图片并做 resize；我们这一版**不支持**，但要写明拒绝码而不是静默失败 | 已定：`binary_unsupported` |

---

## 5. 与 kernel v1 的差距（不是设计缺口，是实现缺口）

| 契约要求 | kernel 现状 |
|---|---|
| `Instruction.capability` + `target` + `snapshot` + `expected_blob` | **已有**（`interface.py`） |
| `expected_sha256` | 内核是 `expected_blob`（blob id），**语义不同源**：一个是原始字节的 sha256，一个是 git blob id。**落地时要二选一，不能两个都留** |
| `edit` 的 `edits[]` | **完全没有** |
| `read` 的 `offset`/`limit` | **没有**（`read` 只返回全文） |
| `bash` | **没有 exec 能力** |
| 四个错误码 | 内核只有 `denied` 系列与 `superseded`；`edit_no_match` / `edit_not_unique` / `edit_overlap` / `secret` / `binary_unsupported` **都不存在** |

---

## 6. 这张契约的地位

它是**候选**，用于下一步实现与测试的输入。`expected_sha256` 与内核 `expected_blob` 的取舍（§5）**必须先定**，否则实现会分叉。其余按本表实现，不自行加字段。
