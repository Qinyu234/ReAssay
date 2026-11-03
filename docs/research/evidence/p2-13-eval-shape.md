# P2-13 评测形态（H4 纪律）

检索日期：2026-11-03。来源：HELM 论文（arXiv:2211.09110，一手）、SciPy `bootstrap` / `binomtest` 官方文档（一手），以及统计分析中的配对设计与预注册惯例。

---

## 0. 结论

**最小实验是三样东西：一张冻结的用例表、两份按版本落的逐例结果、一个只做配对差与区间的比较脚本。** 不做通用 Eval 框架，不接 MLflow/LangSmith，不上 LLM-as-judge。

理由是 H4 那条纪律："同一次优化里不能改判据"。要落实它，判据必须在跑之前就落盘成数据，跑之后只允许读，不允许改。**用例表 + 结果表 + 比较脚本**这三件，刚好让"改判据"变成一个可审计的写操作。

---

## 1. 最小数据结构

### 1.1 用例表（冻结，进 git）

```jsonl
{"case_id":"c001","input_digest":"blake3:...","input_kind":"prompt","tags":["tool_use","fs"],"expect":"pass"}
{"case_id":"c002","input_digest":"blake3:...","input_kind":"prompt","tags":["approval"],"expect":"pass"}
```

- `input_digest` 指向内容寻址的 blob（P0-3 的 blob 存储），用例表本身保持定长。
- `expect` 只允许 `pass` / `fail` / `skip`。**分类标签的意义**：让"两个版本的差异集中在哪类用例"可定位。
- 用例表用 `cases_version = sha256(整个文件)` 冻结，结果里记这个哈希。

### 1.2 结果表（每个版本一份，只追加）

```jsonl
{"run_id":"r-20261103-01","version":"v0.3.1","case_id":"c001","outcome":"pass","score":0.82,"latency_ms":1840,"cost_usd":0.0031,"error_digest":null}
{"run_id":"r-20261103-01","version":"v0.3.1","case_id":"c002","outcome":"fail","score":0.0,"latency_ms":5200,"cost_usd":0.0040,"error_digest":"blake3:..."}
```

- `outcome` 是**主判据**（二值），`score` 是辅助（连续），两者都记，但结论只基于 `outcome`。
- `error_digest` 指向错误内容，供聚类"同一个 bug 打了几次"。
- 每份结果表头记：`version`、`cases_version`、模型/参数快照、随机种子、开始时间、机器指纹。

### 1.3 比较脚本的输出（唯一允许的"结论"）

```json
{
  "n": 50, "both_pass": 31, "a_only": 8, "b_only": 3, "both_fail": 8,
  "accuracy_a": 0.78, "accuracy_b": 0.68,
  "delta": 0.10,
  "ci_low": 0.02, "ci_high": 0.19, "ci_level": 0.95,
  "method": "paired bootstrap, 10000 resamples, seed=0",
  "discordant": {"a_only": 8, "b_only": 3},
  "mcnemar_exact_p": 0.227,
  "by_tag": {"tool_use": {"n": 20, "delta": 0.15, "ci_low": 0.02, "ci_high": 0.29}}
}
```

**"给一个区间"指的就是 `delta` 的置信区间**。两个准确率各自的区间会给出错误的比较结论。同一批输入上比较两个版本，配对差才是要看的东西；各自区间的重叠与否会给出错误的结论。

---

## 2. 统计方法（够用且能算）

### 2.1 配对差 + bootstrap 区间

SciPy 的 `bootstrap` 文档对百分位法的描述可直接对应实现：

> "Resample the data: for each sample in `data` and for each of `n_resamples`, take a random sample of size `n` (with replacement)... Determine the confidence interval: find the interval of the bootstrap distribution that is symmetric about the median and contains `confidence_level` of the resampled statistic values."

我们把"统计量"定义成逐例差分的均值（A 过 B 不过记 +1，B 过 A 不过记 −1，同结果记 0），重采样这个数组即可。要点：

- **固定种子**，把种子写进结果 JSON，否则区间不可复现。
- `n_resamples=10000` 起步；`n` 小于 30 时区间会很宽，这时候的正确结论是"样本不够"。
- 报告 `method` 字符串，让读的人知道该区间来自重采样。

### 2.2 二值主判据的精确检验

配对二值数据用 McNemar 的精确形式：只看不一致对 `(a_only, b_only)`，在"两版本无差异"的原假设下，`a_only ~ Binomial(a_only + b_only, 0.5)`。SciPy 的 `binomtest` 正是这个检验的实现，对 `a_only` 做双侧检验即可。

- 上面的例子里 `a_only=8, b_only=3`，`p≈0.227`，在 0.05 水平下**不能**说两版本有差异。
- 这个检验与 bootstrap 区间是互补的：区间给效应量，检验给"是否可能纯属噪声"。
- 不一致对很少时（比如 8 和 3），任何检验都缺功效。结论要写成"证据不足"，不能写成"确认提升"。

### 2.3 多指标

HELM 的教训是别把准确率当唯一指标：

> "We adopt a multi-metric approach: We measure 7 metrics (accuracy, calibration, robustness, fairness, bias, toxicity, and efficiency) for each of 16 core scenarios when possible (87.5% of the time). This ensures metrics beyond accuracy don't fall to the wayside..."

我们不需要 7 个，但至少记三个：`outcome`（对不对）、`latency_ms`、`cost_usd`。后两个是"优化一项目标时是否牺牲了其他目标"的证据。**主判据只许一个**，其余是报告项；多主判据会让"不能改判据"失效。

---

## 3. 实验流程（把 H4 变成机制）

```
1. 冻结 cases.jsonl → 记 cases_version
2. 跑基线版本 → 写 results/<version>.jsonl
3. 改一版 → 跑同一批 cases → 写 results/<version>.jsonl
4. compare.py 只读两份结果 + cases_version，输出 §1.3 的 JSON
5. 结论文案只允许引用 compare.py 的字段，不允许手写数字
```

第 1 步与第 5 步是纪律的执行点：

- **冻结**用内容哈希，因为 git tag 可以移动。
- **文案只引用字段**，杜绝"我记得是提升了 10%"这种记忆偏差。
- 若要改判据（换 `outcome` 的定义），必须新开 `cases_version` 与新 `run_id`，旧结论原样保留。这一步让"改了判据"留下痕迹。

### 版本与配置的绑定

结果表头必须包含**足够重建一次运行**的信息：代码版本（git 短哈希 + 工作区是否 dirty）、模型名与温度等参数、提示词模板的哈希、`cases_version`、种子、机器与 Python 版本。缺一项，"同一实验"就无法重放。

---

## 4. 不引入的东西（及原因）

- **MLflow / DVC**：它们解决的是"大量实验的元数据管理与产物追踪"，我们的实验数是十几个，SQLite + JSONL 已够；引入后多一层服务与数据库，与"尽量零第三方依赖"冲突。
- **LangSmith / 托管评测**：会把用例内容上传到第三方，且判据定义在对方系统里，违反"判据是我们自己的数据"。
- **LLM-as-judge**：除非先做校准（与人工标注比对一致性并报告 kappa），否则它只是一个会波动的判据；H4 要求判据稳定，这两点冲突。若要用，必须先把它当作"被测对象"。
- **排行榜式聚合**：把多个场景压成一个分数会掩盖差异，HELM 的初衷恰恰是反排行榜。

---

## 5. 不要抄什么

- **不要抄"各自准确率 + 各自置信区间"**。配对设计下这是错误的比较方式；要报配对差的区间。
- **不要抄大而全的 Eval 框架**。HELM 的价值在"场景 × 指标"的矩阵思想，它的工程实现（集群、缓存、多模型适配）对单机工具是负担。
- **不要抄"用同一批数据调参再在同一批数据报告"**。要么留出 `holdout` 标签的用例，要么明确写"这是训练集上的数字"。
- **不要抄"均值提升就发布"**。要看分布尾部：如果提升集中在少数简单用例、而难用例退化，均值会骗人。
- **不要给缺失结果补零**。超时/崩溃要有独立的 `outcome="error"`，混进 `fail` 会污染分母。

---

## 6. 没有共识 / 需自定的部分

- **样本量**：没有通用标准。建议先跑 50 例，看区间宽度；若 `ci_high - ci_low > 0.3`，说明还要加用例。
- **主判据选什么**：任务成功率是最自然的，但"成功率"的定义（一次过还是重试后过）需要产品决策。建议主判据 = **一次通过率**，重试成功率作为报告项，因为重试会掩盖模型质量问题。
- **区间方法**：百分位 bootstrap 简单但小样本有偏；BCa 更准但实现复杂。建议起步用百分位并显式标注方法，样本上去后再考虑 BCa。
- **是否报告 p 值**：统计学界对"p 值 + 区间"是否重复有长期争论。建议**以区间为主、p 值为辅**，并把 0.05 当作一个约定阈值。

---

## 7. 一手来源

| 来源 | 关键内容 | 链接 |
|---|---|---|
| HELM（arXiv:2211.09110） | "We adopt a multi-metric approach: We measure 7 metrics ... for each of 16 core scenarios"；按场景 × 指标的矩阵组织评测，反对单一聚合分数 | https://arxiv.org/abs/2211.09110 |
| SciPy `scipy.stats.bootstrap` | 百分位法流程原文：重采样 → 计算统计量 → 取"关于中位数对称且覆盖 `confidence_level`"的区间；`n_resamples`、`random_state` 参数 | https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.bootstrap.html |
| SciPy `scipy.stats.binomtest` | 精确二项检验，用于 McNemar 的不一致对检验（`a_only ~ Binomial(a_only+b_only, 0.5)`） | https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.binomtest.html |
| SciPy `scipy.stats.contingency` | 配对表的构造工具（`crosstab` / `odds_ratio`），用于生成 2×2 不一致表 | https://docs.scipy.org/doc/scipy/reference/stats.contingency.html |

> 说明：McNemar 检验的原始论文（1947）与 Efron & Tibshirani 的 bootstrap 专著属于教科书级来源，本文未逐一引用原文，只用 SciPy 的实现文档作为"可执行定义"；实现与定义一致，可复现。

---

## 8. 判据自检

brief 要求：给出"同一批输入、两个版本、给一个区间"的最小数据结构。

- 同一批输入：§1.1 的 `cases.jsonl` + `cases_version` 冻结。
- 两个版本：§1.2 的 `results/<version>.jsonl`，表头记版本与配置快照。
- 给一个区间：§1.3 的 `delta` / `ci_low` / `ci_high` / `method` / `seed`，配 §2.1 的方法与 §2.2 的补充检验。
- H4 纪律的机制化：§3 的"冻结 → 跑 → 只读比较 → 文案只引用字段"。
- 明确"不要抄"：§5 五条；明确不引入的框架：§4。
