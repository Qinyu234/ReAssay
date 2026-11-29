import { ApiError } from "./api.js";
import { decodeEvent, decodeSession, decodeTurn } from "./decode_session.js";
import { isRecord } from "./decode.js";
import { openForm, confirm } from "./dialogs.js";
import { selectSession } from "./event_data.js";
import { scheduleGrep } from "./grep.js";
import { status as formatStatus } from "./format.js";
import type { SessionEvent, Turn } from "./globals.js";
import { formResult, reconciliation, run } from "./mutations.js";
import { renderComposer } from "./render_brief.js";
import { wireWorkDrawer } from "./session_switch.js";
import { clearDraft, ensureDraft, loaded, selectedSession, setError, setStatus, state } from "./state.js";

let render: () => void = () => undefined;
let refresh: (preserve?: boolean) => Promise<boolean> = async () => false;

export function configureSessionData(draw: () => void, reload: (preserve?: boolean) => Promise<boolean>): void {
  render = draw;
  refresh = reload;
}
function revisionSelection(): { configurationID: string; revision: number } | null {
  const select = document.getElementById("config-rev");
  if (!(select instanceof HTMLSelectElement) || !select.value || state.configurations.status !== "loaded") return null;
  const separator = select.value.indexOf("|");
  if (separator <= 0) return null;
  const configurationID = select.value.slice(0, separator);
  const revision = Number(select.value.slice(separator + 1));
  const configuration = state.configurations.value.find((item) => item.id === configurationID);
  if (!configuration || !Number.isSafeInteger(revision) || !configuration.revisions.some((item) => item.number === revision)) return null;
  return { configurationID, revision };
}
function clearCommittedDraft(sessionID: string, token: string, content: string): void {
  const message = document.getElementById("composer-message");
  if (state.sessionSelection.requestedID === sessionID && state.draft?.token === token && message instanceof HTMLTextAreaElement && message.value === content) clearDraft(sessionID, token);
}
interface SendRequestBody {
  expected_seq: number;
  idempotency_key: string;
  configuration_id: string;
  configuration_revision: number;
  workspace_id: string;
  content: string;
}
interface AppendRequestBody {
  expected_seq: number;
  kind: "note";
  content: string;
}
function reusableBody(action: "send" | "append", sessionID: string, draftToken: string): unknown | null {
  const mutation = state.lastMutation;
  return mutation?.phase === "unknown" && mutation.request.kind === action && mutation.request.targetID === sessionID && mutation.request.draftToken === draftToken
    ? mutation.request.body : null;
}
function isSendBody(value: unknown, content: string, key: string): value is SendRequestBody {
  return isRecord(value) && Number.isSafeInteger(value.expected_seq) && typeof value.idempotency_key === "string" && value.idempotency_key === key &&
    typeof value.configuration_id === "string" && Number.isSafeInteger(value.configuration_revision) && typeof value.workspace_id === "string" && value.content === content;
}
function isAppendBody(value: unknown, content: string): value is AppendRequestBody {
  return isRecord(value) && Number.isSafeInteger(value.expected_seq) && value.kind === "note" && value.content === content;
}
function submit(action: "send" | "append"): void {
  const session = selectedSession();
  const message = document.getElementById("composer-message");
  if (!session || !(message instanceof HTMLTextAreaElement) || state.busy) return;
  const content = message.value;
  if (!content.trim()) {
    setError("Enter a message before submitting.", "invalid_input");
    return;
  }
  if (session.state === "archived") {
    setError("Archived sessions are read-only.", "archived");
    return;
  }
  const draft = ensureDraft(session.id, content);
  const original = reusableBody(action, session.id, draft.token);
  render();
  if (action === "send") {
    let body: SendRequestBody;
    if (original !== null) {
      if (!isSendBody(original, content, draft.key)) {
        setError("The original send request is unavailable. Start a new draft instead of recalculating the sequence.", "invalid_input");
        return;
      }
      body = original;
    } else {
      const revision = revisionSelection();
      if (!revision) {
        setError("Select an available configuration revision before sending.", "invalid_input");
        return;
      }
      body = { expected_seq: session.next_seq - 1, idempotency_key: draft.key, configuration_id: revision.configurationID,
        configuration_revision: revision.revision, workspace_id: session.workspace_id, content };
    }
    void run<Turn>({
      kind: "send", path: `/api/sessions/${encodeURIComponent(session.id)}/send`, body, targetID: session.id, draftToken: draft.token,
      retryPolicy: "idempotency", reconcileOnFailure: true, decoder: decodeTurn, reconcile: () => reconciliation(() => refresh(true)),
      classify: (turn) => {
        if (turn.status === "responded") return null;
        const failure = turn.failure;
        const prefix = turn.status === "delivery_unknown" ? "Delivery unknown. " : "Send failed. ";
        return new ApiError(failure?.code || turn.status, `${prefix}${failure?.message || `The send ended with status ${formatStatus(turn.status)}.`}`,
          200, turn.status === "delivery_unknown");
      },
      apply: async () => {
        clearCommittedDraft(session.id, draft.token, content);
        setStatus("The provider response was recorded.");
        await refresh(false);
      }
    });
    return;
  }
  let body: AppendRequestBody;
  if (original !== null) {
    if (!isAppendBody(original, content)) {
      setError("The original append request is unavailable. Start a new draft instead of recalculating the sequence.", "invalid_input");
      return;
    }
    body = original;
  } else {
    body = { expected_seq: session.next_seq - 1, kind: "note", content };
  }
  void run<SessionEvent>({
    kind: "append", path: `/api/sessions/${encodeURIComponent(session.id)}/append`, body, targetID: session.id, draftToken: draft.token,
    retryPolicy: "precondition", decoder: decodeEvent, reconcile: () => reconciliation(() => refresh(true)),
    apply: async () => {
      clearCommittedDraft(session.id, draft.token, content);
      setStatus("The note was appended.");
      await refresh(false);
    }
  });
}
function createSession(): void {
  const projects = [{ value: "", label: "No project" }].concat(state.projects.value.map((project) => ({ value: project.id, label: project.name })));
  const workspaces = [{ value: "", label: "No workspace" }].concat(state.workspaces.value.map((workspace) => ({ value: workspace.id, label: workspace.name })));
  if (state.projects.status !== "loaded" || state.workspaces.status !== "loaded") {
    setError("Project or workspace records are unavailable. Refresh before creating a session.", "load_failed");
    return;
  }
  openForm("Create session", [
    { name: "title", label: "Title", type: "text", required: true },
    { name: "project_id", label: "Project", type: "select", options: projects, value: state.projectID || "" },
    { name: "workspace_id", label: "Workspace", type: "select", options: workspaces, value: selectedSession()?.workspace_id || state.workspaceSelection.requestedID || "" }
  ], "Create", async (values) => {
    const title = values.title.trim();
    if (!title) {
      setError("Enter a session title.", "invalid_input");
      return false;
    }
    const previous = state.sessionSelection.requestedID;
    const body: { title: string; project_id?: string; workspace_id?: string } = { title };
    if (values.project_id) body.project_id = values.project_id;
    if (values.workspace_id) body.workspace_id = values.workspace_id;
    const outcome = await run({
      kind: "create-session", path: "/api/sessions", body, targetID: "session", retryPolicy: "none", decoder: decodeSession,
      reconcile: () => reconciliation(() => refresh(true)),
      apply: async (session) => {
        setStatus(`Created session ${session.id}.`);
        await refresh(false);
      }
    });
    if (outcome.phase === "succeeded" && outcome.value && state.sessionSelection.requestedID === previous) await selectSession(outcome.value.id, true);
    return formResult(outcome);
  });
}
async function archive(): Promise<void> {
  const session = selectedSession();
  if (!session || session.state === "archived" || state.busy || state.sessionSelection.result.status !== "loaded") return;
  const accepted = await confirm("Archive session", `Archive ${session.id}? The session becomes read-only; read and grep remain available.`, "Archive");
  if (!accepted) return;
  await run({
    kind: "archive", path: `/api/sessions/${encodeURIComponent(session.id)}/archive`, body: {}, targetID: session.id, retryPolicy: "precondition",
    decoder: decodeSession, reconcile: () => reconciliation(() => refresh(true)),
    apply: async (record) => {
      if (state.sessionSelection.requestedID === session.id) state.sessionSelection.result = loaded(record);
      const index = state.sessions.value.findIndex((item) => item.id === record.id);
      if (index >= 0) state.sessions.value[index] = record;
      render();
      setStatus(`Archived ${record.id}.`);
      await refresh(false);
    }
  });
}
export function wireBrief(): void {
  wireWorkDrawer();
  document.getElementById("session-create")?.addEventListener("click", createSession);
  const message = document.getElementById("composer-message");
  if (message instanceof HTMLTextAreaElement) {
    message.addEventListener("input", () => {
      const session = selectedSession();
      if (!session) return;
      if (!message.value) state.draft = null;
      else if (!state.draft || state.draft.sessionID !== session.id || state.draft.content !== message.value) ensureDraft(session.id, message.value);
      renderComposer();
    });
  }
  const grep = document.getElementById("grep-input");
  if (grep instanceof HTMLInputElement) {
    grep.addEventListener("input", () => scheduleGrep(grep.value));
  }
  document.getElementById("composer")?.addEventListener("submit", (event) => {
    event.preventDefault();
    submit("send");
  });
  document.getElementById("append-note")?.addEventListener("click", () => submit("append"));
  document.getElementById("archive-session")?.addEventListener("click", () => void archive());
}
