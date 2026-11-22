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

// post 走同一个错误形状。两个写端点：/api/sync 只把已经发生的改动补进链，
// 没有 body；/api/file 接收 {path, text, base}，text 是 base64。
//
// X-Reassay: 1 不是装饰：它是 CSRF 防线。回环上的写端点对任何网页都可达，
// 自定义头会让浏览器先发一次预检，而服务端不回应预检——跨源页面就发不出来。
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

// encodeBase64 把文本按 UTF-8 编码后转 base64：世界是字节精确的，
// 保存端点要的是 bytes，不是 JSON 字符串里的码点。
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
  // base 是 GET /api/file 返回的 digest；空串表示「新建，文件必须不存在」。
  saveFile: (path, text, base) =>
    post("/api/file", { path, text: encodeBase64(text), base }),
  syncStatus: () => get("/api/sync"),
  sync: () => post("/api/sync"),
  // 本地注册与 BYOK。密钥只出去、不回来：setup() 只有 key_set 与 key_hint。
  setup: () => get("/api/setup"),
  setupProviders: () => get("/api/setup/providers"),
  setupProfile: (profile) => post("/api/setup/profile", profile),
  setupProvider: (provider) => post("/api/setup/provider", provider),
  setupCheck: () => post("/api/setup/check", {}),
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
