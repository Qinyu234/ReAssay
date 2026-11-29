import { el } from "./dom.js";
import { excerpt } from "./format.js";
import type { JsonValue } from "./globals.js";

export function evidenceRegion(value: string, label: string): HTMLElement {
  const region = el("pre", "evidence-full code-scroll mono", value);
  region.tabIndex = 0;
  region.setAttribute("role", "region");
  region.setAttribute("aria-label", label);
  return region;
}

export function appendEvidence(host: HTMLElement, value: string, label = "Show full evidence", limit = 320): void {
  host.appendChild(el("p", "evidence-preview", excerpt(value, limit)));
  if (value.length <= limit) {
    return;
  }
  const details = el("details", "evidence-disclosure");
  details.appendChild(el("summary", "", label));
  details.appendChild(evidenceRegion(value, label));
  host.appendChild(details);
}

export function appendRaw(host: HTMLElement, value: JsonValue): void {
  const details = el("details", "evidence-disclosure");
  details.appendChild(el("summary", "", "Show raw JSON"));
  details.appendChild(evidenceRegion(JSON.stringify(value, null, 2) || "null", "Raw JSON evidence"));
  host.appendChild(details);
}
