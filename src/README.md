# `src/` — 第一版代码

**版本：** 0.0.1
**日期：** 2026-10-25
**状态：** **零 I/O 骨架**——跑得通，但不完整
**上游：** [`docs/architecture/module-interfaces.md`](../docs/architecture/module-interfaces.md)

> **用户指定的三件事（2026-10-25）**：
> **"尝试写一版代码"** · **"文件夹使用 src 形式"** · **"语言先写 python 再说，uv 管理"**

---

## 一句话

**这一版只做一件事：把"节拍器内部零 I/O"从一句话变成一条能跑的测试。**

不碰文件系统、不碰网络、不碰时钟。所以现在能验证的是**结构**，不是**功能**。

---

## 有什么

| 文件 | 承载判据 | 状态 |
|---|---|---|
| [`src/myagi/types.py`](myagi/types.py) | #1 #3 #5 #7 #14 | ✅ 完整 |
| [`src/myagi/record.py`](myagi/record.py) | #1 #5 #7 #9 #14 | ⚠️ 除 `verify` 外完整 |
| [`src/myagi/io_gate.py`](myagi/io_gate.py) | 用户 OS 类比 | ✅ `FakeGate`；真实 gate 未做 |
| [`src/myagi/metronome.py`](myagi/metronome.py) | 全局抽象 | ✅ 完整（零 I/O） |
| [`src/myagi/judgment.py`](myagi/judgment.py) | #2 #4 #15 #18 | ❌ **只有接口** |

---

## 为什么 `judgment` 一行实现都没有

文档自己写着：

> `module-interfaces.md` §6：**这是四条硬约束里唯一没有参照的部分**
> §11：**`authorize` 的具体判定规则 —— 无参照，最需要从零设计**

**写一个"看起来合理"的 `authorize` 比不写更危险**：它给"目标正当"提供了一条看起来能通过的路径，而判据 #2 要挡的正是这个。

所以 `judgment.py` 里每个入口都**显式抛 `NotImplementedError`**，并且 `tests/test_judgment.py` 把这个"未实现"锁成了断言——将来有人想让它悄悄返回 `True`，测试会拦下来。

---

## 第一个待定项：`record.verify`

`verify(Ref, Evidence)` 被文档称作**补 #1/#3 缺口的关键接口**（`module-interfaces.md` §6.3）。它也**没有实现**。

原因不是漏了，是这条判据和 `authorize` 是同一个问题的两面：

> **什么叫"可指认的证据"？**

这个问题没有现成答案，就不该由实现者顺手定一个。`Evidence` 类型规定了**形状**（`kind` + `payload` + `snapshot`），但"`kind` 为何值时算数"属于判据，不属于代码。

当前行为：**校验形状 → 抛 `NotImplementedError`**。测试 `test_verify_is_not_implemented_and_says_why` 锁住这个行为。

---

## 怎么跑

```powershell
uv sync                  # 装环境（首次约 9 分钟，网络慢）
uv run pytest -q         # 48 passed
uv run mypy              # Success: no issues found in 6 source files
```

### 跑一遍完整的一拍

```python
from myagi import metronome, record, io_gate
from myagi.types import Kind

rec, m, gate = record.Record(), metronome.Metronome(version="v0"), io_gate.FakeGate()

t = m.tick(1.0)
e = rec.append("任务", snapshot=t.snapshot, actor="human")

t = m.tick(2.0, head=e.ref)
req = m.request(Kind.MODEL, {"ask": "……"})

ch = gate.open(Kind.MODEL)
ch.send(req)          # ← I/O 只在这里发生
m.mark_sent([req])
ch.reply(req, body="提案")

m.deliver(req, ch.poll()[0])   # ← 唯一的回流口
print(m.state().to_json())
```

**注意 `m.request()` 和 `ch.send()` 是分开的。** 这不是啰嗦，是设计：
节拍器手里没有 gate，它只能"声明需要"，**无法自己去做**。

---

## 已经能验证的约束

| 约束 | 怎么验证的 |
|---|---|
| 节拍器内部零 I/O | `test_metronome.py` **静态解析 AST**，禁止 `socket`/`subprocess`/`pathlib`/`os`/**`time`** 等 |
| 节拍器不读时钟 | `time` 都在禁止列表里；`now` 只能由 `tick(now)` 传入 |
| 外部世界内容不进节拍器 | `state().to_json()` 里查不到请求 body |
| 假 gate 足以跑通 | `test_gate_drives_the_metronome` 全程不接触真实环境 |
| 条目不可变 | frozen dataclass + `FrozenInstanceError` |
| 被取代的不删除 | `test_superseded_entry_stays_addressable` |
| 提案不是事实 | `append` 永远产出 `DRAFT` |
| 行动不是成功的证据 | 节拍器状态里没有 `ok`/`success` 字段 |
| 人类/模型/工具无歧视 | `test_actor_is_not_discriminated` |

---

## 一次设计修正（写代码时发现的）

第一版 `Metronome.deliver()` 里我写了"结果快照与请求快照不符就拒绝"。

**这是错的。** 请求产生于拍 N、结果在拍卖 N+1 回来是**常态**，不是异常。
照那样写，任何跨拍的结果都会被拒——节拍器永远收不到东西。

改成只挡一件事：**没 `mark_sent` 就 `deliver`**（说明它从未出去，或已回来过一次）。

> 这次修正是**代码检验了文档**的例子：`module-interfaces.md` §2.3 写的是
> "外部世界的信息与本地快照属**同一时刻**"，那句话说的是**快照内容**，
> 不是"请求与结果必须在同一拍"。是接口描述的歧义，不是判据的错。

---

## 还没有的

| 缺什么 | 为什么现在不做 |
|---|---|
| 持久化（记录落盘） | 会引入 I/O，破坏"零 I/O"这一版的可验证性 |
| 真实 `Gate`（model / environment / user） | 每种都要"特定环境特定配置"，属于下一步 |
| `concurrency`（读锁、两层 batch） | 判据 #10 #13；`mode` 枚举已留位 |
| `model` 面（`call` / `assemble` / `route`） | 需要真实 provider |
| `docs` 面 | 用户明说**文本系统不需要现在实现** |
| `authorize` / `verify` | 见上，判据未定 |

**顺序建议**：先定 `verify` 的判据（它比 `authorize` 窄，可能先有答案），
再拿它去检验 `authorize` 需要什么。

---

## 证据强度

- **一手（用户）**：`src` 形态、Python、uv、第一版范围（零 I/O 骨架三件）、`verify` 先留接口
- **一手（文档）**：判据编号、接口签名，均照抄 `module-interfaces.md`
- **推导**：`Ref` 的 `(内容指纹, seq)` 双段结构；`mark_sent` 作为独立动作；`StaleResult` 的收窄
- **须注意**：**接口是候选形态**（`module-interfaces.md` §12 原话），实现时可能推翻
