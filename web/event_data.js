import { asApiError, localError, request } from "./api.js";
import { decodeSession, decodeSessionView } from "./decode_session.js";
import { confirm } from "./dialogs.js";
import { cancelGrep, configureGrep, loadGrep, renderGrepInline } from "./grep.js";
import { renderPreservingFocus } from "./focus.js";
import { setRoute } from "./router.js";
import { clearError, failed, handleError, loaded, loading, noteReconnect, state } from "./state.js";
const EVENT_LIMIT = 100;
const MAX_EVENTS = 300;
let render = () => undefined;
let pollPending = false;
export function configureEventData(draw) {
    render = draw;
    configureGrep(draw);
}
function summary(id) {
    return state.sessions.value.find((session) => session.id === id) || null;
}
function current(generation, id) {
    return state.sessionSelection.requestedID === id && state.sessionSelection.generation === generation;
}
function resetSessionScroll() {
    document.querySelectorAll("#inspector-body, .tape-scroll, .dialogue-list, .lineage").forEach((node) => {
        node.scrollTop = 0;
        node.scrollLeft = 0;
    });
}
function replaceSession(session) {
    const index = state.sessions.value.findIndex((item) => item.id === session.id);
    if (index >= 0) {
        state.sessions.value[index] = session;
    }
}
function validate(view, id, after) {
    if (view.session.id !== id || view.events.length > EVENT_LIMIT) {
        throw localError("invalid_response", "The server returned a mismatched session range.");
    }
    let expected = after + 1;
    for (const event of view.events) {
        if (event.session_id !== id || event.seq !== expected || event.seq >= view.session.next_seq) {
            throw localError("invalid_response", "The server returned a non-contiguous session range.");
        }
        expected += 1;
    }
}
function trimOlder(events, cursor) {
    if (events.length <= MAX_EVENTS) {
        return events;
    }
    const cursorIndex = events.findIndex((event) => event.seq === cursor);
    if (cursorIndex < 0) {
        return events.slice(-MAX_EVENTS);
    }
    const start = Math.max(0, cursorIndex + 1 - MAX_EVENTS);
    return events.slice(start, start + MAX_EVENTS);
}
function commit(view, mode, previousCursor) {
    state.sessionSelection.result = loaded(view.session);
    replaceSession(view.session);
    const window = state.eventWindow;
    const fetchedLast = view.events[view.events.length - 1]?.seq || 0;
    window.nextSeq = view.session.next_seq;
    window.highWaterSeq = Math.max(window.highWaterSeq, fetchedLast);
    if (mode === "poll") {
        state.events = loaded(state.events.value);
        window.hasNewer = Math.max(window.highWaterSeq, window.nextSeq - 1) > window.lastSeq;
        return;
    }
    let events;
    if (mode === "older") {
        const merged = new Map();
        state.events.value.concat(view.events).forEach((event) => merged.set(event.seq, event));
        events = trimOlder(Array.from(merged.values()).sort((left, right) => left.seq - right.seq), previousCursor);
    }
    else {
        events = view.events.slice().sort((left, right) => left.seq - right.seq);
    }
    state.events = loaded(events);
    window.firstSeq = events[0]?.seq || view.session.next_seq;
    window.lastSeq = events[events.length - 1]?.seq || 0;
    window.hasOlder = window.firstSeq > 1;
    window.hasNewer = Math.max(window.highWaterSeq, window.nextSeq - 1) > window.lastSeq;
    if (mode === "latest") {
        state.cursor = window.lastSeq;
    }
    else if (mode === "newest" && !events.some((event) => event.seq === previousCursor)) {
        state.cursor = window.lastSeq;
    }
}
async function loadRange(id, generation, mode, quiet) {
    const polling = quiet && mode === "poll";
    if (polling && pollPending) {
        return state.events;
    }
    const requestGeneration = ++state.eventRequestGeneration;
    const active = () => current(generation, id) && requestGeneration === state.eventRequestGeneration;
    const previous = state.events;
    const previousCursor = state.cursor;
    const previousSession = state.sessionSelection.result.value;
    const previousWindow = { ...state.eventWindow };
    if (polling) {
        pollPending = true;
    }
    else {
        state.events = loading(previous.value);
        if (mode === "older") {
            state.eventWindow.loadingOlder = true;
        }
        render();
    }
    try {
        let after = 0;
        if (mode === "newest" || mode === "latest") {
            let next = summary(id)?.next_seq || state.sessionSelection.result.value?.next_seq || 0;
            if (!next) {
                const session = await request(`/api/sessions/${encodeURIComponent(id)}`, {}, decodeSession);
                if (!active()) {
                    return state.events;
                }
                next = session.next_seq;
            }
            after = Math.max(0, next - 1 - EVENT_LIMIT);
        }
        else if (mode === "poll") {
            after = state.eventWindow.highWaterSeq;
        }
        else {
            after = Math.max(0, state.eventWindow.firstSeq - 1 - EVENT_LIMIT);
        }
        const view = await request(`/api/sessions/${encodeURIComponent(id)}/events?after=${after}&limit=${EVENT_LIMIT}`, {}, decodeSessionView);
        if (!active()) {
            return state.events;
        }
        validate(view, id, after);
        commit(view, mode, previousCursor);
        if (!quiet) {
            clearError();
        }
        const window = state.eventWindow;
        const changed = !polling || previous.status !== "loaded" || previousWindow.nextSeq !== window.nextSeq || previousWindow.highWaterSeq !== window.highWaterSeq ||
            previousWindow.hasNewer !== window.hasNewer || JSON.stringify(previousSession) !== JSON.stringify(view.session);
        if (changed) {
            renderPreservingFocus(render);
        }
        return state.events;
    }
    catch (cause) {
        if (!active()) {
            return state.events;
        }
        const error = asApiError(cause);
        const result = failed(previous, error);
        const statusChanged = previous.status !== result.status;
        state.events = result;
        if (mode === "newest" || mode === "latest") {
            state.sessionSelection.result = failed(state.sessionSelection.result, error);
        }
        if (!quiet || error.status === 401 || error.code === "unauthorized") {
            handleError(error);
        }
        else {
            noteReconnect(error);
        }
        if (!polling || statusChanged) {
            renderPreservingFocus(render);
        }
        return state.events;
    }
    finally {
        if (polling) {
            pollPending = false;
        }
        if (active()) {
            state.eventWindow.loadingOlder = false;
        }
    }
}
async function guardSelection(id) {
    if (!id)
        return false;
    if (id === state.sessionSelection.requestedID)
        return true;
    if (state.busy)
        return false;
    const message = document.getElementById("composer-message");
    const hasDraft = (message instanceof HTMLTextAreaElement && message.value.trim() !== "") || !!state.draft?.content.trim();
    if (hasDraft && !await confirm("Discard draft?", "Switching sessions discards the current unsent message.", "Switch session"))
        return false;
    return !state.busy;
}
export async function requestSessionSelection(id, push = true) {
    if (!await guardSelection(id))
        return false;
    await selectSession(id, push, false, true);
    return state.sessionSelection.requestedID === id;
}
export async function selectSession(id, push = false, force = false, trusted = false) {
    const slot = state.sessionSelection;
    const accepted = id ? trusted || await guardSelection(id) : !state.busy;
    if (!accepted) {
        if (state.route.section === "brief") {
            setRoute("brief", slot.requestedID || "", false);
        }
        return slot.result;
    }
    if (!id) {
        cancelGrep();
        slot.generation += 1;
        state.eventRequestGeneration += 1;
        slot.requestedID = null;
        slot.result = loaded(null);
        state.events = loaded([]);
        state.grep = loaded([]);
        state.grepQuery = "";
        state.cursor = 0;
        state.draft = null;
        state.eventWindow = { firstSeq: 0, lastSeq: 0, nextSeq: 1, highWaterSeq: 0, limit: EVENT_LIMIT, hasOlder: false, hasNewer: false, loadingOlder: false };
        if (push || state.route.section === "brief") {
            setRoute("brief", "", push);
        }
        render();
        renderGrepInline();
        return slot.result;
    }
    if (slot.requestedID === id && !force && (slot.result.status === "loaded" || slot.result.status === "loading")) {
        if (push || state.route.section === "brief") {
            setRoute("brief", id, push);
        }
        return slot.result;
    }
    cancelGrep();
    const changed = slot.requestedID !== id;
    const previousStatus = slot.result.status;
    const generation = ++slot.generation;
    slot.requestedID = id;
    slot.result = loading(changed ? null : slot.result.value);
    if (changed) {
        resetSessionScroll();
        state.draft = null;
        state.grep = loaded([]);
        state.grepQuery = "";
        state.cursor = 0;
        state.events = loading([]);
        state.eventWindow = { firstSeq: 0, lastSeq: 0, nextSeq: summary(id)?.next_seq || 1, highWaterSeq: 0, limit: EVENT_LIMIT, hasOlder: false, hasNewer: false, loadingOlder: false };
        const message = document.getElementById("composer-message");
        const grep = document.getElementById("grep-input");
        if (message instanceof HTMLTextAreaElement) {
            message.value = "";
        }
        if (grep instanceof HTMLInputElement) {
            grep.value = "";
        }
        clearError();
    }
    if (push || state.route.section === "brief") {
        setRoute("brief", id, push);
    }
    render();
    renderGrepInline();
    const mode = changed || previousStatus === "failed" ? "newest" : force ? "poll" : "newest";
    await loadRange(id, generation, mode, false);
    if (current(generation, id) && force && state.grepQuery) {
        await loadGrep(state.grepQuery, true);
    }
    return slot.result;
}
export function selectCursor(seq) {
    if (!state.events.value.some((event) => event.seq === seq)) {
        return;
    }
    state.cursor = seq;
    render();
}
export function loadOlder() {
    const id = state.sessionSelection.requestedID;
    const window = state.eventWindow;
    if (!id || !window.hasOlder || window.loadingOlder || (state.events.value.length >= MAX_EVENTS && state.cursor === window.lastSeq)) {
        return Promise.resolve(state.events);
    }
    return loadRange(id, state.sessionSelection.generation, "older", false);
}
export function loadLatest() {
    const id = state.sessionSelection.requestedID;
    return id ? loadRange(id, state.sessionSelection.generation, "latest", false) : Promise.resolve(state.events);
}
export function pollBrief() {
    const id = state.sessionSelection.requestedID;
    return id ? loadRange(id, state.sessionSelection.generation, "poll", true) : Promise.resolve(state.events);
}
