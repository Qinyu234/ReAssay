/**
 * Access face — grants and tokens. **The front end for the permission layer.**
 *
 * Three questions this page answers, in the order a person asks them:
 *
 *   who am I        → `/v1/me`     (subject comes from the token, not the URL)
 *   what may happen → `/v1/grants` (list / issue / revoke)
 *   who is talking  → `/v1/tokens` (mint once, secret shown once, revoke)
 *
 * Everything here goes through the same `/v1` contract as the other faces:
 * a plain JSON body in, a plain JSON body out. No client-side permission
 * judgement — the page only *displays* what the kernel decided, and hides the
 * forms when the caller is not an administrator (`model:` tokens).
 */

import { Api, ApiError } from "../api.js";
import { esc, faceNav, inboxMarkup } from "../chrome.js";
import type {
  ApprovalRow,
  GrantRow,
  Me,
  TaskRow,
  TokenRow,
  ToolRow,
} from "../types.js";

const api = new Api();
const root = document.querySelector("#root");
if (root === null) throw new Error("root missing");

let me: Me | null = null;
let grants: GrantRow[] = [];
let tokens: TokenRow[] = [];
let tools: ToolRow[] = [];
let approvals: ApprovalRow[] = [];
let tasks: TaskRow[] = [];
let status = "Connecting…";
let busy = false;
let lastSecret: string | null = null;
let lastSecretFor: string | null = null;
let inboxOpen = false;

function setStatus(text: string): void {
  status = text;
  paint();
}

function describe(error: unknown): string {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}

function when(seconds: number): string {
  const date = new Date(seconds * 1000);
  return date.toISOString().replace("T", " ").slice(0, 16);
}

function shortId(value: string): string {
  return value.length > 14 ? `${value.slice(0, 14)}…` : value;
}

function grantRow(row: GrantRow): string {
  const state = row.revoked_at !== null
    ? `<span class="bad off">revoked</span>`
    : row.active
      ? `<span class="bad on">active</span>`
      : `<span class="bad off">expired</span>`;
  const action = row.active && me?.administrator
    ? `<button data-action="revoke-grant" data-id="${esc(row.grant_id)}">Revoke</button>`
    : "";
  return `<tr>
    <td><code>${esc(shortId(row.grant_id))}</code></td>
    <td><code>${esc(row.subject)}</code></td>
    <td><code>${esc(row.capability)}</code></td>
    <td>${row.paths.map((p) => `<code>${esc(p)}</code>`).join(" ")}</td>
    <td>${when(row.expires_at)}</td>
    <td>${state}</td>
    <td>${action}</td>
  </tr>`;
}

function tokenRow(row: TokenRow): string {
  const state = row.revoked_at !== null
    ? `<span class="bad off">revoked</span>`
    : `<span class="bad on">live</span>`;
  const action = row.revoked_at === null && me?.administrator
    ? `<button data-action="revoke-token" data-id="${esc(row.token_id)}">Revoke</button>`
    : "";
  return `<tr>
    <td><code>${esc(row.name)}</code></td>
    <td><code>${esc(row.subject)}</code></td>
    <td>${when(row.expires_at)}</td>
    <td>${state}</td>
    <td>${action}</td>
  </tr>`;
}

function approvalRow(row: ApprovalRow): string {
  const state = `<span class="bad ${row.state === "approved" ? "on" : row.state === "pending" ? "wait" : "off"}">${esc(row.state)}</span>`;
  const actions: string[] = [];
  if (me?.administrator && row.state === "pending") {
    actions.push(
      `<button data-action="decide-approval" data-id="${esc(row.approval_id)}" data-decision="approved">Approve</button>`,
    );
    actions.push(
      `<button data-action="decide-approval" data-id="${esc(row.approval_id)}" data-decision="denied">Deny</button>`,
    );
  }
  if (row.state === "approved" && me?.administrator) {
    actions.push(
      `<button class="primary" data-action="resume-approval" data-id="${esc(row.approval_id)}">Run once</button>`,
    );
  }
  return `<tr>
    <td><code>${esc(row.subject)}</code></td>
    <td><code class="cmd">${esc(row.command)}</code></td>
    <td>${when(row.expires_at)}</td>
    <td>${state}</td>
    <td>${actions.join(" ")}</td>
  </tr>`;
}

function forms(): string {
  if (me === null) return "";
  if (!me.administrator) {
    return `<div class="note">
      <strong>Read-only.</strong> This token is <code>${esc(me.subject)}</code>,
      which is not a <code>human:</code> subject. Issuing and revoking needs a human
      token — a model cannot widen its own authority.
    </div>`;
  }
  const writable = tools.filter((tool) => tool.mutates);
  const options = writable
    .map(
      (tool) =>
        `<option value="${esc(tool.capability)}">${esc(tool.capability)} — ${esc(tool.summary)}</option>`,
    )
    .join("");
  return `
  <section class="panel">
    <h2>Issue a grant</h2>
    <p class="hint">A grant is data. It names a subject, one capability, and the
    paths it covers. It is appended to <code>grants.jsonl</code>; revoking appends
    to <code>revocations.jsonl</code> and never rewrites the grant.</p>
    <div class="form">
      <label>Subject<input id="grant-subject" placeholder="model:planner" spellcheck="false"></label>
      <label>Capability<select id="grant-capability">${options}</select></label>
      <label>Paths<input id="grant-paths" placeholder="docs/, web/src/" spellcheck="false"></label>
      <label>Hours<input id="grant-hours" type="number" min="1" value="24"></label>
      <button class="primary" data-action="issue-grant">Issue grant</button>
    </div>
  </section>
  <section class="panel">
    <h2>Mint a token</h2>
    <p class="hint">The secret is shown <strong>once</strong>. Only its SHA-256
    digest is stored — if you lose it, mint another and revoke the old one.</p>
    <div class="form">
      <label>Name<input id="token-name" placeholder="planner" spellcheck="false"></label>
      <label>Subject<input id="token-subject" placeholder="model:planner" spellcheck="false"></label>
      <label>Hours<input id="token-hours" type="number" min="1" value="2160"></label>
      <button class="primary" data-action="issue-token">Mint token</button>
    </div>
    ${lastSecret === null ? "" : `<div class="secret">
      <div class="secret-head">Secret for <code>${esc(lastSecretFor ?? "")}</code> — copy it now, it will not be shown again.</div>
      <pre id="secret">${esc(lastSecret)}</pre>
      <button data-action="dismiss-secret">I copied it</button>
    </div>`}
  </section>`;
}

function paint(): void {
  const admin = me?.administrator === true;
  root!.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("authority")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status">${esc(status)}</div>
  </header>
  <main class="page">
    <div class="who">
      <div>
        <div class="label">acting as</div>
        <div class="subject"><code>${esc(me?.subject ?? "…")}</code></div>
      </div>
      <div class="badge ${admin ? "on" : "off"}">${admin ? "administrator" : "read-only"}</div>
    </div>
    <section class="panel">
      <h2>Approvals <span class="count">${approvals.length}</span></h2>
      <p class="hint">A denied instruction can wait here instead of dying. Approving
      allows <strong>exactly that command</strong>, once; the digest is checked before
      running, so "approve A, run B" does not work.</p>
      <table>
        <thead><tr><th>subject</th><th>command</th><th>expires</th><th>state</th><th></th></tr></thead>
        <tbody>${approvals.length === 0
          ? `<tr><td colspan="5" class="empty">Nothing waiting.</td></tr>`
          : approvals.map(approvalRow).join("")}</tbody>
      </table>
    </section>
    <section class="panel">
      <h2>Grants <span class="count">${grants.length}</span></h2>
      <p class="hint">What a subject may do, on which paths, until when. Default is
      deny: an instruction with no covering grant is refused and recorded.</p>
      <table>
        <thead><tr><th>id</th><th>subject</th><th>capability</th><th>paths</th><th>expires</th><th>state</th><th></th></tr></thead>
        <tbody>${grants.length === 0
          ? `<tr><td colspan="7" class="empty">No grants. Everything is denied.</td></tr>`
          : grants.map(grantRow).join("")}</tbody>
      </table>
    </section>
    <section class="panel">
      <h2>Tokens <span class="count">${tokens.length}</span></h2>
      <p class="hint">Which secret maps to which subject. This is the only place
      the subject of a request comes from.</p>
      <table>
        <thead><tr><th>name</th><th>subject</th><th>expires</th><th>state</th><th></th></tr></thead>
        <tbody>${tokens.length === 0
          ? `<tr><td colspan="5" class="empty">No tokens.</td></tr>`
          : tokens.map(tokenRow).join("")}</tbody>
      </table>
    </section>
    ${forms()}
  </main>`;
}

function input(id: string): string {
  const element = document.querySelector<HTMLInputElement>(`#${id}`);
  return element?.value.trim() ?? "";
}

async function refresh(): Promise<void> {
  const [view, meResult, grantList, toolList, approvalList] = await Promise.all([
    api.view(10),
    api.me(),
    api.grants(),
    api.tools(),
    api.approvals("open"),
  ]);
  me = meResult;
  grants = grantList.grants;
  tools = toolList.tools;
  approvals = approvalList.approvals;
  tasks = view.tasks;
  if (meResult.administrator) {
    tokens = (await api.tokens()).tokens;
  } else {
    tokens = [];
  }
}

async function load(): Promise<void> {
  if (busy) return;
  busy = true;
  try {
    await refresh();
    setStatus("Ready");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

async function issueGrant(): Promise<void> {
  const paths = input("grant-paths")
    .split(",")
    .map((part) => part.trim())
    .filter((part) => part !== "");
  const hours = Number(input("grant-hours"));
  if (input("grant-subject") === "" || paths.length === 0) {
    setStatus("Subject and at least one path are required.");
    return;
  }
  busy = true;
  try {
    const row = await api.issueGrant({
      subject: input("grant-subject"),
      capability: input("grant-capability"),
      paths,
      hours: Number.isFinite(hours) && hours > 0 ? hours : 24,
    });
    await refresh();
    setStatus(`Granted ${row.capability} to ${row.subject}.`);
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

async function issueToken(): Promise<void> {
  const hours = Number(input("token-hours"));
  if (input("token-name") === "" || input("token-subject") === "") {
    setStatus("Name and subject are required.");
    return;
  }
  busy = true;
  try {
    const issued = await api.issueToken({
      name: input("token-name"),
      subject: input("token-subject"),
      hours: Number.isFinite(hours) && hours > 0 ? hours : 2160,
    });
    lastSecret = issued.secret;
    lastSecretFor = issued.token.subject;
    await refresh();
    setStatus(`Minted token for ${issued.token.subject}. Copy the secret now.`);
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

async function decideApproval(
  id: string,
  decision: "approved" | "denied",
): Promise<void> {
  busy = true;
  try {
    await api.decideApproval(id, decision);
    await refresh();
    setStatus(decision === "approved" ? "Approved — Run once to execute." : "Denied.");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

async function resumeApproval(id: string): Promise<void> {
  busy = true;
  try {
    const result = await api.resumeApproval(id);
    await refresh();
    setStatus(`Ran once: ${result.status}.`);
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

async function revokeGrant(id: string): Promise<void> {
  if (!window.confirm("Revoke this grant? The row stays; the revocation is appended.")) return;
  busy = true;
  try {
    await api.revokeGrant(id);
    await refresh();
    setStatus("Grant revoked.");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

async function revokeToken(id: string): Promise<void> {
  if (!window.confirm("Revoke this token? Anything using it stops working.")) return;
  busy = true;
  try {
    await api.revokeToken(id);
    await refresh();
    setStatus("Token revoked.");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}

root.addEventListener("click", (event) => {
  const target = event.target as HTMLElement;
  const action = target.closest<HTMLElement>("[data-action]")?.dataset.action;
  if (action === undefined) return;
  const id = target.closest<HTMLElement>("[data-action]")?.dataset.id ?? "";
  const decision = target.closest<HTMLElement>("[data-action]")?.dataset.decision;
  if (action === "decide-approval") {
    void decideApproval(id, decision === "denied" ? "denied" : "approved");
  } else if (action === "resume-approval") void resumeApproval(id);
  else if (action === "issue-grant") void issueGrant();
  else if (action === "issue-token") void issueToken();
  else if (action === "revoke-grant") void revokeGrant(id);
  else if (action === "revoke-token") void revokeToken(id);
  else if (action === "dismiss-secret") {
    lastSecret = null;
    lastSecretFor = null;
    paint();
  }
});

paint();
void load();
