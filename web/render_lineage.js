import { clear, el } from "./dom.js";
import { selectedSession, state } from "./state.js";
export function renderLineage() {
    const host = document.getElementById("lineage-list");
    if (!host) {
        return;
    }
    clear(host);
    host.appendChild(el("p", "lineage-intro", "Explicit references only."));
    const selection = state.sessionSelection.result.status;
    if (selection === "loading") {
        host.appendChild(el("p", "lineage-note", "Loading…"));
        return;
    }
    if (selection === "failed") {
        host.appendChild(el("p", "lineage-note", "Unavailable"));
        host.appendChild(el("p", "lineage-note", "No stitched lineage can be shown. Use Dialogue or Tape for authoritative records."));
        return;
    }
    const session = selectedSession();
    if (!session) {
        host.appendChild(el("p", "lineage-note", selection === "stale" ? "Stale" : "No session"));
        return;
    }
    if (selection === "stale") {
        host.appendChild(el("p", "lineage-note", "Stale"));
    }
    host.appendChild(el("p", "lineage-note", "Lineage graph unavailable in this build; no parent, fork, or subagent edge is recorded."));
    const row = el("div", "lineage-row");
    const archived = session.state === "archived";
    const node = el("span", `node node-unavailable node-current${archived ? " node-sealed" : ""}`);
    node.appendChild(el("span", "node-kind", archived ? "archive" : "session"));
    node.appendChild(el("span", "node-id", session.id));
    node.appendChild(el("span", "node-detail", "current session · no recorded edges"));
    row.appendChild(node);
    host.appendChild(row);
    host.appendChild(el("p", "lineage-note", "Continue in Dialogue or Tape; neither view infers an unrecorded edge."));
}
