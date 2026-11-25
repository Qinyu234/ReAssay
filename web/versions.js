import { state } from "./state.js";
import { formatTime, make, notify } from "./dom.js";
export function renderVersions() {
  const body = document.querySelector("#inspector-body");
  const list = make("ul", "version-list");
  for (const version of state.assay.versions) {
    const item = make("li", `point ${version.revision === state.selectedVersion ? "selected" : ""}`);
    const button = make("button");
    button.type = "button";
    button.dataset.version = String(version.revision);
    button.setAttribute("aria-pressed", String(version.revision === state.selectedVersion));
    const label = make("span", "point-id", `Revision ${version.revision} / ${formatTime(version.at)}`);
    if (version.current) label.append(make("span", "current-tag", "current"));
    button.append(label, make("span", "version-note", version.note));
    if (version.revision === state.selectedVersion) {
      const changes = make("ul", "version-changes");
      for (const change of version.changes) changes.append(make("li", "", change));
      button.append(changes);
    }
    item.append(button);
    list.append(item);
  }
  body.replaceChildren(list);
}
export function compareVersions() {
  const current = state.assay.versions.find((version) => version.current);
  if (!current) return;
  if (state.selectedVersion === current.revision) {
    const previous = state.assay.versions.find((version) => version.revision < current.revision);
    if (!previous) {
      notify("There is no earlier version to compare.");
      return;
    }
    state.selectedVersion = previous.revision;
  }
  state.versionComparison = !state.versionComparison;
}
