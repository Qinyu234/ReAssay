// Host API 的唯一入口。所有错误统一成 {status, message}，不吞。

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

export const api = {
  workspace: () => get("/api/workspace"),
  sessions: () => get("/api/sessions"),
  session: (id) => get(`/api/sessions/${encodeURIComponent(id)}`),
  chain: (params) => get("/api/chain", params),
  record: (seq) => get(`/api/chain/${encodeURIComponent(seq)}`),
  files: (path) => get("/api/files", { path }),
  file: (path) => get("/api/file", { path }),
};

// connectEvents 自己管重连：浏览器默认重连不会带 after，断线会丢一段历史。
// 游标用事件自己的 seq（不是 Last-Event-ID），与服务端约定一致。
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
