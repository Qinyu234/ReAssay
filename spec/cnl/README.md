# spec/cnl/ —— 需求写成 FRETish 的可行性实测

拿 `core/FILESYSTEM.md` 的性质去试「受控自然语言 → 形式逻辑」的入口。
结论：**FRETish 只吃得下时序/顺序类性质，关系与等式类吃不下。**

## 怎么跑

```powershell
pwsh -File spec/cnl/setup.ps1      # 一次性：克隆 + 打补丁 + 两棵依赖树 + 构建 + 自检
pwsh -File spec/cnl/generate.ps1   # 生成 P*.ltl
```

- 落地在 `.tools/fret`（已 `.gitignore` 忽略），固定 commit。`setup.ps1` 幂等，`-Force` 强制重装；失败打印 `[FAIL] 卡在步骤：…` 并非 0 退出，不静默继续。
- `generate.ps1` 只认 `P*.fretish` 第一条 `REQ:` 行；没有 `REQ:` 行 = 判定写不出，**故意不产出 `.ltl`**。
- `.ltl` 正文在 `---` 行之后，逐字节来自 FRET stdout，脚本只加头，**不许手改**。

## FRET 版本

| 项 | 值 |
|---|---|
| 仓库 | https://github.com/NASA-SW-VnV/fret |
| commit | `cf0f913cc15c41705e803593297e89cd6056b839`（master，2026-04-10） |
| 版本 | `package.json` 写 `3.0`；README 标 release `v3.1`；许可证 Apache-2.0 |
| 本机验证 | Node v24.21.0 / npm 11.19.0 / Windows |

安装必踩的两个坑（`setup.ps1` 已处理）：① npm 11 拒绝旧式 `devEngines`，删掉
`fret-electron/package.json` 该键（原文件 286-290 行）；② 需要**两棵**依赖树（根 + `app/`），
且必须 `--ignore-scripts`（否则 node-sass 要 gcc，本机没有）。
**realizability 在原生 Windows 上不可用**（官方原文：*not currently supported in native
Microsoft Windows installations*），所以这里只用 `formalize`。

## ⚠️ `where` 的陷阱（重要）

我们本来打算直接拿 EARS 句式当模板，**不可以**：

| | EARS | FRETish |
|---|---|---|
| `where` 含义 | 可选特性 / 产品变体（`WHERE <feature is included>`） | **前置条件**，与 `if`/`when` 同义 |
| 形式语义 | 无，只是写作规范 | 有，编译成 metric LTL |

- EARS 是 Mavin 等的**六句式写作模板**，不绑定工具，也无语义。
- FRETish 是 FRET 自己的 ANTLR 文法，`where` 属于 `qualifier_word`
  （`UPON|WHENEVER|WHEN|UNLESS|WHERE|IF`），出现在组件**之前**。
- 实测：`where y, car shall satisfy x` 与 `if y, car shall satisfy x` 生成**完全相同**的
  LTL —— 把 EARS 的 `where` 句子直接喂 FRET，会被当成「当前置条件」，语义被悄悄改掉。

## 四条性质的判定

| | 性质 | 判定 | 理由（一句） |
|---|---|---|---|
| P1 | 帧条件（只在 F 内变） | **写不出** | 需 ∀p∉F 与跨时间点逐路径相等；FRETish 无量词、谓词内无时序算子 |
| P2 | 逆元精确性 | **写不出** | 等式两边取自两个时间点；FRETish 只能挪整条谓词，不能把旧值取回来比较 |
| P3 | 拒绝优先 | **半** | 「前置不成立 → 被拒绝」写得出；「世界不变」同 P1，写不出 |
| P4 | 撤销只作用于链尾 | **写得出** | 就是「linear 期间 `undoTarget = tail`」，同一时间点的真等式 |

P1/P2 没有 `.ltl` 不是漏了：只有 `P3.ltl`（仅拒绝那一半）和 `P4.ltl`。
→ 核心性质（T2/T3）属**关系/等式**层，不是时序逻辑。FRET 只能当「并发/顺序类需求」的
入口，别硬套；T2/T3 继续留给 Dafny（`spec/Inverse.dfy`、`spec/Frame.dfy`）。
