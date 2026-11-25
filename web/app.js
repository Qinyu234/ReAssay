import { state } from "./state.js";
import { renderContext } from "./context.js";
import { renderInspector } from "./inspector.js";
import { renderCode } from "./code.js";
import { renderBrief } from "./brief.js";
import { renderAssay } from "./assay.js";
export function renderAll() {
  renderContext();
  renderInspector();
  renderCode();
  renderBrief();
  renderAssay();
}
export function setView(view, updateHash = true) {
  state.view = view;
  for (const button of document.querySelectorAll("[data-view]")) {
    if (button.dataset.view === view)
      button.setAttribute("aria-current", "page");
    else button.removeAttribute("aria-current");
  }
  for (const section of document.querySelectorAll(".view"))
    section.hidden = section.id !== `view-${view}`;
  if (updateHash) history.replaceState(null, "", `#${view}`);
  renderAll();
}
