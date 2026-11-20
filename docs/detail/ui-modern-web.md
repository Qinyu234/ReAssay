# Modern Web (Modern Web Guidance)

Updated 2026-11-16. The **repo-wide** entry point for platform-layer front-end guidance: use [Modern Web Guidance](https://developer.chrome.com/docs/modern-web-guidance), co-maintained by Chrome / Edge / Firefox / MDN. Every bit of HTML / CSS / client-side JS in this repo (including the desktop WebView) goes through this gate.

**Product aesthetics and layout temperament** follow [`ui-user-preferences.md`](ui-user-preferences.md) (repo-wide). This document only covers "how to implement it with modern platform capabilities", not "who it should look like".

## 1. Installed

| Item | Location |
|---|---|
| Agent skill | [`.agents/skills/modern-web-guidance/`](../../.agents/skills/modern-web-guidance/) |
| Upstream | `GoogleChrome/modern-web-guidance` |
| Install / update | `npx modern-web-guidance@latest install` (or `update`) |

When doing **HTML / CSS / client-side JS** (including the WebView surface in the `desktop/` shell): go through this skill first, then write the plan. Backend, CI, the Rust kernel, and pure documentation changes **do not** trigger it.

## 2. Workflow (for developers / agents)

1. **search**: 2–5 words, action-oriented, one single capability (e.g. `light dismiss dialog`, `focus visible ring`). Drop framework names and business nouns.  
2. **retrieve**: fetch the full guide text by the returned `id`.  
3. **Land it**: prefer native HTML / CSS / platform APIs; when a fallback is needed, follow the guide's lightweight path, and do not pile on libraries by default.  
4. **Then apply the preferences**: restrained layout, soft, few colours, few focal points, clear selection, motion only to point the way — see [`ui-user-preferences.md`](ui-user-preferences.md).

```bash
npx -y modern-web-guidance@latest search "focus visible selected"
npx -y modern-web-guidance@latest retrieve "<id>"
npx -y modern-web-guidance@latest legacy-scan desktop
```

## 3. Boundaries with this repo

| Question | Answer |
|---|---|
| Where does UI state live? | Chain / projection; the UI has zero local truth ([`views.md`](../views.md)) |
| Who wins: preferences vs MWG? | Temperament / composition / colour / motion density → preferences; API / accessibility / performance / Baseline → MWG |
| Where are Assay components borrowed from? | What is borrowed from which source is owned by [`views-design.md`](views-design.md) §2.1; from the platform side only this binds: no second runtime, no paid blocks as dependencies |
| Can it serve as an A/B scorer? | **No** (0017) |

## 4. Revision

Upgrade the skill with the official CLI; this page only records the install location and the workflow, and does not copy the guide body.
