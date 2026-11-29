import { ApiError, asApiError } from "./api.js";
import { el, setText } from "./dom.js";
import type { AppState, Draft, LoadResult, MutationLifecycle, Selection, Session, Workspace, Configuration } from "./globals.js";

function idle<T>(value: T): LoadResult<T> {
  return { status: "idle", value };
}

function selection<T>(): Selection<T> {
  return { requestedID: null, generation: 0, result: idle(null) };
}

export const state: AppState = {
  section: "workspace",
  view: "dialogue",
  cursor: 0,
  projectID: null,
  route: { section: "workspace", id: "" },
  initialized: false,
  workspaces: idle([]),
  projects: idle([]),
  configurations: idle([]),
  sessions: idle([]),
  workspaceSelection: selection<Workspace>(),
  sessionSelection: selection<Session>(),
  configurationSelection: selection<Configuration>(),
  operationID: null,
  editPath: null,
  operationReturnedCount: 0,
  operationHistoryCapped: false,
  operations: idle([]),
  events: idle([]),
  eventWindow: { firstSeq: 0, lastSeq: 0, nextSeq: 1, highWaterSeq: 0, limit: 100, hasOlder: false, hasNewer: false, loadingOlder: false },
  grep: idle([]),
  grepQuery: "",
  draft: null,
  busy: null,
  lastMutation: null,
  error: null,
  reloadGeneration: 0,
  mutationGeneration: 0,
  operationRequestGeneration: 0,
  eventRequestGeneration: 0,
  grepRequestGeneration: 0
};

let controlsListener: (() => void) | null = null;
let conflictHandler: (() => void) | null = null;

export function configureState(controls: () => void, conflict: () => void): void {
  controlsListener = controls;
  conflictHandler = conflict;
}

export function loaded<T>(value: T): LoadResult<T> {
  return { status: "loaded", value };
}

export function loading<T>(value: T): LoadResult<T> {
  return { status: "loading", value };
}

export function failed<T>(previous: LoadResult<T>, error: ApiError): LoadResult<T> {
  return { status: previous.status === "loaded" || previous.status === "stale" ? "stale" : "failed", value: previous.value, error };
}

export function setStatus(message: string): void {
  const node = document.getElementById("status-message");
  if (node && node.textContent !== message) {
    node.textContent = message;
  }
}

export function setConnection(status: "LOCAL" | "OFFLINE"): void {
  setText("status-badge", status);
}

export function setError(message: string, code: string, retryLabel?: string, retry?: () => void): void {
  state.error = new ApiError(code, message, 0, false);
  const region = document.getElementById("error-region");
  if (region) {
    region.hidden = false;
  }
  setText("error-message", `${message} [${code}]`);
  setText("status-badge", code === "unauthorized" ? "OFFLINE" : authoritativeBadge());
  document.getElementById("error-retry")?.remove();
  if (region && retryLabel && retry) {
    const button = el("button", "btn", retryLabel);
    button.type = "button";
    button.id = "error-retry";
    button.addEventListener("click", retry);
    region.appendChild(button);
  }
  controlsListener?.();
}

export function clearError(): void {
  state.error = null;
  if (!state.busy) {
    setText("status-badge", authoritativeBadge());
  }
  const region = document.getElementById("error-region");
  if (region) {
    region.hidden = true;
  }
  setText("error-message", "");
  document.getElementById("error-retry")?.remove();
  const composerError = document.getElementById("composer-error");
  if (composerError) {
    composerError.hidden = true;
    composerError.textContent = "";
  }
}

export function handleError(value: unknown): void {
  const error = asApiError(value);
  if (error.status === 401 || error.code === "unauthorized") {
    setError("Authentication required. Reload this page from the local server; existing records were preserved.", "unauthorized");
    return;
  }
  setError(error.message, error.code);
  if (error.status === 409 && state.initialized) {
    setStatus(`Conflict ${error.code}. Refreshing authoritative records.`);
    conflictHandler?.();
  }
}

export function noteReconnect(value: unknown): void {
  const error = asApiError(value);
  setText("status-badge", "STALE");
  setStatus(`Reconnect pending: ${error.code}. Showing last known records.`);
}

function authoritativeBadge(): string {
  if (state.error) {
    return "ERROR";
  }
  const results = [state.workspaces, state.projects, state.configurations, state.sessions, state.workspaceSelection.result, state.sessionSelection.result, state.configurationSelection.result, state.operations, state.events];
  if (results.some((result) => result.status === "failed")) {
    return "OFFLINE";
  }
  if (results.some((result) => result.status === "stale")) {
    return "STALE";
  }
  return results.every((result) => result.status === "loaded") ? "LOCAL" : "OFFLINE";
}

export function setBusy(value: MutationLifecycle | null): void {
  state.busy = value;
  setText("status-badge", value ? "BUSY" : authoritativeBadge());
  controlsListener?.();
}

export function selectedSession(): Session | null {
  return state.sessionSelection.result.value;
}

export function selectedWorkspace(): Workspace | null {
  return state.workspaceSelection.result.value;
}

export function selectedConfiguration(): Configuration | null {
  return state.configurationSelection.result.value;
}

function randomKey(): string {
  const bytes = new Uint8Array(16);
  if (globalThis.crypto?.getRandomValues) {
    globalThis.crypto.getRandomValues(bytes);
  } else {
    for (let index = 0; index < bytes.length; index += 1) {
      bytes[index] = Math.floor(Math.random() * 256);
    }
  }
  return `idem-${Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
}

export function ensureDraft(sessionID: string, content: string): Draft {
  if (state.draft && state.draft.sessionID === sessionID && state.draft.content === content) {
    return state.draft;
  }
  state.draft = { sessionID, content, key: randomKey(), token: String(++state.mutationGeneration) };
  return state.draft;
}

export function clearDraft(sessionID?: string, token?: string): void {
  if (sessionID && state.draft?.sessionID !== sessionID) {
    return;
  }
  if (token && state.draft?.token !== token) {
    return;
  }
  state.draft = null;
}
