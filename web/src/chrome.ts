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
