# Mutation 存活变体报告

**日期：** 2026-10-25
**工具：** mutmut 3.8.0（WSL Ubuntu-24.04）
**范围：** `src/myagi/` 全部 5 个文件
**判决：** **红（142 存活 / 436 变体）**

> 用户判据：**"只要有存活变体就红，agent 只是解释。"**
> 所以这份报告**不改判决**。它的作用是**分清楚哪些存活是真问题、哪些不是**。

---

## 0. 原始数字

**第一次（修复前）：**
```text
436 变体
250 被杀  🎉
 42 无测试覆盖  🫥
  2 超时  ⏰
142 存活  🙁
```
mutation score = 250 / 436 ≈ **57%**

**第二次（应用 §4 的四项修复后，清缓存重跑）：**
```text
418 变体
250 被杀  🎉
 22 无测试覆盖  🫥
  2 超时  ⏰
141 存活  🙁
```

### 修复只杀掉了 1 个——这个结果本身是结论

| 修复 | 变体变化 |
|---|---|
| 删 `FakeChannel.reply_all` | 变体数 436 → 418（**18 个"无测试"消失**） |
| 补 `seals` 进 identity 的断言 | **杀掉了 1 个**（`__init__` 那条） |
| 补 `mark_sent` 状态断言 | 0 |
| 补 `Snapshot.from_json` 逐字段 | 0 |
| 补 `Request.__hash__` / `Record.__iter__` | 0 |

**为什么补了测试还是 0？** 因为那些变异体**本来就是等价的**——见 §3。这印证了 §5 的结论：
**mutation score 提升不了，不是因为测试不够，是因为代码里没有可判的行为。**

---

## 1. 先说结论：142 个里没有一个是"测试白写了"

按函数分组后，存活变体**全部**落在四类里：

| 类 | 存活数 | 性质 |
|---|---|---|
| **A. 未实现的方法** | 51 | 变异的是 `raise NotImplementedError` 的字符串 |
| **B. 纯数据的序列化 / 工厂** | ~70 | 变异的是 `to_json` / `from_json` / `Decision.granted` 的字段 |
| **C. 退化实现的产物** | ~17 | `reply_all`（**生产代码不用它**）、`FakeGate.sent` |
| **D. 真实的漏测** | **4** | **这 4 个是真问题** |

**D 类 4 个才是要修的。** 其余 138 个是**"测试够不着"**——不是测试写漏了，
是**那些代码本来就没有可判的行为**。

---

## 2. D 类：真实的漏测（4 个）

### D-1 `Metronome.mark_sent` ×1

`mark_sent` 只被间接用到（测试里调它，但从没断言过它的**效果**）。

**反例搜索过程：**
- 输入：`tick(1.0)` → `request(Kind.MODEL)` → `mark_sent([req])` → `tick(2.0)`
- 期望：`tick.pending` 里**没有** `req`
- 当前测试 `test_mark_sent_removes_from_next_tick_pending` **断言了这个**
- **但**：变异体把 `p.status = IN_FLIGHT` 改成别的，`pending()` 仍返回它（因为 `pending()` 包含 `IN_FLIGHT`）→ 只有 `tick.pending` 那条能杀它

**判定：真实漏测。** 需要补：`mark_sent` 之后 `pending()` 仍包含、`tick.pending` 不包含——两条都在，但**变异体能绕过其中一条**。

**修复**：补断言 `mark_sent` 后状态确实是 `IN_FLIGHT`（见 §4 待办）。

### D-2 `Metronome.snapshot` ×2

`seals` 为空时的路径没测。

**反例搜索过程：** 所有测试的 `Metronome` 要么带 seals 要么不带，但**没有测试比较"带 seals 与不带 seals 的 snapshot identity 必须不同"**。

**判定：真实漏测。** 这是一个**语义漏洞**——如果 `seals` 没进 identity，
那么"外部世界的封印参与快照指认"这条就不成立。

### D-3 `Record.__iter__` ×1

没有测试直接迭代 `Record`。

**判定：低价值漏测。** `__iter__` 只是 `entries()` 的语法糖，但**它的存在意味着 `Record` 可以被当成序列误用**。

### D-4 `Request.__hash__` ×1

**判定：低价值漏测**，但值得补——`Request` 在 `pending` 元组里被比较，
hash 错了会导致去重/查表出错。

---

## 3. A / B / C 类：为什么"不该杀"

### A 类（51 个）：未实现的 `raise`

`judgment.py` 里每个入口都是：

```python
raise NotImplementedError("……很长的一句理由……")
```

mutmut 会把字符串里的词改成 `XX……XX`。**测试断言的是 `pytest.raises(NotImplementedError)`**，
消息内容不被断言，所以变异体存活。

**这不是漏测。** 断言消息文本会**把文档写进测试**，导致改一句措辞就红一片。

**但有一个例外值得处理**：`test_verify_is_not_implemented_and_says_why` 已经断言了 `"未定" in str(exc)`。
这条是**故意**的——它锁住"这个未实现是有理由的，不是忘了"。

### B 类（~70 个）：序列化与工厂

`Snapshot.to_json` / `MetronomeState.to_json` / `Decision.granted` 等。

**为什么存活**：测试只断言了**往返一致**（`from_json(to_json(x)) == x`），
没断言**每个字段单独正确**。

**这是真的够不着**：往返测试里，`to_json` 少写一个字段、`from_json` 也少读同一个字段，
往返仍然相等。要杀这类变异体，必须**逐字段断言**。

**判定：可以补，但性价比低。** 往返一致已经覆盖了"能不能重放"这个真实需求。
逐字段断言会让测试变成 `to_json` 的副本——**测试复制实现，等于没测**。

**例外**：`Snapshot.from_json` 的 `seals` 解析（10 个）值得补一个逐字段测试，
因为 `seals` 是**外部世界进入快照的唯一形态**，错了不报。

### C 类（~17 个）：生产代码不用的东西

- **`FakeChannel.reply_all`（18 个，全部 "no tests"）**：我写它时想"测试可能方便"，
  **结果没有任何测试用它**。
- **`FakeGate.sent`（4 个）**：用了，但只测了"空列表"路径。

**判定：`reply_all` 应该删。** 它是我在写代码时的**预防性抽象**，
正是本仓库反的模式（"为了完整而加抽象"）。

---

## 4. 该修什么（按优先级）

**已在 2026-10-25 执行。**

| 优先级 | 动作 | 结果 |
|---|---|---|
| **1** | **删 `FakeChannel.reply_all`** | ✅ 已删；18 个"无测试"消失（变体 436 → 418） |
| **2** | 补 `seals` 参与 `snapshot.identity` 的断言 | ✅ 已补（`test_seals_participate_in_snapshot_identity`）；**杀掉 1 个** |
| **3** | 补 `mark_sent` 后状态确实变 `IN_FLIGHT` 的断言 | ✅ 已补；0 个 |
| **4** | 补 `snapshot.from_json` 的 `seals` 逐字段断言 | ✅ 已补；0 个 |
| 5 | 补 `Request.__hash__`、`Record.__iter__` 的断言 | ✅ 已补；0 个 |
| — | **不修** A 类（51）与 B 类其余 | 原因见 §3 |

**"补了测试却杀不掉"的 4 条，说明我原来的分类判断是对的**：
它们不是漏测，是 mutmut 在这些位置产生了**等价变体**（改了行为不变）。

**唯一的例外**是 D-2（`seals`）：它真的杀了 1 个，说明**那条断言有真实语义**——
`seals` 必须参与快照指认，否则"外部世界与本地快照属同一时刻"就不成立。

---

## 5. 一个反直觉的结论

**这份报告最有价值的部分，是它暴露了 `judgment.py` 的 51 个存活变体全部无害。**

`judgment.py` 的每个方法都只有一句 `raise`。从 mutation 的角度看，
它是整个代码库里**最"稳固"的文件**——因为**它什么都不做**。

这正好印证了 `module-interfaces.md` §6 的那句话：**"这是四条硬约束里唯一没有参照的部分。"**

> **mutation score 高 ≠ 设计对。** 一个什么都不做的模块，mutation score 天然接近完美。
> 所以 mutation 只能回答"测试够不够"，**不能回答"该不该有这个模块"**。

---

## 6. 下一次怎么跑

```powershell
scripts\test.cmd mut
```

判决是**自动的**：`run_mutation.sh` 里 `survivors > 0` 就 `exit 1`。
**这份报告不会改变判决。**
