import { state } from "./state.js";
import { renderAll, setView } from "./app.js";
import { loadFile } from "./api.js";
import { comparePoints } from "./recovery.js";
import { renderBrief, traceLatest } from "./brief.js";
import { compareVersions } from "./versions.js";
export function installEvents() {
  for (const button of document.querySelectorAll("[data-view]"))
    button.addEventListener("click", () => setView(button.dataset.view));
  document.querySelector("#context-list").addEventListener("click", (event) => {
    const file = event.target.closest("[data-file]");
    if (file) loadFile(file.dataset.file, renderAll);
    const session = event.target.closest("[data-session]");
    if (session) {
      state.selectedSession = session.dataset.session;
      state.selectedEvent = 0;
      state.focusedAtom = "";
      state.filter = "all";
      renderAll();
    }
  });
  document.querySelector("#inspector-body").addEventListener("click", (event) => {
    const point = event.target.closest("[data-point]");
    if (point) {
      state.selectedPoint = point.dataset.point;
      state.comparison = null;
      renderAll();
    }
    const version = event.target.closest("[data-version]");
    if (version) {
      state.selectedVersion = Number(version.dataset.version);
      state.versionComparison = false;
      renderAll();
    }
  });
  document.querySelector("#session-log").addEventListener("click", (event) => {
    const row = event.target.closest("[data-event]");
    if (!row) return;
    state.selectedEvent = Number(row.dataset.event);
    state.focusedAtom = state.brief.events[state.selectedEvent]?.atomIds[0] || "";
    renderAll();
  });
  for (const button of document.querySelectorAll("[data-filter]"))
    button.addEventListener("click", () => {
      state.filter = button.dataset.filter;
      renderBrief();
    });
  document.querySelector("#compare-points").addEventListener("click", () => {
    if (state.comparison) state.comparison = null;
    else comparePoints();
    renderAll();
  });
  document.querySelector("#trace-source").addEventListener("click", () => {
    traceLatest();
    renderAll();
  });
  document.querySelector("#compare-versions").addEventListener("click", () => {
    compareVersions();
    renderAll();
  });
  window.addEventListener("hashchange", () => {
    const hash = location.hash.slice(1);
    if (["edit", "brief", "assay"].includes(hash)) setView(hash, false);
  });
}
