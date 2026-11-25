import { state } from "./state.js";
import { make } from "./dom.js";
export function buildTree(entries) {
  const root = { children: new Map() };
  for (const entry of entries) {
    let node = root;
    const parts = entry.path.split("/");
    parts.forEach((part, index) => {
      const path = parts.slice(0, index + 1).join("/");
      if (!node.children.has(part))
        node.children.set(part, {
          name: part,
          path,
          type: index === parts.length - 1 ? entry.type : "directory",
          children: new Map(),
        });
      node = node.children.get(part);
    });
  }
  return renderTreeNodes(root, make("ul", "tree"));
}
export function renderTreeNodes(node, list) {
  const sorted = [...node.children.values()].sort(
    (a, b) => Number(b.type === "directory") - Number(a.type === "directory") || a.name.localeCompare(b.name),
  );
  for (const child of sorted) {
    const item = make("li");
    if (child.type === "directory") {
      const details = make("details");
      details.open = true;
      details.append(make("summary", "", child.name), renderTreeNodes(child, make("ul", "tree children")));
      item.append(details);
    } else {
      const button = make("button", "tree-file", child.name);
      button.type = "button";
      button.dataset.file = child.path;
      button.title = child.path;
      if (child.path === state.workspace.activePath) button.setAttribute("aria-current", "true");
      item.append(button);
    }
    list.append(item);
  }
  return list;
}
