import { state } from "./state.js";
export function isVisible(target) {
    return !!target && target.isConnected && !target.closest("[hidden]") && target.getAttribute("aria-hidden") !== "true";
}
export function capture() {
    const active = document.activeElement;
    return active instanceof HTMLElement && isVisible(active) && active !== document.body ? active : null;
}
export function heading(section) {
    const page = document.querySelector(`[data-page="${section}"]`);
    const target = page?.querySelector("h1") || null;
    if (target) {
        target.tabIndex = -1;
    }
    return target;
}
export function restore(invoker) {
    if (isVisible(invoker) && !invoker.hasAttribute("disabled") && !invoker.matches(":disabled")) {
        invoker.focus();
        return;
    }
    const page = document.querySelector(".page:not([hidden])");
    const fallback = page?.querySelector("h1") || document.getElementById("app");
    if (fallback instanceof HTMLElement) {
        if (fallback.tagName !== "H1") {
            fallback.tabIndex = -1;
        }
        fallback.focus();
    }
}
export function byData(selector, key, value) {
    const nodes = Array.from(document.querySelectorAll(selector));
    return nodes.find((node) => node.dataset[key] === value) || null;
}
export function byID(id) {
    const node = document.getElementById(id);
    return node instanceof HTMLElement && isVisible(node) ? node : null;
}
function detailKey(details) {
    return details.id || (details.dataset.revision ? `revision:${details.dataset.revision}` : details.querySelector("summary")?.textContent || "details");
}
function scrollKey(element) {
    return element.id || element.className || element.tagName;
}
function nodePath(node) {
    const path = [];
    let current = node;
    while (current && current !== document.body) {
        const parent = current.parentNode;
        if (!parent) {
            return [];
        }
        path.unshift(Array.prototype.indexOf.call(parent.childNodes, current));
        current = parent;
    }
    return current === document.body ? path : [];
}
function nodeFromPath(path) {
    let node = document.body;
    for (const index of path) {
        const child = node.childNodes[index];
        if (!child) {
            return null;
        }
        node = child;
    }
    return node;
}
export function renderPreservingFocus(draw) {
    const active = document.activeElement;
    const hadActive = active instanceof HTMLElement && active !== document.body;
    const seq = active instanceof HTMLElement ? active.dataset.seq : undefined;
    const path = active instanceof HTMLElement ? active.dataset.path : undefined;
    const pathScope = active instanceof HTMLElement && active.closest("#ws-tree") ? "#ws-tree button[data-path]" : active instanceof HTMLElement && active.closest("#ws-operations") ? "#ws-operations button[data-path]" : "button[data-path]";
    const operationID = active instanceof HTMLElement ? active.dataset.operationId : undefined;
    const workspaceID = active instanceof HTMLElement ? active.dataset.workspaceId : undefined;
    const sessionID = active instanceof HTMLElement ? active.dataset.sessionId : undefined;
    const projectID = active instanceof HTMLElement ? active.dataset.projectId : undefined;
    const configurationID = active instanceof HTMLElement ? active.dataset.configurationId : undefined;
    const viewTarget = active instanceof HTMLElement ? active.dataset.viewTarget : undefined;
    const drawerClose = active instanceof HTMLElement ? active.dataset.drawerClose : undefined;
    const id = active instanceof HTMLElement ? active.id : "";
    const activeDetails = active instanceof HTMLElement && active.tagName === "SUMMARY" ? active.closest("details") : null;
    let summaryFocus = null;
    if (activeDetails) {
        const key = detailKey(activeDetails);
        let index = 0;
        for (const details of Array.from(document.querySelectorAll(".page:not([hidden]) details"))) {
            if (details === activeDetails) {
                break;
            }
            if (detailKey(details) === key) {
                index += 1;
            }
        }
        summaryFocus = { key, index };
    }
    const openDetails = Array.from(document.querySelectorAll(".page:not([hidden]) details[open]")).map(detailKey);
    const scrollSelector = ".tape-scroll, .dialogue-list, .lineage, .code-scroll, .trace-body, .term-body, .tree-body, .panel-body";
    const scrollCounts = new Map();
    const scrollPositions = Array.from(document.querySelectorAll(`.page:not([hidden]) ${scrollSelector}`)).map((element) => {
        const key = scrollKey(element);
        const index = scrollCounts.get(key) || 0;
        scrollCounts.set(key, index + 1);
        return { key, index, top: element.scrollTop, left: element.scrollLeft };
    });
    const selection = window.getSelection();
    const selectionRange = selection && selection.rangeCount > 0 && !selection.isCollapsed ? selection.getRangeAt(0) : null;
    const selectionStart = selectionRange ? nodePath(selectionRange.startContainer) : null;
    const selectionEnd = selectionRange ? nodePath(selectionRange.endContainer) : null;
    const selectionStartOffset = selectionRange?.startOffset ?? 0;
    const selectionEndOffset = selectionRange?.endOffset ?? 0;
    const textSelection = selectionStart && selectionEnd && selectionStart.length > 0 && selectionEnd.length > 0;
    draw();
    const remainingDetails = new Map();
    openDetails.forEach((key) => remainingDetails.set(key, (remainingDetails.get(key) || 0) + 1));
    document.querySelectorAll(".page:not([hidden]) details").forEach((details) => {
        const key = detailKey(details);
        const remaining = remainingDetails.get(key) || 0;
        if (remaining > 0) {
            details.open = true;
            remainingDetails.set(key, remaining - 1);
        }
    });
    const restoredCounts = new Map();
    document.querySelectorAll(`.page:not([hidden]) ${scrollSelector}`).forEach((element) => {
        const key = scrollKey(element);
        const index = restoredCounts.get(key) || 0;
        restoredCounts.set(key, index + 1);
        const saved = scrollPositions.find((entry) => entry.key === key && entry.index === index);
        if (saved) {
            element.scrollTop = saved.top;
            element.scrollLeft = saved.left;
        }
    });
    if (textSelection && selectionStart && selectionEnd) {
        const start = nodeFromPath(selectionStart);
        const end = nodeFromPath(selectionEnd);
        if (start && end && document.contains(start) && document.contains(end)) {
            try {
                const restoredRange = document.createRange();
                restoredRange.setStart(start, Math.min(selectionStartOffset, start.textContent?.length || 0));
                restoredRange.setEnd(end, Math.min(selectionEndOffset, end.textContent?.length || 0));
                const current = window.getSelection();
                current?.removeAllRanges();
                current?.addRange(restoredRange);
            }
            catch { }
        }
    }
    let target = null;
    if (seq) {
        target = byData("#tape-body tr, #cursor-track button, #grep-inline button, #ws-operations button", "seq", seq);
    }
    else if (path) {
        target = byData(pathScope, "path", path);
    }
    else if (operationID) {
        target = byData("#ws-operations button", "operationId", operationID);
    }
    else if (workspaceID) {
        target = byData("#ws-list button", "workspaceId", workspaceID);
    }
    else if (sessionID) {
        target = byData("#session-list button, #ws-operations button", "sessionId", sessionID);
    }
    else if (projectID) {
        target = byData("#project-list button", "projectId", projectID);
    }
    else if (configurationID) {
        target = byData("#cfg-list button", "configurationId", configurationID);
    }
    else if (viewTarget) {
        target = document.querySelector(`[data-view-target="${viewTarget}"]`);
    }
    else if (drawerClose) {
        target = document.querySelector(`[data-drawer-close="${drawerClose}"]`);
    }
    else if (id) {
        target = byID(id);
    }
    if (!target && summaryFocus) {
        let index = 0;
        for (const details of Array.from(document.querySelectorAll(".page:not([hidden]) details"))) {
            if (detailKey(details) === summaryFocus.key) {
                if (index === summaryFocus.index) {
                    target = details.querySelector("summary");
                    break;
                }
                index += 1;
            }
        }
    }
    if (target && isVisible(target) && !target.matches(":disabled")) {
        target.focus();
    }
    else if (hadActive) {
        const fallback = byID(id) || heading(state.section);
        if (fallback && isVisible(fallback)) {
            fallback.focus();
        }
    }
}
export function wireEditDrawer() {
    const toggle = document.getElementById("ws-files-toggle");
    const panel = document.getElementById("ws-files-panel");
    const shell = document.querySelector(".app-shell");
    if (!(toggle instanceof HTMLButtonElement) || !(panel instanceof HTMLElement) || !shell) {
        return;
    }
    const media = window.matchMedia("(max-width: 900px) and (orientation: portrait)");
    let returnFocus = toggle;
    const sync = () => {
        const open = media.matches && panel.classList.contains("is-open");
        const otherOpen = !!document.querySelector(".drawer-panel.is-open:not(#ws-files-panel)");
        if (!media.matches) {
            panel.classList.remove("is-open");
        }
        toggle.setAttribute("aria-expanded", String(open));
        panel.setAttribute("aria-hidden", String(media.matches && !open));
        panel.toggleAttribute("inert", media.matches && !open);
        if (open) {
            panel.setAttribute("role", "dialog");
            panel.setAttribute("aria-modal", "true");
        }
        else {
            panel.removeAttribute("role");
            panel.removeAttribute("aria-modal");
        }
        shell.classList.toggle("has-drawer-open", panel.classList.contains("is-open") || otherOpen);
        if (media.matches && !open && panel.contains(document.activeElement)) {
            toggle.focus();
        }
    };
    const close = () => {
        if (!panel.classList.contains("is-open")) {
            return;
        }
        panel.classList.remove("is-open");
        if (returnFocus && isVisible(returnFocus)) {
            returnFocus.focus();
        }
        sync();
    };
    toggle.addEventListener("click", () => {
        if (!media.matches) {
            sync();
            return;
        }
        returnFocus = toggle;
        panel.classList.toggle("is-open");
        sync();
        if (panel.classList.contains("is-open")) {
            panel.querySelector('[data-drawer-close="ws-files"]')?.focus();
        }
    });
    document.querySelector('[data-drawer-close="ws-files"]')?.addEventListener("click", close);
    document.querySelector("[data-drawer-scrim]")?.addEventListener("click", close);
    document.addEventListener("keydown", (event) => {
        if (!panel.classList.contains("is-open")) {
            return;
        }
        if (document.querySelector("dialog[open]")) {
            return;
        }
        if (event.key === "Escape") {
            event.preventDefault();
            close();
            return;
        }
        if (event.key !== "Tab") {
            return;
        }
        const nodes = Array.from(panel.querySelectorAll('button:not(:disabled), a[href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])')).filter((node) => isVisible(node) && !node.closest('[aria-hidden="true"]'));
        const first = nodes[0];
        const last = nodes[nodes.length - 1];
        if (!first || !last) {
            event.preventDefault();
            panel.focus();
        }
        else if (event.shiftKey && (document.activeElement === first || !panel.contains(document.activeElement))) {
            event.preventDefault();
            last.focus();
        }
        else if (!event.shiftKey && document.activeElement === last) {
            event.preventDefault();
            first.focus();
        }
    });
    window.addEventListener("hashchange", () => {
        if (panel.classList.contains("is-open")) {
            close();
        }
    });
    media.addEventListener("change", sync);
    sync();
}
