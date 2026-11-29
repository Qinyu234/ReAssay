import { asApiError, localError, request } from "./api.js";
import { decodeConfiguration } from "./decode_config.js";
import { openForm } from "./dialogs.js";
import { setRoute } from "./router.js";
import { clearError, failed, handleError, loaded, loading, selectedConfiguration, setError, setStatus, state } from "./state.js";
import { formResult, reconciliation, run } from "./mutations.js";
let render = () => undefined;
let refresh = async () => false;
let drawerOpen = false;
let drawerInvoker = null;
export function configureAssayData(draw, reload) {
    render = draw;
    refresh = reload;
}
export function latestRevision(configuration) {
    let latest = null;
    configuration?.revisions.forEach((revision) => {
        if (!latest || revision.number > latest.number) {
            latest = revision;
        }
    });
    return latest;
}
function current(generation, id) {
    return state.configurationSelection.requestedID === id && state.configurationSelection.generation === generation;
}
function portraitDrawer() {
    return window.matchMedia("(max-width: 900px) and (orientation: portrait)").matches;
}
function setAssayDrawer(open, returnFocus = true) {
    const panel = document.getElementById("assay-config-panel");
    const toggle = document.getElementById("assay-config-toggle");
    const available = portraitDrawer();
    const next = open && available;
    const changed = drawerOpen !== next;
    if (next)
        drawerInvoker = toggle;
    drawerOpen = next;
    panel?.classList.toggle("is-open", next);
    panel?.toggleAttribute("inert", available && !next);
    available ? panel?.setAttribute("aria-hidden", String(!next)) : panel?.removeAttribute("aria-hidden");
    if (next) {
        panel?.setAttribute("role", "dialog");
        panel?.setAttribute("aria-modal", "true");
    }
    else {
        panel?.removeAttribute("role");
        panel?.removeAttribute("aria-modal");
    }
    document.querySelector(".app-shell")?.classList.toggle("has-drawer-open", !!document.querySelector(".drawer-panel.is-open"));
    if (toggle instanceof HTMLButtonElement)
        toggle.setAttribute("aria-expanded", String(next));
    if (next && changed) {
        panel?.querySelector("[data-drawer-close], button:not([disabled]), summary")?.focus();
    }
    else if (!next && changed && returnFocus) {
        const target = drawerInvoker?.isConnected && drawerInvoker.getClientRects().length ? drawerInvoker : document.querySelector(".page:not([hidden]) h1");
        target?.focus();
    }
}
export function syncAssayDrawer(returnFocus = false) {
    setAssayDrawer(drawerOpen, returnFocus);
}
export async function selectConfiguration(id, push = false, force = false) {
    const slot = state.configurationSelection;
    if (!id) {
        slot.generation += 1;
        slot.requestedID = null;
        slot.result = loaded(null);
        if (push || state.route.section === "config") {
            setRoute("config", "", push);
        }
        render();
        return slot.result;
    }
    if (slot.requestedID === id && !force && (slot.result.status === "loaded" || slot.result.status === "loading")) {
        if (push || state.route.section === "config") {
            setRoute("config", id, push);
        }
        if (drawerOpen)
            setAssayDrawer(false);
        return slot.result;
    }
    const changed = slot.requestedID !== id;
    const generation = ++slot.generation;
    slot.requestedID = id;
    slot.result = loading(changed ? null : slot.result.value);
    if (changed) {
        clearError();
    }
    if (push || state.route.section === "config") {
        setRoute("config", id, push);
    }
    render();
    try {
        const configuration = await request(`/api/configurations/${encodeURIComponent(id)}`, {}, decodeConfiguration);
        if (!current(generation, id)) {
            return slot.result;
        }
        slot.result = loaded(configuration);
        const index = state.configurations.value.findIndex((item) => item.id === id);
        if (index >= 0) {
            state.configurations.value[index] = configuration;
        }
        render();
        if (drawerOpen)
            setAssayDrawer(false);
        return slot.result;
    }
    catch (cause) {
        if (!current(generation, id)) {
            return slot.result;
        }
        const error = asApiError(cause);
        slot.result = failed(slot.result, error);
        handleError(error);
        render();
        if (drawerOpen)
            setAssayDrawer(false);
        return slot.result;
    }
}
function revisionFields(revision) {
    const fields = [
        { name: "provider", label: "Provider", type: "select", options: [{ value: "mock", label: "mock" }, { value: "openai", label: "openai" }], value: revision?.provider.provider || "mock" },
        { name: "model", label: "Model", type: "text", value: revision?.provider.model || "" },
        { name: "base_url", label: "Safe base URL", type: "text", value: revision?.provider.base_url || "", placeholder: "absolute endpoint without credentials" },
        { name: "api_key_env", label: "API key environment variable name", type: "text", value: revision?.provider.api_key_env || "", placeholder: "EXAMPLE_API_KEY" },
        { name: "temperature", label: "Temperature", type: "number", min: 0, max: 2, step: 0.1, value: revision?.provider.temperature == null ? "" : String(revision.provider.temperature) },
        { name: "max_tokens", label: "Maximum tokens", type: "number", min: 1, max: 1000000, step: 1, value: revision?.provider.max_tokens == null ? "" : String(revision.provider.max_tokens) },
        { name: "system_prompt", label: "System prompt trait", type: "textarea", value: revision?.system_prompt || "" },
        { name: "max_tool_rounds", label: "Maximum tool rounds", type: "number", min: 0, max: 16, step: 1, value: String(revision?.tools.max_tool_rounds || 0) },
        { name: "allow_workspace_tools", label: "Workspace tools", type: "select", options: [{ value: "no", label: "not allowed" }, { value: "yes", label: "allowed" }], value: revision?.tools.allow_workspace_tools ? "yes" : "no" }
    ];
    const entries = revision ? Object.entries(revision.extensions) : [];
    const rows = Math.min(64, Math.max(4, entries.length + 1));
    for (let index = 0; index < rows; index += 1) {
        fields.push({ name: `extension_key_${index}`, label: `Extension ${index + 1} key`, type: "text", maxLength: 64, value: entries[index]?.[0] || "" });
        fields.push({ name: `extension_value_${index}`, label: `Extension ${index + 1} value`, type: "text", maxLength: 4096, value: entries[index]?.[1] || "" });
    }
    return fields;
}
function optionalNumber(raw, minimum, maximum, label, whole = false) {
    if (!raw.trim()) {
        return undefined;
    }
    const value = Number(raw);
    if (!Number.isFinite(value) || value < minimum || value > maximum || (whole && !Number.isSafeInteger(value))) {
        throw localError("invalid_input", `${label} must be ${whole ? "an integer" : "a number"} in [${minimum}, ${maximum}].`);
    }
    return value;
}
function revisionFrom(values) {
    const extensions = new Map();
    for (let index = 0; index < 64; index += 1) {
        const key = values[`extension_key_${index}`] || "";
        const value = values[`extension_value_${index}`] || "";
        if (!key) {
            if (value) {
                throw localError("invalid_input", `Extension ${index + 1} needs a key.`);
            }
            continue;
        }
        if (Array.from(key).length > 64 || new TextEncoder().encode(value).length > 4096 || extensions.has(key)) {
            throw localError("invalid_input", `Extension ${index + 1} exceeds its bounds or duplicates another key.`);
        }
        extensions.set(key, value);
    }
    return {
        system_prompt: values.system_prompt || "",
        provider: {
            provider: values.provider || "mock",
            model: values.model || "",
            base_url: values.base_url || "",
            api_key_env: values.api_key_env || "",
            temperature: optionalNumber(values.temperature || "", 0, 2, "Temperature"),
            max_tokens: optionalNumber(values.max_tokens || "", 1, 1000000, "Maximum tokens", true)
        },
        tools: {
            allow_workspace_tools: values.allow_workspace_tools === "yes",
            max_tool_rounds: Number(values.max_tool_rounds) || 0
        },
        extensions: Object.fromEntries(extensions)
    };
}
function createConfiguration() {
    if (state.configurations.status !== "loaded") {
        setError("Configuration records are unavailable. Refresh before creating a configuration.", "load_failed");
        return;
    }
    const template = state.configurationSelection.result.status === "loaded" ? latestRevision(selectedConfiguration()) : null;
    const fields = [{ name: "name", label: "Name", type: "text", required: true }];
    openForm("Create configuration", fields.concat(revisionFields(template || undefined)), "Create", (values) => {
        const name = values.name.trim();
        if (!name) {
            setError("Enter a configuration name.", "invalid_input");
            return false;
        }
        const previous = state.configurationSelection.requestedID;
        return run({
            kind: "create-configuration",
            path: "/api/configurations",
            body: { name, revision: revisionFrom(values) },
            targetID: "configuration",
            retryPolicy: "none",
            decoder: decodeConfiguration,
            reconcile: () => reconciliation(() => refresh(true)),
            apply: async (configuration) => {
                setStatus(`Created configuration ${configuration.id}.`);
                await refresh(false);
                if (state.configurationSelection.requestedID === previous) {
                    await selectConfiguration(configuration.id, true);
                }
            }
        }).then(formResult);
    });
}
function addRevision() {
    const configuration = selectedConfiguration();
    if (state.configurationSelection.result.status !== "loaded" || !configuration) {
        setError("Select an authoritative configuration before adding a revision.", "invalid_input");
        return;
    }
    openForm("Add immutable revision", revisionFields(latestRevision(configuration) || undefined), "Add revision", (values) => {
        return run({
            kind: "add-revision",
            path: `/api/configurations/${encodeURIComponent(configuration.id)}/revisions`,
            body: revisionFrom(values),
            targetID: configuration.id,
            retryPolicy: "none",
            decoder: decodeConfiguration,
            reconcile: () => reconciliation(() => refresh(true)),
            apply: async (record) => {
                setStatus(`Added revision to ${record.id}.`);
                await refresh(false);
            }
        }).then(formResult);
    });
}
function wireDrawer() {
    const toggle = document.getElementById("assay-config-toggle");
    const panel = document.getElementById("assay-config-panel");
    if (toggle instanceof HTMLButtonElement) {
        toggle.addEventListener("click", () => setAssayDrawer(!drawerOpen));
    }
    document.querySelectorAll('[data-drawer-close="assay-config"]').forEach((button) => {
        button.addEventListener("click", () => setAssayDrawer(false));
    });
    document.querySelector("[data-drawer-scrim]")?.addEventListener("click", () => setAssayDrawer(false));
    document.addEventListener("keydown", (event) => {
        if (!drawerOpen || document.querySelector("dialog[open]")) {
            return;
        }
        if (event.key === "Escape") {
            event.preventDefault();
            setAssayDrawer(false);
            return;
        }
        if (event.key !== "Tab" || !panel) {
            return;
        }
        const focusable = Array.from(panel.querySelectorAll("button:not([disabled]), summary, [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex='-1'])"))
            .filter((node) => node.tabIndex >= 0 && !node.closest("[hidden]"));
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (!first || !last)
            return;
        if (event.shiftKey && (document.activeElement === first || !panel.contains(document.activeElement))) {
            event.preventDefault();
            last.focus();
        }
        else if (!event.shiftKey && (document.activeElement === last || !panel.contains(document.activeElement))) {
            event.preventDefault();
            first.focus();
        }
    });
    window.matchMedia("(max-width: 900px) and (orientation: portrait)").addEventListener("change", () => syncAssayDrawer(true));
    window.addEventListener("hashchange", () => {
        if (state.route.section !== "config") {
            setAssayDrawer(false, false);
        }
    });
    document.querySelectorAll("[data-page-target]").forEach((button) => {
        button.addEventListener("click", () => {
            if (button.dataset.pageTarget !== "config") {
                setAssayDrawer(false, false);
            }
        });
    });
    syncAssayDrawer();
}
export function wireAssay() {
    document.getElementById("cfg-create")?.addEventListener("click", createConfiguration);
    document.getElementById("cfg-add-revision")?.addEventListener("click", addRevision);
    wireDrawer();
}
