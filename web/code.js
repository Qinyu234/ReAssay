import { state } from "./state.js";
import { clear, escapeHTML, formatBytes, make, select } from "./dom.js";
export function renderCode() {
  const lines = select("#code-lines");
  const empty = select("#code-empty");
  clear(lines);
  select("#compare-points").textContent = state.comparison ? "Hide comparison" : "Compare points";
  if (!state.file) {
    empty.hidden = false;
    select("#file-meta").textContent = "";
    select("#code-status-text").textContent = "Read-only preview";
    return;
  }
  empty.hidden = true;
  select("#file-path").textContent = state.file.path;
  select("#file-meta").textContent = `${state.file.language} / ${formatBytes(state.file.bytes)}`;
  const contentLines = state.file.content.split(/\r?\n/);
  const visible = contentLines.slice(0, 4000);
  const fragment = document.createDocumentFragment();
  visible.forEach((line, index) => {
    const row = make("div", "code-row");
    row.append(make("span", "line-number", String(index + 1)), make("code", "", line || " "));
    fragment.append(row);
  });
  lines.append(fragment);
  select("#code-status-text").textContent =
    contentLines.length > 4000
      ? `First 4000 of ${contentLines.length} lines`
      : `${contentLines.length} lines / read only`;
  const comparison = select("#comparison");
  if (state.comparison) {
    comparison.innerHTML = `<strong>${escapeHTML(state.comparison.title)}</strong><br>` +
      escapeHTML(state.comparison.detail);
    comparison.hidden = false;
  } else comparison.hidden = true;
}
