import { hasToken } from "./api.js";
import { configureAssayData, selectConfiguration, wireAssay } from "./assay_data.js";
import { openForm } from "./dialogs.js";
import { configureEventData, pollBrief, selectCursor, selectSession } from "./event_data.js";
import { byData, heading } from "./focus.js";
import { loadCatalog } from "./loader.js";
import { configureSessionData, wireBrief } from "./session_data.js";
import { parseRoute, setRoute } from "./router.js";
import { requestSessionSelection } from "./session_switch.js";
import { renderAssay } from "./render_assay.js";
import { renderBrief } from "./render_brief.js";
import { configureEditNavigation, renderEdit } from "./render_edit.js";
import { clearError, configureState, setConnection, setError, setStatus, state } from "./state.js";
import { configureWorkspaceData, pollEdit, selectWorkspace, wireEdit } from "./workspace_data.js";
import "./theme.js";
function desiredID(section, current, first) {
    if (state.route.section === section && state.route.id) {
        return state.route.id;
    }
    return current || first || null;
}
export async function reloadAll(preserveError = false) {
    const results = await loadCatalog(refreshControls);
    if (!results) {
        return false;
    }
    const workspaceID = desiredID("workspace", state.workspaceSelection.requestedID, results.workspaces.value[0]?.id);
    const sessionID = desiredID("brief", state.sessionSelection.requestedID, results.sessions.value[0]?.id);
    const configurationID = desiredID("config", state.configurationSelection.requestedID, results.configurations.value[0]?.id);
    await Promise.all([
        selectWorkspace(workspaceID, false, true),
        selectSession(sessionID, false, true),
        selectConfiguration(configurationID, false, true)
    ]);
    if (state.workspaceSelection.requestedID !== workspaceID || state.sessionSelection.requestedID !== sessionID || state.configurationSelection.requestedID !== configurationID) {
        setStatus("Selection changed while authoritative records were refreshing.");
        return false;
    }
    const catalogLoaded = results.workspaces.status === "loaded" && results.projects.status === "loaded" && results.configurations.status === "loaded" && results.sessions.status === "loaded";
    const workspaceLoaded = !workspaceID || state.workspaceSelection.result.status === "loaded";
    const sessionLoaded = !sessionID || state.sessionSelection.result.status === "loaded";
    const configurationLoaded = !configurationID || state.configurationSelection.result.status === "loaded";
    const operationsLoaded = !workspaceID || state.operations.status === "loaded";
    const complete = catalogLoaded && workspaceLoaded && sessionLoaded && configurationLoaded && operationsLoaded;
    if (!complete) {
        const errors = [results.workspaces.error, results.projects.error, results.configurations.error, results.sessions.error, state.workspaceSelection.result.error, state.sessionSelection.result.error, state.configurationSelection.result.error, state.operations.error];
        if (errors.some((error) => error?.status === 401 || error?.code === "unauthorized")) {
            setError("Authentication required. Reload this page from the local server; existing records were preserved.", "unauthorized");
        }
        else if (!preserveError || !state.error) {
            setError("One or more authoritative requests failed. Empty lists are not substituted for failed or stale data.", "load_failed", "Retry loading records", () => void reloadAll(false));
        }
        setStatus("Some authoritative records are unavailable. Last known records remain visible.");
        return false;
    }
    !preserveError && clearError();
    !state.error && setConnection("LOCAL");
    setStatus("Authoritative records loaded.");
    return true;
}
export function refreshControls() {
    renderEdit();
    renderBrief();
    renderAssay();
}
function activatePage(section, moveFocus) {
    document.querySelectorAll("[data-page]").forEach((page) => {
        page.hidden = page.dataset.page !== section;
    });
    document.querySelectorAll("[data-page-target]").forEach((button) => {
        const active = button.dataset.pageTarget === section;
        button.classList.toggle("is-active", active);
        button.setAttribute("aria-pressed", String(active));
        if (active) {
            button.setAttribute("aria-current", "page");
        }
        else {
            button.removeAttribute("aria-current");
        }
    });
    state.section = section;
    if (moveFocus) {
        heading(section)?.focus();
    }
}
function syncBriefView(view) {
    const cursor = document.querySelector(".cursor-strip");
    if (cursor) {
        cursor.hidden = view === "dialogue";
    }
}
function activateView(view, source) {
    state.view = view;
    syncBriefView(view);
    document.querySelectorAll("[data-view-target]").forEach((button) => {
        const active = button.dataset.viewTarget === view;
        button.classList.toggle("is-active", active);
        button.setAttribute("aria-pressed", String(active));
    });
    renderBrief();
    source?.focus();
}
function selectFromRoute(section, id) {
    if (!id || !state.initialized) {
        return;
    }
    if (section === "workspace") {
        void selectWorkspace(id, false);
    }
    else if (section === "brief") {
        void selectSession(id, false);
    }
    else {
        void selectConfiguration(id, false);
    }
}
function applyRoute(moveFocus) {
    const route = parseRoute();
    if (!route) {
        return;
    }
    activatePage(route.section, moveFocus);
    setRoute(route.section, route.id, false);
    selectFromRoute(route.section, route.id);
}
export function navigate(section, push = true) {
    const selected = section === "workspace" ? state.workspaceSelection.requestedID : section === "brief" ? state.sessionSelection.requestedID : state.configurationSelection.requestedID;
    setRoute(section, selected || "", push);
    activatePage(section, true);
}
function switchSession() {
    if (state.sessions.status !== "loaded" || !state.sessions.value.length) {
        setStatus("No authoritative sessions are available to switch.");
        return;
    }
    openForm("Switch session", [{ name: "session", label: "Session", type: "select", options: state.sessions.value.map((session) => ({ value: session.id, label: `${session.id} · ${session.title} [${session.state}]` })) }], "Switch", async (values) => {
        const accepted = await requestSessionSelection(values.session, true);
        if (accepted) {
            activatePage("brief", true);
        }
        return accepted;
    });
}
function switchWorkspace() {
    if (state.workspaces.status !== "loaded" || !state.workspaces.value.length) {
        setStatus("No authoritative workspaces are available to switch.");
        return;
    }
    openForm("Switch workspace", [{ name: "workspace", label: "Workspace", type: "select", options: state.workspaces.value.map((workspace) => ({ value: workspace.id, label: `${workspace.id} · ${workspace.name}` })) }], "Switch", async (values) => {
        activatePage("workspace", true);
        await selectWorkspace(values.workspace, true);
        return true;
    });
}
function switchConfiguration() {
    if (state.configurations.status !== "loaded" || !state.configurations.value.length) {
        setStatus("No authoritative configurations are available to switch.");
        return;
    }
    openForm("Switch configuration", [{ name: "configuration", label: "Configuration", type: "select", options: state.configurations.value.map((configuration) => ({ value: configuration.id, label: `${configuration.id} · ${configuration.name}` })) }], "Switch", async (values) => {
        activatePage("config", true);
        await selectConfiguration(values.configuration, true);
        return true;
    });
}
function dispatch(command) {
    if (command === "edit" || command === "brief" || command === "assay") {
        navigate(command === "assay" ? "config" : command === "edit" ? "workspace" : command);
    }
    else if (command === "session") {
        switchSession();
    }
    else if (command === "workspace") {
        switchWorkspace();
    }
    else if (command === "configuration") {
        switchConfiguration();
    }
    else if (command === "grep") {
        navigate("brief");
        activateView("tape");
        document.getElementById("grep-input")?.focus();
    }
}
function commandPalette() {
    openForm("Command palette", [{
            name: "command",
            label: "Command",
            type: "select",
            options: [
                { value: "edit", label: "Go to Edit" },
                { value: "brief", label: "Go to Brief" },
                { value: "assay", label: "Go to Assay" },
                { value: "session", label: "Switch session" },
                { value: "workspace", label: "Switch workspace" },
                { value: "configuration", label: "Switch configuration" },
                { value: "grep", label: "Focus session grep" }
            ]
        }], "Run", (values) => {
        window.setTimeout(() => dispatch(values.command), 0);
        return true;
    });
}
function wireKeys() {
    document.addEventListener("keydown", (event) => {
        if (event.altKey || event.defaultPrevented || (!event.ctrlKey && !event.metaKey) || document.querySelector("dialog[open]")) {
            return;
        }
        const pages = { "1": "workspace", "2": "brief", "3": "config" };
        if (pages[event.key]) {
            event.preventDefault();
            navigate(pages[event.key]);
        }
        else if (event.key.toLowerCase() === "k") {
            event.preventDefault();
            commandPalette();
        }
        else if (event.key.toLowerCase() === "p") {
            event.preventDefault();
            switchSession();
        }
    });
}
function startPolling() {
    window.setInterval(() => {
        if (document.hidden || state.busy || !hasToken()) {
            return;
        }
        if (state.section === "brief" && state.sessionSelection.requestedID && state.events.status !== "loading") {
            void pollBrief();
        }
        if (state.section === "workspace" && state.workspaceSelection.requestedID && state.operations.status !== "loading") {
            void pollEdit();
        }
    }, 2500);
}
export function bootstrap() {
    configureState(refreshControls, () => void reloadAll(true));
    configureEventData(renderBrief);
    configureSessionData(renderBrief, reloadAll);
    configureAssayData(renderAssay, reloadAll);
    configureWorkspaceData(renderEdit, reloadAll);
    configureEditNavigation((sessionID, seq) => {
        if (typeof seq !== "number" || !Number.isSafeInteger(seq) || seq < 1 || (sessionID && sessionID !== state.sessionSelection.requestedID) || !state.events.value.some((event) => event.seq === seq))
            return;
        navigate("brief");
        activateView("tape");
        selectCursor(seq);
        byData("#tape-body tr", "seq", String(seq))?.focus();
    });
    document.querySelector('a.skip-link[href="#app"]')?.addEventListener("click", (event) => {
        event.preventDefault();
        const main = document.getElementById("app");
        if (main instanceof HTMLElement) {
            main.tabIndex = -1;
            main.focus();
        }
    });
    document.querySelectorAll("[data-page-target]").forEach((button) => {
        const target = button.dataset.pageTarget;
        button.addEventListener("click", () => {
            if (target === "workspace" || target === "brief" || target === "config") {
                navigate(target);
            }
        });
    });
    document.querySelectorAll("[data-view-target]").forEach((button) => {
        const target = button.dataset.viewTarget;
        button.addEventListener("click", () => {
            if (target === "dialogue" || target === "tape" || target === "lineage") {
                activateView(target, button);
            }
        });
    });
    window.addEventListener("hashchange", () => { applyRoute(false); window.setTimeout(() => heading(state.section)?.focus(), 0); });
    wireKeys();
    wireEdit();
    wireBrief();
    wireAssay();
    syncBriefView(state.view);
    applyRoute(true);
    refreshControls();
    if (hasToken()) {
        void reloadAll();
    }
    else {
        setConnection("OFFLINE");
        setError("The local token is unavailable. Reload this page from the local server.", "unauthorized");
        setStatus("Live records unavailable.");
    }
    startPolling();
}
if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", bootstrap, { once: true });
}
else {
    bootstrap();
}
