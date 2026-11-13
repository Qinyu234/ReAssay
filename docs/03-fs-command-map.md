# FS 指令：bash 对照与可逆改写

更新 2026-11-13。本文回答一个问题：**真实 FS 工作里用哪些 bash 指令，各自的鉴权与可逆版本是什么样。**

前提（贯穿全篇）：**FS 本身没有历史。** 一个文件没有"之前"，所以可逆性不可能来自 FS——
它只来自 `events` 与 `commands` 上的 **forward/backward 配对**。任何一条写指令，
如果在执行前算不出 backward，就**拒在入口**。

## 四族（借 0027 的 SQL 分类，作为鉴权轴）

| 族 | 语义 | 进不进 chain | 默认鉴权 |
|---|---|---|---|
| **R · Read** | 只读，世界不变 | **不进** | `Cap::Fs` 的读资格 |
| **M · Mutate** | 改字节，有前像 | 进（forward+backward） | `Cap::Fs` + Registry 文法门 |
| **S · Structure** | 改命名空间（目录/移动） | 进（需整棵前像） | 上面 + **结构门**（跨目录移动另审） |
| **X · Exit** | 不可逆（真删/截断） | 不产生可逆对 | **五步危险授权**（0034） |

## 1. 清单：真实 FS 工作用到的 bash 指令

按本会话 84 次 shell 调用实测（占比）＋ bash 常见 FS 集补全。

### R 族（只读，进不了 chain）

| bash | 用途 | 现码 | 可逆改写 |
|---|---|---|---|
| `cat f…` | 读全文 | ✅ `read` | 无需；**加速**＝流式，不整体载入 |
| `head/tail -n f` | 读片段 | ❌ | 纯读；按行切片 |
| `wc -l f` | 计数 | ❌ | 纯读 |
| `ls [-a] [dir]` | 列目录 | ⚠️ 无参 | 纯读；补 `dir` 与 `-a` |
| `find . -name` | 递归找 | ✅ `glob` | 纯读 |
| `grep [-n] pat [f…]` | 搜内容 | ⚠️ 只有全局 | 纯读；补"限定到文件" |
| `stat f` | 元信息 | ✅ `stat_path` | 纯读 |
| `pwd` | 当前目录 | ❌ | 纯读（`cd` 展开后回显） |
| `du -sh` | 体积 | ❌ | 纯读 |
| `diff a b` | 比较 | ❌ | 纯读；**A/B 直接用得上** |

R 族**不产生任何 record**。这是关键：读不该污染链，否则链里全是噪声。

### M 族（改字节，逆元＝前像）

| bash | 用途 | 现码 | forward | backward | 备注 |
|---|---|---|---|---|---|
| `> f` | 覆盖写 | ✅ `write` | Write | 前像 Write／原本无则 Hide | 已有 |
| `>> f` | 追加 | ✅ `append` | Append | 前像 Write | 已有 |
| `touch f` | 建空/更新时间 | ✅ `touch` | Write("") | 原本无则 Hide | 时间戳不建模 |
| `cp a b` | 复制 | ✅ `copy_path` | Copy | 前像 Write／无则 Hide | **加速**：大文件走 OS 复制 |
| `sed -i` | 原地改行 | ❌ | **行级 Edit** | 恢复被改行 | **必须行级**，否则链爆 |
| `tee f` | 写并透传 | ❌ | Write | 前像 | 管道终端 |
| `truncate -s` | 截断 | ❌ | Write 前缀 | 前像 | 低频 |

### S 族（改命名空间）

| bash | 用途 | 现码 | forward | backward | 备注 |
|---|---|---|---|---|---|
| `mkdir d` | 建目录 | ❌ | Mkdir | Rmdir | 需目录进世界模型 |
| `rmdir d` | 删空目录 | ❌ | Rmdir | Mkdir | 逆元含内容 |
| `mv a b` | 改名/移动 | ✅ `move_path` | Move | Move 反向 | **加速**：用 rename，别读写字节 |
| `rm f` | 删除 | ✅ `delete_path` | Hide | Unhide | 见下节：只写不可见标记 |

**`mv` 是当前实现最该加速的一条**：现在 `MovePath` 是"读字节→写目标→删源"，
O(文件大小)；bash 的 `mv` 是 rename，O(1)。逆元是反向 rename，同样 O(1)。

### X 族（不可逆，唯一削短可复原范围的口子）

| bash | 用途 | 现码 | 鉴权 |
|---|---|---|---|
| `vacuum` | 真正释放被隐藏的内容 | ❌ | **五步**：`draft_risk` → 风险展示 → voice/手写/打字承诺 → 校验绑定 → 执行+审计 |
| 截断历史 | 删一��� seq | ✅ `danger_execute` | 同上 |
| `chmod/chown/ln` | 权限/链接 | **拒** | 世界模型不含权限与链接（0009），不是"待实现" |

## 2. `rm`＝只写不可见标记

现有实现是**复制字节到 `objects/` + 真删文件**——这既是 O(大小) 的开销，
也和"删除只是不可见"不符。目标形态：

```
rm f        →  写 Hide(f) 标记；字节原地不动
undo/restor →  撤标记；O(1)
vacuum      →  唯一真删，走五步授权
```

三个必须同时改的出口，否则"删了还能读到"：`read_bytes` / `list` / `snapshot` / `exists_file`
全部要认隐藏集（落在状态根，子树之外，合 0009）。改完 `objects/` 可删。

## 3. 鉴权：三条门，不是一套

1. **文法门**（`Registry::admit`）——指令是否注册、形是否合法。
2. **能力门**（`AuthTemplate` ∩ `Caps`）——调用方是否有 `Cap::Fs`；X 族**不足以**放行。
3. **结构门**（新增）——S 族里跨目录 `mv`、非空 `rmdir` 另审；R 族免。

X 族永远走 0034 五步，且承诺只认 voice / handwriting / typing。

## 4. 与现码的差距

- 已有：`read/write/append/edit/insert/copy/move/delete/restore/list/stat`
- 缺 R：`head/tail/wc/pwd/du/diff`、`ls dir`、`grep` 限定文件
- 缺 M：`sed -i`（行级）、`tee/truncate`
- 缺 S：`mkdir/rmdir`；`mv` 待改 rename
- 缺 X：`vacuum`
- 待改：`rm` 从"复制+删除"改为"只写标记"

---

**表已外置**：指令清单、族、逆元与实现状态唯一存放在 [data/commands.json](data/commands.json)。本文只保留规则与已定决策，不再复制表。
