import { clear, el, setText } from "./dom.js";
import { appendEvidence } from "./disclosure.js";
import { loadLatest, loadOlder, selectCursor } from "./event_data.js";
import { byData, byID } from "./focus.js";
import { excerpt, hlc, id } from "./format.js";
import { selectedSession, state } from "./state.js";
import { renderLineage } from "./render_lineage.js";
import { decodePayload } from "./decode_session.js";
export function provenance(kind) {
    if (kind === "message.user" || kind === "note") {
        return "[U] user";
    }
    if (kind.startsWith("tool.") || kind === "workspace.operation") {
        return "[T] tool";
    }
    if (kind === "message.assistant" || kind.startsWith("turn.") || kind.startsWith("session.")) {
        return "[D] derived";
    }
    return "[R] retrieved";
}
export function delivery(event) {
    const payload = decodePayload(event.payload, event.kind);
    if (event.kind === "turn.failed") {
        if (payload.outcome === "delivery_unknown") {
            return `[?] delivery_unknown${payload.code ? ` · ${payload.code}` : ""}`;
        }
        return `[×] failed${payload.code ? ` · ${payload.code}` : ""}`;
    }
    if (event.kind === "turn.responded") {
        return "[✓✓] responded";
    }
    if (event.kind === "turn.received") {
        return "[✓] received";
    }
    if (event.kind === "turn.sent") {
        return "[·] handoff recorded";
    }
    if (payload.outcome === "delivery_unknown") {
        return "[?] delivery_unknown";
    }
    if (payload.outcome === "not_sent") {
        return "[·] not_sent";
    }
    if (payload.outcome === "failed") {
        return "[×] failed";
    }
    return "";
}
function eventText(event) {
    const payload = decodePayload(event.payload, event.kind);
    if (payload.content) {
        return payload.content;
    }
    if (event.kind === "turn.failed") {
        return payload.message || payload.code || event.kind;
    }
    if (event.kind === "tool.call") {
        return `${payload.name || "tool"} ${payload.arguments}`;
    }
    if (event.kind === "workspace.operation") {
        return payload.operation_id || event.kind;
    }
    return payload.code ? `${event.kind} · ${payload.code}` : event.kind;
}
export function renderCursor() {
    const events = state.events.value;
    const first = state.eventWindow.firstSeq;
    const last = state.eventWindow.lastSeq;
    setText("cursor-value", `@ seq ${state.cursor}`);
    setText("cursor-note", `${events.filter((event) => event.seq <= state.cursor).length} loaded`);
    const track = document.getElementById("cursor-track");
    if (!track) {
        return;
    }
    clear(track);
    const candidates = [first, Math.round(first + (last - first) / 4), Math.round(first + (last - first) / 2), Math.round(first + (last - first) * 3 / 4), last, state.cursor]
        .filter((value) => value > 0 && events.some((event) => event.seq === value));
    const ticks = Array.from(new Set(candidates)).sort((left, right) => left - right).slice(0, 9);
    ticks.forEach((value) => {
        const active = value === state.cursor;
        const tick = el("button", `cursor-tick${active ? " is-here" : ""}`);
        tick.type = "button";
        tick.textContent = String(value);
        tick.dataset.seq = String(value);
        tick.setAttribute("aria-pressed", String(active));
        tick.addEventListener("click", () => {
            selectCursor(value);
            byData("#cursor-track button", "seq", String(value))?.focus();
        });
        track.appendChild(tick);
    });
    if (!ticks.length) {
        track.appendChild(el("span", "cursor-tick", state.events.status === "idle" || state.events.status === "loading" ? "…" : "0"));
    }
}
function emptyTapeMessage() {
    if (state.events.status === "idle" || state.events.status === "failed") {
        return "Unavailable";
    }
    if (state.events.status === "loading") {
        return "Loading…";
    }
    if (state.events.status === "stale") {
        return "Stale events";
    }
    return "No events";
}
export function renderTape() {
    const body = document.getElementById("tape-body");
    const foot = document.getElementById("tape-foot");
    if (!body || !foot) {
        return;
    }
    clear(body);
    clear(foot);
    const filtering = state.grepQuery.trim() !== "" && state.grep.status === "loaded";
    const matches = new Set(state.grep.value.map((match) => match.event.seq));
    const visible = filtering ? state.events.value.filter((event) => matches.has(event.seq)) : state.events.value;
    if (!visible.length) {
        const row = el("tr");
        const cell = el("td", "panel-caption", filtering ? "No matches" : emptyTapeMessage());
        cell.colSpan = 7;
        row.appendChild(cell);
        body.appendChild(row);
    }
    visible.forEach((event) => {
        const active = event.seq === state.cursor;
        const matched = filtering && matches.has(event.seq);
        const summary = excerpt(eventText(event), 120);
        const row = el("tr", `${active ? "is-current" : ""}${matched ? " is-match" : ""}`);
        row.tabIndex = active || (!visible.some((item) => item.seq === state.cursor) && event === visible[0]) ? 0 : -1;
        row.dataset.seq = String(event.seq);
        row.dataset.match = String(matched);
        if (active) {
            row.setAttribute("aria-current", "true");
        }
        row.setAttribute("aria-label", `Sequence ${event.seq}, ${event.kind}, ${summary}${active ? ", current cursor" : ""}${matched ? ", grep match" : ""}`);
        const values = [event.seq, provenance(event.kind), event.kind, summary, hlc(event.timestamp), event.turn_id ? id(event.turn_id, 10) : "—", active ? "▸" : matched ? "◆" : ""];
        values.forEach((value, index) => {
            const cell = el("td", index === 0 || index === 4 || index === 5 || index === 6 ? "mono" : "");
            cell.textContent = String(value);
            if (index === 4) {
                cell.title = JSON.stringify(event.timestamp);
            }
            if (index === 5 && event.turn_id) {
                cell.title = event.turn_id;
            }
            row.appendChild(cell);
        });
        const select = () => {
            selectCursor(event.seq);
            byData("#tape-body tr", "seq", String(event.seq))?.focus();
        };
        row.addEventListener("click", select);
        row.addEventListener("keydown", (event) => {
            if (event.key === "Enter" || event.key === " ") {
                event.preventDefault();
                select();
                return;
            }
            const rows = Array.from(document.querySelectorAll("#tape-body tr[data-seq]"));
            const position = rows.indexOf(row);
            let next = -1;
            if (event.key === "ArrowDown") {
                next = Math.min(rows.length - 1, position + 1);
            }
            else if (event.key === "ArrowUp") {
                next = Math.max(0, position - 1);
            }
            else if (event.key === "Home") {
                next = 0;
            }
            else if (event.key === "End") {
                next = rows.length - 1;
            }
            if (next >= 0 && rows[next]) {
                event.preventDefault();
                rows.forEach((candidate) => { candidate.tabIndex = -1; });
                rows[next].tabIndex = 0;
                rows[next].focus();
            }
        });
        body.appendChild(row);
    });
    const window = state.eventWindow;
    const range = visible.length ? `@ ${window.firstSeq}–${window.lastSeq}` : "No events";
    const footer = el("span", "", `${range} · next ${window.nextSeq}`);
    footer.title = `High-water ${window.highWaterSeq}`;
    foot.appendChild(footer);
    if (window.hasNewer) {
        foot.appendChild(el("span", "badge badge-quiet", "newer"));
    }
    if (window.hasOlder) {
        const capped = state.events.value.length >= 300 && state.cursor === window.lastSeq;
        const older = el("button", "btn btn-quiet", "Older");
        older.type = "button";
        older.id = "tape-older";
        older.disabled = window.loadingOlder || capped;
        older.setAttribute("aria-label", window.loadingOlder ? "Loading older range" : "Load older range");
        older.title = window.loadingOlder ? "Loading older range…" : capped ? "Window capped; move the cursor toward the first row." : "Load older range";
        older.addEventListener("click", () => void loadOlder().then(() => byID("tape-older")?.focus()));
        foot.appendChild(older);
    }
    const sessionReady = !!selectedSession() && state.sessionSelection.result.status === "loaded";
    const latest = el("button", "btn btn-quiet", "Latest");
    latest.type = "button";
    latest.id = "tape-latest";
    latest.disabled = !sessionReady || state.events.status === "loading";
    latest.setAttribute("aria-label", sessionReady ? "Jump to latest range" : "No session selected");
    latest.title = sessionReady ? "Jump to latest range" : "Select a session before loading the latest range";
    latest.addEventListener("click", () => void loadLatest().then(() => byID("tape-latest")?.focus()));
    foot.appendChild(latest);
}
export function renderDialogue() {
    const host = document.getElementById("dialogue-list");
    if (!host) {
        return;
    }
    clear(host);
    const groups = [];
    state.events.value.forEach((event) => {
        const key = event.turn_id || `event-${event.seq}`;
        const last = groups[groups.length - 1];
        if (!last || last.turnID !== key) {
            groups.push({ turnID: key, events: [event] });
        }
        else {
            last.events.push(event);
        }
    });
    const cursorEvent = state.events.value.find((event) => event.seq === state.cursor) || null;
    groups.forEach((group) => {
        const current = !!cursorEvent && (group.turnID === cursorEvent.turn_id || (!cursorEvent.turn_id && group.events.includes(cursorEvent)));
        const card = el("article", `turn-card${current ? " is-current" : ""}`);
        if (current) {
            card.setAttribute("aria-current", "true");
        }
        const head = el("div", "turn-head");
        if (current) {
            head.appendChild(el("span", "badge badge-quiet", "▸ current"));
        }
        const hasTurn = !group.turnID.startsWith("event-");
        head.appendChild(el("span", "mono", hasTurn ? `turn ${id(group.turnID, 14)}` : "no turn"));
        const started = group.events.find((event) => event.kind === "turn.started");
        const boundary = started ? decodePayload(started.payload, started.kind).boundary_seq : 0;
        if (hasTurn) {
            head.appendChild(el("span", "mono", boundary ? `@ seq ${boundary}` : "no boundary"));
        }
        const failed = group.events.find((event) => event.kind === "turn.failed");
        const terminal = failed || group.events.find((event) => event.kind === "turn.responded") || group.events.find((event) => event.kind === "turn.received");
        const mark = terminal ? delivery(terminal) : "";
        if (mark) {
            head.appendChild(el("span", mark.startsWith("[×]") ? "chip chip-danger" : mark.startsWith("[?]") ? "chip chip-warn" : mark.startsWith("[✓]") ? "chip chip-ok" : "chip chip-quiet", mark));
        }
        card.appendChild(head);
        group.events.forEach((event) => {
            const who = event.kind === "message.user" ? "User" : event.kind === "message.assistant" ? "Assistant" : event.kind.startsWith("tool.") ? "Tool" : "Record";
            card.appendChild(el("p", "turn-who", `${who} · seq ${event.seq}`));
            appendEvidence(card, eventText(event));
        });
        host.appendChild(card);
    });
    if (!groups.length) {
        host.appendChild(el("article", "turn-card is-empty", emptyTapeMessage()));
    }
}
export function renderBriefViews(view) {
    renderCursor();
    renderTape();
    renderDialogue();
    renderLineage();
    const tape = document.querySelector('[data-view="tape"]');
    const dialogue = document.querySelector('[data-view="dialogue"]');
    const lineage = document.querySelector('[data-view="lineage"]');
    if (tape) {
        tape.hidden = view !== "tape";
    }
    if (dialogue) {
        dialogue.hidden = view !== "dialogue";
    }
    if (lineage) {
        lineage.hidden = view !== "lineage";
    }
    if (view !== "tape") {
        clear(document.getElementById("tape-body"));
    }
    if (view !== "dialogue") {
        clear(document.getElementById("dialogue-list"));
    }
    if (view !== "lineage") {
        clear(document.getElementById("lineage-list"));
    }
}
