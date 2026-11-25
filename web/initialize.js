import { state } from "./state.js";
import { notify, select, setConnection } from "./dom.js";
import { loadFile, request } from "./api.js";
import { renderAll, setView } from "./app.js";
export async function initialize() {
  try {
    const [workspace, brief, assay] = await Promise.all([
      request("/api/workspace"),
      request("/api/brief"),
      request("/api/assay"),
    ]);
    state.workspace = workspace;
    state.brief = brief;
    state.assay = assay;
    state.selectedPoint = workspace.recoveryPoints[0]?.id || "";
    state.selectedSession = brief.sessions[0]?.id || "";
    const latest = brief.events
      .map((event, index) => ({ event, index }))
      .reverse()
      .find(({ event }) => event.atomIds.length);
    if (latest) {
      state.selectedEvent = latest.index;
      state.focusedAtom = latest.event.atomIds[0];
    }
    const current = assay.versions.find((version) => version.current) || assay.versions[0];
    state.selectedVersion = current?.revision || 0;
    select("#workspace-name").textContent = workspace.name;
    select("#workspace-root").textContent = workspace.root;
    select("#workspace-root").title = workspace.root;
    select("#workspace-warning").textContent = workspace.warning || "";
    setConnection("ready", "Loopback connected");
    if (workspace.activePath) await loadFile(workspace.activePath, renderAll);
    const hash = location.hash.slice(1);
    setView(["edit", "brief", "assay"].includes(hash) ? hash : "edit", false);
    renderAll();
  } catch (error) {
    setConnection("error", "Local API unavailable");
    select("#file-path").textContent = "Workspace unavailable";
    select("#code-empty").textContent = error.message;
    notify(error.message);
  }
}
