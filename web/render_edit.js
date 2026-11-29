import { clear, el, setText } from "./dom.js";
import { byData, renderPreservingFocus } from "./focus.js";
import { excerpt, id, status } from "./format.js";
import { selectedWorkspace, state } from "./state.js";
import { canUndo, undoReason } from "./workspace_rules.js";
import { appendEvidenceLinks, glyph, operationMatchesPath, operationPaths, renderTrace } from "./render_edit_trace.js";
let editNavigation = null;
function loadCaption(status, empty) {
    if (status === "loading")
        return "Loading…";
    if (status === "stale")
        return `Stale · ${empty}`;
    return status === "loaded" ? empty : "Unavailable";
}
function countCaption(shown) {
    if (state.operations.status !== "loaded" && state.operations.status !== "stale")
        return "counts unavailable";
    return `${state.operations.status === "stale" ? "stale · " : ""}${shown} shown · ${state.operationReturnedCount} returned · ${state.operationHistoryCapped ? "cap reached" : "not capped"}`;
}
function visibleOperations() {
    const path = state.editPath;
    return path ? state.operations.value.filter((operation) => operationMatchesPath(operation, path)) : state.operations.value;
}
function newest(operations) {
    return operations.slice().sort((left, right) => right.sequence - left.sequence)[0] || null;
}
function renderWorkspaceList() {
    const list = document.getElementById("ws-list");
    if (list) {
        clear(list);
        state.workspaces.value.forEach((workspace) => {
            const active = workspace.id === state.workspaceSelection.requestedID;
            const accessible = `${workspace.name} · ${workspace.id} · root ${workspace.root}`;
            const button = el("button", `rail-item${active ? " is-active" : ""}`);
            button.type = "button";
            button.dataset.workspaceId = workspace.id;
            button.title = accessible;
            button.setAttribute("aria-label", accessible);
            button.setAttribute("aria-pressed", String(active));
            button.appendChild(el("span", "rail-mark", active ? "●" : "·"));
            button.appendChild(el("span", "rail-name", workspace.name || id(workspace.id, 18)));
            button.addEventListener("click", () => void selectWorkspace(workspace.id, true));
            const item = el("li");
            item.appendChild(button);
            list.appendChild(item);
        });
        if (!state.workspaces.value.length) {
            list.appendChild(el("li", "panel-caption", loadCaption(state.workspaces.status, "No records")));
        }
    }
    const current = selectedWorkspace();
    setText("ws-current-id", current ? current.id : state.workspaceSelection.result.status === "loading" ? "loading workspace…" : "no workspace selected");
    document.getElementById("ws-current-id")?.setAttribute("title", current ? current.id : "");
    setText("ws-current-root", current ? current.root : "—");
    setText("ws-count", state.workspaces.status === "loaded" ? state.workspaces.value.length : "—");
    setText("ws-op-count", countCaption(visibleOperations().length));
    const register = document.getElementById("ws-register");
    const execute = document.getElementById("ws-execute");
    if (register instanceof HTMLButtonElement) {
        register.disabled = !!state.busy || state.workspaces.status !== "loaded";
        register.title = register.disabled ? state.busy ? "A mutation is pending" : "Authoritative workspaces are unavailable" : "Register workspace";
    }
    if (execute instanceof HTMLButtonElement) {
        execute.disabled = !current || state.workspaceSelection.result.status !== "loaded" || !!state.busy;
        execute.title = execute.disabled ? state.busy ? "A mutation is pending" : "Select an authoritative workspace" : "Execute restricted source";
    }
}
function renderTree() {
    const host = document.getElementById("ws-tree");
    if (!host) {
        return;
    }
    clear(host);
    const root = { path: "", children: [] };
    const paths = new Set();
    state.operations.value.forEach((operation) => operationPaths(operation).forEach((path) => paths.add(path)));
    Array.from(paths).sort((left, right) => left.localeCompare(right, "en")).forEach((path) => {
        const parts = path.split("/").filter(Boolean);
        let children = root.children;
        let prefix = "";
        parts.forEach((part) => {
            const full = prefix ? `${prefix}/${part}` : part;
            let node = children.find((item) => item.path === full);
            if (!node) {
                node = { path: full, children: [] };
                children.push(node);
            }
            prefix = full;
            children = node.children;
        });
    });
    let all = document.getElementById("ws-tree-all");
    if (!all) {
        const item = el("li");
        all = el("button", "tree-item is-folder", "All recorded paths");
        all.id = "ws-tree-all";
        item.appendChild(all);
        host.appendChild(item);
    }
    if (all instanceof HTMLButtonElement) {
        all.type = "button";
        all.classList.toggle("is-selected", state.editPath === null);
        all.setAttribute("aria-pressed", String(state.editPath === null));
        all.title = state.operationHistoryCapped ? "All recorded paths in the loaded window; history cap reached" : "All recorded paths in the loaded window";
        all.setAttribute("aria-label", all.title);
        if (all.dataset.wired !== "true") {
            all.addEventListener("click", () => selectEditPath(null));
            all.dataset.wired = "true";
        }
    }
    const draw = (nodes, depth) => {
        nodes.forEach((node) => {
            const folder = node.children.length > 0;
            const selected = state.editPath === node.path;
            const item = el("li");
            const button = el("button", `tree-item ${folder ? "is-folder" : "is-file"}${depth ? " is-nested" : ""}${depth > 1 ? " is-nested-2" : ""}${selected ? " is-selected" : ""}`);
            button.type = "button";
            button.dataset.path = node.path;
            button.title = node.path;
            button.setAttribute("aria-label", `${folder ? "Folder" : "Path"}: ${node.path}`);
            button.setAttribute("aria-pressed", String(selected));
            if (selected) {
                button.dataset.emphasis = "active";
            }
            button.appendChild(el("span", folder ? "twist" : "file-glyph", folder ? "▾" : "◇"));
            button.appendChild(el("span", "", node.path));
            button.addEventListener("click", () => selectEditPath(node.path));
            item.appendChild(button);
            const children = el("ul", "tree");
            draw(node.children, depth + 1);
            item.appendChild(children);
            host.appendChild(item);
        });
    };
    draw(root.children, 0);
    if (!paths.size) {
        host.appendChild(el("li", "panel-caption", loadCaption(state.operations.status, "No paths")));
    }
    setText("ws-tree-foot", `${paths.size} recorded paths in loaded window · ${countCaption(visibleOperations().length)}`);
}
function renderOperations() {
    setText("refs-title", "Evidence Book");
    const host = document.getElementById("ws-operations");
    if (!host) {
        return;
    }
    clear(host);
    const operations = visibleOperations();
    host.appendChild(el("p", "panel-caption", countCaption(operations.length)));
    if (state.operationHistoryCapped) {
        host.appendChild(el("p", "panel-caption", "History cap reached; records outside the returned window are unavailable."));
    }
    if (state.editPath) {
        host.appendChild(el("p", "panel-caption", `Path filter: ${state.editPath}`));
    }
    const history = el("section", "ref-group");
    history.appendChild(el("h3", "", "History"));
    if (!operations.length) {
        history.appendChild(el("p", "panel-caption", state.editPath ? "No loaded operations match this path." : loadCaption(state.operations.status, "No operations")));
    }
    operations.forEach((operation) => {
        const group = el("div", "ref-group");
        const active = operation.id === state.operationID;
        const button = el("button", `rail-item${active ? " is-active" : ""}`);
        button.type = "button";
        button.dataset.operationId = operation.id;
        button.setAttribute("aria-pressed", String(active));
        button.title = `Operation ${operation.id} · seq ${operation.sequence}`;
        button.appendChild(el("span", "rail-mark", glyph(operation.status)));
        button.appendChild(el("span", "rail-name mono", `${operation.id} · seq ${operation.sequence}`));
        button.addEventListener("click", () => selectOperation(operation.id));
        const item = el("li");
        item.appendChild(button);
        group.appendChild(item);
        const detail = el("ul", "ref-list");
        detail.appendChild(el("li", "", `${glyph(operation.status)} ${status(operation.status)}${operation.undone_by ? ` · undone by ${operation.undone_by}` : ""}`));
        detail.appendChild(el("li", "", `paths: ${excerpt(operationPaths(operation).join(", ") || "none", 100)}`));
        const source = el("details", "evidence-disclosure");
        source.appendChild(el("summary", "", "Show operation source"));
        source.appendChild(el("pre", "evidence-full code-scroll mono", operation.source));
        group.appendChild(detail);
        group.appendChild(source);
        history.appendChild(group);
    });
    host.appendChild(history);
    const selected = operations.find((operation) => operation.id === state.operationID) || newest(operations);
    appendEvidenceLinks(host, selected, selectEditPath, selectOperation, editNavigation);
}
function renderEditor() {
    const body = document.getElementById("ws-source");
    const operation = visibleOperations().find((item) => item.id === state.operationID) || null;
    setText("editor-title", "Operation source");
    setText("editor-status", operation ? `${glyph(operation.status)} ${status(operation.status)}` : state.operations.status === "loading" ? "loading" : "no selection");
    setText("editor-meta", operation ? `seq ${operation.sequence}` : "");
    if (!body) {
        return;
    }
    clear(body);
    const lines = operation ? operation.source.split("\n") : [state.operations.status === "loading" ? "Loading…" : "No operation"];
    lines.forEach((line, index) => {
        const row = el("li", "code-line");
        row.appendChild(el("span", "ln", index + 1));
        row.appendChild(el("code", "", line));
        body.appendChild(row);
    });
}
function renderTerminal() {
    const host = document.getElementById("ws-term");
    if (!host) {
        return;
    }
    clear(host);
    state.operations.value.slice(-12).forEach((operation) => {
        const line = el("div", "term-line");
        line.appendChild(el("span", "term-prompt", `${operation.id} / seq ${operation.sequence}`));
        line.appendChild(el("code", "", excerpt(operation.source, 120)));
        host.appendChild(line);
    });
    if (!state.operations.value.length) {
        host.appendChild(el("div", "term-line is-out", loadCaption(state.operations.status, "No operations")));
    }
}
function updateUndo() {
    const button = document.getElementById("ws-undo");
    if (!(button instanceof HTMLButtonElement)) {
        return;
    }
    const latest = newest(state.operations.value);
    const best = latest && canUndo(latest) ? latest : null;
    let reason;
    if (state.operations.status !== "loaded") {
        reason = state.operations.status === "loading" ? "operation history is loading" : "operation history is unavailable or stale";
    }
    else if (!latest) {
        reason = "no operations are loaded";
    }
    else if (state.operationHistoryCapped) {
        reason = "global latest cannot be proven because operation history is capped";
    }
    else if (best) {
        reason = `newest loaded operation ${best.id} is finished and has a committed reversible atom`;
    }
    else {
        reason = `newest loaded operation ${latest.id} is ineligible because ${undoReason(latest) || "it has no committed reversible atom"}`;
    }
    if (state.busy) {
        reason += "; a mutation is pending";
    }
    const accessibleName = `Undo: ${reason}`;
    button.textContent = "Undo";
    button.title = accessibleName;
    button.dataset.operationId = best && !state.operationHistoryCapped ? best.id : "";
    button.setAttribute("aria-label", accessibleName);
    button.disabled = !best || state.operationHistoryCapped || state.operations.status !== "loaded" || !!state.busy;
}
export function renderEdit() {
    renderPreservingFocus(() => {
        renderWorkspaceList();
        renderTree();
        renderOperations();
        renderEditor();
        renderTrace();
        renderTerminal();
        updateUndo();
    });
}
export function selectEditPath(path) {
    state.editPath = path;
    const matches = visibleOperations();
    if (path && !matches.some((operation) => operation.id === state.operationID)) {
        state.operationID = newest(matches)?.id || null;
    }
    renderEdit();
    if (path) {
        byData("button[data-path]", "path", path)?.focus();
    }
    else {
        document.getElementById("ws-tree-all")?.focus();
    }
}
export function configureEditNavigation(open) {
    editNavigation = open;
    renderEdit();
}
export function selectOperation(id) {
    const operation = state.operations.value.find((item) => item.id === id);
    if (!operation || (state.editPath && !operationMatchesPath(operation, state.editPath))) {
        return;
    }
    state.operationID = id;
    renderEdit();
    byData("#ws-operations button", "operationId", id)?.focus();
}
async function selectWorkspace(id, push) {
    const { selectWorkspace: select } = await import("./workspace_data.js");
    await select(id, push);
}
