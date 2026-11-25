import { state } from "./state.js";
import { clear, escapeHTML, make, select } from "./dom.js";
export function renderAssay() {
  if (!state.assay) return;
  const config = state.assay.configuration;
  const container = select("#configuration");
  container.innerHTML = `
<div class="config-head">
<div><h2 class="config-name">${escapeHTML(config.name)}</h2>
<p class="config-sub">${escapeHTML(config.id)} / revision ${config.revision}</p></div>
<div class="fingerprint"><span class="fingerprint-label">Fingerprint</span>${escapeHTML(config.fingerprint)}</div>
</div>
<dl class="config-grid">
<div><dt>Provider</dt><dd>${escapeHTML(config.provider)}</dd></div>
<div><dt>Model</dt><dd>${escapeHTML(config.model)}</dd></div>
<div><dt>Persona</dt><dd>${escapeHTML(config.persona)}</dd></div>
</dl>
<ul class="instructions">${config.instructions
  .map((instruction) => `<li>${escapeHTML(instruction)}</li>`)
  .join("")}</ul>`;
  const permissions = select("#permission-list");
  clear(permissions);
  for (const permission of state.assay.permissions) {
    const row = make("div", "permission-row");
    const name = make("div", "permission-name", permission.name);
    name.append(make("span", "permission-scope", `${permission.id} / ${permission.scope}`));
    row.append(name, make("span", "permission-effect", permission.effect), make("span", "lock-state", ""));
    row.lastElementChild.append(make("span", "lock-glyph"), make("span", "", permission.locked ? "locked" : "open"));
    row.children[1].dataset.effect = permission.effect;
    permissions.append(row);
  }
  select("#lock-state").textContent = `Locked by ${state.assay.lockedBy}`;
  select("#configuration-state").textContent = `${state.assay.versions.length} immutable versions`;
  select("#compare-versions").textContent = state.versionComparison ? "Hide comparison" : "Compare versions";
  const comparison = select("#version-comparison");
  const selected = state.assay.versions.find((version) => version.revision === state.selectedVersion);
  const current = state.assay.versions.find((version) => version.current);
  if (state.versionComparison && selected && current && selected.revision !== current.revision) {
    comparison.innerHTML = `<strong>Revision ${current.revision} compared with ${selected.revision}</strong><br>` +
      `${escapeHTML(current.changes.join(" / "))}. Earlier fingerprint ${escapeHTML(selected.fingerprint)}.`;
    comparison.hidden = false;
  } else comparison.hidden = true;
}
