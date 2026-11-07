# Reassay 设计模块图

更新 2026-11-05。这份记**设计意图**，不记现状（现状看 03 / 05）。

> **历史文件（2026-11-08 标注）**：本表描述 Python 内核时代的意图，其中 `ticks.jsonl`、`/v1/view`、`/search`、`/authority`、`beat_seq` 在 Go 主干里都不存在。保留作语义参考，不要据此判断现状。

## 主干

三段 + 一道门：消息到达 → 内核判定（授权门）→ 存史与呈现。读和写是两条入口，写多一道「指认快照 + 逆元」；模型 / 人 / 注册工具在 executor 面前不区分。

两个方向逼近：设计往下推、骨架往上长；先有可跑的最小闭环，再挂细节。

## 实现

| 意图 | 落点 |
|---|---|
| 提交入口 | `POST /v1/commands`；一次成功提交 = 一次到达，人 / 模型都走同一条（模型是 mock，无厂商对接） |
| 一次提交 = 一拍 | `changes.py` 在 `Engine.observe` 登记 trigger，`ticks.jsonl` 每次心跳一行 |
| 网页拼指令 | 前端产出 `write p "正文"` 文本，后端不认识「组件」，只认指令 |
| 读视图 | `GET /v1/view` → `Gateway.view()` 装一帧 |
| 三张脸 | Assay（snapshot chain + step scrubber，surveillance-style replay）、Edit（VS Code 结构）、Brief（最小委派）；另有 `/search`、`/authority`，`/` 是 legacy 工程台 |

已实测：起 serve、发两条 `POST /v1/commands`，`ticks.jsonl` 恰好四行（两拍各起跳 / 落地），`/v1/health` 的 `beat_seq` = 2，空闲 2 秒文件不变。

## 分支细节

变更待议清单、事实核对（代码里到底有没有）、缺口自述、图怎么验证（Mermaid 11 解析器逐块跑）见历史版本（git）。设计包（`docs/design/`）是外部协作工作区，**不是定位来源**。
