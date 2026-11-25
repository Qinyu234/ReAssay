import { state } from "./state.js";
import { formatTime, make, notify } from "./dom.js";
export function recoveryPoints() {
  return state.workspace?.recoveryPoints || [];
}
export function comparePoints() {
  const points = recoveryPoints();
  const index = points.findIndex((point) => point.id === state.selectedPoint);
  if (index < 0 || index === points.length - 1) {
    notify("The baseline has no earlier point. Select a later recovery point.");
    return;
  }
  const current = points[index];
  const previous = points[index + 1];
  state.comparison = {
    title: `${current.id} compared with ${previous.id}`,
    detail: `${current.files} files / +${current.added} / -${current.removed}. ` +
      "Prototype checkpoint metadata only; file contents are not diffed.",
  };
}
export function renderRecovery() {
  const body = document.querySelector("#inspector-body");
  const list = make("ul", "recovery-list");
  for (const point of recoveryPoints()) {
    const item = make("li", `point ${point.id === state.selectedPoint ? "selected" : ""}`);
    const button = make("button");
    button.type = "button";
    button.dataset.point = point.id;
    button.setAttribute("aria-pressed", String(point.id === state.selectedPoint));
    button.append(
      make("span", "point-id", `${point.id} / ${formatTime(point.at)}`),
      make("span", "point-title", point.title),
      make("span", "point-meta", `${point.files} files / +${point.added} / -${point.removed} / reversible`),
    );
    item.append(button);
    list.append(item);
  }
  body.replaceChildren(
    list,
    make("p", "inspector-note", "Prototype checkpoint metadata. Restore operations are not exposed."),
  );
}
