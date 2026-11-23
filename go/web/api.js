

function httpError(status, message) {
  return { status, message };
}

async function get(path, params) {
  const url = new URL(path, window.location.origin);
  for (const [key, value] of Object.entries(params || {})) {
    if (value === undefined || value === null || value === "") continue;
    url.searchParams.set(key, String(value));
  }

  let response;
  try {
    response = await fetch(url, { headers: { Accept: "application/json" } });
  } catch (err) {
    throw httpError(0, err && err.message ? err.message : String(err));
  }

  const text = await response.text();
  let body = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = null;
    }
  }
  if (!response.ok) {
    const message = body && typeof body.error === "string" ? body.error : text || response.statusText;
    throw httpError(response.status, message);
  }
  return body;
}






async function post(path, payload) {
  const headers = { Accept: "application/json", "X-Reassay": "1" };
  const init = { method: "POST", headers };
  if (payload !== undefined) {
    headers["Content-Type"] = "application/json";
    init.body = JSON.stringify(payload);
  }
  let response;
  try {
    response = await fetch(new URL(path, window.location.origin), init);
  } catch (err) {
    throw httpError(0, err && err.message ? err.message : String(err));
  }

  const text = await response.text();
  let body = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = null;
    }
  }
  if (!response.ok) {
    const message = body && typeof body.error === "string" ? body.error : text || response.statusText;
    throw httpError(response.status, message);
  }
  return body;
}



async function request(method, path, payload) {
  const headers = { Accept: "application/json", "X-Reassay": "1" };
  const init = { method, headers };
  if (payload !== undefined) {
    headers["Content-Type"] = "application/json";
    init.body = JSON.stringify(payload);
  }
  let response;
  try {
    response = await fetch(new URL(path, window.location.origin), init);
  } catch (err) {
    throw httpError(0, err && err.message ? err.message : String(err));
  }

  const text = await response.text();
  let body = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = null;
    }
  }
  if (!response.ok) {
    const message = body && typeof body.error === "string" ? body.error : text || response.statusText;
    throw httpError(response.status, message);
  }
  return body;
}

function encodeBase64(text) {
  const bytes = new TextEncoder().encode(text);
  let binary = "";
  for (let i = 0; i < bytes.length; i += 1) {
    binary += String.fromCharCode(bytes[i]);
  }
  return btoa(binary);
}

export const api = {
  workspace: () => get("/api/workspace"),
  sessions: () => get("/api/sessions"),
  session: (id) => get(`/api/sessions/${encodeURIComponent(id)}`),
  chain: (params) => get("/api/chain", params),
  record: (seq) => get(`/api/chain/${encodeURIComponent(seq)}`),
  files: (path) => get("/api/files", { path }),
  file: (path) => get("/api/file", { path }),
  references: (params) => get("/api/references", params),
  objects: (kind) => get("/api/objects", { kind }),
  createObject: (object) => request("POST", "/api/objects", object),
  updateObject: (id, patch) => request("PATCH", `/api/objects/${encodeURIComponent(id)}`, patch),
  deleteObject: (id) => request("DELETE", `/api/objects/${encodeURIComponent(id)}`),
  configurations: () => get("/api/configurations"),
  configuration: (id) => get(`/api/configurations/${encodeURIComponent(id)}`),
  configurationRevisions: (id) =>
    get(`/api/configurations/${encodeURIComponent(id)}/revisions`),
  configurationRevision: (id, revision) =>
    get(`/api/configurations/${encodeURIComponent(id)}/revisions/${encodeURIComponent(revision)}`),
  createConfiguration: (payload) => request("POST", "/api/configurations", payload),
  publishConfiguration: (id, payload) =>
    request("POST", `/api/configurations/${encodeURIComponent(id)}/revisions`, payload),
  personas: () => get("/api/personas"),
  persona: (id, revision) => get(`/api/personas/${encodeURIComponent(id)}`, { revision }),
  skills: () => get("/api/skills"),
  skill: (id, revision) => get(`/api/skills/${encodeURIComponent(id)}`, { revision }),
  createPersona: (payload) => post("/api/personas", payload || {}),
  publishPersona: (id, payload) =>
    post(`/api/personas/${encodeURIComponent(id)}/revisions`, payload || {}),
  createSkill: (payload) => post("/api/skills", payload || {}),
  publishSkill: (id, payload) =>
    post(`/api/skills/${encodeURIComponent(id)}/revisions`, payload || {}),
  createSession: (payload) => post("/api/sessions", payload || {}),
  sendSession: (id, payload) =>
    post(`/api/sessions/${encodeURIComponent(id)}/send`, payload || {}),
  compactSession: (id, payload) =>
    post(`/api/sessions/${encodeURIComponent(id)}/compact`, payload || {}),
  clearSession: (id, payload) =>
    post(`/api/sessions/${encodeURIComponent(id)}/clear`, payload || {}),

  saveFile: (path, text, base) =>
    post("/api/file", { path, text: encodeBase64(text), base }),
  renameFile: (from, to) => post("/api/file/rename", { from, to }),
  deleteFile: (path) => post("/api/file/delete", { path }),
  syncStatus: () => get("/api/sync"),
  sync: () => post("/api/sync"),
  
  setup: () => get("/api/setup"),
  setupProviders: () => get("/api/setup/providers"),
  setupProfile: (profile) => post("/api/setup/profile", profile),
  setupProvider: (provider) => post("/api/setup/provider", provider),
  setupCheck: () => post("/api/setup/check", {}),
};



export function connectEvents(handlers = {}) {
  let source = null;
  let lastSeq = Number(handlers.after) || 0;
  let timer = 0;
  let stopped = false;

  const open = () => {
    if (stopped) return;
    const url = lastSeq > 0 ? `/api/events?after=${lastSeq}` : "/api/events";
    source = new EventSource(url);

    source.addEventListener("chain/record", (ev) => {
      let payload;
      try {
        payload = JSON.parse(ev.data);
      } catch {
        return;
      }
      if (Number.isFinite(payload.seq)) lastSeq = Math.max(lastSeq, payload.seq);
      if (handlers.event) handlers.event(payload);
    });

    source.addEventListener("gap", (ev) => {
      let payload = {};
      try {
        payload = JSON.parse(ev.data);
      } catch {
        payload = {};
      }
      if (handlers.gap) handlers.gap(payload);
    });

    source.onopen = () => {
      if (handlers.open) handlers.open();
    };

    source.onerror = () => {
      if (handlers.error) handlers.error();
      source.close();
      source = null;
      if (stopped) return;
      clearTimeout(timer);
      timer = setTimeout(open, 1000);
    };
  };

  open();

  return {
    get lastSeq() {
      return lastSeq;
    },
    close() {
      stopped = true;
      clearTimeout(timer);
      if (source) source.close();
      source = null;
    },
  };
}
