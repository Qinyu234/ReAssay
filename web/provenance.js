import { state } from "./state.js";
import { make } from "./dom.js";
export function renderProvenance() {
  const body = document.querySelector("#inspector-body");
  const event = state.brief.events[state.selectedEvent];
  const atomID = state.focusedAtom || event?.atomIds[0];
  const provenance = state.brief.provenance.find((item) => item.atomId === atomID);
  if (!provenance) {
    body.replaceChildren(make("p", "context-empty", "Select a session event with an atom to inspect its sources."));
    return;
  }
  const list = make("div", "provenance-list");
  const source = make("div", "chain-source");
  source.append(
    make("span", "source-label", provenance.sourceId),
    make("span", "source-path", provenance.path),
    make("span", "source-meta", `${provenance.lines} / digest ${provenance.digest}`),
  );
  const atom = make("div", "atom");
  atom.append(
    make("span", "atom-id", provenance.atomId),
    make("h3", "atom-title", provenance.title),
    make("p", "atom-meta", `${provenance.transform} / ${provenance.confidence} confidence`),
  );
  list.append(source, atom);
  body.replaceChildren(
    list,
    make("p", "inspector-note", "Each atom retains the source range and transformation that produced it."),
  );
}
