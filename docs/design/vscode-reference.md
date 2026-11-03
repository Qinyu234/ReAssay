# VS Code 参考源码（只抄结构）

**这份是 [interaction-spec.md](interaction-spec.md) §2.1 的落地记录。** 源码本身按仓库政策
放在 `research/vscode/`（`.gitignore` 里 `research/*`，只作参考、不参与构建），本文件
留在版本库里的只有**来源、日期、以及从每个文件取走的那一条结构事实**。

> 用户 2026-11-03：**"对于抄袭 VS Code 的 Edit 和 Brief 模式也先把源码下载，或者骨架搭建，
> 总之双向逼近一个最小必要 GUI。"** —— 下载源码是"向下逼近"的那一半，骨架是另一半。

Downloaded 2026-11-03 from `https://raw.githubusercontent.com/microsoft/vscode/main/<path>`
(MIT). These files are reference material for the Edit face layout; they are not
built, imported, or shipped. `research/*` is gitignored.

| Local file | Source path | Structural fact taken |
|---|---|---|
| `activitybarPart.ts` | `src/vs/workbench/browser/parts/activitybar/activitybarPart.ts` | `ActivitybarPart.ACTIVITYBAR_WIDTH = 48` (action height also 48); the part publishes `--activity-bar-width` and stacks actions vertically. Our activity rail is 48 px with 48 px-tall items. |
| `sidebarPart.ts` | `src/vs/workbench/browser/parts/sidebar/sidebarPart.ts` | `get preferredWidth()` returns `Math.max(width, 300)`; `minimumWidth = 170`; the part is a collapsible side container with a single header. Our sidebar is 300 px, collapsible to 0, header 35 px. |
| `statusbarPart.ts` | `src/vs/workbench/browser/parts/statusbar/statusbarPart.ts` | `StatusbarPart.HEIGHT = 22`; entries are split into a `left-items` and a `right-items` container. Our status bar is 22 px with left (sync) and right (cursor/encoding/subject) groups. |
| `iconLabel.ts` | `src/vs/base/browser/ui/iconLabel/iconLabel.ts` | One compact row is `.monaco-icon-label` → `.monaco-icon-label-container` → name container + optional description container (icon, name, description inline, truncating). Our tree rows and tabs use the same icon + name (+ short badge) single-line shape. |
| `explorerView.ts` | `src/vs/workbench/contrib/files/browser/views/explorerView.ts` | The explorer is a focus/selection tree: `onDidChangeFocus` / `onDidChangeSelection` are separate, `onMouseDblClick` opens, collapse state is kept in `workbench.explorer.treeViewState`, and rows expose `aria-label`. Our Files panel separates the keyboard focus row from the open file, with Arrow/Enter navigation. |

Tab strip height (35 px) comes from `docs/design/interaction-spec.md` §2.1; the
corresponding `editorPart.ts` was not part of the requested download set.
