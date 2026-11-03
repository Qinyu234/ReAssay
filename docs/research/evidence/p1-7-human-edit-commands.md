# P1-7 人类编辑操作 → 指令 + 逆操作

检索日期：2026-11-03。来源：CodeMirror 6 `ChangeSet` API、ProseMirror `Step` API、Yjs `UndoManager` 文档，全部一手。

---

## 0. 结论

**"编辑 → 指令 + 逆指令；撤销 = 再发一遍逆指令"就是三家编辑器库的共同形状，可以直接沿用；真正要补的是"逆指令如何拿到被替换掉的原文"，用内容寻址引用即可。**

三处原文可以直接对上：

- CodeMirror：`ChangeSet.invert(doc)` —— "Given the document as it existed **before** the changes, return a change set that represents the inverse of this set"。
- ProseMirror：`Step.invert(doc)` —— "Create an inverted version of this step. **Needs the document as it was before the step** as argument."
- Yjs：`UndoManager` 在对 scope 的修改发生时"adds a **reverse-operation** on its stack"，`undo()` 之后"the reverse operation will be put on the **redo-stack**"。

三家的逆操作都是**同构的操作**（replace 的逆还是 replace），撤销的撤销天然就是重做。
我们的 `reverse` 表做的正是这件事，方向是对的；差别只在粒度与逆操作的存放方式。

---

## 1. 指令形状

```jsonc
{
  "op": "text.replace",
  "path": "sub/app.py",
  "before_digest": "blake3:4d2a...",   // 编辑前的整文件 blob
  "edits": [
    { "start": 1180, "end": 1211,       // 字节偏移，左闭右开
      "text": "return compute_total(items)" }
  ],
  "after_digest": "blake3:9f1c..."
}
```

逆指令由执行器在应用的同一时刻构造：

```jsonc
{
  "op": "text.replace",
  "path": "sub/app.py",
  "before_digest": "blake3:9f1c...",   // 就是正向的 after_digest
  "edits": [
    { "start": 1180, "end": 1211,
      "from_blob": ["blake3:4d2a...", 1180, 1211] }   // 引用，不内联
  ],
  "after_digest": "blake3:4d2a..."
}
```

关键在 `from_blob`：**被删掉的原文以"blob + 区间"表示，不把文本抄进逆指令**。
这正好补上 CodeMirror / ProseMirror 需要"把前态文档传进来"的那一步——我们传的是前态的摘要，
文本从内容寻址库里取，且读取时能校验摘要。

三条直接的收益：

1. 逆指令体积恒定（约 150 字节 JSON），与编辑内容的长短无关。
2. `before_digest` 天然成为"这条逆指令只能作用于这个状态"的守卫，应用前校验失败就拒绝。
3. 逆指令自己能作为普通指令被记录、被审计、被再次求逆（即 redo）。

---

## 2. 三类人类动作的编译

| UI 动作 | 正向指令 | 逆指令 |
|---|---|---|
| 选区替换 | `text.replace(path, start, end, new)` | `text.replace(path, start, start+len(new), from_blob=[before, start, end])` |
| 删行 | `text.replace(path, line_start, next_line_start, "")` | `text.replace(path, line_start, line_start, from_blob=[before, line_start, next_line_start])` |
| 插行 | `text.replace(path, pos, pos, text)` | `text.replace(path, pos, pos+len(text), from_blob=[before, pos, pos])` |

三个都归一到同一个原语 `replace(range, content)`，逆操作是 `replace(新区间, 旧内容)`。
`from_blob=[before, start, end]` 里的区间取的是**编辑前的位置**，与正向完全一致——这点很重要：
逆指令不需要重新计算"删掉之后这些字节跑到哪了"，它引用的是 blob 里的原始坐标。

---

## 3. 为什么"逆序重放逆指令"不需要位置映射

这是整套方案成立的核心论证。

设正向指令序列 `F1, F2, F3`，状态 `S0 →F1→ S1 →F2→ S2 →F3→ S3`。
撤销时按 `inv(F3), inv(F2), inv(F1)` 的顺序应用：

- `inv(F3)` 面对的是 `S3`，也就是 `F3` 刚执行完的状态——正是构造 `inv(F3)` 时的那个状态。
- `inv(F2)` 面对的是 `inv(F3)` 之后的 `S2`，同理。
- `inv(F1)` 面对 `S1`。

每条逆指令都作用在它自己的正指令所留下的状态上，所以**偏移量始终有效**，
不需要 CodeMirror 的 `mapPos` / ProseMirror 的 `map` 那套位置映射。

反过来说：如果在撤销之前插入了新编辑，或者跳过中间的某条逆指令，这个前提就破了。
P2-16 里的"逆序重放"规则与这里是一条约束的两面。

---

## 4. 整行粒度 vs 字符粒度

brief 关心的是"我们的整行粒度和 change-set 的字符粒度差在哪、要不要补、补了逆指令会不会变长"。

**差在哪：**

| | 字符粒度（CodeMirror / ProseMirror / Yjs） | 整行粒度（现状） |
|---|---|---|
| 表达一次单字符修改 | `replace(1180, 1181, "x")` | `replace(行首, 行尾+换行, "整行新内容")` |
| 逆指令引用的旧内容 | 1 个字符 | 整行 + 换行 |
| 撤销粒度 | 字符 | 整行 |
| 指令可读性 | 差（一堆偏移） | 好（能对着行号读） |
| 合并相邻编辑 | 靠位置映射 compose | 自然合并（同一行只出一条） |

**补了会不会变长：**

不会。因为 §1 的 `from_blob` 采用引用形式：
整行粒度的逆指令里也只有 `[digest, start, end]` 三个字段，与字符粒度同为常量大小。
**被放大的只是"指令文本可读性"和"偏移量的语义"**，存储与日志不受影响。

**要不要补：**

补一个 `span`（行内字节区间）就够，不需要引入 change-set 模型。建议的规则是：

- 用户在编辑器里的选择落在行内局部时，产出 `[start, end)` 精确到字节；
- 选择跨整行时，UI 把区间对齐到行边界（这样指令读起来是"第 118 行整行替换"）；
- 命令模型只认字节区间，粒度是 **UI 的编译选择**，内核不因此多一套类型。

这样既保住"人能读懂的指令"，又能在需要时精确到字符，且逆指令大小恒定。

---

## 5. undo 的 undo = redo，不需要第二个栈

Yjs 显式维护 undo-stack 与 redo-stack，`undo()` 把 reverse-operation 放进 redo-stack。
我们的做法是**把逆指令也当普通正向指令写进日志**，于是：

- 撤销一条编辑，就是提交一条新指令（内容是逆指令）；
- 这条新指令自己也有逆指令（就是原来那条正向指令）；
- 再撤销一次，等于回到原状。

好处：只有一套记录、一套权限判定、一套审计；不会出现"undo 栈里的操作没进日志、重启后消失"这种裂缝。
代价：日志里混入撤销记录，读时间线时要能识别 `is_undo` 标记。这个标记由 `inverse_of: <action_id>` 字段给出，可推导，不必额外存布尔。

Yjs 用两个栈是因为它要在内存里回答"还能撤销几步"，这个属性我们能从日志推出（未撤销的 `action_id` 集合），不需要额外状态。

---

## 6. 边界

| 情况 | 处理 |
|---|---|
| 二进制文件 | 走 blob 整体替换，`edits` 只有一个区间（0, 旧长度）；粒度概念不适用 |
| 大文件 | 同上，但 `before_digest` 必须存在，否则拒绝编辑（不能对未登记状态做局部修改） |
| 重命名 / 移动 | 用 `path.replace {from,to}`，逆指令是反向的 `path.replace`；不要用"删除 + 新建"，否则内容寻址会丢历史关系 |
| 批量跨文件编辑 | 一条指令包含多个 `path` 的 edits；逆指令同样包含全部，**整条原子应用**：要么全成、要么全不成 |
| 编辑目标在编辑期间被别人改过 | `before_digest` 校验失败 → 拒绝，要求重新加载；这正是"读改写的乐观锁" |

---

## 7. 不要抄什么

- **`captureTimeout` 的时间窗分组**（Yjs 默认 500 ms 内的编辑合并成一个撤销单元）：
  它让"撤销一步"的边界取决于手速，不可预测、难测试。合并的边界应当来自明确的 UI 动作（一次提交、一次回车），计时器无法承担这个职责。
- **OT / CRDT 的位置映射与并发合并**：单写者 + 只追加日志不需要解决并发编辑，引入 `mapPos` 这套矩阵会带来大量与产品无关的复杂度。
- **`ChangeDesc` / `invertedDesc` 的"不带文本的变换描述"**：它是为协同编辑里"先传轻量描述再补内容"设计的；我们的内容已经在 blob store 里，不需要这一层。
- **在编辑器内部维护撤销栈**：栈存在内存里，页面刷新或进程重启就丢；我们的撤销必须能跨会话，所以只能落在日志。
- **把逆指令写成"恢复到某个快照"**：那是状态回退，会抹掉快照之后的全部编辑；我们要的是补偿动作（见 P2-16）。

---

## 8. 没有共识 / 需自定的部分

- **粒度选择没有标准**：三家库都做字符级，是因为它们的第一场景是协同编辑与富文本，字符粒度是并发合并的最小单位。
  单写者场景下"人类写一条可读指令"的最佳粒度没有权威答案。本文的判断（命令模型用字节区间、粒度交给 UI 编译）是工程取舍。
- **逆指令里内联文本还是引用 blob**：CodeMirror / ProseMirror 都是内联（因为要能独立应用），
  Yjs 的 reverse-operation 引用 CRDT 内部 item。我们是单机 + 内容寻址，引用在体积与校验上都更优；
  代价是逆指令**不能脱离 blob store 单独存在**，导出/备份必须连 blob 一起。这条要写进备份文档。
- **一批编辑是否合成一条指令**：无共识。本文建议按"一次明确的用户提交"合并，避免按时间窗合并。

---

## 9. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| CodeMirror 6 · `ChangeSet` | `invert(doc: Text) → ChangeSet`："Given the document as it existed before the changes, return a change set that represents the inverse"；`invertedDesc`；`compose`；`iterChanges` 提供 `fromA/toA/fromB/toB` | https://codemirror.net/docs/ref/#state.ChangeSet.invert |
| ProseMirror · `Step` | "Steps can be inverted to create a step that undoes their effect"；`invert(doc: Node) → Step`："Needs the document as it was before the step as argument"；`map` 用于位置映射 | https://prosemirror.net/docs/ref/#transform.Step.invert |
| Yjs · `UndoManager` | 对 scope 的修改"adds a reverse-operation on its stack"；`undo()` 后 reverse-operation 进 redo-stack；`captureTimeout` 默认 500 ms 合并；`trackedOrigins`；`stopCapturing()` | https://docs.yjs.dev/api/undo-manager |

---

## 10. 判据自检

brief 要求：确认"编辑 → 指令 + 逆操作、撤销 = 再发逆指令"是否为成熟做法；整行 vs 字符粒度差在哪、要不要补、补了逆指令会不会变长。

- 是否成熟：§0 三家库的一手原文，`invert(pre_state) → inverse op` 是共同形状。
- 粒度差异：§4 表格（表达、旧内容引用量、撤销粒度、可读性、合并方式）。
- 要不要补：§4，补 `span`（字节区间），内核保持单一原语；粒度作为 UI 编译选择。
- 会不会变长：§1 + §4，`from_blob` 引用使逆指令恒定 ~150 字节，与内容长度无关。
- 附加：§3 给出"逆序重放无需位置映射"的证明，§5 说明 redo 不需要第二个栈，§6 列出边界。
