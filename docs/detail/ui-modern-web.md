# 现代前端（Modern Web Guidance）

更新 2026-11-16。本仓**全仓库**平台层前端指南入口：使用 Chrome／Edge／Firefox／MDN 共同维护的 [Modern Web Guidance](https://developer.chrome.com/docs/modern-web-guidance)。凡本仓 HTML／CSS／客户端 JS（含桌面 WebView）均走此门。

**产品审美与布局气质**以 [`ui-user-preferences.md`](ui-user-preferences.md) 为准（全仓通用）。本文只管「用现代平台能力怎么实现」，不管「看起来像谁」。

## 1. 已安装

| 项 | 落点 |
|---|---|
| Agent skill | [`.agents/skills/modern-web-guidance/`](../../.agents/skills/modern-web-guidance/) |
| 上游 | `GoogleChrome/modern-web-guidance` |
| 安装／更新 | `npx modern-web-guidance@latest install`（或 `update`） |

做 **HTML／CSS／客户端 JS**（含 `desktop/` 壳里的 WebView 面）时：先走本 skill，再写方案。后端、CI、Rust 内核、纯文档改动**不要**触发。

## 2. 工作流（给开发者／agent）

1. **search**：2–5 词、动作向、单一能力（如 `light dismiss dialog`、`focus visible ring`）。去掉框架名与业务名词。  
2. **retrieve**：按返回的 `id` 取指南全文。  
3. **落地**：优先原生 HTML／CSS／平台 API；需要 fallback 时按指南的轻量路径，不默认堆库。  
4. **再套偏好**：布局克制、柔和、少色、少焦点、选中清楚、动效只指路——见 [`ui-user-preferences.md`](ui-user-preferences.md)。

```bash
npx -y modern-web-guidance@latest search "focus visible selected"
npx -y modern-web-guidance@latest retrieve "<id>"
npx -y modern-web-guidance@latest legacy-scan desktop
```

## 3. 与本仓的边界

| 问 | 答 |
|---|---|
| UI 状态存在哪？ | 链／投影；UI 零本地真相（[`views.md`](../views.md)） |
| 谁赢：偏好 vs MWG？ | 气质／构图／色／动效密度 → 偏好；API／无障碍／性能／Baseline → MWG |
| 能否当 A/B scorer？ | **否**（0017） |
| Assay 组件从哪借？ | shadcn.io **源码进仓**形态可借；不借第二运行时／付费块当依赖 |

## 4. 修订

升级 skill 用官方 CLI；本页只记安装位置与工作流，不复制指南正文。
