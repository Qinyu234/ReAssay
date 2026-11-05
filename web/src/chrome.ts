/** Shared face chrome helpers (Edit · Brief · Assay). Engineering only — not visual final. */

import type { TaskRow } from "./types.js";

export type Face = "edit" | "brief" | "assay" | "authority" | "search";

export function esc(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

export function faceNav(active: Face): string {
  const item = (face: Face, href: string, label: string, title?: string) => {
    const cls = face === active ? ' class="on"' : "";
    const t = title ? ` title="${esc(title)}"` : "";
    return `<a${cls} href="${href}"${t}>${label}</a>`;
  };
  return `<nav class="faces" aria-label="Faces">
    ${item("assay", "/assay", "Assay", "Surveillance-style replay: scrub a run, see what changed")}
    ${item("edit", "/edit", "Edit")}
    ${item("brief", "/brief", "Brief")}
    ${item("search", "/search", "Search", "Every content that ever existed, with its tick")}
    ${item("authority", "/authority", "Access", "Grants and tokens — who may do what")}
  </nav>`;
}

/**
 * **删除类能力**：它们让内容从世界里消失，撤销要靠快照回滚而不是再来一条指令。
 *
 * 审批面板用它把"会毁东西的"和"只改字的"分开画——两者长得一样，
 * 就是在训练人盲点"批准"。后端记的是**能力名**（`Capability.name`），不是具名工具前缀，
 * 所以表里写的是前两个词（`delete_path` 而不是 `delete`）。
 */
const DESTRUCTIVE_CAPABILITIES: ReadonlySet<string> = new Set([
  "delete_path",
  "move_path",
  "restore_path",
]);

/** 这条指令是不是删除类的。**不认识的删法按"删"算**（宁可见得重一点）。 */
export function isDestructive(capability: string, command = ""): boolean {
  if (DESTRUCTIVE_CAPABILITIES.has(capability)) return true;
  const verb = command.trim().split(/\s+/, 1)[0] ?? "";
  return DESTRUCTIVE_CAPABILITIES.has(verb);
}

/** **还剩多久**：过期是读时算的（`Approval.state_at`），所以倒计时只能由前端算。 */
export function remaining(expiresAt: number, nowSeconds: number): string {
  const left = Math.floor(expiresAt - nowSeconds);
  if (left <= 0) return "expired";
  if (left < 60) return `${left}s`;
  if (left < 3600) return `${Math.floor(left / 60)}m`;
  return `${Math.floor(left / 3600)}h ${Math.floor((left % 3600) / 60)}m`;
}

/** Open / hangup tasks until assignee exists on the task fabric. */
export function humanInboxTasks(tasks: TaskRow[]): TaskRow[] {
  return tasks.filter((t) => t.status === "open" || t.status === "hangup");
}

export function inboxMarkup(
  open: boolean,
  tasks: TaskRow[],
): string {
  const items = humanInboxTasks(tasks);
  const list =
    items.length === 0
      ? `<li>No open tasks.</li>`
      : items
          .map(
            (t) =>
              `<li><code>${esc(t.task_id.slice(0, 8))}</code> ${esc(t.name)} · ${esc(t.status)}</li>`,
          )
          .join("");
  return `<div class="inbox${open ? " open" : ""}" id="inbox" role="button" tabindex="0" aria-expanded="${open ? "true" : "false"}">
    ${open ? "Human tasks ▾" : "Human tasks ▸"}
    ${open ? `<ul>${list}</ul>` : ""}
  </div>`;
}
