import { clear, el } from "./dom.js";
import { decodePayload } from "./decode_session.js";
import { evidenceRegion } from "./disclosure.js";
import { excerpt, id } from "./format.js";
import { selectedSession, state } from "./state.js";
function row(list, label, value) {
    const wrap = el("div");
    wrap.appendChild(el("dt", "", label));
    wrap.appendChild(el("dd", "mono", value));
    list.appendChild(wrap);
}
function fullEventText(event) {
    const payload = decodePayload(event.payload, event.kind);
    return payload.content || payload.message || payload.arguments || payload.operation_id || payload.name || event.kind;
}
function eventEvidence(event, summary) {
    const block = el("div", "evidence-block");
    block.appendChild(el("h4", "inspector-subhead", summary));
    block.appendChild(el("p", "evidence-preview", excerpt(fullEventText(event), 240)));
    const details = el("details", "evidence-disclosure");
    details.appendChild(el("summary", "", `Raw JSON for ${event.session_id} sequence ${event.seq} · ${summary}`));
    details.appendChild(evidenceRegion(JSON.stringify(event.payload, null, 2) || "null", `Raw JSON for ${event.session_id} sequence ${event.seq}`));
    block.appendChild(details);
    return block;
}
function grepMatch(match) {
    const item = el("li");
    item.appendChild(eventEvidence(match.event, `seq ${match.event.seq} · ${id(match.event.id, 12)} · ${excerpt(match.excerpt, 80)}`));
    return item;
}
export function renderInspector() {
    const host = document.getElementById("inspector-body");
    if (!host) {
        return;
    }
    clear(host);
    const session = selectedSession();
    const list = el("dl", "inspector-list");
    row(list, "Selected session", session?.id || "none");
    row(list, "State", session?.state || "unavailable");
    row(list, "Next sequence", session ? String(session.next_seq) : "—");
    row(list, "Loaded range", state.events.value.length ? `@ ${state.eventWindow.firstSeq}–${state.eventWindow.lastSeq}` : "empty");
    row(list, "Project", session?.project_id || "none");
    row(list, "Workspace", session?.workspace_id || "none");
    row(list, "Cursor boundary", `@ seq ${state.cursor}`);
    const started = state.events.value.filter((event) => event.kind === "turn.started" && event.seq <= state.cursor).pop();
    if (started) {
        const payload = decodePayload(started.payload, started.kind);
        row(list, "Configuration revision", `${payload.configuration_id} / rev ${payload.configuration_revision}`);
        row(list, "Fixed send boundary", `@ seq ${payload.boundary_seq}`);
    }
    else {
        row(list, "Configuration revision", "no loaded turn");
    }
    host.appendChild(list);
    const selected = state.events.value.find((event) => event.seq === state.cursor);
    if (selected) {
        host.appendChild(el("h3", "inspector-subhead", `Selected evidence · seq ${selected.seq}`));
        host.appendChild(eventEvidence(selected, "Full selected event"));
    }
    host.appendChild(el("h3", "inspector-subhead", "Grep matches"));
    const matches = el("ul", "ref-list");
    if (state.grep.status === "loading") {
        matches.appendChild(el("li", "panel-caption", "Searching…"));
    }
    else if (state.grep.status === "failed") {
        matches.appendChild(el("li", "panel-caption", "Unavailable"));
    }
    else if (!state.grepQuery.trim()) {
        matches.appendChild(el("li", "panel-caption", "Enter query"));
    }
    else if (!state.grep.value.length) {
        matches.appendChild(el("li", "panel-caption", state.grep.status === "stale" ? "Stale matches" : "No matches"));
    }
    else {
        state.grep.value.forEach((match) => matches.appendChild(grepMatch(match)));
    }
    host.appendChild(matches);
    const selectedTurn = selected?.turn_id
        ? state.events.value.find((event) => event.turn_id === selected.turn_id && event.kind === "turn.started")
        : undefined;
    if (selectedTurn) {
        host.appendChild(el("h3", "inspector-subhead", "Delivery evidence"));
        const evidence = el("ul", "ref-list");
        state.events.value.filter((event) => event.turn_id === selectedTurn.turn_id && ["turn.sent", "turn.received", "turn.responded", "turn.failed"].includes(event.kind)).forEach((event) => {
            const payload = decodePayload(event.payload, event.kind);
            evidence.appendChild(el("li", "", `seq ${event.seq} · ${event.kind}${payload.code ? ` · ${payload.code}` : ""}${payload.message ? ` · ${excerpt(payload.message, 120)}` : ""}`));
        });
        host.appendChild(evidence);
    }
}
