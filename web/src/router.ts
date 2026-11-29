import { state } from "./state.js";
import type { PageName, RouteState } from "./globals.js";

const sectionRoute: Record<PageName, string> = { workspace: "edit", brief: "brief", config: "assay" };
const routeSection: Record<string, PageName> = { edit: "workspace", brief: "brief", assay: "config" };

export function setRoute(section: PageName, id: string, push: boolean): void {
  state.route = { section, id };
  const hash = `#/${sectionRoute[section]}/${encodeURIComponent(id)}`;
  if (location.hash === hash) {
    return;
  }
  if (push) {
    location.hash = hash;
  } else {
    history.replaceState(null, "", hash);
  }
}

export function parseRoute(): RouteState | null {
  if (location.hash === "" || location.hash === "#") {
    return { section: "workspace", id: "" };
  }
  if (!location.hash.startsWith("#/")) {
    return null;
  }
  const parts = location.hash.slice(2).split("/");
  const section = routeSection[parts[0]];
  if (!section) {
    return null;
  }
  let id = "";
  try {
    id = decodeURIComponent(parts[1] || "");
  } catch {
    return null;
  }
  return { section, id };
}
