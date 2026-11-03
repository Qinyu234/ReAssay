# P1-9 令牌存储与轮换

检索日期：2026-11-03。来源：NIST SP 800-63B（rev3 原文，§5.1.2.2）、RFC 6749 §10.10、OWASP Password Storage Cheat Sheet、GitHub 官方博客（令牌格式）、GitLab PAT 文档，全部一手。

---

## 0. 结论

**高熵随机串用 SHA-256 存就够，慢哈希没有收益；令牌至少 128 位熵，建议 178 位（30 个 Base62 字符）+ 6 位校验和；轮换用"过期时间 + 事件驱动"，放弃强制周期轮换。**

三条一手依据，正好构成完整论证链：

1. **NIST SP 800-63B §5.1.2.2**（look-up secret verifiers）：
   "Look-up secrets having **at least 112 bits of entropy SHALL be hashed with an approved one-way function**.
   Look-up secrets with **fewer than 112 bits of entropy SHALL be salted and hashed using a suitable one-way key derivation function**."
   ——分界线是熵，与"令牌"或"密码"的类别无关。
2. **RFC 6749 §10.10**：猜测概率 "MUST be less than or equal to **2^(-128)** and SHOULD be less than or equal to **2^(-160)**"。
   128 位以上的随机串，离线爆破在 2^-128 量级，加慢哈希不会把这个数字再改善成有意义的差别。
3. **OWASP Password Storage Cheat Sheet**：慢哈希存在的理由是 "Fast hashing algorithms such as SHA-256 are not suitable for password storage **because they allow attackers to perform large numbers of guesses quickly**"。
   它针对的是低熵口令的字典攻击（NIST 的门槛是 <112 位）；高熵串上这个攻击模型不成立。

反过来：**给令牌用 bcrypt/Argon2 只会把每次鉴权变成一次内存硬化计算**，在本地回环场景直接表现为延迟，安全性没有对应提升。
NIST 的规则把这一点写得很清楚：够熵就用单向函数，不够熵才用 KDF。

---

## 1. 长度与字符集

| 熵 | Base62 字符数 | 说明 |
|---|---|---|
| 128 位 | 22 | RFC 6749 的 MUST 下限 |
| 160 位 | 27 | RFC 6749 的 SHOULD 目标 |
| 178 位 | 30 | **建议值**，与 GitHub 现格式一致 |

GitHub 的实测口径可以直接照抄：旧格式 40 位十六进制 = 160 位熵；新格式 30 位 Base62 = 178 位熵
（博客原文用 `Math.log(62)/Math.log(2) * 30 = 178` 算出来的）。

建议的令牌字面形态：

```
rt_<30 个 Base62 字符><6 个 Base62 字符的 CRC32 校验和>
```

- 前缀 `rt_` 让令牌可被密钥扫描规则识别（GitHub 换格式的公开动机之一就是"便于 secret scanning"）。
- 尾部 6 位 Base62 承载 32 位 CRC32，用来**在查库之前**拒掉格式对但校验错的输入
  （GitHub 原文：可以 "eliminate fake tokens without having to hit our database"）。
- 30 位随机段用 `secrets.choice` 从 Base62 字母表取，**不要**用 `random`。

校验和价值在于把"随便猜一串"的成本从我方数据库查询降为一次本地 CRC 计算；它承担工程便利，安全强度由熵提供。

---

## 2. 表结构

```sql
CREATE TABLE tokens (
  token_id     TEXT PRIMARY KEY,        -- 内部 id，日志里只出现它
  prefix       TEXT NOT NULL,           -- "rt_7Kf2..."，用于列表展示，不可用于鉴权
  hash         TEXT NOT NULL UNIQUE,    -- sha256(完整令牌) 的 hex
  subject      TEXT NOT NULL,
  issued_at    TEXT NOT NULL,
  expires_at   TEXT,                    -- NULL = 不过期（仅限服务账号，需显式）
  revoked_at   TEXT,                    -- 只追加：撤销通过写这个字段完成
  rotated_from TEXT,                    -- 轮换链：新令牌指向被替换的旧令牌
  last_used_at TEXT
);
CREATE INDEX tokens_hash ON tokens(hash);
```

四个要点：

- **只存 `hash`，不存明文**；明文只在签发响应里出现一次，之后无法取回。
- **`prefix` 与 `hash` 分开存**：列表页需要显示"这条令牌大概长什么样"，
  而前缀**绝不能**作为鉴权依据（否则 8 个字符就能当凭证用）。
- **用 `revoked_at` 标记撤销**：与只追加一致，也保住审计。GitLab 的做法一模一样——
  "GitLab retains the token for audit purposes. You cannot permanently delete tokens"。
- **校验必须常量时间**：`hmac.compare_digest(stored, sha256(presented))`，不要用 `==`。

哈希用不加盐的 SHA-256 是安全的，理由与 §0 相同：令牌本身是均匀随机的，
不存在"彩虹表/字典"可利用的结构，加盐只是增加存储与查询成本。

---

## 3. 鉴权路径

```python
def authenticate(presented: str) -> Subject | None:
    if not presented.startswith("rt_"):
        return None
    body = presented[3:]
    if len(body) != 36:
        return None
    payload, checksum = body[:30], body[30:]
    if not verify_crc32(payload, checksum):     # 查库之前
        return None
    h = hashlib.sha256(presented.encode()).hexdigest()
    row = db.get_token_by_hash(h)               # 唯一索引
    if row is None or row.revoked_at or expired(row):
        return None
    return row.subject
```

三条失败原因在返回给调用方时**合并为同一个 `unauthorized`**：
区分"格式错 / 校验和错 / 不存在 / 已撤销 / 已过期"会形成令牌探测的预言机。

---

## 4. 轮换

分三类，各有依据：

| 类型 | 做法 | 依据 |
|---|---|---|
| **过期** | 默认 365 天；服务账号可不设过期，但只能由 owner 显式声明 | GitLab：默认 365 天，管理员可配上限；GitHub：PAT 默认有过期时间 |
| **事件驱动轮换** | 泄露、权限变更、主体变更、检测到异常使用时立即签发新令牌并撤销旧的 | NIST：credential "SHALL force a change if there is evidence of compromise" |
| **手动 rotate** | 一次性生成新令牌、旧令牌立即失效，`rotated_from` 记录链路 | GitLab 的 Rotate 动作；"This action cannot be undone" |

**放弃强制周期轮换**。NIST 的原文是 "Verifiers SHOULD NOT require memorized secrets to be changed arbitrarily (e.g., periodically)"。
把"每 90 天强制换"加回来会制造三种损害：用户把令牌贴到随手能找到的地方、
轮换窗口里新旧并存、以及频繁轮换掩盖了真正该有的"检测泄露"能力。

**不要设宽限期**。宽限期意味着两个令牌同时有效，把"撤销"从布尔操作变成时间窗操作；
若确实需要平滑迁移，正确做法是**新旧并存但各自有独立的过期时间与独立的 grant**，
这样每一条都能被单独审计与撤销。

**撤销没有逆指令**。按 P1-5 §6 的规则记为 `reversible: false`；
"重新签发"是另一个动作，不属于撤销的逆操作。

---

## 5. 日志脱敏

| 位置 | 做法 |
|---|---|
| 服务端日志 | 只记 `token_id` 与 `prefix`，永不记 `hash` 之后的原文或完整 hash |
| 错误信息 | 不回显任何输入片段；统一成 `unauthorized` |
| 审计事件 | `token.issued` / `token.revoked` / `token.auth_failed`，只带 `token_id` |
| 前端 | 签发后仅显示一次，关闭即不可再取；列表只显示 `prefix` + 尾 4 位 |

`hash` 本身也不该进普通日志：它是数据库里的等价凭证，进日志等于把哈希给了读日志的人。

---

## 6. 不要抄什么

- **用 bcrypt / Argon2 存令牌**：NIST 的规则对 ≥112 位熵的 look-up secret 明确要求"approved one-way function"，
  KDF 是为低熵口令准备的；对令牌使用 KDF 只增加每次鉴权的成本。
- **可逆加密存令牌**：能把明文取回来的设计意味着"库被读走 = 全部令牌泄露"，与"明文只显示一次"直接矛盾。
- **令牌前缀当凭证**：前缀是给人看的，长度通常只有 8 个字符，熵远远不够。
- **强制周期轮换**：见 §4。
- **撤销即删行**：破坏审计，且与只追加冲突。GitLab 的"retains the token for audit purposes"是同类做法。
- **给撤销设宽限期**：把布尔态变成时间窗态，审计时无法回答"某一刻它是否有效"。
- **在错误信息里区分"不存在"与"已撤销"**：那是免费的令牌枚举接口。

---

## 7. 没有共识 / 需自定的部分

- **轮换周期**：GitLab 给 365 天默认并允许管理员配上限，GitHub 让用户自选过期时间，
  NIST 对"强制周期变更"明确不推荐。三者的共同点是"有过期时间"，分歧在"是否强制短周期"。
  本文取 365 天默认 + 事件驱动，属于工程取舍。
- **是否保留宽限期**：无共识。本文选不保留，理由是审计可判定性优先。
- **前缀长度**：GitHub 用 4 位（`ghp_` 之后可辨识的短前缀），本文建议 8 位，纯粹是可读性与碰撞概率的折中，无权威依据。
- **是否加盐**：对均匀随机串没有安全收益，但对"同一令牌被重复签发"这类实现 bug 有一定暴露作用。本文选择不加。

---

## 8. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| NIST SP 800-63B（rev3）§5.1.2.2 | ≥112 位熵的 look-up secret "SHALL be hashed with an approved one-way function"；<112 位 "SHALL be salted and hashed using a suitable one-way key derivation function"；§5.1.1.2 "SHOULD NOT require memorized secrets to be changed arbitrarily (e.g., periodically)"，但 "SHALL force a change if there is evidence of compromise" | https://raw.githubusercontent.com/usnistgov/800-63-3/master/sp800-63b/sec5_authenticators.md |
| RFC 6749 §10.10 | "The probability of an attacker guessing generated tokens ... MUST be less than or equal to 2^(-128) and SHOULD be less than or equal to 2^(-160)" | https://www.rfc-editor.org/rfc/rfc6749.txt |
| OWASP Password Storage Cheat Sheet | SHA-256 不适用的理由是"allow attackers to perform large numbers of guesses quickly"；推荐 Argon2id / scrypt / bcrypt / PBKDF2 针对**口令** | https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Password_Storage_Cheat_Sheet.md |
| GitHub 博客 · Behind GitHub's new authentication token formats | 旧格式 40 位十六进制 = 160 位熵；新格式 30 位 Base62 = 178 位；32 位 CRC32 编码进末 6 位，用于"eliminate fake tokens without having to hit our database"；更易被 secret scanning 识别 | https://github.blog/engineering/behind-githubs-new-authentication-token-formats/ |
| GitLab 文档 · Personal access tokens | 默认 365 天过期，管理员可设最大生命周期；Rotate 动作；撤销"cannot be undone"；"GitLab retains the token for audit purposes. You cannot permanently delete tokens" | https://docs.gitlab.com/user/profile/personal_access_tokens/ |

> 说明：NIST 800-63B rev4 的发布站点在当前环境不可达（`pages.nist.gov` 两次超时），本文引用的是可获取的 rev3 原文；
> rev4 沿用同一"112 位熵"分界的可能性很高，但未验证，使用前建议对照 rev4 复核。

---

## 9. 判据自检

brief 要求：一句"高熵串不需要慢哈希"的一手依据 + 令牌长度的下限建议。

- 一手依据：§0 第 1 条，NIST SP 800-63B §5.1.2.2 原文用 112 位熵划分"单向函数"与"salted KDF"。
- 长度下限：§1，128 位 = 22 个 Base62 字符（RFC 6749 §10.10 的 MUST 对应值）；建议 178 位 = 30 个字符。
- 附带：校验和设计（§1）、表结构与常量时间比较（§2）、鉴权路径与错误合并（§3）、三类轮换与"不强制周期轮换"的依据（§4）、日志脱敏清单（§5）、不要抄的七项（§6）。
