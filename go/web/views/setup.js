import { el } from "../dom.js";

const ID_RE = /^[a-z][a-z0-9_-]{0,63}$/;
const SKILL_REF_RE = /^([a-z][a-z0-9_-]{0,63})(?:@([0-9]+))?$/;

const ENDPOINTS = [
  ["GET", "/api/setup", "注册状态（无密钥）"],
  ["GET", "/api/setup/providers", "厂商目录"],
  ["POST", "/api/setup/profile", "本地注册 / 更新 profile"],
  ["POST", "/api/setup/provider", "保存 BYOK（可选）"],
  ["POST", "/api/setup/check", "格式检查（不出网）"],
  ["GET", "/api/personas", "Persona 目录（只读）"],
  ["GET", "/api/personas/{id}", "Persona 详情与展开技能（只读）"],
  ["POST", "/api/personas", "新建 Persona（expected=0）"],
  ["POST", "/api/personas/{id}/revisions", "发布 Persona 新版本（expected=当前版本）"],
  ["GET", "/api/skills", "Skill 目录（只读）"],
  ["GET", "/api/skills/{id}", "Skill 详情（只读）"],
  ["POST", "/api/skills", "新建 Skill（expected=0）"],
  ["POST", "/api/skills/{id}/revisions", "发布 Skill 新版本（expected=当前版本）"],
];

function errorText(err) {
  if (err == null) return "未知错误";
  if (typeof err === "string") return err;
  if (err.message) return String(err.message);
  return String(err);
}

function textOf(value, fallback = "—") {
  if (value == null || value === "") return fallback;
  return String(value);
}

function revisionOf(item) {
  if (!item) return 0;
  const raw = item.revision === undefined ? item.latestRevision : item.revision;
  const value = Number(raw);
  return Number.isSafeInteger(value) && value >= 0 ? value : 0;
}

function chip(label, strong = false) {
  return el("span", {
    class: strong ? "setup-chip setup-chip-strong" : "setup-chip",
    text: String(label),
  });
}

function chipList(tools) {
  const values = Array.isArray(tools) ? tools : [];
  if (!values.length) return el("span", { class: "setup-hint", text: "无工具" });
  return el("span", { class: "setup-chips" }, ...values.map((tool) => chip(tool)));
}

function parseSkillRefs(raw) {
  const refs = [];
  const lines = String(raw == null ? "" : raw).split(/\r?\n/);
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index].trim();
    if (!line) continue;
    const match = SKILL_REF_RE.exec(line);
    if (!match) {
      return { error: `skills 第 ${index + 1} 行格式错误：每行应为 id 或 id@revision。` };
    }
    const revision = match[2] === undefined ? 0 : Number(match[2]);
    if (!Number.isSafeInteger(revision) || revision < 0) {
      return { error: `skills 第 ${index + 1} 行的 revision 必须是非负整数。` };
    }
    refs.push({ id: match[1], revision });
  }
  return { refs };
}

function parseTools(raw) {
  const tools = [];
  const seen = new Set();
  const lines = String(raw == null ? "" : raw).split(/\r?\n/);
  for (const line of lines) {
    const tool = line.trim();
    if (!tool || seen.has(tool)) continue;
    seen.add(tool);
    tools.push(tool);
  }
  if (!tools.length) return { error: "tools 至少需要一个非空行。" };
  return { tools };
}

export function mount(root, ctx) {
  const body = root.querySelector("#setup-body");
  const panel = document.getElementById("setup-panel");
  const closeBtn = document.getElementById("setup-close");
  let state = null;
  let providers = [];
  let busy = false;
  let message = "";

  const catalog = {
    loaded: false,
    loading: false,
    error: "",
    personas: [],
    skills: [],
    persona: null,
    skill: null,
    personaDetail: null,
    skillDetail: null,
    personaDetailError: "",
    skillDetailError: "",
    personaDetailLoading: false,
    skillDetailLoading: false,
    personaBusy: false,
    skillBusy: false,
    personaDraft: null,
    skillDraft: null,
    message: "",
    messageTone: "",
  };
  let catalogHost = null;
  let catalogToken = 0;
  let personaToken = 0;
  let skillToken = 0;

  function field(label, control, hint) {
    if (!control.id) control.id = `setup-field-${control.name || "input"}`;
    return el(
      "label",
      { class: "setup-field", for: control.id },
      el("span", { class: "setup-label", text: label }),
      control,
      hint ? el("span", { class: "setup-hint", text: hint }) : null,
    );
  }

  function input(name, value, type = "text", placeholder = "") {
    return el("input", {
      class: "setup-input",
      name,
      type,
      value: value || "",
      placeholder,
      autocomplete: "off",
      spellcheck: "false",
    });
  }

  function button(text, onclick, disabled) {
    return el("button", {
      class: "setup-btn",
      type: "button",
      text,
      disabled: Boolean(disabled) || busy,
      onclick: busy ? null : onclick,
    });
  }

  function statusLine() {
    if (!state) return "读状态中…";
    if (!state.registered) return "未注册：先填本地账户，再配 BYOK。";
    const profile = state.profile || {};
    const provider = state.provider || {};
    const key = state.key_set ? `已保存（${provider.key_hint || "…"}）` : "未保存";
    return `已注册：${profile.name || profile.owner} · ${profile.owner}/${profile.project} · ${profile.workspace} · ${provider.vendor || "无厂商"}/${provider.model || "无模型"} · 密钥 ${key}`;
  }

  function densitySection() {
    const options = [
      ["compact", "紧凑"],
      ["default", "默认"],
      ["comfortable", "宽松"],
    ];
    return el("div", { class: "setup-section" },
      el("h3", { text: "界面密度" }),
      el("div", { class: "setup-density" },
        ...options.map(([value, label]) =>
          el("button", {
            class: "setup-density-btn",
            type: "button",
            text: label,
            "aria-pressed": ctx.state.density === value ? "true" : "false",
            onclick: () => ctx.setDensity(value),
          }),
        ),
      ),
    );
  }

  function profileForm() {
    const profile = (state && state.profile) || {};
    const form = el("form", {
      class: "setup-form",
      onsubmit: (event) => {
        event.preventDefault();
        saveProfile(event.currentTarget);
      },
    },
      el("h3", { text: "1 本地注册" }),
      field("显示名", input("name", profile.name, "text", "Alice")),
      field("owner（虚拟根第一段）", input("owner", profile.owner, "text", "alice")),
      field("project（虚拟根第二段）", input("project", profile.project, "text", "my-project")),
      field("世界根（真实目录）", input("workspace", profile.workspace, "text", "C:\\Work\\my-project")),
      button("注册 / 更新", () => form.requestSubmit()),
    );
    return form;
  }

  function providerForm() {
    const provider = (state && state.provider) || {};
    const vendorSelect = el("select", { class: "setup-input", name: "vendor" });
    for (const item of providers) {
      const option = el("option", { value: item.vendor, text: `${item.vendor} · ${item.wire}` });
      if (provider.vendor === item.vendor) option.selected = true;
      vendorSelect.append(option);
    }
    const custom = el("option", { value: "__custom", text: "自定义网关地址" });
    if (provider.vendor && !providers.some((item) => item.vendor === provider.vendor)) custom.selected = true;
    vendorSelect.append(custom);
    const gateway = input("gateway", provider.vendor && !providers.some((item) => item.vendor === provider.vendor) ? provider.vendor : "", "url", "http://127.0.0.1:8000/v1");
    gateway.hidden = vendorSelect.value !== "__custom";

    const form = el("form", {
      class: "setup-form",
      onsubmit: (event) => {
        event.preventDefault();
        saveProvider(event.currentTarget);
      },
    },
      el("h3", { text: "2 BYOK" }),
      field("厂商", vendorSelect, "自定义网关按 OpenAI 形状发。"),
      field("网关地址（仅自定义时填）", gateway),
      field("模型", input("model", provider.model, "text", "gpt-5.2")),
      field("API key", input("api_key", "", "password", "只在保存时上传一次，不回显"), "留空 = 沿用同厂商已保存的密钥。"),
      button("保存密钥", () => form.requestSubmit()),
    );
    vendorSelect.addEventListener("change", () => {
      gateway.hidden = vendorSelect.value !== "__custom";
    });
    return form;
  }

  function checkActions() {
    return el("div", { class: "setup-actions" },
      button("检查格式", check, !state || !state.registered),
    );
  }

  function render() {
    if (!body) return;
    body.replaceChildren();
    body.append(
      el("p", { class: "setup-note", text: statusLine() }),
      el("p", { class: "setup-warn", text: "注册与 BYOK 会写盘；Persona / Skill 目录会直接创建或发布版本。发送消息、保存文件等动作在各自工作区完成，格式检查不出网。" }),
      densitySection(),
    );
    if (message) {
      body.append(el("p", { class: "setup-msg", role: "status", "aria-live": "polite", text: message }));
    }
    body.append(profileForm(), providerForm(), checkActions());

    const catalogSection = el("section", {
      class: "setup-catalog",
      "aria-labelledby": "setup-catalog-title",
    });
    catalogHost = catalogSection;
    body.append(catalogSection);

    body.append(el("h3", { text: "接口（当前 host 路由）" }));
    body.append(el("p", { class: "setup-hint", text: "写端点需要 X-Reassay: 1（CSRF）。密钥只落盘、不回读；目录写入共用 .reassay/personas.json。" }));
    body.append(el("table", { class: "setup-table" },
      el("tbody", null, ...ENDPOINTS.map(([method, path, desc]) =>
        el("tr", null,
          el("td", { class: "setup-method", text: method }),
          el("td", { class: "setup-path", text: path }),
          el("td", { text: desc }),
        ),
      )),
    ));

    renderCatalog();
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
      message = `读状态失败：${errorText(err)}`;
    }
    render();
  }

  async function saveProfile(form) {
    if (!form || busy) return;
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
      message = `注册失败：${errorText(err)}`;
    }
    busy = false;
    render();
  }

  async function saveProvider(form) {
    if (!form || busy) return;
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
      message = `保存失败：${errorText(err)}`;
    }
    busy = false;
    render();
  }

  async function check() {
    if (busy) return;
    busy = true;
    message = "检查中…";
    render();
    try {
      const result = await ctx.api.setupCheck();
      const bad = (result.checks || []).filter((item) => !item.ok).map((item) => item.name);
      message = result.ok ? result.note : `还差：${bad.join(", ")}。${result.note}`;
    } catch (err) {
      message = `检查失败：${errorText(err)}`;
    }
    busy = false;
    render();
  }

  function callApi(name, method, path, args, payload) {
    const api = ctx.api || {};
    if (typeof api[name] === "function") return api[name](...args);
    if (typeof api.request === "function") {
      return method === "GET" ? api.request("GET", path) : api.request("POST", path, payload);
    }
    return Promise.reject(new Error(`api.js 缺少 ${name}()，目录暂不可用`));
  }

  async function loadCatalog() {
    const token = ++catalogToken;
    catalog.loading = true;
    catalog.error = "";
    renderCatalog();
    try {
      const [personaData, skillData] = await Promise.all([
        callApi("personas", "GET", "/api/personas", [], undefined),
        callApi("skills", "GET", "/api/skills", [], undefined),
      ]);
      if (token !== catalogToken) return;
      catalog.personas = Array.isArray(personaData && personaData.personas) ? personaData.personas : [];
      catalog.skills = Array.isArray(skillData && skillData.skills) ? skillData.skills : [];
      catalog.loaded = true;
      if (catalog.persona && !catalog.personas.some((item) => item.id === catalog.persona.id)) {
        catalog.persona = null;
        catalog.personaDetail = null;
        catalog.personaDetailError = "";
        catalog.personaDraft = null;
      }
      if (catalog.skill && !catalog.skills.some((item) => item.id === catalog.skill.id)) {
        catalog.skill = null;
        catalog.skillDetail = null;
        catalog.skillDetailError = "";
        catalog.skillDraft = null;
      }
    } catch (err) {
      if (token !== catalogToken) return;
      catalog.error = `目录加载失败：${errorText(err)}`;
      catalog.loaded = false;
      catalog.personas = [];
      catalog.skills = [];
      catalog.persona = null;
      catalog.skill = null;
      catalog.personaDetail = null;
      catalog.skillDetail = null;
      catalog.personaDraft = null;
      catalog.skillDraft = null;
    } finally {
      if (token === catalogToken) {
        catalog.loading = false;
        renderCatalog();
      }
    }
  }

  async function refreshCatalog() {
    await loadCatalog();
    if (catalog.persona) await loadPersonaDetail(catalog.persona.id, true);
    if (catalog.skill) await loadSkillDetail(catalog.skill.id, true);
  }

  async function loadPersonaDetail(id, quiet = false) {
    const token = ++personaToken;
    catalog.personaDetailLoading = true;
    catalog.personaDetailError = "";
    if (!quiet) {
      catalog.personaDetail = null;
      renderCatalog();
    }
    try {
      const detail = await callApi("persona", "GET", `/api/personas/${encodeURIComponent(id)}`, [id], undefined);
      if (token !== personaToken) return;
      if (!catalog.persona || catalog.persona.id !== id) return;
      catalog.personaDetail = detail;
      if (detail && detail.persona) {
        catalog.persona = { id, revision: revisionOf(detail.persona) };
      }
    } catch (err) {
      if (token !== personaToken) return;
      if (!catalog.persona || catalog.persona.id !== id) return;
      catalog.personaDetailError = `读取 Persona 详情失败：${errorText(err)}`;
    } finally {
      if (token === personaToken) {
        catalog.personaDetailLoading = false;
        renderCatalog();
      }
    }
  }

  async function loadSkillDetail(id, quiet = false) {
    const token = ++skillToken;
    catalog.skillDetailLoading = true;
    catalog.skillDetailError = "";
    if (!quiet) {
      catalog.skillDetail = null;
      renderCatalog();
    }
    try {
      const detail = await callApi("skill", "GET", `/api/skills/${encodeURIComponent(id)}`, [id], undefined);
      if (token !== skillToken) return;
      if (!catalog.skill || catalog.skill.id !== id) return;
      catalog.skillDetail = detail;
      if (detail && detail.skill) {
        catalog.skill = { id, revision: revisionOf(detail.skill) };
      }
    } catch (err) {
      if (token !== skillToken) return;
      if (!catalog.skill || catalog.skill.id !== id) return;
      catalog.skillDetailError = `读取 Skill 详情失败：${errorText(err)}`;
    } finally {
      if (token === skillToken) {
        catalog.skillDetailLoading = false;
        renderCatalog();
      }
    }
  }

  function setCatalogMessage(text, tone = "") {
    catalog.message = text;
    catalog.messageTone = tone;
  }

  function selectPersona(id) {
    if (catalog.persona && catalog.persona.id === id) {
      catalog.persona = null;
      catalog.personaDetail = null;
      catalog.personaDetailError = "";
      catalog.personaDraft = null;
      setCatalogMessage("");
      renderCatalog();
      return;
    }
    catalog.persona = { id, revision: 0 };
    catalog.personaDetail = null;
    catalog.personaDetailError = "";
    catalog.personaDraft = null;
    setCatalogMessage("");
    loadPersonaDetail(id);
  }

  function selectSkill(id) {
    if (catalog.skill && catalog.skill.id === id) {
      catalog.skill = null;
      catalog.skillDetail = null;
      catalog.skillDetailError = "";
      catalog.skillDraft = null;
      setCatalogMessage("");
      renderCatalog();
      return;
    }
    catalog.skill = { id, revision: 0 };
    catalog.skillDetail = null;
    catalog.skillDetailError = "";
    catalog.skillDraft = null;
    setCatalogMessage("");
    loadSkillDetail(id);
  }

  function clearPersonaSelection() {
    catalog.persona = null;
    catalog.personaDetail = null;
    catalog.personaDetailError = "";
    catalog.personaDraft = null;
    setCatalogMessage("");
    renderCatalog();
  }

  function clearSkillSelection() {
    catalog.skill = null;
    catalog.skillDetail = null;
    catalog.skillDetailError = "";
    catalog.skillDraft = null;
    setCatalogMessage("");
    renderCatalog();
  }

  function catalogField(label, control, hint) {
    return el("label", { class: "setup-field", for: control.id },
      el("span", { class: "setup-label", text: label }),
      control,
      hint ? el("span", { class: "setup-hint", text: hint }) : null,
    );
  }

  function catalogTextarea(id, name, value, rows, placeholder) {
    return el("textarea", {
      class: "setup-input setup-textarea",
      id,
      name,
      rows: String(rows),
      placeholder,
      spellcheck: "false",
    }, value || "");
  }

  function personaRow(item) {
    const selected = Boolean(catalog.persona && catalog.persona.id === item.id);
    const skills = Array.isArray(item.skills) ? item.skills : [];
    return el("li", null,
      el("button", {
        class: "setup-row",
        type: "button",
        "aria-pressed": selected ? "true" : "false",
        onclick: () => selectPersona(item.id),
      },
        el("span", { class: "setup-row-main" },
          el("span", { class: "setup-row-id", text: textOf(item.id) }),
          el("span", { class: "setup-row-name", text: textOf(item.name) }),
          el("span", { class: "setup-row-rev", text: `rev ${revisionOf(item)}` }),
          el("span", { class: "setup-row-meta", text: `${skills.length} skills` }),
        ),
      ),
    );
  }

  function skillRow(item) {
    const selected = Boolean(catalog.skill && catalog.skill.id === item.id);
    return el("li", null,
      el("button", {
        class: "setup-row",
        type: "button",
        "aria-pressed": selected ? "true" : "false",
        onclick: () => selectSkill(item.id),
      },
        el("span", { class: "setup-row-main" },
          el("span", { class: "setup-row-id", text: textOf(item.id) }),
          el("span", { class: "setup-row-name", text: textOf(item.name) }),
          el("span", { class: "setup-row-rev", text: `rev ${revisionOf(item)}` }),
        ),
        el("span", { class: "setup-row-tools" }, chipList(item.tools)),
      ),
    );
  }

  function personaDetail() {
    if (!catalog.persona) {
      return el("p", { class: "setup-hint", text: "选中 Persona 查看 prompt 与技能；选中后可发布新版本。" });
    }
    if (catalog.personaDetailLoading) {
      return el("p", { class: "setup-hint", text: "正在读取 Persona 详情…" });
    }
    if (catalog.personaDetailError) {
      return el("div", { class: "setup-catalog-error", role: "alert" },
        el("span", { text: catalog.personaDetailError }),
        el("button", {
          class: "setup-btn",
          type: "button",
          text: "重试",
          onclick: () => loadPersonaDetail(catalog.persona.id),
        }),
      );
    }
    const detail = catalog.personaDetail;
    if (!detail || !detail.persona) {
      return el("p", { class: "setup-hint", text: "没有读到 Persona 详情。" });
    }
    const persona = detail.persona;
    const skills = Array.isArray(detail.skills) ? detail.skills : [];
    return el("div", { class: "setup-detail" },
      el("p", { class: "setup-hint", text: `${textOf(persona.description, "无描述")} · rev ${revisionOf(persona)} · ${skills.length} skills` }),
      el("details", { class: "setup-fold", open: true },
        el("summary", { text: "Prompt" }),
        el("pre", { class: "setup-preview", text: textOf(persona.prompt, "—") }),
      ),
      el("h5", { text: "Skills" }),
      skills.length
        ? el("div", null, ...skills.map((skill) =>
          el("div", { class: "setup-detail-skill" },
            el("div", { class: "setup-detail-skill-head" },
              chip(`${skill.id}@${revisionOf(skill)}`, true),
              el("span", { text: textOf(skill.name, "") }),
            ),
            chipList(skill.tools),
          ),
        ))
        : el("p", { class: "setup-hint", text: "这个 Persona 没有引用 Skill。" }),
    );
  }

  function skillDetail() {
    if (!catalog.skill) {
      return el("p", { class: "setup-hint", text: "选中 Skill 查看 instructions；选中后可发布新版本。" });
    }
    if (catalog.skillDetailLoading) {
      return el("p", { class: "setup-hint", text: "正在读取 Skill 详情…" });
    }
    if (catalog.skillDetailError) {
      return el("div", { class: "setup-catalog-error", role: "alert" },
        el("span", { text: catalog.skillDetailError }),
        el("button", {
          class: "setup-btn",
          type: "button",
          text: "重试",
          onclick: () => loadSkillDetail(catalog.skill.id),
        }),
      );
    }
    const detail = catalog.skillDetail;
    if (!detail || !detail.skill) {
      return el("p", { class: "setup-hint", text: "没有读到 Skill 详情。" });
    }
    const skill = detail.skill;
    return el("div", { class: "setup-detail" },
      el("p", { class: "setup-hint", text: `${textOf(skill.description, "无描述")} · rev ${revisionOf(skill)}` }),
      el("details", { class: "setup-fold", open: true },
        el("summary", { text: "Instructions" }),
        el("pre", { class: "setup-preview", text: textOf(skill.instructions, "—") }),
      ),
      el("h5", { text: "Tools" }),
      chipList(skill.tools),
    );
  }

  function personaForm() {
    const editing = Boolean(catalog.persona);
    const detail = catalog.personaDetail;
    const persona = detail && detail.persona ? detail.persona : null;
    const draft = catalog.personaDraft;
    const source = draft || persona || {};
    const idValue = editing ? catalog.persona.id : draft ? draft.id : "";
    const skillsValue = draft
      ? draft.skills
      : persona && Array.isArray(persona.skills)
        ? persona.skills.map((ref) => `${ref.id}@${revisionOf(ref)}`).join("\n")
        : "";
    const submitDisabled = catalog.personaBusy || (editing && !persona);
    const submitText = catalog.personaBusy ? "提交中…" : editing ? "发布新版本" : "创建 Persona";
    const idInput = el("input", {
      class: "setup-input",
      id: "setup-persona-id",
      name: "id",
      type: "text",
      value: idValue,
      placeholder: "general",
      autocomplete: "off",
      spellcheck: "false",
      readonly: editing,
    });
    const nameInput = el("input", {
      class: "setup-input",
      id: "setup-persona-name",
      name: "name",
      type: "text",
      value: textOf(source.name, ""),
      placeholder: "通用",
      autocomplete: "off",
      spellcheck: "false",
    });
    const descriptionInput = el("input", {
      class: "setup-input",
      id: "setup-persona-description",
      name: "description",
      type: "text",
      value: textOf(source.description, ""),
      placeholder: "一句话说明用途",
      autocomplete: "off",
      spellcheck: "false",
    });
    const promptInput = catalogTextarea("setup-persona-prompt", "prompt", source.prompt, 4, "Persona 的 system prompt");
    const skillsInput = catalogTextarea("setup-persona-skills", "skills", skillsValue, 4, "explore@1\nchange@2\nreview");
    const submit = el("button", {
      class: "setup-btn",
      type: "submit",
      text: submitText,
      disabled: submitDisabled,
    });
    const cancel = el("button", {
      class: "setup-btn",
      type: "button",
      text: "转为新建",
      onclick: clearPersonaSelection,
    });
    const form = el("form", {
      class: "setup-catalog-form",
      onsubmit: (event) => {
        event.preventDefault();
        submitPersona(form);
      },
    },
      el("h4", { text: editing ? "发布 Persona 新版本" : "新建 Persona" }),
      el("p", {
        class: "setup-hint",
        text: editing
          ? persona
            ? `当前 rev ${revisionOf(persona)}，发布后为 rev ${revisionOf(persona) + 1}；id 不可改。`
            : catalog.personaDetailError
              ? "详情读取失败，先重试读取详情；详情可用前不能发布。"
              : "正在读取当前版本…"
          : "skills 每行 id@revision；只写 id 表示 revision 0（最新）。",
      }),
      catalogField("id", idInput),
      catalogField("name", nameInput),
      catalogField("description", descriptionInput),
      catalogField("prompt", promptInput),
      catalogField("skills", skillsInput),
      el("div", { class: "setup-catalog-actions" },
        submit,
        editing ? cancel : null,
      ),
    );
    form.addEventListener("input", () => {
      const data = new FormData(form);
      catalog.personaDraft = {
        id: String(data.get("id") || ""),
        name: String(data.get("name") || ""),
        description: String(data.get("description") || ""),
        prompt: String(data.get("prompt") || ""),
        skills: String(data.get("skills") || ""),
      };
    });
    return form;
  }

  function skillForm() {
    const editing = Boolean(catalog.skill);
    const detail = catalog.skillDetail;
    const skill = detail && detail.skill ? detail.skill : null;
    const draft = catalog.skillDraft;
    const source = draft || skill || {};
    const idValue = editing ? catalog.skill.id : draft ? draft.id : "";
    const toolsValue = draft ? draft.tools : skill && Array.isArray(skill.tools) ? skill.tools.join("\n") : "";
    const submitDisabled = catalog.skillBusy || (editing && !skill);
    const submitText = catalog.skillBusy ? "提交中…" : editing ? "发布新版本" : "创建 Skill";
    const idInput = el("input", {
      class: "setup-input",
      id: "setup-skill-id",
      name: "id",
      type: "text",
      value: idValue,
      placeholder: "explore",
      autocomplete: "off",
      spellcheck: "false",
      readonly: editing,
    });
    const nameInput = el("input", {
      class: "setup-input",
      id: "setup-skill-name",
      name: "name",
      type: "text",
      value: textOf(source.name, ""),
      placeholder: "代码探索",
      autocomplete: "off",
      spellcheck: "false",
    });
    const descriptionInput = el("input", {
      class: "setup-input",
      id: "setup-skill-description",
      name: "description",
      type: "text",
      value: textOf(source.description, ""),
      placeholder: "一句话说明用途",
      autocomplete: "off",
      spellcheck: "false",
    });
    const instructionsInput = catalogTextarea("setup-skill-instructions", "instructions", source.instructions, 4, "Skill 的 instructions");
    const toolsInput = catalogTextarea("setup-skill-tools", "tools", toolsValue, 3, "read_file\nlist_files");
    const submit = el("button", {
      class: "setup-btn",
      type: "submit",
      text: submitText,
      disabled: submitDisabled,
    });
    const cancel = el("button", {
      class: "setup-btn",
      type: "button",
      text: "转为新建",
      onclick: clearSkillSelection,
    });
    const form = el("form", {
      class: "setup-catalog-form",
      onsubmit: (event) => {
        event.preventDefault();
        submitSkill(form);
      },
    },
      el("h4", { text: editing ? "发布 Skill 新版本" : "新建 Skill" }),
      el("p", {
        class: "setup-hint",
        text: editing
          ? skill
            ? `当前 rev ${revisionOf(skill)}，发布后为 rev ${revisionOf(skill) + 1}；id 不可改。`
            : catalog.skillDetailError
              ? "详情读取失败，先重试读取详情；详情可用前不能发布。"
              : "正在读取当前版本…"
          : "tools 每行一个名字，提交时去空白、去重并保持顺序。",
      }),
      catalogField("id", idInput),
      catalogField("name", nameInput),
      catalogField("description", descriptionInput),
      catalogField("instructions", instructionsInput),
      catalogField("tools", toolsInput),
      el("div", { class: "setup-catalog-actions" },
        submit,
        editing ? cancel : null,
      ),
    );
    form.addEventListener("input", () => {
      const data = new FormData(form);
      catalog.skillDraft = {
        id: String(data.get("id") || ""),
        name: String(data.get("name") || ""),
        description: String(data.get("description") || ""),
        instructions: String(data.get("instructions") || ""),
        tools: String(data.get("tools") || ""),
      };
    });
    return form;
  }

  function catalogColumn(title, count, list, detail, form) {
    return el("div", { class: "setup-catalog-col" },
      el("h4", null,
        el("span", { text: title }),
        el("span", { class: "setup-catalog-count", text: String(count) }),
      ),
      list,
      detail,
      form,
    );
  }

  function personaList() {
    const list = el("ul", { class: "setup-catalog-list", "aria-label": "Persona 列表" });
    if (!catalog.personas.length) {
      list.append(el("li", { class: "setup-note", text: "还没有 Persona。" }));
      return list;
    }
    for (const item of catalog.personas) list.append(personaRow(item));
    return list;
  }

  function skillList() {
    const list = el("ul", { class: "setup-catalog-list", "aria-label": "Skill 列表" });
    if (!catalog.skills.length) {
      list.append(el("li", { class: "setup-note", text: "还没有 Skill。" }));
      return list;
    }
    for (const item of catalog.skills) list.append(skillRow(item));
    return list;
  }

  function renderCatalog() {
    if (!catalogHost) return;
    const nodes = [];
    nodes.push(el("header", { class: "setup-catalog-head" },
      el("div", null,
        el("h3", { id: "setup-catalog-title", text: "3 Persona / Skill 目录" }),
        el("p", { class: "setup-hint", text: "目录只读预览；选中条目后可创建或发布新版本。" }),
      ),
      el("button", {
        class: "setup-btn",
        type: "button",
        text: catalog.loading ? "刷新中…" : "刷新",
        disabled: catalog.loading,
        onclick: refreshCatalog,
      }),
    ));
    nodes.push(el("p", {
      class: "setup-catalog-msg",
      role: "status",
      "aria-live": "polite",
      "data-tone": catalog.messageTone || null,
      text: catalog.message || (catalog.loading && !catalog.loaded ? "正在读取目录…" : ""),
    }));
    if (catalog.error) {
      nodes.push(el("div", { class: "setup-catalog-error", role: "alert" },
        el("span", { text: catalog.error }),
        el("button", {
          class: "setup-btn",
          type: "button",
          text: "重试",
          disabled: catalog.loading,
          onclick: loadCatalog,
        }),
      ));
    }
    if (!catalog.loaded && !catalog.personas.length && !catalog.skills.length) {
      if (!catalog.error) {
        nodes.push(el("p", { class: "setup-note", text: catalog.loading ? "目录加载中，注册表单仍可使用。" : "目录尚未加载。" }));
      }
      catalogHost.replaceChildren(...nodes);
      return;
    }
    nodes.push(el("div", { class: "setup-catalog-columns" },
      catalogColumn("Persona", catalog.personas.length, personaList(), personaDetail(), personaForm()),
      catalogColumn("Skill", catalog.skills.length, skillList(), skillDetail(), skillForm()),
    ));
    catalogHost.replaceChildren(...nodes);
  }

  function showValidation(problems) {
    setCatalogMessage(problems.join(" "), "error");
    renderCatalog();
  }

  async function submitPersona(form) {
    if (catalog.personaBusy) return;
    const editing = Boolean(catalog.persona);
    const current = catalog.personaDetail && catalog.personaDetail.persona ? catalog.personaDetail.persona : null;
    if (editing && !current) {
      showValidation(["当前版本尚未读取，请稍后重试。"]);
      return;
    }
    const data = new FormData(form);
    const id = editing ? catalog.persona.id : String(data.get("id") || "").trim();
    const name = String(data.get("name") || "").trim();
    const description = String(data.get("description") || "").trim();
    const prompt = String(data.get("prompt") || "");
    const parsed = parseSkillRefs(data.get("skills"));
    const problems = [];
    if (!id) problems.push("id 必填。");
    else if (!ID_RE.test(id)) problems.push("id 需匹配 ^[a-z][a-z0-9_-]{0,63}$。");
    if (!name) problems.push("name 必填。");
    if (!prompt.trim()) problems.push("prompt 必填。");
    if (parsed.error) problems.push(parsed.error);
    if (editing && revisionOf(current) < 1) problems.push("当前版本号无效，请刷新后重试。");
    if (problems.length) {
      showValidation(problems);
      return;
    }
    const payload = {
      id,
      name,
      description,
      prompt,
      skills: parsed.refs,
      expected: editing ? revisionOf(current) : 0,
    };
    catalog.personaBusy = true;
    setCatalogMessage(editing ? "正在发布…" : "正在创建…");
    renderCatalog();
    try {
      const result = editing
        ? await callApi("publishPersona", "POST", `/api/personas/${encodeURIComponent(id)}/revisions`, [id, payload], payload)
        : await callApi("createPersona", "POST", "/api/personas", [payload], payload);
      const published = result && result.persona ? result.persona : null;
      const revision = revisionOf(published);
      setCatalogMessage(editing
        ? `已发布 ${id}${revision ? ` rev ${revision}` : " 新版本"}。`
        : `已创建 ${id}${revision ? ` rev ${revision}` : ""}。`);
      catalog.persona = { id, revision: revision || (editing ? revisionOf(current) + 1 : 1) };
      catalog.personaDraft = null;
      await loadCatalog();
      await loadPersonaDetail(id, true);
    } catch (err) {
      if (editing && err && err.status === 409) {
        setCatalogMessage("版本冲突，已刷新到最新，请重试", "attention");
        catalog.personaDraft = null;
        await loadCatalog();
        await loadPersonaDetail(id, true);
      } else {
        setCatalogMessage(`${editing ? "发布" : "创建"}失败：${errorText(err)}`, "error");
      }
    } finally {
      catalog.personaBusy = false;
      renderCatalog();
    }
  }

  async function submitSkill(form) {
    if (catalog.skillBusy) return;
    const editing = Boolean(catalog.skill);
    const current = catalog.skillDetail && catalog.skillDetail.skill ? catalog.skillDetail.skill : null;
    if (editing && !current) {
      showValidation(["当前版本尚未读取，请稍后重试。"]);
      return;
    }
    const data = new FormData(form);
    const id = editing ? catalog.skill.id : String(data.get("id") || "").trim();
    const name = String(data.get("name") || "").trim();
    const description = String(data.get("description") || "").trim();
    const instructions = String(data.get("instructions") || "");
    const parsed = parseTools(data.get("tools"));
    const problems = [];
    if (!id) problems.push("id 必填。");
    else if (!ID_RE.test(id)) problems.push("id 需匹配 ^[a-z][a-z0-9_-]{0,63}$。");
    if (!name) problems.push("name 必填。");
    if (!instructions.trim()) problems.push("instructions 必填。");
    if (parsed.error) problems.push(parsed.error);
    if (editing && revisionOf(current) < 1) problems.push("当前版本号无效，请刷新后重试。");
    if (problems.length) {
      showValidation(problems);
      return;
    }
    const payload = {
      id,
      name,
      description,
      instructions,
      tools: parsed.tools,
      expected: editing ? revisionOf(current) : 0,
    };
    catalog.skillBusy = true;
    setCatalogMessage(editing ? "正在发布…" : "正在创建…");
    renderCatalog();
    try {
      const result = editing
        ? await callApi("publishSkill", "POST", `/api/skills/${encodeURIComponent(id)}/revisions`, [id, payload], payload)
        : await callApi("createSkill", "POST", "/api/skills", [payload], payload);
      const published = result && result.skill ? result.skill : null;
      const revision = revisionOf(published);
      setCatalogMessage(editing
        ? `已发布 ${id}${revision ? ` rev ${revision}` : " 新版本"}。`
        : `已创建 ${id}${revision ? ` rev ${revision}` : ""}。`);
      catalog.skill = { id, revision: revision || (editing ? revisionOf(current) + 1 : 1) };
      catalog.skillDraft = null;
      await loadCatalog();
      await loadSkillDetail(id, true);
    } catch (err) {
      if (editing && err && err.status === 409) {
        setCatalogMessage("版本冲突，已刷新到最新，请重试", "attention");
        catalog.skillDraft = null;
        await loadCatalog();
        await loadSkillDetail(id, true);
      } else {
        setCatalogMessage(`${editing ? "发布" : "创建"}失败：${errorText(err)}`, "error");
      }
    } finally {
      catalog.skillBusy = false;
      renderCatalog();
    }
  }

  function open() {
    if (!panel) return;
    panel.hidden = false;
    refresh();
    loadCatalog();
  }

  function close() {
    if (!panel) return;
    panel.hidden = true;
  }

  if (closeBtn) closeBtn.addEventListener("click", close);
  if (panel) {
    panel.addEventListener("click", (event) => {
      if (event.target === panel) close();
    });
  }
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && panel && !panel.hidden) close();
  });

  const setupParam = new URLSearchParams(window.location.search).has("setup");
  if (setupParam) open();
  else {
    refresh();
    loadCatalog();
  }

  return { open, close, refresh, refreshCatalog };
}
