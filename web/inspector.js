import { state } from "./state.js";
import { select } from "./dom.js";
import { renderRecovery } from "./recovery.js";
import { renderProvenance } from "./provenance.js";
import { renderVersions } from "./versions.js";
export function renderInspector() {
  if (!state.workspace || !state.brief || !state.assay) return;
  const kicker = select("#inspector-kicker");
  const title = select("#inspector-title");
  const copy = select("#inspector-copy");
  if (state.view === "edit") {
    kicker.textContent = "Recovery";
    title.textContent = "Recovery points";
    copy.textContent = "Reversible checkpoints for the active session.";
    renderRecovery();
  } else if (state.view === "brief") {
    kicker.textContent = "Provenance";
    title.textContent = "Source to atom";
    copy.textContent = "The exact source behind the selected action.";
    renderProvenance();
  } else {
    kicker.textContent = "History";
    title.textContent = "Configuration versions";
    copy.textContent = "Every revision keeps its own fingerprint.";
    renderVersions();
  }
}
