import { clear, el, setText } from "./dom.js";
import { latestRevision, selectConfiguration, syncAssayDrawer } from "./assay_data.js";
import { appendEvidence, evidenceRegion } from "./disclosure.js";
import { date, id } from "./format.js";
import { renderPreservingFocus } from "./focus.js";
import { selectedConfiguration, state } from "./state.js";
let inspectedRevision = null;
function recordCaption(result) {
    if (result === "loading") {
        return "Loading…";
    }
    if (result === "stale") {
        return "Stale · showing last known records";
    }
    return result === "failed" ? "Unavailable · last known records may be incomplete" : "";
}
function selectionStatus() {
    const selection = state.configurationSelection.result.status;
    return selection === "idle" ? state.configurations.status : selection;
}
function renderConfigList() {
    const host = document.getElementById("cfg-list");
    if (!host) {
        return;
    }
    clear(host);
    const status = state.configurations.status;
    state.configurations.value.forEach((configuration) => {
        const active = configuration.id === state.configurationSelection.requestedID;
        const revision = latestRevision(configuration);
        const button = el("button", `config-item${active ? " is-selected" : ""}`);
        button.type = "button";
        button.dataset.configurationId = configuration.id;
        button.setAttribute("aria-current", active ? "true" : "false");
        button.setAttribute("aria-pressed", String(active));
        button.appendChild(el("span", "config-name", configuration.name));
        button.appendChild(el("span", "config-id", id(configuration.id, 16)));
        button.appendChild(el("span", "config-rev", `rev ${revision?.number || 0} · ${configuration.revisions.length} immutable`));
        button.title = configuration.id;
        button.addEventListener("click", () => void selectConfiguration(configuration.id, true));
        const item = el("li");
        item.appendChild(button);
        host.appendChild(item);
    });
    const caption = recordCaption(status) || (status === "loaded" && !state.configurations.value.length ? "No records" : "");
    if (caption) {
        host.appendChild(el("li", "panel-caption", caption));
    }
}
function revisionLine(label, value) {
    const row = el("span", "revision-line");
    row.appendChild(el("span", "", label));
    row.appendChild(el("code", "", value || "—"));
    return row;
}
function extensionEvidence(revision) {
    const row = el("div", "revision-line");
    row.appendChild(el("span", "", "extensions"));
    const values = el("div", "revision-value");
    const entries = Object.entries(revision.extensions);
    if (!entries.length) {
        values.appendChild(el("code", "", "none"));
    }
    entries.forEach(([key, value]) => {
        const entry = el("div", "extension-entry");
        entry.appendChild(el("code", "extension-key", key));
        entry.appendChild(evidenceRegion(value || "empty", `Full extension value for ${key}`));
        values.appendChild(entry);
    });
    row.appendChild(values);
    return row;
}
function revisionEvidence(revision) {
    const body = el("div", "revision-body");
    body.appendChild(revisionLine("provider / model", `${revision.provider.provider} / ${revision.provider.model || "none"}`));
    body.appendChild(revisionLine("safe base URL", revision.provider.base_url || "none"));
    body.appendChild(revisionLine("key environment name", revision.provider.api_key_env || "not set"));
    body.appendChild(revisionLine("temperature", revision.provider.temperature == null ? "unset" : String(revision.provider.temperature)));
    body.appendChild(revisionLine("maximum tokens", revision.provider.max_tokens == null ? "unset" : String(revision.provider.max_tokens)));
    body.appendChild(revisionLine("workspace tools", revision.tools.allow_workspace_tools ? "allowed" : "not allowed"));
    body.appendChild(revisionLine("tool rounds", String(revision.tools.max_tool_rounds)));
    const prompt = el("div", "revision-line");
    prompt.appendChild(el("span", "", "system prompt"));
    const promptValue = el("div", "revision-value");
    promptValue.appendChild(evidenceRegion(revision.system_prompt || "empty", "Full system prompt"));
    prompt.appendChild(promptValue);
    body.appendChild(prompt);
    body.appendChild(extensionEvidence(revision));
    body.appendChild(revisionLine("recorded at", date(revision.created_at)));
    return body;
}
function latestSummary(revision) {
    const item = el("li", "revision-item is-current");
    item.appendChild(el("span", "revision-mark", "●"));
    const body = el("div", "revision-body");
    const top = el("div", "revision-top");
    top.appendChild(el("span", "mono", `rev ${revision.number}`));
    top.appendChild(el("span", "badge badge-quiet", "Latest"));
    top.appendChild(el("span", "badge badge-quiet", "Immutable"));
    body.appendChild(top);
    body.appendChild(revisionLine("provider / model", `${revision.provider.provider} / ${revision.provider.model || "none"}`));
    body.appendChild(revisionLine("recorded at", date(revision.created_at)));
    item.appendChild(body);
    return item;
}
function olderSummary(configuration, current, older) {
    const item = el("li", "revision-item");
    item.appendChild(el("span", "revision-mark", "○"));
    const details = el("details", "revision-body evidence-disclosure");
    details.dataset.revision = `older:${configuration.id}`;
    details.appendChild(el("summary", "revision-top", `Older revisions (${older.length})`));
    const list = el("div", "config-list");
    older.forEach((revision) => {
        const selected = inspectedRevision?.configurationID === configuration.id && inspectedRevision.number === revision.number;
        const button = el("button", `config-item${selected ? " is-selected" : ""}`);
        button.type = "button";
        button.id = `cfg-older-revision-${revision.number}`;
        button.setAttribute("aria-pressed", String(selected));
        button.setAttribute("aria-controls", "cfg-older-inspection");
        button.appendChild(el("span", "config-name", `rev ${revision.number}`));
        button.appendChild(el("span", "config-rev", `${revision.provider.provider} / ${revision.provider.model || "none"}`));
        button.appendChild(el("span", "config-id", date(revision.created_at)));
        button.addEventListener("click", () => {
            inspectedRevision = { configurationID: configuration.id, number: revision.number };
            renderAssay();
        });
        list.appendChild(button);
    });
    details.appendChild(list);
    const inspection = el("div", "revision-body");
    inspection.id = "cfg-older-inspection";
    const inspected = older.find((revision) => revision.number === inspectedRevision?.number);
    if (inspected) {
        const top = el("div", "revision-top");
        top.appendChild(el("span", "mono", `rev ${inspected.number}`));
        top.appendChild(el("span", "badge badge-quiet", "Inspecting"));
        top.appendChild(el("span", "badge badge-quiet", "Immutable"));
        top.appendChild(el("span", "", `Latest remains rev ${current.number}`));
        inspection.appendChild(top);
        inspection.appendChild(revisionEvidence(inspected));
    }
    else {
        inspection.appendChild(el("p", "panel-caption", `Select an older revision to inspect it. Traits remain pinned to rev ${current.number}.`));
    }
    details.appendChild(inspection);
    item.appendChild(details);
    return item;
}
function renderRevisions() {
    const host = document.getElementById("cfg-revisions");
    if (!host) {
        return;
    }
    clear(host);
    const configuration = selectedConfiguration();
    const status = selectionStatus();
    if (!configuration) {
        host.appendChild(el("li", "panel-caption", recordCaption(status) || "No configuration"));
        return;
    }
    const caption = recordCaption(status);
    if (caption) {
        host.appendChild(el("li", "panel-caption", caption));
    }
    const revisions = configuration.revisions.slice().sort((left, right) => right.number - left.number);
    const current = revisions[0];
    if (!current) {
        host.appendChild(el("li", "panel-caption", "No revisions"));
        return;
    }
    if (inspectedRevision?.configurationID !== configuration.id) {
        inspectedRevision = null;
    }
    const older = revisions.slice(1);
    if (inspectedRevision && !older.some((revision) => revision.number === inspectedRevision?.number)) {
        inspectedRevision = null;
    }
    host.appendChild(latestSummary(current));
    if (older.length) {
        host.appendChild(olderSummary(configuration, current, older));
    }
}
function trait(name, meta, text) {
    const box = el("div", "trait");
    const head = el("div", "trait-head");
    head.appendChild(el("span", "trait-name", name));
    head.appendChild(el("span", "trait-meta", meta));
    box.appendChild(head);
    if (text) {
        box.appendChild(el("p", "trait-body", text));
    }
    return box;
}
function renderTraits() {
    const host = document.getElementById("cfg-traits");
    if (!host) {
        return;
    }
    clear(host);
    const status = selectionStatus();
    const revision = latestRevision(selectedConfiguration());
    const caption = recordCaption(status);
    if (caption) {
        host.appendChild(el("p", "panel-caption", caption));
    }
    if (!revision) {
        host.appendChild(el("p", "panel-caption", caption ? "No current traits" : "No traits"));
        return;
    }
    if (revision.system_prompt.trim() === "") {
        host.appendChild(trait("system_prompt", "outbound", "empty"));
    }
    else {
        const prompt = trait("system_prompt", "outbound", "");
        appendEvidence(prompt, revision.system_prompt, "Show full system prompt", 160);
        host.appendChild(prompt);
    }
    host.appendChild(trait("provider", "outbound", revision.provider.provider || "none"));
    host.appendChild(trait("model", "outbound", revision.provider.model || "none"));
    host.appendChild(trait("base_url", "safe endpoint", revision.provider.base_url || "none"));
    host.appendChild(trait("api_key_env", "environment name only", revision.provider.api_key_env || "not set"));
    host.appendChild(trait("temperature", "provider", revision.provider.temperature == null ? "unset" : String(revision.provider.temperature)));
    host.appendChild(trait("max_tokens", "provider", revision.provider.max_tokens == null ? "unset" : String(revision.provider.max_tokens)));
    host.appendChild(trait("allow_workspace_tools", "tools", revision.tools.allow_workspace_tools ? "allowed" : "not allowed"));
    host.appendChild(trait("max_tool_rounds", "tools", String(revision.tools.max_tool_rounds)));
    const entries = Object.entries(revision.extensions);
    if (!entries.length) {
        host.appendChild(trait("extensions", "bounded settings", "none"));
    }
    entries.forEach(([key, value]) => {
        const extension = trait(key, "extension", "");
        appendEvidence(extension, value, "Show full extension value", 160);
        host.appendChild(extension);
    });
}
function renderStrip() {
    const configuration = selectedConfiguration();
    const revision = latestRevision(configuration);
    setText("cfg-strip-id", configuration?.id || (state.configurationSelection.result.status === "loading" ? "loading configuration…" : "no configuration selected"));
    document.getElementById("cfg-strip-id")?.setAttribute("title", configuration?.id || "");
    setText("cfg-current-id", configuration?.id || "—");
    setText("cfg-current-name", configuration?.name || "—");
    setText("cfg-current-rev", revision ? `rev ${revision.number}` : "—");
    setText("cfg-revision-count", state.configurations.status === "loaded" ? configuration?.revisions.length || 0 : "—");
}
export function renderAssay() {
    renderPreservingFocus(() => {
        syncAssayDrawer();
        renderStrip();
        renderConfigList();
        renderRevisions();
        renderTraits();
        const create = document.getElementById("cfg-create");
        const add = document.getElementById("cfg-add-revision");
        if (create instanceof HTMLButtonElement) {
            create.disabled = !!state.busy || state.configurations.status !== "loaded";
            create.title = create.disabled ? state.busy ? "A mutation is pending" : "Authoritative configurations are unavailable" : "Create configuration";
        }
        if (add instanceof HTMLButtonElement) {
            add.disabled = !!state.busy || state.configurationSelection.result.status !== "loaded" || !latestRevision(selectedConfiguration());
            add.title = add.disabled ? state.busy ? "A mutation is pending" : "Select an authoritative configuration with a latest revision" : "Add revision";
        }
    });
}
