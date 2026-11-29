import { clear, el, setText } from "./dom.js";
import { isRecord } from "./decode.js";
import { date, hlc, status } from "./format.js";
import { state } from "./state.js";
const GLYPHS = {
    succeeded: "[✓]",
    failed: "[×]",
    running: "[~]",
    pending: "[·]",
    skipped: "[·]",
    rolled_back: "[↶]",
    undo_failed: "[×]",
    unresolved: "[?]"
};
const READ_KINDS = new Set(["list_dir", "read_file", "stat"]);
const FORWARD_STATES = new Set(["succeeded", "rolled_back", "undo_failed"]);
export function glyph(value) {
    return GLYPHS[value] || "[·]";
}
export function operationPaths(operation) {
    const paths = [];
    operation.stages.forEach((stage) => stage.atoms.forEach((atom) => atom.paths.forEach((path) => {
        if (path && !paths.includes(path)) {
            paths.push(path);
        }
    })));
    return paths;
}
export function atomMatchesPath(atom, path) {
    return atom.paths.some((item) => item === path || item.startsWith(`${path}/`));
}
export function operationMatchesPath(operation, path) {
    return operation.stages.some((stage) => stage.atoms.some((atom) => atomMatchesPath(atom, path)));
}
function observedState(result) {
    if (!isRecord(result) || !isRecord(result.state)) {
        return null;
    }
    const value = result.state;
    if (typeof value.exists !== "boolean" || typeof value.kind !== "string" || !value.kind || typeof value.size !== "number" || !Number.isSafeInteger(value.size) || value.size < 0 || typeof value.mode !== "number" || !Number.isSafeInteger(value.mode) || value.mode < 0) {
        return null;
    }
    return { exists: value.exists, kind: value.kind, size: value.size, mode: value.mode, sha256: typeof value.sha256 === "string" ? value.sha256 : "" };
}
function stateText(value) {
    if (!value.exists) {
        return "absent";
    }
    return `${value.kind} · ${value.size} bytes · mode ${value.mode.toString(8)} · sha256 ${value.sha256 || "unavailable"}`;
}
function stateEvidence(atom, path) {
    const inverse = atom.inverse;
    if (atom.kind === "undo") {
        return { before: "unavailable on undo atoms", after: atom.status === "succeeded" ? "not recorded; undo succeeded" : atom.status === "failed" || atom.status === "unresolved" ? "not confirmed" : "not recorded" };
    }
    if (READ_KINDS.has(atom.kind)) {
        const observed = atom.status === "succeeded" ? observedState(atom.result) : null;
        return { before: "not applicable; read-only", after: observed ? stateText(observed) : atom.status === "succeeded" ? "read succeeded; PathState not recorded" : atom.status === "failed" ? "not confirmed; read failed" : "not recorded; read-only" };
    }
    if (atom.kind === "move_file" || atom.kind === "copy_file") {
        const source = inverse?.source_path || atom.paths[0] || "";
        const target = inverse?.target_path || atom.paths[1] || "";
        if (path === source && atom.kind === "copy_file") {
            return { before: "not recorded; source is read-only", after: "not recorded; copy does not mutate source" };
        }
        if (path === source) {
            return { before: inverse ? stateText(inverse.before) : "not recorded", after: atom.status === "succeeded" ? "absent" : atom.status === "rolled_back" ? "absent after forward move; rollback confirmed" : atom.status === "undo_failed" ? "absent after forward move; rollback failed" : "not confirmed" };
        }
        if (path === target) {
            const rollback = atom.status === "rolled_back" ? "; rollback confirmed" : atom.status === "undo_failed" ? "; rollback failed" : "";
            return { before: inverse ? stateText(inverse.before) : "not recorded", after: inverse && FORWARD_STATES.has(atom.status) ? `${stateText(inverse.after)}${rollback}` : "not confirmed" };
        }
    }
    if (!inverse) {
        return { before: "not recorded", after: FORWARD_STATES.has(atom.status) ? "not recorded" : "not confirmed" };
    }
    const rollback = atom.status === "rolled_back" ? "; rollback confirmed" : atom.status === "undo_failed" ? "; rollback failed" : "";
    return { before: stateText(inverse.before), after: FORWARD_STATES.has(atom.status) ? `${stateText(inverse.after)}${rollback}` : "not confirmed; planned state is not an observed result" };
}
function stateRow(label, value) {
    const row = el("div", "kv");
    row.appendChild(el("span", "k", label));
    row.appendChild(el("code", "", value));
    return row;
}
function appendAtom(detail, atom) {
    const section = el("section", "ref-group");
    section.appendChild(el("h3", "", `${atom.kind} · ${atom.id} · ${status(atom.status)}`));
    section.appendChild(el("p", "panel-caption", `paths: ${atom.paths.join(", ") || "none"}`));
    atom.paths.forEach((path) => {
        const evidence = stateEvidence(atom, path);
        section.appendChild(el("p", "panel-caption", path));
        section.appendChild(stateRow("Before", evidence.before));
        section.appendChild(stateRow("After", evidence.after));
    });
    if (atom.failure) {
        section.appendChild(el("p", "panel-caption", `[×] ${atom.failure.message} [${atom.failure.code}]`));
    }
    if (atom.kind === "undo") {
        section.appendChild(el("p", "panel-caption", "Undo atoms record outcomes, not resulting PathState metadata."));
    }
    detail.appendChild(section);
}
export function renderTrace() {
    const rail = document.getElementById("ws-trace");
    const detail = document.getElementById("ws-trace-detail");
    const path = state.editPath;
    const selected = state.operations.value.find((item) => item.id === state.operationID) || null;
    const operation = selected && (!path || operationMatchesPath(selected, path)) ? selected : null;
    setText("trace-meta", operation ? path ? `${path} · matching evidence` : `${operation.stages.length} stages` : path ? `No operation for ${path}` : state.operations.status === "loading" ? "Loading…" : "No operation");
    if (!rail || !detail) {
        return;
    }
    clear(rail);
    clear(detail);
    if (!operation) {
        rail.appendChild(el("span", "panel-caption", state.operations.status === "loading" ? "Loading…" : "No operation"));
        return;
    }
    let atomCount = 0;
    let stageCount = 0;
    operation.stages.forEach((stage) => {
        const atoms = stage.atoms.filter((atom) => !path || atomMatchesPath(atom, path));
        if (!atoms.length) {
            return;
        }
        stageCount += 1;
        const node = el("span", "trace-node");
        node.setAttribute("role", "img");
        node.appendChild(el("span", "trace-dot", glyph(stage.status)));
        node.appendChild(el("span", "trace-name", `Stage ${stage.index}`));
        node.appendChild(el("span", "trace-sub", stage.command));
        node.setAttribute("aria-label", `Stage ${stage.index}, whole-stage status ${status(stage.status)}, ${stage.command}`);
        rail.appendChild(node);
        atoms.forEach((atom) => {
            atomCount += 1;
            const child = el("span", "trace-node");
            child.setAttribute("role", "img");
            child.appendChild(el("span", "trace-dot", glyph(atom.status)));
            child.appendChild(el("span", "trace-name", atom.kind));
            child.appendChild(el("span", "trace-sub", atom.paths.join(", ") || "no path"));
            child.setAttribute("aria-label", `${atom.kind} ${status(atom.status)} paths ${atom.paths.join(", ") || "none"}`);
            rail.appendChild(child);
        });
    });
    const rows = [
        ["status", `${glyph(operation.status)} ${status(operation.status)}`],
        ["source", operation.source],
        ["started", hlc(operation.started_at)],
        ["finished", operation.finished_at ? hlc(operation.finished_at) : "not finished"],
        ["undone by", operation.undone_by || "none"],
        ["undo of", operation.undo_of || "none"]
    ];
    if (path) {
        rows.unshift(["path filter", path]);
    }
    rows.forEach(([key, value]) => {
        const row = stateRow(key, value);
        const code = row.querySelector("code");
        if (code) {
            code.title = key === "started" ? date(operation.started_at) : key === "finished" && operation.finished_at ? date(operation.finished_at) : "";
        }
        detail.appendChild(row);
    });
    operation.stages.forEach((stage) => {
        const atoms = stage.atoms.filter((atom) => !path || atomMatchesPath(atom, path));
        if (!atoms.length) {
            return;
        }
        if (stage.failure) {
            detail.appendChild(el("p", "panel-caption", `[×] Whole stage ${stage.index}: ${stage.failure.message} [${stage.failure.code}]`));
        }
        atoms.forEach((atom) => appendAtom(detail, atom));
    });
    setText("trace-meta", `${atomCount} matching atom${atomCount === 1 ? "" : "s"} · ${stageCount} stage${stageCount === 1 ? "" : "s"}`);
}
function eventOperationID(event) {
    return event.kind === "workspace.operation" && isRecord(event.payload) && typeof event.payload.operation_id === "string" ? event.payload.operation_id : "";
}
function evidenceSection(title) {
    const section = el("section", "ref-group");
    section.appendChild(el("h3", "", title));
    return section;
}
function pathButton(path, select) {
    const active = state.editPath === path;
    const button = el("button", `rail-item${active ? " is-active" : ""}`, path);
    button.type = "button";
    button.dataset.path = path;
    button.title = path;
    button.setAttribute("aria-pressed", String(active));
    button.addEventListener("click", () => select(path));
    return button;
}
function operationButton(operation, select) {
    const button = el("button", "rail-item", `${operation.id} · seq ${operation.sequence}`);
    button.type = "button";
    button.dataset.operationId = operation.id;
    button.setAttribute("aria-pressed", String(operation.id === state.operationID));
    button.addEventListener("click", () => select(operation.id));
    return button;
}
export function appendEvidenceLinks(host, operation, selectPath, selectOperation, navigate) {
    const references = evidenceSection("References");
    if (!operation) {
        references.appendChild(el("p", "panel-caption", "Select an operation to inspect related paths."));
    }
    else {
        const related = operationPaths(operation).filter((path) => path !== state.editPath);
        related.forEach((path) => references.appendChild(pathButton(path, selectPath)));
        if (!related.length) {
            references.appendChild(el("p", "panel-caption", "No additional paths are recorded in this operation."));
        }
        if (operation.undo_of) {
            const original = state.operations.value.find((item) => item.id === operation.undo_of) || null;
            references.appendChild(original ? operationButton(original, selectOperation) : el("p", "panel-caption", `Original operation ${operation.undo_of} is outside loaded history.`));
        }
    }
    host.appendChild(references);
    const incoming = evidenceSection("Referenced-by");
    const operationID = operation?.id || "";
    const operations = operation ? state.operations.value.filter((item) => item.id !== operationID && (item.undo_of === operationID || item.id === operation.undone_by)) : [];
    operations.forEach((item) => incoming.appendChild(operationButton(item, selectOperation)));
    if (operation && !operations.length) {
        incoming.appendChild(el("p", "panel-caption", "No loaded undo operations reference this operation."));
    }
    const events = operation ? state.events.value.filter((event) => eventOperationID(event) === operation.id) : [];
    if (state.events.status !== "loaded" && state.events.status !== "stale") {
        incoming.appendChild(el("p", "panel-caption", "Session references unavailable."));
    }
    else {
        if (state.events.status === "stale") {
            incoming.appendChild(el("p", "panel-caption", "Loaded Session references are stale."));
        }
        if (!events.length) {
            incoming.appendChild(el("p", "panel-caption", operation ? "No loaded Session events reference this operation." : "Select an operation to inspect Session references."));
        }
        events.forEach((event) => {
            const session = state.sessions.value.find((item) => item.id === event.session_id);
            const button = el("button", "rail-item", `${session?.title || event.session_id} · ${event.session_id} · turn ${event.turn_id || "unavailable"} · seq ${event.seq}`);
            button.type = "button";
            button.dataset.sessionId = event.session_id;
            button.dataset.seq = String(event.seq);
            button.disabled = !navigate;
            button.title = navigate ? `Open ${event.session_id} at sequence ${event.seq}` : "Session navigation is not configured.";
            button.addEventListener("click", () => navigate?.(event.session_id, event.seq));
            incoming.appendChild(button);
        });
    }
    host.appendChild(incoming);
    const limits = evidenceSection("Evidence limits");
    limits.appendChild(el("p", "panel-caption", "Current contents: unavailable from recorded-operation evidence."));
    limits.appendChild(el("p", "panel-caption", "Historical bytes: unavailable as reconstructed file states."));
    limits.appendChild(el("p", "panel-caption", "Initial state: unavailable; no workspace baseline is recorded."));
    host.appendChild(limits);
}
