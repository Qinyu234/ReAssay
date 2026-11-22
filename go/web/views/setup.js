// setup.js 是本地注册与 BYOK 的 **stub** 界面：表单会真的打后端，但注册完
// 还不能发消息、保存、撤销。它存在的目的是把接口摆出来、让人看见状态，
// 不是假装产品已经能用。
//
// 三条硬规矩：
//  1. 密钥只输入、不回显；保存后清空输入框，只显示 key_hint。
//  2. 任何失败都写在面板里，不 alert、不静默。
//  3. 面板默认隐藏；?setup=1 或顶栏「设置」才打开，避免干扰 V1–V15。

import { el } from "../dom.js";

const ENDPOINTS = [
  ["GET", "/api/setup", "注册状态（无密钥）"],
  ["GET", "/api/setup/providers", "厂商目录"],
  ["POST", "/api/setup/profile", "本地注册 / 更新 profile"],
  ["POST", "/api/setup/provider", "保存 BYOK"],
  ["POST", "/api/setup/check", "格式检查（不出网）"],
];

export function mount(root, ctx) {
  const body = root.querySelector("#setup-body");
  const panel = document.getElementById("setup-panel");
  const closeBtn = document.getElementById("setup-close");
  let state = null;
  let providers = [];
  let busy = false;
  let message = "";

  function field(label, input, hint) {
    return el("label", { class: "setup-field" },
      el("span", { class: "setup-label", text: label }),
      input,
      hint ? el("span", { class: "setup-hint", text: hint }) : null,
    );
  }

  function input(name, value, type = "text", placeholder = "") {
    return el("input", {
      class: "setup-input", name, type, value: value || "", placeholder,
      autocomplete: "off", spellcheck: "false",
    });
  }

  function button(text, onclick, disabled = false) {
    return el("button", {
      class: "setup-btn", type: "button", text, disabled,
      onclick: busy ? null : onclick,
    });
  }

  function statusLine() {
    if (!state) return "读状态中…";
    if (!state.registered) return "未注册：先填本地账户，再配 BYOK。";
    const p = state.profile || {};
    const pr = state.provider || {};
    const key = state.key_set ? `已保存（${pr.key_hint || "…"}）` : "未保存";
    return `已注册：${p.name || p.owner} · ${p.owner}/${p.project} · ${p.workspace} · ${pr.vendor || "无厂商"}/${pr.model || "无模型"} · 密钥 ${key}`;
  }

  function render() {
    if (!body) return;
    body.replaceChildren();

    body.append(
      el("p", { class: "setup-note", text: stateLine() }),
      el("p", { class: "setup-warn", text: "这是 stub：注册与 BYOK 会写盘；发消息、保存、撤销、审批都还没接线。" }),
    );
    if (message) body.append(el("p", { class: "setup-msg", text: message }));

    const p = (state && state.profile) || {};
    const profileForm = el("form", {
      class: "setup-form",
      onsubmit: (event) => { event.preventDefault(); saveProfile(event.currentTarget); },
    },
      el("h3", { text: "1 本地注册" }),
      field("显示名", input("name", p.name, "text", "Alice")),
      field("owner（虚拟根第一段）", input("owner", p.owner, "text", "alice")),
      field("project（虚拟根第二段）", input("project", p.project, "text", "my-project")),
      field("世界根（真实目录）", input("workspace", p.workspace, "text", "C:\\Work\\my-project")),
      button("注册 / 更新", () => profileForm.requestSubmit()),
    );

    const pr = (state && state.provider) || {};
    const vendorSelect = el("select", { class: "setup-input", name: "vendor" });
    for (const item of providers) {
      const option = el("option", { value: item.vendor, text: `${item.vendor} · ${item.wire}` });
      if (pr.vendor === item.vendor) option.selected = true;
      vendorSelect.append(option);
    }
    const custom = el("option", { value: "__custom", text: "自定义网关地址" });
    if (pr.vendor && !providers.some((item) => item.vendor === pr.vendor)) custom.selected = true;
    vendorSelect.append(custom);
    const gateway = input("gateway", pr.vendor && !providers.some((item) => item.vendor === pr.vendor) ? pr.vendor : "", "url", "http://127.0.0.1:8000/v1");
    gateway.hidden = vendorSelect.value !== "__custom";

    const providerForm = el("form", {
      class: "setup-form",
      onsubmit: (event) => { event.preventDefault(); saveProvider(event.currentTarget); },
    },
      el("h3", { text: "2 BYOK" }),
      field("厂商", vendorSelect, "自定义网关按 OpenAI 形状发。"),
      field("网关地址（仅自定义时填）", gateway),
      field("模型", input("model", pr.model, "text", "gpt-5.2")),
      field("API key", input("api_key", "", "password", "只在保存时上传一次，不回显"), "留空 = 沿用同厂商已保存的密钥。"),
      button("保存密钥", () => providerForm.requestSubmit()),
    );
    vendorSelect.addEventListener("change", () => {
      gateway.hidden = vendorSelect.value !== "__custom";
    });

    body.append(profileForm, providerForm,
      el("div", { class: "setup-actions" },
        button("检查格式", check, !state || !state.registered),
      ),
      el("h3", { text: "接口（后端已实现）" }),
      el("table", { class: "setup-table" },
        el("tbody", null, ...ENDPOINTS.map(([method, path, desc]) =>
          el("tr", null,
            el("td", { class: "setup-method", text: method }),
            el("td", { class: "setup-path", text: path }),
            el("td", { text: desc }),
          ))),
      ),
      el("p", { class: "setup-note", text: "写端点需要 X-Reassay: 1（CSRF）。密钥只落盘、不回读；这里没有同源以外的鉴权。" }),
    );
  }

  function stateLine() {
    return statusLine();
  }

  async function refresh() {
    try {
      const [nextState, catalogue] = await Promise.all([
        ctx.api.setup(),
        ctx.api.setupProviders(),
      ]);
      state = nextState;
      providers = (catalogue && catalogue.providers) || [];
      message = "";
    } catch (err) {
      message = `读状态失败：${(err && err.message) || err}`;
    }
    render();
  }

  async function saveProfile(form) {
    const data = new FormData(form);
    busy = true;
    message = "保存中…";
    render();
    try {
      state = await ctx.api.setupProfile({
        name: String(data.get("name") || ""),
        owner: String(data.get("owner") || ""),
        project: String(data.get("project") || ""),
        workspace: String(data.get("workspace") || ""),
      });
      message = "本地账户已保存。";
    } catch (err) {
      message = `注册失败：${(err && err.message) || err}`;
    }
    busy = false;
    render();
  }

  async function saveProvider(form) {
    const data = new FormData(form);
    const chosen = String(data.get("vendor") || "");
    const vendor = chosen === "__custom" ? String(data.get("gateway") || "").trim() : chosen;
    busy = true;
    message = "保存中…";
    render();
    try {
      state = await ctx.api.setupProvider({
        vendor,
        model: String(data.get("model") || ""),
        api_key: String(data.get("api_key") || ""),
      });
      message = "BYOK 已保存；密钥只显示后四位。";
    } catch (err) {
      message = `保存失败：${(err && err.message) || err}`;
    }
    busy = false;
    render();
  }

  async function check() {
    busy = true;
    message = "检查中…";
    render();
    try {
      const result = await ctx.api.setupCheck();
      const bad = (result.checks || []).filter((item) => !item.ok).map((item) => item.name);
      message = result.ok ? result.note : `还差：${bad.join(", ")}。${result.note}`;
    } catch (err) {
      message = `检查失败：${(err && err.message) || err}`;
    }
    busy = false;
    render();
  }

  function open() {
    if (!panel) return;
    panel.hidden = false;
    refresh();
  }

  function close() {
    if (panel) panel.hidden = true;
  }

  closeBtn?.addEventListener("click", close);
  panel?.addEventListener("click", (event) => {
    if (event.target === panel) close();
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && panel && !panel.hidden) close();
  });

  if (new URLSearchParams(window.location.search).has("setup")) open();

  return { open, close, refresh };
}
