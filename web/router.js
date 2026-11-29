import { state } from "./state.js";
const sectionRoute = { workspace: "edit", brief: "brief", config: "assay" };
const routeSection = { edit: "workspace", brief: "brief", assay: "config" };
export function setRoute(section, id, push) {
    state.route = { section, id };
    const hash = `#/${sectionRoute[section]}/${encodeURIComponent(id)}`;
    if (location.hash === hash) {
        return;
    }
    if (push) {
        location.hash = hash;
    }
    else {
        history.replaceState(null, "", hash);
    }
}
export function parseRoute() {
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
    }
    catch {
        return null;
    }
    return { section, id };
}
