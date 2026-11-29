import { asApiError, localError, request } from "./api.js";
import { clear, el } from "./dom.js";
import { items } from "./decode.js";
import { decodeMatch } from "./decode_session.js";
import { excerpt } from "./format.js";
import { byData } from "./focus.js";
import { clearError, failed, handleError, loaded, loading, noteReconnect, state } from "./state.js";
let draw = () => undefined;
let timer = null;
export function configureGrep(render) {
    draw = render;
}
export function cancelGrep() {
    if (timer !== null) {
        window.clearTimeout(timer);
        timer = null;
    }
    state.grepRequestGeneration += 1;
}
function active(context) {
    return state.sessionSelection.requestedID === context.id && state.sessionSelection.generation === context.generation;
}
function grepCaption() {
    if (state.grep.status === "loading") {
        return "Searching…";
    }
    if (state.grep.status === "failed") {
        return "Unavailable";
    }
    const count = state.grep.value.length;
    return `${count} ${state.grep.status === "stale" ? "stale " : ""}${count === 1 ? "match" : "matches"}`;
}
export function renderGrepInline() {
    const query = state.grepQuery.trim();
    const status = document.getElementById("grep-status");
    if (status) {
        status.textContent = query ? grepCaption() : "";
        status.hidden = !query;
    }
    const tools = document.querySelector(".tape-tools");
    if (!tools) {
        return;
    }
    let host = document.getElementById("grep-inline");
    if (!(host instanceof HTMLElement)) {
        host = document.createElement("div");
        host.id = "grep-inline";
        host.className = "grep-inline";
        tools.insertBefore(host, tools.querySelector(".legend"));
    }
    clear(host);
    const hasMatches = query && (state.grep.status === "loaded" || state.grep.status === "stale") && state.grep.value.length > 0;
    host.hidden = !hasMatches;
    if (!hasMatches) {
        return;
    }
    const list = el("ul", "ref-list");
    state.grep.value.forEach((match) => {
        const available = state.events.value.some((event) => event.seq === match.event.seq);
        const button = el("button", "rail-item");
        button.type = "button";
        button.dataset.seq = String(match.event.seq);
        button.setAttribute("aria-label", `Sequence ${match.event.seq}, ${match.event.kind}, ${excerpt(match.excerpt, 80)}`);
        button.appendChild(el("span", "rail-name", `seq ${match.event.seq} · ${match.event.kind}`));
        button.appendChild(el("span", "rail-state", excerpt(match.excerpt, 80)));
        button.disabled = !available;
        button.title = available ? "Select matching event" : "Matching event is outside the loaded range";
        button.addEventListener("click", () => {
            if (available) {
                state.cursor = match.event.seq;
                draw();
                renderGrepInline();
                byData("#grep-inline button", "seq", String(match.event.seq))?.focus();
            }
        });
        const item = el("li");
        item.appendChild(button);
        list.appendChild(item);
    });
    host.appendChild(list);
}
async function execute(context, quiet) {
    if (!active(context)) {
        return state.grep;
    }
    const requestGeneration = ++state.grepRequestGeneration;
    state.grepQuery = context.query;
    if (context.query.length > 256) {
        const error = localError("invalid_input", "Grep queries must contain at most 256 characters.");
        state.grep = failed(state.grep, error);
        handleError(error);
        draw();
        renderGrepInline();
        return state.grep;
    }
    const previous = state.grep;
    state.grep = loading(previous.value);
    draw();
    renderGrepInline();
    try {
        const value = await request(`/api/sessions/${encodeURIComponent(context.id)}/grep?q=${encodeURIComponent(context.query)}&limit=100`, {}, (data) => items(data, decodeMatch));
        if (!active(context) || requestGeneration !== state.grepRequestGeneration) {
            return state.grep;
        }
        state.grep = loaded(value);
        if (!quiet) {
            clearError();
        }
        draw();
        renderGrepInline();
        return state.grep;
    }
    catch (cause) {
        if (!active(context) || requestGeneration !== state.grepRequestGeneration) {
            return state.grep;
        }
        const error = asApiError(cause);
        state.grep = failed(previous, error);
        if (!quiet || error.status === 401 || error.code === "unauthorized") {
            handleError(error);
        }
        else {
            noteReconnect(error);
        }
        draw();
        renderGrepInline();
        return state.grep;
    }
}
export function scheduleGrep(query) {
    cancelGrep();
    const id = state.sessionSelection.requestedID;
    const generation = state.sessionSelection.generation;
    state.grepQuery = query;
    if (!id || query.trim() === "") {
        state.grep = loaded([]);
        draw();
        renderGrepInline();
        return;
    }
    state.grep = loading(state.grep.value);
    draw();
    renderGrepInline();
    const context = { id, generation, query };
    timer = window.setTimeout(() => {
        timer = null;
        if (active(context)) {
            void execute(context, false);
        }
    }, 300);
}
export async function loadGrep(query, quiet = false) {
    cancelGrep();
    const id = state.sessionSelection.requestedID;
    state.grepQuery = query;
    if (!id || query.trim() === "") {
        state.grep = loaded([]);
        draw();
        renderGrepInline();
        return state.grep;
    }
    return execute({ id, generation: state.sessionSelection.generation, query }, quiet);
}
