# Mutation 报告（fuzz + 环复杂度 + mutation，七轮）

**日期：** 2026-10-26
**工具：** mutmut 3.8.0（WSL Ubuntu-24.04）、hypothesis、radon
**判决：** **红（129 存活 / 1320 变体，score 90.2%）**

> 用户判据：**"只要有存活变体就红，agent 只是解释。"**
> 报告**不改判决**。

---

## 0. 七轮的数字

| 轮 | 测试数 | 存活 | score | 这一轮做了什么 |
|---|---|---|---|---|
| 起点 | 285 | 295 | 77.6% | 首次全量跑 |
| 1 | 329 | 258 | 80.4% | Outcome 身份字段 + `arg` 默认值 + 锁尾斜杠 |
| 2 | 341 | 238 | 81.9% | 裁决路径的身份字段 |
| 3 | 374 | 202 | 84.6% | **手工字典**测 `from_json` + I/O 文件**字节** |
| 4 | 384 | 178 | 86.4% | `Ref` 指纹构成手算 |
| 5 | 408 | 146 | 88.9% | `_execute` 的**成功路径** + `parse_instructions` 缺键 + `verify` 三条件 |
| 6 | 418 | 129 | 90.2% | 裁决的**空分支** + `_stale_seqs` 的 `continue` |

测试从 285 涨到 434，**存活从 295 降到 129**。

---

## 1. 这一轮最重要的发现：**四类系统性漏测**

存活变体不是零散漏掉的，是**四种测试写法**导致的。
每一类都值得单独记，因为它们会**再次发生**。

### 1.1 只测「出错」，不测「成功」

`_execute` 有五个出口，测试只查了前两个（撞锁、范围外）的字段。
**三个成功出口的身份字段从没被断言**。

```text
-            instruction_seq=instruction.seq,
+            instruction_seq=None,
```

同样的改写存活了 **21 次**——因为 I/O 文件里写回去的正是这个对象，
而**前端读的就是它**。

### 1.2 round-trip 对键名错误**免疫**

```python
assert Outcome.from_json(o.to_json()) == o   # 永远成立
```

`to_json` 用同一份实现生成字典，`from_json` 拼错键名时两边**一起错**。
15 个存活变体全是 `"content"` → `"CONTENT"` 这类。

**唯一的解法：手工构造字典**（`tests/test_wire_format.py`）。

### 1.3 只读回值，不看**写出去的字节**

`json.dumps(..., ensure_ascii=True)` 会把中文转义，
**读回来还是原来的中文**——往返仍然正确。

但 I/O 文件是**人要读的**。用户要求"任何操作必须指认快照"，
`\u4e2d\u6587` 形式的记录**人指认不出来**。

`sort_keys` 同理：键序不稳 → 同一内容的指纹变 → 节拍器空转。

### 1.4 「缺键」路径从没走过

```text
-        name = str(row.get("verb", ""))
+        name = str(row.get("verb", "XXXX"))
```

测试喂的**每一行都带全套字段**。而上游是模型，**模型会漏字段**。

编出来的 `"XXXX"` 是个**看起来合法的路径**——
违反"任何操作必须指认快照"。

---

## 2. 三个**真实 bug**（不是等价变体）

### 2.1 `edit` 缺 `old` 会把内容插碎

```python
>>> "abc".replace("", "Z")
'ZaZbZcZ'
```

`edit` 只给 `new` 不给 `old` 时，`replace("", new)` **在每个字符之间插入**。

**mutation 只是指出来了**，这是原实现的行为。
当前测试**钉住现状**并标注"待修"——在决定改不改之前，
先让行为可被看见。

### 2.2 `remove` / `move` 在真区从未生效

（本轮之前已修，记录在此以免重复踩）

`_execute` 里执行器对它们返回 `None`，旧版见到 `None` 就 return，
于是**真区没动过**——而 `_simulate` 里是动的，两边不一致。

### 2.3 `root` 兼作 `cwd`

边界与工作目录是两件事。合并后 `VirtualText` 的工作区名 `"w"`
被当成目录去 `CreateProcess`：`NotADirectoryError [WinError 267]`。

**边界可以是虚拟的，工作目录不行。**

---

## 3. 一条被反例纠正的判断

我一开始断言"空 target 不参与配对 → 0 冲突"。**反例给出 2。**

查下去：`_normalize("")` 返回 `None`，
`_may_intersect` 里 `if na is None or nb is None: return True`（保守）。

**保守那个对。** 判据是"不冲突就静默通行"——
静默通行是**放行**，放行必须有依据。
"判定不出来"不等于"一定无交集"。

这与 `InstructionRegistry.register` 拒绝
`requires_write_check=False` 是同一条：**拿不准就别放行。**

---

## 4. 环复杂度的用途（用户："mut 保证环都测试到"）

| 等级 | 数量 | 说明 |
|---|---|---|
| **A**（1–5） | 148 | 直线或一两个分支 |
| **B**（6–10） | 10 | 有真分支 |
| **C**（11–20） | 1 | `handle_text_verb` = 12 |

**`handle_text_verb` 的 C(12) 不是坏味道**：它是 11 个**平铺**的
`if v is VERB: return ...`，每支复杂度 1。
radon 数的是**分支数**，不是**嵌套深度**。

判据是**粒度**不是大小：这个函数**只做一件事**（动词 → 文本操作）。
真该拆的是**嵌套**。

**复杂度在这里的用途是排序，不是判决**——判决由存活变体给出。
用 `scripts/mutation_scope.py` 打印排序。

---

## 5. 剩下的 129 个

按函数分组（前 10）：

| 函数 | 存活 |
|---|---|
| `Metronome._simulate` | 8 |
| `FileIoFile.append_outcome` | 7 |
| `Metronome.tick` | 7 |
| `Metronome._resolve` | 6 |
| `types._wire_of` | 6 |
| `types.digest` | 6 |
| `judgment.authority_is_unresolved` | 5 |

**还没处理的类别**：

- `_wire_of` 的 6 个：和 `from_json` 同源，但反方向（写出去时拼错键）
- `digest` 的 6 个：哈希常量被改，但**没有测试钉住具体哈希值**
- `authority_is_unresolved` 的 5 个：这是**故意未实现**的模块，
  文案变体不改变"它一定抛异常"这个事实
- `tick` 的 7 个：时钟推进的边界

---

## 6. 判决

**红。129 个存活变体。**

按用户判据，**解释不能变绿**。下一轮继续：

```powershell
scripts\test.cmd mut
```

或分步：

```bash
wsl -d Ubuntu-24.04 -- bash scripts/run_mutation.sh
```

看具体变体：`python scripts/dump_survivors.py <函数名>`

---

## 7. 证据强度

- **一手（实测）**：七轮 mutation 数字、434 passed、mypy 8 文件干净
- **一手（用户）**：存活即红、agent 只解释、必须给反例搜索过程、
  "先判断明显不会有交集"、判据"不冲突就静默通行"
- **推导**：§1 的四类漏测归纳；§3 的保守判定取舍
