import { asApiError, request } from "./api.js";
import { decodeOperation, decodeWorkspace, items } from "./decode.js";
import { confirm, openForm } from "./dialogs.js";
import { renderPreservingFocus, wireEditDrawer } from "./focus.js";
import { status as formatStatus } from "./format.js";
import { formResult, reconciliation, run } from "./mutations.js";
import { selectOperation } from "./render_edit.js";
import { setRoute } from "./router.js";
import { clearError, failed, handleError, loaded, loading, noteReconnect, selectedWorkspace, setError, setStatus, state } from "./state.js";
import { canUndo } from "./workspace_rules.js";
const OPERATION_PAGE_LIMIT = 200;
const VISIBLE_OPERATION_LIMIT = 50;
let render = () => undefined;
let pollPending = false;
let refresh = async () => false;
export function configureWorkspaceData(draw, reload) {
    render = draw;
    refresh = reload;
}
function current(generation, id) {
    return state.workspaceSelection.requestedID === id && state.workspaceSelection.generation === generation;
}
async function loadOperations(generation, id, quiet) {
    if (quiet && pollPending) {
        return state.operations;
    }
    const requestGeneration = ++state.operationRequestGeneration;
    const active = () => current(generation, id) && requestGeneration === state.operationRequestGeneration;
    const previous = state.operations;
    const previousCapped = state.operationHistoryCapped;
    const previousReturned = state.operationReturnedCount;
    const previousOperationID = state.operationID;
    if (quiet) {
        pollPending = true;
    }
    else {
        state.operations = loading(previous.value);
        render();
    }
    try {
        const all = await request(`/api/workspaces/${encodeURIComponent(id)}/operations?limit=${OPERATION_PAGE_LIMIT}`, {}, (data) => items(data, decodeOperation));
        if (!active()) {
            return state.operations;
        }
        const ordered = all.slice().sort((left, right) => left.sequence - right.sequence);
        const value = ordered.slice(-VISIBLE_OPERATION_LIMIT);
        const capped = ordered.length >= OPERATION_PAGE_LIMIT;
        let operationID = state.operationID;
        if (!value.some((operation) => operation.id === operationID)) {
            operationID = value[value.length - 1]?.id || null;
        }
        const changed = !quiet || previous.status !== "loaded" || previousCapped !== capped || previousReturned !== ordered.length || previousOperationID !== operationID || JSON.stringify(previous.value) !== JSON.stringify(value);
        state.operationHistoryCapped = capped;
        state.operationReturnedCount = ordered.length;
        state.operations = loaded(value);
        state.operationID = operationID;
        if (!quiet) {
            clearError();
        }
        if (changed) {
            renderPreservingFocus(render);
        }
        return state.operations;
    }
    catch (cause) {
        if (!active()) {
            return state.operations;
        }
        const error = asApiError(cause);
        const result = failed(previous, error);
        const statusChanged = previous.status !== result.status;
        state.operations = result;
        if (!quiet || error.status === 401 || error.code === "unauthorized") {
            handleError(error);
        }
        else {
            noteReconnect(error);
        }
        if (!quiet || statusChanged) {
            renderPreservingFocus(render);
        }
        return state.operations;
    }
    finally {
        if (quiet) {
            pollPending = false;
        }
    }
}
export async function selectWorkspace(id, push = false, force = false) {
    const slot = state.workspaceSelection;
    if (!id) {
        slot.generation += 1;
        state.operationRequestGeneration += 1;
        slot.requestedID = null;
        slot.result = loaded(null);
        state.operations = loaded([]);
        state.editPath = null;
        state.operationReturnedCount = 0;
        state.operationHistoryCapped = false;
        state.operationID = null;
        if (push || state.route.section === "workspace") {
            setRoute("workspace", "", push);
        }
        render();
        return slot.result;
    }
    if (slot.requestedID === id && !force && (slot.result.status === "loaded" || slot.result.status === "loading")) {
        if (push || state.route.section === "workspace") {
            setRoute("workspace", id, push);
        }
        return slot.result;
    }
    const changed = slot.requestedID !== id;
    const previousOperations = state.operations;
    const generation = ++slot.generation;
    state.operationRequestGeneration += 1;
    slot.requestedID = id;
    slot.result = loading(changed ? null : slot.result.value);
    state.operations = loading(changed ? [] : state.operations.value);
    if (changed) {
        state.editPath = null;
        state.operationReturnedCount = 0;
        state.operationHistoryCapped = false;
        state.operationID = null;
        clearError();
    }
    if (push || state.route.section === "workspace") {
        setRoute("workspace", id, push);
    }
    render();
    try {
        const workspace = await request(`/api/workspaces/${encodeURIComponent(id)}`, {}, decodeWorkspace);
        if (!current(generation, id)) {
            return slot.result;
        }
        slot.result = loaded(workspace);
        const index = state.workspaces.value.findIndex((item) => item.id === id);
        if (index >= 0) {
            state.workspaces.value[index] = workspace;
        }
        await loadOperations(generation, id, false);
        render();
        return slot.result;
    }
    catch (cause) {
        if (!current(generation, id)) {
            return slot.result;
        }
        state.operationRequestGeneration += 1;
        const error = asApiError(cause);
        slot.result = failed(slot.result, error);
        state.operations = failed(changed ? state.operations : previousOperations, error);
        state.operationID = null;
        handleError(error);
        render();
        return slot.result;
    }
}
function undoCandidate() {
    if (state.operations.status !== "loaded" || state.operationHistoryCapped) {
        return null;
    }
    const latest = state.operations.value.slice().sort((left, right) => right.sequence - left.sequence)[0] || null;
    return latest && canUndo(latest) ? latest : null;
}
function register() {
    if (state.busy || state.workspaces.status !== "loaded") {
        return;
    }
    openForm("Register workspace", [
        { name: "name", label: "Display name", type: "text", required: true },
        { name: "root", label: "Absolute root path", type: "text", required: true }
    ], "Register", (values) => {
        const previous = state.workspaceSelection.requestedID;
        const body = { name: values.name.trim(), root: values.root.trim() };
        if (!body.name || !body.root) {
            setError("Enter a display name and absolute root path.", "invalid_input");
            return false;
        }
        return run({
            kind: "create-workspace",
            path: "/api/workspaces",
            body,
            targetID: "workspace",
            retryPolicy: "none",
            decoder: decodeWorkspace,
            reconcile: () => reconciliation(() => refresh(true)),
            apply: async (workspace) => {
                setStatus(`Registered workspace ${workspace.id}.`);
                await refresh(false);
                if (state.workspaceSelection.requestedID === previous) {
                    await selectWorkspace(workspace.id, true);
                }
            }
        }).then(formResult);
    });
}
function execute() {
    if (state.busy) {
        return;
    }
    const workspace = selectedWorkspace();
    if (!workspace || state.workspaceSelection.result.status !== "loaded") {
        setError("Select an authoritative workspace before executing a command.", "invalid_input");
        return;
    }
    openForm("Execute restricted source", [
        { name: "source", label: "Restricted command source", type: "textarea", required: true, placeholder: "cat path/to/file" }
    ], "Execute", (values) => {
        if (!values.source.trim()) {
            return false;
        }
        return run({
            kind: "execute",
            path: `/api/workspaces/${encodeURIComponent(workspace.id)}/operations`,
            body: { source: values.source },
            targetID: workspace.id,
            retryPolicy: "none",
            decoder: decodeOperation,
            reconcile: () => reconciliation(() => refresh(true)),
            apply: async (operation) => {
                setStatus(`Recorded operation ${operation.id} with status ${formatStatus(operation.status)}.`);
                await refresh(false);
                if (state.workspaceSelection.requestedID === workspace.id && state.operations.value.some((item) => item.id === operation.id)) {
                    selectOperation(operation.id);
                }
            }
        }).then(formResult);
    });
}
async function undo() {
    if (state.busy) {
        return;
    }
    const operation = undoCandidate();
    if (!operation || state.operations.status !== "loaded") {
        return;
    }
    const accepted = await confirm("Undo operation", `Undo ${operation.id}? The server will revalidate its exact inverse evidence before changing files.`, "Undo");
    if (!accepted) {
        return;
    }
    await run({
        kind: "undo",
        path: `/api/operations/${encodeURIComponent(operation.id)}/undo`,
        body: {},
        targetID: operation.id,
        retryPolicy: "precondition",
        decoder: decodeOperation,
        reconcile: () => reconciliation(() => refresh(true)),
        apply: async (record) => {
            setStatus(`Undo operation ${record.id} recorded with status ${formatStatus(record.status)}.`);
            await refresh(false);
            if (state.workspaceSelection.requestedID === operation.workspace_id && state.operations.value.some((item) => item.id === record.id)) {
                selectOperation(record.id);
            }
        }
    });
}
export function pollEdit() {
    const id = state.workspaceSelection.requestedID;
    return id && state.workspaceSelection.result.status === "loaded" ? loadOperations(state.workspaceSelection.generation, id, true) : Promise.resolve(state.operations);
}
export function wireEdit() {
    wireEditDrawer();
    document.getElementById("ws-register")?.addEventListener("click", register);
    document.getElementById("ws-execute")?.addEventListener("click", execute);
    document.getElementById("ws-undo")?.addEventListener("click", () => void undo());
}
