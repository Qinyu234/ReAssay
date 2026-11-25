import { state } from "./state.js";
import { clear, make, select } from "./dom.js";
export function renderBrief() {
  if (!state.brief) return;
  const session = state.brief.sessions.find((item) => item.id === state.selectedSession) || state.brief.sessions[0];
  select("#session-name").textContent = session ? session.name : "Session";
  const events = session?.id === state.brief.sessions[0]?.id ? state.brief.events : [];
  const filtered = events
    .map((event, index) => ({ event, index }))
    .filter(({ event }) => {
      if (state.filter === "atom") return event.kind === "atom" || event.kind === "source" || event.atomIds.length > 0;
      if (state.filter === "permission") return event.kind === "permission";
      return true;
    });
  const log = select("#session-log");
  clear(log);
  for (const { event, index } of filtered) {
    const button = make("button", "event");
    button.type = "button";
    button.dataset.event = String(index);
    button.dataset.kind = event.kind;
    button.setAttribute("aria-pressed", String(index === state.selectedEvent));
    const body = make("div", "event-body");
    body.append(make("span", "event-message", event.message));
    const atoms = event.atomIds.length
      ? `${event.atomIds.length} atom${event.atomIds.length === 1 ? "" : "s"}`
      : "no atom";
    body.append(make("span", "event-actor", `${event.actor} / ${atoms}`));
    button.append(make("span", "event-time", event.at), make("span", "event-kind", event.kind), body);
    log.append(button);
  }
  if (!filtered.length) log.append(make("div", "empty", "This prototype exposes the active session log only."));
  select("#event-count").textContent = `${filtered.length} shown / ${events.length} entries`;
  select("#trace-source").disabled = !events.some((event) => event.atomIds.length);
  for (const button of document.querySelectorAll("[data-filter]"))
    button.setAttribute("aria-pressed", String(button.dataset.filter === state.filter));
}
export function traceLatest() {
  const latest = state.brief.events
    .map((event, index) => ({ event, index }))
    .reverse()
    .find(({ event }) => event.atomIds.length);
  if (!latest) return;
  state.selectedEvent = latest.index;
  state.focusedAtom = latest.event.atomIds[0];
  state.filter = "all";
  document.querySelector("#inspector-body").scrollTop = 0;
}
