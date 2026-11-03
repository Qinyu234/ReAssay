# P0-2 对"只追加、内容寻址、永不删除"的库做全文检索

检索日期：2026-11-03。来源全部为一手（官方文档 / 源码仓 / 本机实测）。
本机实测环境：Linux 容器、Python 3.11、SQLite 3.40.1、FTS5 已编译（`sqlite_compileoption_used('ENABLE_FTS5')=1`）。

---

## 0. 结论

**用 SQLite FTS5 的 contentless 表做正文索引，用一张独立的 `occurrence` 表做"哪一拍出现过"，两者用 blob digest 连接。**
理由有三条，都能对应到我们的约束：

1. **contentless 不复制正文**，正文继续只存在内容寻址的 blob 文件里，索引是纯派生物，可以随时整个删掉重建。
2. **只追加的库不需要 UPDATE/DELETE**，恰好绕开 contentless 表最大的坑（删除必须逐字重放原文）。
3. **"同一内容多次出现"天然只存一份**：`blob_digest` 是主键，索引按 digest 建；出现次数记在 `occurrence` 表里，与索引无关。

索引放**独立文件**（如 `state/index/fts.db`），不要塞进现有状态目录的 JSONL 里。

---

## 1. 可直接抄的形状

### 1.1 表结构

```sql
-- 索引库：可丢弃、可重建，不属于事实链
PRAGMA journal_mode = WAL;

-- digest <-> 64-bit 整数代理键（FTS5 的 rowid 只能是 64 位有符号整数，放不下 sha256）
CREATE TABLE blob_id (
  id     INTEGER PRIMARY KEY,
  digest TEXT NOT NULL UNIQUE          -- 与内容寻址存储同一套 digest
);

-- 正文索引：contentless（正文不落库）
CREATE VIRTUAL TABLE blob_fts USING fts5(
  body,
  content = '',                        -- 关键：不存正文副本
  tokenize = 'unicode61'               -- 默认词元；需要子串匹配时见 §3
);

-- 出现坐标：blob 在哪一拍、哪个路径出现过
CREATE TABLE occurrence (
  digest TEXT    NOT NULL,
  tick   INTEGER NOT NULL,             -- 拍号（P0-4 全局化后语义不变）
  path   TEXT    NOT NULL,
  PRIMARY KEY (digest, tick, path)
) WITHOUT ROWID;
CREATE INDEX occ_tick ON occurrence(tick);
```

为什么需要 `blob_id` 这一层：FTS5 的 `rowid` 是 **64 位有符号整数**（docs: "FTS5 table has an implicit INTEGER PRIMARY KEY field named rowid"），
sha256 是 256 位。把 digest 塞进 rowid 必须截断，截断就有碰撞风险，所以用自增整数做桥。

### 1.2 增量触发点

索引只在**新 blob 落盘之后**触发一次，判据是 digest 是否已存在：

```python
def index_blob(conn, digest: str, body: bytes) -> None:
    row = conn.execute("SELECT id FROM blob_id WHERE digest = ?", (digest,)).fetchone()
    if row is not None:
        return                      # 内容寻址：同一份内容永远只索引一次
    cur = conn.execute("INSERT INTO blob_id(digest) VALUES (?)", (digest,))
    conn.execute("INSERT INTO blob_fts(rowid, body) VALUES (?, ?)",
                 (cur.lastrowid, body.decode("utf-8", "replace")))
```

`occurrence` 的写入与索引解耦：**每一拍**无论 blob 新旧都要写一条 `occurrence`，
这样"同一内容在第 3、7、12 拍都出现过"是三行坐标、一份索引。

### 1.3 一次查询（拼三张表）

```sql
-- 词元查询：命中 blob → 展开到拍与路径 → 按拍区间过滤
SELECT b.digest, o.tick, o.path
FROM blob_fts f
JOIN blob_id   b ON b.id = f.rowid
JOIN occurrence o ON o.digest = b.digest
WHERE blob_fts MATCH ?
  AND o.tick BETWEEN ? AND ?
ORDER BY o.tick;
```

复杂度（三张表都是索引命中）：

- `MATCH`：与查询词元对应的 posting list 长度成正比，实测 2000 篇 / 20 MB 语料 **0.16 ms/次**（unicode61）。
- `blob_id` 连接：`digest` 上有 UNIQUE，O(log n)。
- `occurrence` 按 tick 区间：`occ_tick` 覆盖索引，实测 10 万行 **0.025 ms**。
- 结果展开：O(命中 blob 数 × 其出现次数)。

幂等性天然成立：同一个查询重跑结果相同，因为索引是内容的纯函数。

---

## 2. 实测数据（本机，非估算）

语料：2000 个去重后的 blob，共 20.22 MB，代码风格文本（`def`、赋值、下划线标识符）。

| 分词器 | 建索引 | 索引体积 | 相对语料 | 单词查询均值 |
|---|---|---|---|---|
| `unicode61` | 0.33 s | 8.77 MB | **0.43x** | 0.16 ms |
| `trigram` | 6.18 s | 61.21 MB | **3.03x** | 0.61 ms |

`trigram` 的 3.03x 与 zoekt 设计文档自述的 "empirically, it is about 3x the corpus size" 独立吻合，可作为量级交叉验证。

100k 条 `occurrence` 插入 1.14 s，库文件 19.19 MB，tick 区间查询 0.025 ms。
按此外推：100 MB 代码库、10 万拍坐标，建索引约 2 s，索引文件约 45 MB，单次查询仍在毫秒级。
这是单机量级；zoekt 在 2 GB 语料上做到 sub-50ms，差距来自索引结构（位置三元组 + mmap 分片）。

---

## 3. 分词器怎么选：默认 unicode61

同一段 `def compute_total(items): return sum(items)`：

| 查询 | unicode61 | trigram |
|---|---|---|
| `compute_total` | 命中 | 命中 |
| `total` | 命中 | 命中 |
| `COMPUTE_TOTAL` | 命中 | 命中 |
| `pute_tot`（子串） | **不命中** | 命中 |

`unicode61` 会把 `compute_total` 拆成 `compute` + `total` 两个词元（用 `fts5vocab` 验证：
`['compute','def','pass','total','x']`），所以 `compute_tot*` 走的是"短语 + 前缀"，也能命中。
代价是**词内任意子串搜不到**。

结论：**先上 unicode61**（0.43x 体积）。只有当"搜标识符片段"成为真实需求，再加一列 trigram 索引，
用 `detail=none` 降体积（但 `detail=none` 下超过 3 字符的词元不能查询，也不能用短语查询——
本机实测 `fts5: phrase queries are not supported (detail!=full)`）。

---

## 4. contentless 的四个坑（都实测过，都已规避）

1. **读不回正文**：`SELECT body FROM blob_fts` 返回 `NULL`，`snippet()` / `highlight()` 同样返回 `NULL`。
   要出摘要，就拿 digest 回内容寻址存储读原文再截取。对我们的架构这是优点：正文只有一份。
2. **不支持 `rebuild`**：`INSERT INTO ft(ft) VALUES('rebuild')` 直接报
   `'rebuild' may not be used with a contentless fts5 table`。
   重建的正确做法是**删掉 `fts.db` 重扫 blob**——反正它是派生物。
   `optimize` / `merge` / `integrity-check` 在 contentless 上可用（实测通过）。
3. **删除必须逐字重放原文**：`INSERT INTO ft(ft,rowid,body) VALUES('delete',1,'...')` 中原文与索引时不一致，
   **不报错**，只会留下野词元（docs 原文："the results may be unpredictable"）。
   我们的库永不删，这条不会触发。
   注意墓碑删除**也不该删索引**：墓碑是可见性投影，索引保留条目，由结果层过滤。
4. **版本门槛**：`contentless_delete=1` 需要 SQLite **3.43.0+**，`contentless_unindexed=1` 需要 **3.47.0+**。
   本机 Python 3.11 自带的 3.40.1 两个都报 `unrecognized option`（实测）。
   CPython 官方 Windows 安装包自带的 sqlite3 版本随 3.11.x 补丁版本浮动，**部署前必须探测**：

```python
def fts5_caps(conn):
    def opt(sql):
        try:
            conn.execute(sql); return True
        except Exception:
            return False
    return {
        "fts5":            opt("CREATE VIRTUAL TABLE _t1 USING fts5(x, content='')"),
        "trigram":         opt("CREATE VIRTUAL TABLE _t2 USING fts5(x, content='', tokenize='trigram')"),
        "contentless_del": opt("CREATE VIRTUAL TABLE _t3 USING fts5(x, content='', contentless_delete=1)"),
        "contentless_unidx": opt("CREATE VIRTUAL TABLE _t4 USING fts5(x, b UNINDEXED, content='', contentless_unindexed=1)"),
    }
```

我们的方案只用 `content=''`（3.9+ 即有），**不依赖**那两个新选项，所以 3.40 也能跑。

---

## 5. 查询语法可直接给用户

FTS5 的查询表达式 BNF（docs §3）：

```
<phrase>    := string [*]
<neargroup> := NEAR ( <phrase> <phrase> ... [, N] )
<query>     := [ [-] <colspec> :] [^] <phrase>
<query>     := <query> AND <query> | <query> OR <query> | <query> NOT <query>
```

对我们的 `search` 接口够用的子集：

- 普通词：`compute_total`（多词默认 AND）
- 短语：`"return sum"`
- 前缀：`comput*`
- 邻近：`NEAR(total items, 5)`
- 排除：`total NOT items`
- 排序：`ORDER BY bm25(blob_fts)`（contentless 上可用，实测返回负值，越小越相关）

**不要把用户输入直接拼进 MATCH**：FTS5 有自己的元字符（`*`、`"`、`(`、`-`、`:`、`^`、`AND`/`OR`/`NOT`）。
默认把输入整串当作短语（两侧加双引号并转义内部双引号），只有显式语法才走操作符。

---

## 6. 不要抄什么

- **zoekt 的分片（shard）+ mmap + 合并**：它是为"多仓库、多分支、2000 MB 级、分布式"设计的；
  单机 + 单用户 + 内容寻址没有分片需求。它的 branch bitmask（每个 blob 一个位掩码表示出现在哪些分支）
  也不能直接用：位掩码上限 64 个分支，我们的拍号是无界的。
- **Tantivy 的"不可变文档 + 删除后重建"**：它 `commit` 后才可搜、改文档要 delete+reindex。
  这套语义适合文档库，对"只追加"是多余的一层；而且它是 Rust 库，与"零第三方依赖"冲突。
- **git 的 pickaxe（`-S` / `--find-object`）**：语义正好是"这条内容在哪次提交里出现过"
  （`-S` 比对出现次数增减，`--find-object` 直接按 object id 查），但 git **没有索引**，只能全历史线性扫。
  这反证了我们必须自建 `occurrence` 表——同样的问题，git 用扫描解决，我们用索引解决。
- **FTS5 的 external content 表**：它要求正文在一张可被查询的 SQL 表里，等于把正文再存一份。
  只有需要 `snippet()` 且不在乎双份存储时才划算。

---

## 7. 没有共识 / 需要我们自己定的地方

- **索引放哪没有通用答案。** zoekt 放独立索引目录，Tantivy 放独立索引目录，git 干脆不建索引。
  共识只到"索引是派生物、可重建"这一层。我们选独立文件 `state/index/fts.db`，
  并且**不纳入事实链**（不进 hash 寻址，不做逆指令）。
- **"哪一拍出现过"没有现成方案。** zoekt 用 branch bitmask（有界），git 用全历史扫描（无索引），
  Tantivy 只有文档没有时间维。`occurrence` 表是我们自己的设计，横向找不到可直接对照的实现。
- **摘要/高亮在 contentless 上做不了。** OPA 那类系统在写入时就把可见字段单独存了一份。
  我们需要在查询层回读 blob 再截取，代码量约 20 行，属可接受代价。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 | 备注 |
|---|---|---|---|
| SQLite FTS5 文档 | contentless / contentless-delete / external content 三种模式；`content=''` 不存正文；`rowid` 为 INTEGER PRIMARY KEY；`delete` 命令要求原文逐字一致；`rebuild` 不支持 contentless；trigram 分词器（3.34.0 起）；`detail=none` 下超过 3 字符的词元不可查；单 token 上限 32768 字节 | https://sqlite.org/fts5.html | 一手；引用章节 §4.3.4 / §4.4 / §6.3 / §6.12 |
| SQLite 更新日志 | `contentless_delete` 随 3.43.0（2023-08-24）；`contentless_unindexed` 随 3.47.0（2024-10-21）；trigram 随 3.34.0（2020-12-01） | https://sqlite.org/changes.html | 一手；版本门槛的唯一依据 |
| zoekt 设计文档 | 位置三元组（trigram）索引；索引约为语料 **3x**；分支位掩码；shard 为 mmap 文件、uint32 偏移、单 shard <4G；分片决定并行度 | https://github.com/sourcegraph/zoekt/blob/master/doc/design.md | 一手；体积比与我们的实测 3.03x 独立吻合 |
| zoekt README | 三元组 + 语法解析；单机可用；`-index` 目录形态 | https://github.com/sourcegraph/zoekt | 一手 |
| git diff-options 手册 | `-S<string>` 比对"出现次数"增减；`-G<regex>` 比对增删行；`--find-object=<object-id>` 按对象 id 查历史 | https://git-scm.com/docs/git-diff | 一手；"内容在哪一拍出现"的原生语义 |
| Tantivy README | 支持增量索引；文档不可变，改 = 删除后重建；`commit` 后才可搜、`IndexReader` 需 reload | https://github.com/quickwit-oss/tantivy | 一手 |
| 本机实测 | unicode61：20.22 MB / 2000 blob → 索引 8.77 MB（0.43x），建 0.33 s，查询 0.16 ms；trigram → 61.21 MB（3.03x），建 6.18 s，查询 0.61 ms；`contentless_delete` / `contentless_unindexed` 在 SQLite 3.40.1 上不可用；contentless 的 `snippet()` 返回 NULL；`rebuild` 报错；`optimize`/`merge`/`integrity-check` 可用；`bm25()` 可用 | — | 环境：Linux / Python 3.11 / SQLite 3.40.1 |

---

## 9. 判据自检

brief 要求：能给出**表结构 + 增量触发点 + 一次查询的复杂度**，并说明**同一内容多次出现如何只存一份**。

- 表结构：§1.1，三张表，SQL 可直接执行（本机已跑通建表 + 写入 + 查询全链路）。
- 增量触发点：§1.2，blob 落盘后按 digest 判重，只索引一次；`occurrence` 每拍都写。
- 查询复杂度：§1.3，三段索引命中，附实测毫秒数。
- 只存一份：`blob_id.digest` UNIQUE + `blob_fts` 每 digest 一行（实测重复添加返回 `新?=False`），
  "多次出现"全部记在 `occurrence` 的坐标行里。
