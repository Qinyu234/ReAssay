import { clear, el, setText } from "./dom.js";
import { renderPreservingFocus } from "./focus.js";
import { id, status } from "./format.js";
import { renderGrepInline } from "./grep.js";
import { renderInspector } from "./render_inspector.js";
import { renderBriefViews } from "./render_brief_views.js";
import { requestSessionSelection, syncWorkDrawer } from "./session_switch.js";
import { selectedSession, state } from "./state.js";
function loadCaption(result, empty) {
    if (result === "loading")
        return "Loading…";
    if (result === "stale")
        return `Stale · ${empty}`;
    return result === "loaded" ? empty : "Unavailable";
}
function filteredSessions() {
    return state.projectID === null ? state.sessions.value : state.sessions.value.filter((session) => session.project_id === state.projectID);
}
function sessionCount(projectID) {
    return projectID === null ? state.sessions.value.length : state.sessions.value.filter((session) => session.project_id === projectID).length;
}
function countLabel(count) {
    return state.sessions.status === "loaded" || state.sessions.status === "stale" ? `${count}${state.sessions.status === "stale" ? " stale" : ""}` : "—";
}
function railButton(list, mark, name, meta, active, action, session) {
    const button = el("button", `rail-item${active ? " is-active" : ""}`);
    const accessible = `${session.title || session.id} · ${session.id}${meta ? ` · ${meta}` : ""}`;
    const disabled = !!state.busy;
    button.type = "button";
    button.dataset.sessionId = session.id;
    button.title = disabled ? "A mutation is pending" : accessible;
    button.setAttribute("aria-label", accessible);
    button.setAttribute("aria-pressed", String(active));
    button.disabled = disabled;
    button.appendChild(el("span", "rail-mark", mark));
    button.appendChild(el("span", "rail-name", name));
    if (meta)
        button.appendChild(el("span", "rail-state mono", meta));
    button.addEventListener("click", action);
    const item = el("li");
    item.appendChild(button);
    list.appendChild(item);
}
function filterButton(list, label, value, count) {
    const active = state.projectID === value;
    const button = el("button", `rail-item${active ? " is-active" : ""}`);
    const key = value === null ? "all" : value === "" ? "unassigned" : value;
    const meta = countLabel(count);
    button.type = "button";
    button.dataset.projectId = key;
    button.title = `${label} · ${meta} sessions`;
    button.setAttribute("aria-label", `${label} ${meta}`);
    button.setAttribute("aria-pressed", String(active));
    const markNode = el("span", "rail-mark", active ? "●" : "·");
    markNode.setAttribute("aria-hidden", "true");
    button.appendChild(markNode);
    button.appendChild(el("span", "rail-name", label));
    button.appendChild(el("span", "rail-count mono", meta));
    button.addEventListener("click", () => {
        state.projectID = value;
        renderWork();
    });
    const item = el("li");
    item.appendChild(button);
    list.appendChild(item);
}
function renderPhoneSessionSelect(sessions) {
    const select = document.getElementById("phone-session-select");
    if (!(select instanceof HTMLSelectElement))
        return;
    if (select.dataset.wired !== "true") {
        select.dataset.wired = "true";
        select.addEventListener("change", () => {
            const target = select.value;
            if (!target)
                return;
            void requestSessionSelection(target, true).then((accepted) => {
                if (!accepted)
                    select.value = state.sessionSelection.requestedID || "";
            });
        });
    }
    const previous = state.sessionSelection.requestedID || select.value;
    clear(select);
    const blank = el("option", "", "Select session");
    blank.value = "";
    select.appendChild(blank);
    sessions.forEach((session) => {
        const option = el("option", "", `${session.title || session.id} · ${session.id}${session.state === "archived" ? " · archived" : ""}`);
        option.value = session.id;
        select.appendChild(option);
    });
    const current = selectedSession() || state.sessions.value.find((session) => session.id === previous) || null;
    if (current && !sessions.some((session) => session.id === current.id)) {
        const option = el("option", "", `${current.title || current.id} · ${current.id} · outside current filter`);
        option.value = current.id;
        select.appendChild(option);
    }
    select.value = previous || "";
    select.disabled = !!state.busy || state.sessions.status !== "loaded" || !state.sessions.value.length || !sessions.length;
    select.title = select.disabled ? state.busy ? "A mutation is pending" : !sessions.length ? "No sessions in this filter" : "Authoritative sessions are unavailable" : "Switch session";
}
function renderSessionList() {
    const list = document.getElementById("session-list");
    const sessions = filteredSessions();
    const current = selectedSession() || state.sessions.value.find((session) => session.id === state.sessionSelection.requestedID) || null;
    const outside = !!current && state.projectID !== null && current.project_id !== state.projectID;
    if (list) {
        clear(list);
        sessions.forEach((session) => {
            const archived = session.state === "archived";
            const meta = `${archived ? "[×] archived" : `[·] ${status(session.state)}`} · next ${session.next_seq}`;
            railButton(list, archived ? "○" : "●", session.title || id(session.id, 18), meta, session.id === state.sessionSelection.requestedID, () => void requestSessionSelection(session.id, true), session);
        });
        if (outside && current) {
            const meta = `${current.state === "archived" ? "[×] archived" : `[·] ${status(current.state)}`} · next ${current.next_seq}`;
            railButton(list, "○", `${current.title || id(current.id, 18)} · outside filter`, meta, true, () => void requestSessionSelection(current.id, true), current);
        }
        if (!sessions.length) {
            const empty = state.projectID === null ? "No sessions" : state.projectID === "" ? "No unassigned sessions" : "No sessions in this filter";
            list.appendChild(el("li", "panel-caption", loadCaption(state.sessions.status, empty)));
        }
        const heading = list.previousElementSibling;
        if (heading)
            heading.textContent = state.projectID === null ? "Sessions" : state.projectID === "" ? "Unassigned sessions" : "Project sessions";
    }
    renderPhoneSessionSelect(sessions);
    const label = current ? `${current.title || current.id} · ${current.id}${outside ? " · outside current filter" : ""}` : state.sessionSelection.requestedID ? `${state.sessionSelection.requestedID} · loading` : "";
    setText("session-current-id", label);
    const header = document.getElementById("session-current-id");
    if (header)
        header.title = label;
    setText("session-state", current ? `[${current.state === "archived" ? "×" : "·"}] ${status(current.state)}` : state.sessionSelection.requestedID ? "Loading…" : "no session");
    setText("composer-state", current ? status(current.state) : "no session");
    setText("inspector-state", current ? status(current.state) : "no session");
    const create = document.getElementById("session-create");
    if (create instanceof HTMLButtonElement) {
        create.disabled = !!state.busy || state.projects.status !== "loaded" || state.workspaces.status !== "loaded";
        create.title = create.disabled ? state.busy ? "A mutation is pending" : "Project or workspace records are unavailable" : "Create session";
    }
}
function renderProjectRail() {
    const list = document.getElementById("project-list");
    const foot = document.getElementById("rail-foot");
    if (list) {
        clear(list);
        filterButton(list, "All sessions", null, sessionCount(null));
        state.projects.value.forEach((project) => filterButton(list, project.name, project.id, sessionCount(project.id)));
        filterButton(list, "Unassigned sessions", "", sessionCount(""));
        if (!state.projects.value.length)
            list.appendChild(el("li", "panel-caption", loadCaption(state.projects.status, "No projects")));
    }
    if (!foot)
        return;
    clear(foot);
    const project = state.projects.value.find((item) => item.id === state.projectID);
    if (!project) {
        foot.appendChild(el("span", "mono", state.projectID === "" ? "Unassigned sessions" : "All sessions"));
        foot.appendChild(el("span", "panel-caption", state.projectID === "" ? "No project workspace membership" : "Select a project to inspect ordered workspace membership"));
        return;
    }
    foot.appendChild(el("span", "mono", `Workspace membership · ${project.name}`));
    if (!project.workspace_ids.length)
        foot.appendChild(el("span", "panel-caption", "No workspace members"));
    project.workspace_ids.forEach((workspaceID, index) => {
        const workspace = state.workspaces.value.find((item) => item.id === workspaceID);
        const label = workspace ? `${index + 1}. ${workspace.name} · ${workspaceID}` : `${index + 1}. [—] ${workspaceID} ${state.workspaces.status === "loading" ? "loading" : "unavailable"}`;
        foot.appendChild(el("span", workspace ? "mono" : "panel-caption rail-warn", label));
    });
}
function renderComposerError(session) {
    const composer = document.getElementById("composer");
    if (!composer)
        return;
    let error = document.getElementById("composer-error");
    if (!(error instanceof HTMLParagraphElement)) {
        error = document.createElement("p");
        error.id = "composer-error";
        error.className = "composer-note";
        error.setAttribute("role", "status");
        composer.insertBefore(error, composer.querySelector(".composer-actions"));
    }
    const relevant = session ? state.error : null;
    error.hidden = !relevant;
    error.textContent = relevant ? `${relevant.message} [${relevant.code}]` : "";
}
function renderComposerProgress() {
    const composer = document.getElementById("composer");
    if (!composer)
        return;
    let progress = document.getElementById("composer-progress");
    if (!(progress instanceof HTMLParagraphElement)) {
        progress = document.createElement("p");
        progress.id = "composer-progress";
        progress.className = "composer-note";
        progress.setAttribute("role", "status");
        composer.insertBefore(progress, composer.querySelector(".composer-actions"));
    }
    progress.hidden = !state.busy;
    progress.textContent = state.busy ? `${state.busy.kind} pending` : "";
}
export function renderComposer() {
    const session = selectedSession();
    const busy = !!state.busy;
    const archived = session?.state === "archived";
    const selectionLoaded = state.sessionSelection.result.status === "loaded";
    const writable = !!session && !archived && !busy && selectionLoaded;
    const composer = document.getElementById("composer");
    composer?.setAttribute("aria-busy", String(busy));
    renderComposerProgress();
    setText("expected-seq", session ? Math.max(0, session.next_seq - 1) : 0);
    const expected = document.getElementById("expected-seq");
    const key = document.getElementById("idem-key");
    const message = document.getElementById("composer-message");
    const select = document.getElementById("config-rev");
    if (expected instanceof HTMLInputElement)
        expected.disabled = busy || !session;
    if (key instanceof HTMLInputElement) {
        key.value = session && state.draft?.sessionID === session.id ? state.draft.key : "";
        key.disabled = busy || !session;
    }
    if (message instanceof HTMLTextAreaElement) {
        message.disabled = !writable;
        message.placeholder = archived ? "Archived session is read-only" : busy ? "A mutation is pending" : session ? "Message for the next turn" : "Select a session to compose";
    }
    if (select instanceof HTMLSelectElement) {
        const previous = select.value;
        clear(select);
        const blank = el("option", "", "Select a configuration revision");
        blank.value = "";
        select.appendChild(blank);
        state.configurations.value.forEach((configuration) => configuration.revisions.slice().sort((left, right) => right.number - left.number).forEach((revision) => {
            const option = el("option", "", `${configuration.id} / rev ${revision.number}`);
            option.value = `${configuration.id}|${revision.number}`;
            select.appendChild(option);
        }));
        select.value = previous;
        select.title = select.options[select.selectedIndex]?.text || "Select a configuration revision";
        select.disabled = !writable || state.configurations.status !== "loaded";
        select.onchange = () => {
            const send = document.getElementById("send-message");
            if (send instanceof HTMLButtonElement)
                send.disabled = !writable || state.configurations.status !== "loaded" || !select.value;
        };
    }
    const append = document.getElementById("append-note");
    const send = document.getElementById("send-message");
    const archive = document.getElementById("archive-session");
    if (append instanceof HTMLButtonElement) {
        append.disabled = !writable;
        append.title = append.disabled ? busy ? "A mutation is pending" : "Session is not writable" : "Append note";
    }
    if (send instanceof HTMLButtonElement) {
        send.disabled = !writable || state.configurations.status !== "loaded" || !(select instanceof HTMLSelectElement) || !select.value;
        send.title = send.disabled ? busy ? "A mutation is pending" : "Select an authoritative session and configuration revision" : "Send message";
    }
    if (archive instanceof HTMLButtonElement) {
        archive.disabled = !session || archived || busy || !selectionLoaded;
        archive.title = archive.disabled ? busy ? "A mutation is pending" : !session ? "No session selected" : !selectionLoaded ? "Session selection is not authoritative" : "Session is already archived" : "Archive session";
    }
    const grep = document.getElementById("grep-input");
    if (grep instanceof HTMLInputElement)
        grep.disabled = !session;
    renderComposerError(session);
    composer?.classList.toggle("is-archived", !!archived);
}
function renderWork() {
    renderPreservingFocus(() => {
        renderSessionList();
        renderProjectRail();
    });
    syncWorkDrawer();
}
export function renderBrief() {
    const drawer = document.getElementById("brief-work-panel");
    const drawerFocus = drawer?.classList.contains("is-open") && drawer.contains(document.activeElement) ? document.activeElement : null;
    renderPreservingFocus(() => {
        renderSessionList();
        renderProjectRail();
        renderBriefViews(state.view);
        renderInspector();
        renderComposer();
        renderGrepInline();
    });
    syncWorkDrawer();
    if (drawerFocus instanceof HTMLElement && drawerFocus.isConnected && drawer?.classList.contains("is-open"))
        drawerFocus.focus({ preventScroll: true });
}
export function chooseSession(session) {
    void requestSessionSelection(session.id, true);
}
