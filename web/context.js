import { state } from "./state.js";
import { clear, make, select } from "./dom.js";
import { buildTree } from "./tree.js";
export function renderContext() {
  const title = select("#context-title");
  const list = select("#context-list");
  clear(list);
  if (!state.workspace || !state.brief || !state.assay) return;
  if (state.view === "edit") {
    title.textContent = `Files ${state.workspace.tree.filter((entry) => entry.type === "file").length}`;
    list.append(buildTree(state.workspace.tree));
    return;
  }
  if (state.view === "brief") {
    title.textContent = "Sessions";
    const sessions = make("ul", "session-list");
    for (const session of state.brief.sessions) {
      const item = make("li");
      const button = make("button", session.id === state.selectedSession ? "selected" : "");
      button.type = "button";
      button.dataset.session = session.id;
      button.setAttribute("aria-pressed", String(session.id === state.selectedSession));
      button.append(
        make("span", "session-name", session.name),
        make("span", "session-meta", `${session.entries} entries / ${session.status}`),
      );
      item.append(button);
      sessions.append(item);
    }
    list.append(sessions);
    return;
  }
  title.textContent = "Configurations";
  const profiles = make("ul", "profile-list");
  const item = make("li");
  const button = make("button", "selected");
  button.type = "button";
  button.setAttribute("aria-pressed", "true");
  const config = state.assay.configuration;
  button.append(
    make("span", "session-name", config.name),
    make("span", "profile-meta", `Revision ${config.revision} / ${config.persona}`),
  );
  item.append(button);
  profiles.append(item);
  list.append(profiles);
}
