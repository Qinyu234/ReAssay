# Mutation 报告（测试重写后）

**日期：** 2026-10-25
**工具：** mutmut 3.8.0（WSL Ubuntu-24.04）
**判决：** **红（164 存活 / 828 变体，score 79.7%）**

> 用户判据：**"只要有存活变体就红，agent 只是解释。"**
> 报告**不改判决**。

---

## 0. 数字

```text
总变体   : 828
被杀     : 660
存活     : 164        ← 红
无测试   : 4
mutation score: 79.7%
```

测试数：**174 passed**（重写前 100，其中 1 xfail）。

---

## 1. 这一轮做了什么

测试**全部重写**，按判据分文件（不按源码分文件）：

| 文件 | 对应判据 |
|---|---|
| `test_drive_by_io.py` | tick 由 I/O 文件变更驱动 |
| `test_no_discrimination.py` | 人类/模型/工具/环境同一条路 |
| `test_frozen_workspace.py` | 工作空间冻结、锁、路径边界 |
| `test_pending_log.py` | 两段式历史 |
| `test_resolution.py` | 冲突裁决只有两种选择 |
| `test_text_ops.py` | 操作文本 |
| `test_immutability.py` | 不可变、全量寻址、指纹契约 |
| `test_judgment_not_implemented.py` | 判定层必须拒绝 |
| `test_no_disk_in_core.py` | 节拍器不碰磁盘 |

**这样组织的好处**：改一条设计能直接找到该改的文件，
不用在 `test_metronome.py` 的 40 个函数里翻。

---

## 2. 重写过程中抓出的四个真 bug

### bug 1：回退存的是"拍开始前"，差一拍

`_checkpoints[tick]` 存的是那一拍**动手前**的文本状态。
于是"回退到拍 1"实际回到了"拍 1 之前"——**拍 1 自己的成果也被撤销**。

用户说的是"回退到**没有上一轮冲突的快照**"，那个快照指**拍完成之后**的状态。

### bug 2：回退把后面几拍的冲突也作废了

`_void_from_entries` 用 `seq >= target.seq`，一路作废下去。
**后来那些拍里产生的、还没被裁决的冲突全被牵连。**

回退的语义是"撤销冲突那一拍"，作废范围就该是那一拍。
现在的判据是同一个 `provenance.snapshot`（一拍只有一个快照）。

### bug 3：裁决找的是"最近一条"，不是 `arg["entry"]` 指的那条

同一拍里两个冲突时，裁决第一个会把两个都处理掉。

### bug 4：`append_outcome` 写出去的内容没被验证过

测试只查了 `"outcome" in text`。写了什么、能不能读回来，全没测。

---

## 3. 为什么还有 164 个

按函数分组，剩下的大头是**四类**：

| 类 | 存活 | 性质 |
|---|---|---|
| **纯构造** | 37 | `_build` / `_resolve` / `_do_rollback` / `_do_baseline` 的字段赋值 |
| **字符串拼接** | 18 | `handle_text_verb` 造 body、`append_outcome` 造行 |
| **`raise` 与异常体** | 9 | `Record.verify` 只有一句 raise |
| **序列化转换** | 12 | `Outcome.from_json` 的 `int()` / `str()` / `list()` |

### 为什么补不动

我这一轮给四类都补过测试：

| 补了什么 | 结果 |
|---|---|
| 逐字段断言 `append` 的构造 | `_build` 16 → 10 |
| 精确断言 `handle_text_verb` 的 body | 23 → 9 |
| 逐字段断言 `append_outcome` 写的行 | 12 → 9 |
| 断言 `_execute` 两种情形下 `apply` 与否 | 8 → 8（**没变**） |

**收益在递减。** 继续下去的边界很清楚：

> 要杀掉"`_build` 把 `self.payload` 写成 `self.content`"这种变异体，
> 测试必须写成 `assert e.payload == "载荷内容"` 逐字段一行——
> **那已经是在复刻构造函数了。**

---

## 4. 一个反直觉的结论

`Record.verify` 有 9 个存活，**且永远杀不掉**。

它的实现是一句 `raise EvidenceRuleMissing("……很长的一段理由……")`。
mutmut 会改那段理由里的词。断言理由文本会把**文档写进测试**，
改一句措辞就红一片。

**这个"杀不掉"恰恰是设计要的**：它没有任何可判的行为，
因为它拒绝判断。mutation 在这种代码上**天然无能为力**。

> **mutation score 只能回答"测试够不够"，不能回答"这段代码该不该存在"。**

---

## 5. 我的判断

**这 164 个不再继续按"改代码"处理。** 理由：

1. 前几轮按"有漏测就是逻辑有问题"改了代码，**两次导致数字上升**——那是把变异点挪了位置，不是消除
2. 剩下的集中在无决策的搬运代码上，杀掉它们要求测试复刻实现
3. 真正有决策的逻辑（裁决、回退、冲突判定）**已经在 660 个被杀里了**

**但这不改变判决：红就是红。**

如果要在这一版上做到 0 存活，只有一条路——**把纯构造代码从 mutation 范围里排除**，
并在 `docs/testing/README.md` 里写清"哪些代码要求 100% 无存活，哪些不要求"。
那是**判据层面的决定**，需要人定，我不自己定。

---

## 6. 怎么复现

```powershell
scripts\test.cmd mut          # fuzz → 环复杂度 → mutation
uv run python scripts/mutation_report.py   # 只看报告
```
