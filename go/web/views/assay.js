import { el } from "../dom.js";

const THINKING = [
  ["", "默认"],
  ["low", "低"],
  ["medium", "中"],
  ["high", "高"],
];
const COMPONENT_KINDS = [
  ["mcp", "MCP"],
  ["skill", "Skill"],
  ["tool", "Tool"],
];

function markNumber(node, source) {
  node.setAttribute("data-num", "");
  node.setAttribute("data-source", source);
  return node;
}

function text(value, fallback = "—") {
  if (value === null || value === undefined) return fallback;
  const out = String(value).trim();
  return out ? out : fallback;
}

function number(value, fallback = 0) {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
}

function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

function contentOf(revision) {
  const source = revision || {};
  return {
    provider: String(source.provider || ""),
    model: String(source.model || ""),
    persona: String(source.persona || ""),
    instructions: (Array.isArray(source.instructions) ? source.instructions : []).map(String),
    components: (Array.isArray(source.components) ? source.components : []).map((item) => ({
      kind: text(item && item.kind, "mcp"),
      id: String((item && item.id) || ""),
      version: String((item && item.version) || ""),
    })),
    budget: {
      contextTokens: number(source.budget && source.budget.contextTokens),
      maxSteps: number(source.budget && source.budget.maxSteps),
      concurrency: number(source.budget && source.budget.concurrency),
    },
    params: {
      temperature: number(source.params && source.params.temperature),
      maxOutput: number(source.params && source.params.maxOutput),
      thinking: text(source.params && source.params.thinking, ""),
    },
  };
}

function pad2(value) {
  return String(value).padStart(2, "0");
}

function absoluteTime(ms) {
  const value = Number(ms);
  if (!Number.isFinite(value) || value <= 0) return "—";
  const date = new Date(value);
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(
    date.getHours(),
  )}:${pad2(date.getMinutes())}`;
}

function relativeTime(ms) {
  const value = Number(ms);
  if (!Number.isFinite(value) || value <= 0) return "—";
  const delta = Math.max(0, Date.now() - value);
  const minutes = Math.floor(delta / 60000);
  if (minutes < 1) return "刚刚";
  if (minutes < 60) return `${minutes} 分钟前`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} 小时前`;
  const days = Math.floor(hours / 24);
  if (days <= 7) return `${days} 天前`;
  return absoluteTime(value);
}

function emptyRevision() {
  return {
    provider: "",
    model: "",
    persona: "",
    instructions: [],
    components: [],
    budget: { contextTokens: 0, maxSteps: 0, concurrency: 0 },
    params: { temperature: 0, maxOutput: 0, thinking: "" },
  };
}

function personaPinnedRevision(content) {
  const components = content && Array.isArray(content.components) ? content.components : [];
  const component = components.find((item) => item && item.kind === "persona");
  if (!component) return "";
  const value = String(component.version || "").trim();
  if (!value) return "";
  if (/^\d+$/.test(value)) {
    const revision = Number(value);
    return revision > 0 ? String(revision) : "";
  }
  return value;
}

export function mount(root, ctx) {
  root.textContent = "";

  let idSeq = 0;
  const nextId = (prefix) => `${prefix}-${++idSeq}`;

  const listCount = el("span", { class: "pane-sub" }, "—");
  const newButton = el("button", { class: "text-btn", type: "button" }, "+ 新建");
  const listBox = el("div", { class: "cfg-list" });
  const left = el(
    "aside",
    { class: "pane left", "data-panel": "left" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "Configurations"),
      listCount,
    ),
    el("div", { class: "cfg-list-top" }, newButton),
    listBox,
  );

  const experimentChip = el("span", { class: "cfg-chip", hidden: true });
  const centerBody = el("div", { class: "cfg-center" });
  const center = el(
    "section",
    { class: "pane center", "data-panel": "center" },
    el(
      "div",
      { class: "pane-head cfg-center-head" },
      el("span", { class: "pane-title" }, "当前版本"),
      experimentChip,
    ),
    centerBody,
  );

  const rightSub = el("span", { class: "pane-sub" }, "—");
  const inspector = el("div", { class: "inspector-scroll" });
  const right = el(
    "aside",
    { class: "pane right", "data-panel": "right" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "版本"),
      rightSub,
    ),
    inspector,
  );

  root.append(left, center, right);

  const state = {
    list: [],
    listLoading: true,
    listError: null,
    unavailable: false,
    selectedId: ctx.state.config || "",
    current: null,
    currentLoading: false,
    currentError: null,
    revisions: [],
    revisionsError: null,
    historyDetail: null,
    historyError: null,
    historyLoading: false,
    draft: null,
    base: null,
    dirty: false,
    creating: false,
    createName: "",
    createError: null,
    createBusy: false,
    publishBusy: false,
    conflict: false,
    actionMessage: "",
    actionError: "",
    actionKind: "",
    capOpen: false,
    personas: [],
    skills: [],
    personaDetail: {},
    catalogLoading: false,
    catalogError: null,
    catalogToken: 0,
    destroyed: false,
    token: 0,
    listToken: 0,
    historyToken: 0,
    experimentToken: 0,
    experimentId: ctx.state.experiment || "",
  };

  let headerRefs = null;

  function isDirty() {
    if (!state.draft || !state.base) return false;
    return JSON.stringify(state.draft) !== JSON.stringify(state.base);
  }

  function applyState() {
    const snap = ctx.state;
    const nextId = snap.config || "";
    if (nextId !== state.selectedId) {
      state.selectedId = nextId;
      state.creating = false;
      state.historyDetail = null;
      state.historyError = null;
      loadCurrent();
    }
    const nextExperiment = snap.experiment || "";
    if (nextExperiment !== state.experimentId) {
      state.experimentId = nextExperiment;
      loadExperiment();
    }
  }

  function syncHeader() {
    state.dirty = isDirty();
    if (!headerRefs) return;
    headerRefs.stateWord.textContent = state.conflict
      ? "有冲突"
      : state.dirty
        ? "未保存"
        : "已保存";
    const blocked = !state.dirty || state.publishBusy || state.conflict;
    headerRefs.publish.disabled = blocked;
    if (blocked) headerRefs.publish.setAttribute("data-text-disabled", "");
    else headerRefs.publish.removeAttribute("data-text-disabled");
    headerRefs.publish.textContent = state.publishBusy ? "发布中" : "发布版本";
  }

  async function loadList() {
    const token = ++state.listToken;
    state.listLoading = true;
    state.listError = null;
    try {
      const data = await ctx.api.configurations();
      if (token !== state.listToken) return;
      const list = data && Array.isArray(data.configurations) ? data.configurations : [];
      state.list = list;
      state.unavailable = false;
      if (!state.selectedId || !list.some((item) => item.id === state.selectedId)) {
        if (list.length) {
          state.selectedId = list[0].id;
          ctx.select("config", state.selectedId);
        } else {
          state.selectedId = "";
          state.current = null;
          state.draft = null;
          state.base = null;
          state.revisions = [];
          state.creating = true;
        }
      }
    } catch (err) {
      if (token !== state.listToken) return;
      state.list = [];
      state.listError = err || { status: 0, message: "请求失败" };
      state.unavailable = Boolean(err && (err.status === 404 || err.status === 0));
      state.current = null;
      state.draft = null;
      state.base = null;
      state.revisions = [];
    } finally {
      if (token !== state.listToken) return;
      state.listLoading = false;
      renderList();
      renderCenter();
      renderRight();
    }
  }

  async function loadCurrent() {
    const id = state.selectedId;
    const token = ++state.token;
    if (!id) {
      state.current = null;
      state.currentError = null;
      state.revisions = [];
      state.historyDetail = null;
      state.draft = null;
      state.base = null;
      renderCenter();
      renderRight();
      return;
    }
    state.currentLoading = true;
    state.currentError = null;
    state.revisionsError = null;
    state.historyDetail = null;
    state.historyError = null;
    state.conflict = false;
    state.actionMessage = "";
    state.actionError = "";
    state.actionKind = "";
    renderCenter();
    try {
      const [envelope, history] = await Promise.all([
        ctx.api.configuration(id),
        ctx.api.configurationRevisions(id),
      ]);
      if (token !== state.token) return;
      state.current = envelope;
      state.base = contentOf(envelope.revision);
      state.draft = clone(state.base);
      state.revisions = history && Array.isArray(history.revisions) ? history.revisions : [];
      state.dirty = false;
    } catch (err) {
      if (token !== state.token) return;
      state.current = null;
      state.currentError = err || { status: 0, message: "请求失败" };
      state.revisions = [];
      state.draft = null;
      state.base = null;
    } finally {
      if (token !== state.token) return;
      state.currentLoading = false;
      renderList();
      renderCenter();
      renderRight();
    }
  }

  async function loadHistoryDetail(revision) {
    const id = state.selectedId;
    if (!id) return;
    const token = ++state.historyToken;
    state.historyLoading = true;
    state.historyError = null;
    state.historyDetail = null;
    renderRight();
    try {
      const envelope = await ctx.api.configurationRevision(id, revision);
      if (token !== state.historyToken) return;
      state.historyDetail = envelope;
    } catch (err) {
      if (token !== state.historyToken) return;
      state.historyError = err || { status: 0, message: "请求失败" };
    } finally {
      if (token !== state.historyToken) return;
      state.historyLoading = false;
      renderRight();
    }
  }

  async function loadExperiment() {
    const id = state.experimentId;
    if (!id) {
      experimentChip.hidden = true;
      return;
    }
    const token = ++state.experimentToken;
    let object = null;
    try {
      const data = await ctx.api.objects("experiment");
      if (token !== state.experimentToken) return;
      const list = data && Array.isArray(data.objects) ? data.objects : [];
      object = list.find((item) => item && item.id === id) || null;
    } catch {
      object = null;
    }
    if (token !== state.experimentToken) return;
    const name = object && object.name ? object.name : id;
    const status = object && object.status ? object.status : "";
    experimentChip.textContent = status ? `${name} · ${status}` : name;
    experimentChip.title = status ? `Experiment：${name}（${status}）` : `Experiment：${name}`;
    experimentChip.hidden = false;
  }

  function apiCall(name, ...args) {
    const fn = ctx.api && ctx.api[name];
    if (typeof fn !== "function") {
      return Promise.reject({ status: 0, message: `${name} 接口未接线` });
    }
    return fn(...args);
  }

  function personaCacheKey(id, revision) {
    const pin = String(revision || "").trim();
    return pin ? `${id}@r${pin}` : `${id}@latest`;
  }

  function personaEntry(id, revision) {
    if (!id) return null;
    return state.personaDetail[personaCacheKey(id, revision)] || null;
  }

  function catalogPersona(id) {
    return state.personas.find((item) => item && item.id === id) || null;
  }

  function catalogSkill(id) {
    return state.skills.find((item) => item && item.id === id) || null;
  }

  function unionPersonaTools(skills, tools) {
    const set = new Set();
    for (const tool of Array.isArray(tools) ? tools : []) {
      const value = String(tool || "").trim();
      if (value) set.add(value);
    }
    for (const skill of Array.isArray(skills) ? skills : []) {
      for (const tool of Array.isArray(skill.tools) ? skill.tools : []) {
        const value = String(tool || "").trim();
        if (value) set.add(value);
      }
    }
    return [...set];
  }

  async function loadCatalogs() {
    const token = ++state.catalogToken;
    state.catalogLoading = true;
    state.catalogError = null;
    const results = await Promise.allSettled([apiCall("personas"), apiCall("skills")]);
    if (token !== state.catalogToken) return;
    const errors = [];
    const personaResult = results[0];
    const skillResult = results[1];
    if (personaResult.status === "fulfilled") {
      const data = personaResult.value;
      state.personas = data && Array.isArray(data.personas) ? data.personas : [];
    } else {
      const err = personaResult.reason || {};
      errors.push(`人格目录：${err.message || "读取失败"}`);
    }
    if (skillResult.status === "fulfilled") {
      const data = skillResult.value;
      state.skills = data && Array.isArray(data.skills) ? data.skills : [];
    } else {
      const err = skillResult.reason || {};
      errors.push(`技能目录：${err.message || "读取失败"}`);
    }
    state.catalogLoading = false;
    state.catalogError = errors.length ? { message: errors.join("；") } : null;
    if (personaResult.status === "fulfilled") {
      for (const key of Object.keys(state.personaDetail)) {
        if (key.endsWith("@latest")) delete state.personaDetail[key];
      }
    }
    refreshPersonaSection();
    renderRight();
  }

  function refreshPersonaSection() {
    const current = centerBody.querySelector("[data-persona-section]");
    if (!current || !state.draft) return;
    current.replaceWith(personaSection());
  }

  function ensurePersonaDetail(id, revision) {
    if (!id) return;
    const pin = String(revision || "").trim();
    const key = personaCacheKey(id, pin);
    if (state.personaDetail[key]) return;
    state.personaDetail[key] = { status: "loading", data: null, error: null };
    const request = pin ? apiCall("persona", id, number(pin)) : apiCall("persona", id);
    request
      .then((data) => {
        state.personaDetail[key] = { status: "ok", data, error: null };
      })
      .catch((err) => {
        state.personaDetail[key] = {
          status: "error",
          data: null,
          error: err || { status: 0, message: "请求失败" },
        };
      })
      .finally(() => {
        if (state.destroyed) return;
        if (state.draft) {
          const currentId = String(state.draft.persona || "").trim();
          const currentPin = personaPinnedRevision(state.draft);
          if (currentId === id && currentPin === pin) refreshPersonaDetail();
        }
        renderRight();
      });
  }

  function refreshPersonaDetail() {
    const box = centerBody.querySelector("[data-persona-detail]");
    if (!box) return;
    box.textContent = "";
    box.append(personaDetailBlock());
  }

  function personaDetailBlock() {
    const id = String((state.draft && state.draft.persona) || "").trim();
    if (!id) {
      return el("p", { class: "cfg-persona-note" }, "未选择人格：使用旧式工具模式。");
    }
    const pin = personaPinnedRevision(state.draft);
    const entry = personaEntry(id, pin);
    if (!entry || entry.status === "loading") {
      return el("p", { class: "cfg-persona-note" }, "…");
    }
    if (entry.status === "error") {
      const error = entry.error || { message: "请求失败" };
      return el(
        "div",
        { class: "cfg-warn" },
        el("span", {}, `人格详情读取失败：${error.message || "请求失败"}`),
        quietButton("重试", () => {
          delete state.personaDetail[personaCacheKey(id, pin)];
          ensurePersonaDetail(id, pin);
          refreshPersonaDetail();
          renderRight();
        }),
      );
    }
    const data = entry.data || {};
    const persona = data.persona || {};
    const skills = Array.isArray(data.skills) ? data.skills : [];
    const tools = unionPersonaTools(skills, data.tools);
    const meta = el(
      "div",
      { class: "cfg-persona-meta" },
      el("span", { class: "cfg-persona-id", title: id }, id),
      markNumber(
        el("span", { class: "cfg-persona-rev" }, `r${number(persona.revision)}`),
        "personas",
      ),
      el("span", {}, `${skills.length} skills`),
      el("span", {}, `${tools.length} tools`),
    );
    const chips = el("div", { class: "cfg-skill-chips" });
    for (const skill of skills) {
      const name = text(skill.name, skill.id);
      const chip = el("span", {
        class: "cfg-skill-chip",
        title: skill.description ? `${name} · ${skill.description}` : name,
      });
      chip.append(el("span", { class: "cfg-skill-chip-name" }, name));
      chip.append(
        markNumber(
          el("span", { class: "cfg-skill-chip-rev" }, `r${number(skill.revision)}`),
          "skills",
        ),
      );
      const skillTools = Array.isArray(skill.tools) ? skill.tools : [];
      for (const tool of skillTools) {
        chip.append(el("span", { class: "cfg-tool-tag" }, String(tool)));
      }
      if (!skillTools.length) {
        chip.append(el("span", { class: "cfg-tool-tag cfg-tool-tag-empty" }, "无工具"));
      }
      chips.append(chip);
    }
    if (!skills.length) {
      chips.append(el("span", { class: "cfg-persona-note" }, "该人格没有 skills"));
    }
    const toolBox = el(
      "div",
      { class: "cfg-persona-tools" },
      el("span", { class: "cfg-persona-tools-label" }, "工具"),
    );
    for (const tool of tools) {
      toolBox.append(el("span", { class: "cfg-tool-tag", title: tool }, tool));
    }
    if (!tools.length) {
      toolBox.append(el("span", { class: "cfg-persona-note" }, "无工具"));
    }
    const wrap = el("div", { class: "cfg-persona-detail-body" }, meta, chips, toolBox);
    const prompt = String(persona.prompt || "");
    if (prompt) {
      wrap.append(
        el(
          "details",
          { class: "cfg-persona-prompt-box" },
          el("summary", { class: "cfg-persona-prompt-summary" }, "Prompt 预览"),
          el("pre", { class: "cfg-persona-prompt" }, prompt),
        ),
      );
    }
    return wrap;
  }

  function renderList() {
    listBox.textContent = "";
    if (state.unavailable) {
      listCount.textContent = "—";
      newButton.hidden = true;
      return;
    }
    newButton.hidden = Boolean(state.listError);
    listCount.textContent = state.listLoading
      ? "…"
      : state.listError
        ? "—"
        : String(state.list.length);
    if (!state.listLoading && !state.listError) {
      markNumber(listCount, "configurations");
    } else {
      listCount.removeAttribute("data-num");
      listCount.removeAttribute("data-source");
    }

    if (state.listError) {
      listBox.append(el("p", { class: "empty" }, "读取失败"));
      return;
    }
    if (state.listLoading) {
      listBox.append(el("p", { class: "empty" }, "…"));
      return;
    }
    if (!state.list.length) {
      listBox.append(el("p", { class: "empty" }, "还没有 Configuration"));
      return;
    }
    for (const item of state.list) {
      const selected = item.id === state.selectedId;
      const name = el("span", { class: "cfg-name", title: item.name || item.id }, item.name || item.id);
      const rev = markNumber(
        el("span", { class: "cfg-rev" }, `rev ${number(item.latestRevision)}`),
        "configurations",
      );
      const row = el(
        "button",
        {
          class: `cfg-row${selected ? " selected" : ""}`,
          type: "button",
          title: `${item.name || item.id} · rev ${number(item.latestRevision)}`,
        },
        name,
        rev,
      );
      row.addEventListener("click", () => {
        if (item.id === state.selectedId && !state.creating) return;
        state.creating = false;
        state.selectedId = item.id;
        ctx.select("config", item.id);
        loadCurrent();
      });
      listBox.append(row);
    }
  }

  function renderCenter() {
    centerBody.textContent = "";
    headerRefs = null;
    if (state.unavailable) {
      centerBody.append(
        el(
          "div",
          { class: "banner" },
          el("strong", {}, "Configuration 服务未接线"),
          el("span", {}, (state.listError && state.listError.message) || "GET /api/configurations"),
          quietButton("重试", () => loadList()),
        ),
      );
      return;
    }
    if (state.listError) {
      centerBody.append(
        el(
          "div",
          { class: "banner" },
          el("strong", {}, "Configuration 读取失败"),
          el("span", {}, state.listError.message || "请求失败"),
          quietButton("重试", () => loadList()),
        ),
      );
      return;
    }
    if (state.creating || (!state.selectedId && !state.list.length && !state.listLoading)) {
      renderCreate();
      return;
    }
    if (state.currentLoading && !state.current) {
      centerBody.append(el("p", { class: "empty" }, "…"));
      return;
    }
    if (state.currentError) {
      centerBody.append(
        el(
          "div",
          { class: "banner" },
          el("strong", {}, "读取 Configuration 失败"),
          el("span", {}, state.currentError.message || "请求失败"),
          quietButton("重试", () => loadCurrent()),
        ),
      );
      return;
    }
    if (!state.current || !state.draft) {
      centerBody.append(el("p", { class: "empty" }, "还没有 Configuration"));
      return;
    }
    renderEditor();
  }

  function quietButton(label, action) {
    const button = el("button", { class: "text-btn", type: "button" }, label);
    button.addEventListener("click", action);
    return button;
  }

  function actionBanner() {
    if (state.conflict) {
      const banner = el(
        "div",
        { class: "banner", "data-tone": "attention" },
        el("strong", {}, "版本冲突"),
        el("span", {}, "这个 Configuration 已在别处更新。"),
        quietButton("重新载入", () => reloadCurrent()),
      );
      return banner;
    }
    if (state.actionError) {
      return el(
        "div",
        { class: "banner", "data-tone": "attention" },
        el("strong", {}, state.actionKind === "validation" ? "发布前检查" : "发布失败"),
        el("span", {}, state.actionError),
      );
    }
    if (state.actionMessage) {
      return el("div", { class: "banner" }, el("span", {}, state.actionMessage));
    }
    return null;
  }

  function renderCreate() {
    const empty = !state.list.length;
    const wrap = el("div", { class: "cfg-create" });
    wrap.append(
      el("p", { class: "cfg-create-note" }, empty ? "还没有 Configuration" : "新建 Configuration"),
    );
    const nameInput = el("input", {
      class: "ctl-input",
      type: "text",
      value: state.createName,
      placeholder: "Configuration 名称",
      "aria-label": "Configuration 名称",
      spellcheck: "false",
    });
    const submit = el("button", { class: "cfg-create-submit", type: "button", "data-primary": "" }, "创建");
    const sync = () => {
      state.createName = nameInput.value;
      const blocked = !nameInput.value.trim() || state.createBusy;
      submit.disabled = blocked;
      if (blocked) submit.setAttribute("data-text-disabled", "");
      else submit.removeAttribute("data-text-disabled");
      submit.textContent = state.createBusy ? "创建中" : "创建";
    };
    nameInput.addEventListener("input", sync);
    sync();

    const row = el(
      "div",
      { class: "ctl-row" },
      el("label", { class: "ctl-label", for: nextId("create-name"), title: "名称" }, "名称"),
      nameInput,
    );
    nameInput.id = row.querySelector("label").getAttribute("for");
    const actions = el("div", { class: "cfg-create-actions" }, submit);
    if (!empty) actions.append(quietButton("取消", () => {
      state.creating = false;
      state.createName = "";
      state.createError = null;
      renderCenter();
    }));
    submit.addEventListener("click", () => createConfiguration(nameInput.value.trim()));
    nameInput.addEventListener("keydown", (event) => {
      if (event.key !== "Enter") return;
      event.preventDefault();
      createConfiguration(nameInput.value.trim());
    });

    wrap.append(row, actions);
    if (state.createError) {
      wrap.append(
        el(
          "div",
          { class: "banner", "data-tone": "attention" },
          el("strong", {}, "创建失败"),
          el("span", {}, state.createError.message || "请求失败"),
        ),
      );
    }
    centerBody.append(wrap);
    if (!empty) queueMicrotask(() => nameInput.focus({ preventScroll: true }));
  }

  async function createConfiguration(name) {
    if (!name || state.createBusy) return;
    state.createBusy = true;
    state.createError = null;
    const draft = emptyRevision();
    const submit = centerBody.querySelector(".cfg-create-submit");
    if (submit) {
      submit.disabled = true;
      submit.setAttribute("data-text-disabled", "");
      submit.textContent = "创建中";
    }
    try {
      const created = await ctx.api.createConfiguration({ name, ...draft });
      state.createBusy = false;
      state.creating = false;
      state.createName = "";
      state.selectedId = created.configuration.id;
      ctx.select("config", state.selectedId);
      await loadList();
      await loadCurrent();
    } catch (err) {
      state.createBusy = false;
      state.createError = err || { status: 0, message: "请求失败" };
      renderCenter();
    }
  }

  function ctlRow(label, control, options = {}) {
    const id = nextId("field");
    const labelNode = el(
      "label",
      { class: "ctl-label", for: id, title: options.title || label },
      label,
    );
    control.id = id;
    const row = el(
      "div",
      { class: `ctl-row${options.wide ? " ctl-row-wide" : ""}` },
      labelNode,
      control,
    );
    return row;
  }

  function textRow(label, get, set, options = {}) {
    const input = el("input", {
      class: "ctl-input",
      type: "text",
      value: get(),
      spellcheck: "false",
      autocomplete: "off",
      "aria-label": label,
    });
    input.addEventListener("input", () => {
      set(input.value);
      syncHeader();
    });
    return ctlRow(label, input, options);
  }

  function numberRow(label, get, set, options = {}) {
    const input = el("input", {
      class: "ctl-input ctl-num",
      type: "number",
      value: String(get()),
      min: options.min === undefined ? "0" : String(options.min),
      max: options.max === undefined ? null : String(options.max),
      step: options.step === undefined ? "1" : String(options.step),
      "aria-label": label,
    });
    markNumber(input, "configurations");
    input.addEventListener("input", () => {
      if (input.value === "") set(0);
      else set(Number(input.value));
      syncHeader();
    });
    return ctlRow(label, input, options);
  }

  function thinkingRow(label, get, set) {
    const select = el("select", { class: "ctl-select", "aria-label": label });
    for (const [value, textValue] of THINKING) {
      const option = new Option(textValue, value);
      if (get() === value) option.selected = true;
      select.append(option);
    }
    select.value = get();
    select.addEventListener("change", () => {
      set(select.value);
      syncHeader();
    });
    return ctlRow(label, select);
  }

  function section(title, rows) {
    return el(
      "section",
      { class: "cfg-section" },
      el("div", { class: "cfg-section-title" }, title),
      ...rows,
    );
  }

  function choosePersona(value) {
    const next = String(value || "").trim();
    state.draft.persona = next;
    state.draft.components = state.draft.components.filter((item) => item.kind !== "persona");
    state.actionError = "";
    state.actionKind = "";
    syncHeader();
    renderCenter();
    renderRight();
  }

  function choosePersonaRevision(value) {
    const id = String(state.draft.persona || "").trim();
    if (!id) return;
    const revision = String(value || "").trim();
    state.draft.components = state.draft.components.filter((item) => item.kind !== "persona");
    if (revision) state.draft.components.push({ kind: "persona", id, version: revision });
    state.actionError = "";
    state.actionKind = "";
    syncHeader();
    renderCenter();
    renderRight();
  }

  function personaStatusNote() {
    const nodes = [];
    if (state.catalogLoading) {
      nodes.push(el("p", { class: "cfg-persona-note" }, "人格与技能目录读取中…"));
    }
    if (state.catalogError) {
      nodes.push(
        el(
          "div",
          { class: "cfg-warn" },
          el("span", {}, `目录读取失败：${state.catalogError.message}`),
          quietButton("重试", () => {
            loadCatalogs();
            refreshPersonaSection();
            renderRight();
          }),
        ),
      );
    }
    const personaId = String(state.draft.persona || "").trim();
    const pinned = state.draft.components.filter((item) => item.kind === "persona");
    const mismatch = pinned.some((item) => String(item.id || "").trim() !== personaId);
    if (pinned.length > 1 || mismatch) {
      nodes.push(
        el(
          "div",
          { class: "cfg-warn" },
          el(
            "span",
            {},
            pinned.length > 1 ? "检测到多个 persona 组件" : "persona 组件与所选人格不一致",
          ),
          quietButton("清理", () => {
            const keep = pinned.find((item) => String(item.id || "").trim() === personaId) || null;
            state.draft.components = state.draft.components.filter((item) => item.kind !== "persona");
            if (keep) state.draft.components.push(keep);
            syncHeader();
            renderCenter();
            renderRight();
          }),
        ),
      );
    }
    return nodes.length ? el("div", { class: "cfg-persona-status" }, ...nodes) : null;
  }

  function personaSection() {
    const personaId = String(state.draft.persona || "").trim();
    const pin = personaPinnedRevision(state.draft);
    const known = catalogPersona(personaId);
    const selectId = nextId("persona");
    const select = el("select", { class: "ctl-select", id: selectId, "aria-label": "人格" });
    select.append(new Option("不使用人格（旧式工具）", ""));
    for (const item of state.personas) {
      if (!item || !item.id) continue;
      select.append(
        new Option(
          `${text(item.name, item.id)} · ${item.id} · r${number(item.revision)}`,
          item.id,
        ),
      );
    }
    if (personaId && !known) {
      const fallback = state.catalogLoading ? "读取中" : "目录外";
      select.append(new Option(`${personaId}（${fallback}）`, personaId));
    }
    select.value = personaId;
    select.addEventListener("change", () => {
      choosePersona(select.value);
    });

    const latest = known ? number(known.revision) : 0;
    const ceiling = Math.max(latest, number(pin));
    const version = el("select", {
      class: "ctl-select cfg-persona-version",
      "aria-label": "人格版本",
    });
    version.append(new Option(latest ? `最新 · r${latest}` : "最新", ""));
    if (ceiling > 200) {
      if (pin) version.append(new Option(`r${pin}`, pin));
    } else {
      for (let value = ceiling; value >= 1; value -= 1) {
        version.append(
          new Option(latest && value === latest ? `r${value}（最新）` : `r${value}`, String(value)),
        );
      }
    }
    version.value = pin;
    version.disabled = !personaId;
    version.addEventListener("change", () => {
      choosePersonaRevision(version.value);
    });

    if (personaId) ensurePersonaDetail(personaId, pin);
    return el(
      "section",
      { class: "cfg-section", "data-persona-section": "" },
      el("div", { class: "cfg-section-title" }, "人格"),
      el(
        "div",
        { class: "ctl-row cfg-persona-pick" },
        el("label", { class: "ctl-label", for: selectId, title: "人格" }, "人格"),
        select,
        version,
      ),
      personaStatusNote(),
      el(
        "div",
        { class: "cfg-persona-detail", "data-persona-detail": "" },
        personaDetailBlock(),
      ),
    );
  }

  function capabilitySection() {
    const personaId = String(state.draft.persona || "").trim();
    const personaMode = personaId !== "";
    const instructions = state.draft.instructions;
    const components = state.draft.components;
    const visible = components
      .map((component, index) => ({ component, index }))
      .filter((item) => item.component.kind !== "persona");
    const count = instructions.length + visible.length;
    const countNode = markNumber(
      el("span", { class: "cfg-cap-count" }, `${count} 项`),
      "configurations",
    );
    const summary = el(
      "summary",
      { class: "cfg-cap-summary" },
      el("span", { class: "cfg-cap-label" }, "能力"),
      countNode,
    );
    const body = el("div", { class: "cfg-cap-body" });
    const skillListId = nextId("skill-list");
    body.append(
      el(
        "p",
        { class: "cfg-note" },
        personaMode
          ? "人格模式：工具由 skills 决定；额外工具请改人格 skills。"
          : "旧式工具模式：组件里的 tool 才会暴露。",
      ),
    );

    instructions.forEach((value, index) => {
      const input = el("input", {
        class: "ctl-input",
        type: "text",
        value,
        "aria-label": `指令 ${index + 1}`,
        spellcheck: "false",
      });
      input.addEventListener("input", () => {
        state.draft.instructions[index] = input.value;
        syncHeader();
      });
      const remove = quietButton("移除", () => {
        state.draft.instructions.splice(index, 1);
        syncHeader();
        renderCenter();
      });
      const row = el(
        "div",
        { class: "ctl-row ctl-row-wide" },
        el("span", { class: "ctl-label", title: `指令 ${index + 1}` }, `指令 ${index + 1}`),
        el("div", { class: "cfg-fields" }, input),
        remove,
      );
      body.append(row);
    });

    visible.forEach((item, position) => {
      const component = item.component;
      const index = item.index;
      const label = `组件 ${position + 1}`;
      const kind = el("select", { class: "ctl-select", "aria-label": `${label} 类型` });
      for (const [value, kindLabel] of COMPONENT_KINDS) {
        const option = new Option(
          value === "tool" && personaMode ? "Tool（人格模式不可用）" : kindLabel,
          value,
        );
        if (component.kind === value) option.selected = true;
        if (value === "tool" && personaMode) option.disabled = true;
        kind.append(option);
      }
      kind.value = component.kind;
      kind.addEventListener("change", () => {
        const next = kind.value;
        state.draft.components[index].kind = next;
        if (next === "skill") {
          const match = catalogSkill(String(state.draft.components[index].id || "").trim());
          if (match) state.draft.components[index].version = String(number(match.revision));
        }
        syncHeader();
        renderCenter();
      });

      let idInput;
      let versionNode;
      if (component.kind === "skill") {
        idInput = el("input", {
          class: "ctl-input",
          type: "text",
          value: component.id,
          placeholder: "skill id",
          list: state.skills.length ? skillListId : null,
          "aria-label": `${label} skill id`,
          spellcheck: "false",
          autocomplete: "off",
        });
        versionNode = el("span", { class: "cfg-skill-version" });
        const syncSkillVersion = () => {
          const target = state.draft.components[index];
          const match = catalogSkill(String(target.id || "").trim());
          const revision = String(target.version || "").trim();
          if (revision) {
            versionNode.textContent = `r${revision}`;
            versionNode.title =
              match && String(number(match.revision)) !== revision
                ? `skill ${target.id} · r${revision}（目录最新 r${number(match.revision)}）`
                : `skill ${target.id} · r${revision}`;
            versionNode.className = "cfg-skill-version";
            markNumber(versionNode, "skills");
          } else {
            versionNode.textContent = "—";
            versionNode.title = match
              ? `目录最新 r${number(match.revision)}；重新选择 id 可自动固定`
              : "目录中未找到该 skill";
            versionNode.className = "cfg-skill-version cfg-skill-version-missing";
            versionNode.removeAttribute("data-num");
            versionNode.removeAttribute("data-source");
          }
        };
        syncSkillVersion();
        const syncSkill = () => {
          const target = state.draft.components[index];
          target.id = idInput.value;
          const match = catalogSkill(target.id.trim());
          if (match) target.version = String(number(match.revision));
          else if (!state.catalogLoading && !state.catalogError) target.version = "";
          syncSkillVersion();
          syncHeader();
        };
        idInput.addEventListener("input", syncSkill);
        idInput.addEventListener("change", syncSkill);
      } else {
        idInput = el("input", {
          class: "ctl-input",
          type: "text",
          value: component.id,
          placeholder: "id",
          "aria-label": `${label} id`,
          spellcheck: "false",
        });
        idInput.addEventListener("input", () => {
          state.draft.components[index].id = idInput.value;
          syncHeader();
        });
        versionNode = el("input", {
          class: "ctl-input",
          type: "text",
          value: component.version,
          placeholder: "版本",
          "aria-label": `${label} 版本`,
          spellcheck: "false",
        });
        versionNode.addEventListener("input", () => {
          state.draft.components[index].version = versionNode.value;
          syncHeader();
        });
      }

      const remove = quietButton("移除", () => {
        state.draft.components.splice(index, 1);
        syncHeader();
        renderCenter();
      });
      const row = el(
        "div",
        { class: "ctl-row ctl-row-wide" },
        el("span", { class: "ctl-label", title: label }, label),
        el(
          "div",
          { class: `cfg-fields${component.kind === "skill" ? " cfg-skill-fields" : ""}` },
          kind,
          idInput,
          versionNode,
        ),
        remove,
      );
      if (component.kind === "tool" && personaMode) {
        body.append(
          el(
            "div",
            { class: "cfg-component" },
            row,
            el(
              "p",
              { class: "cfg-warn cfg-component-warn" },
              "人格模式下不允许 Tool 组件；发布前请移除。",
            ),
          ),
        );
      } else {
        body.append(row);
      }
    });

    if (!count) {
      body.append(el("p", { class: "empty" }, personaMode ? "没有额外能力项" : "没有能力项"));
    }

    const datalist = el("datalist", { id: skillListId });
    for (const skill of state.skills) {
      if (!skill || !skill.id) continue;
      datalist.append(
        el("option", {
          value: skill.id,
          label: `${text(skill.name, skill.id)} · ${skill.id} · r${number(skill.revision)}`,
        }),
      );
    }
    body.append(datalist);

    const addInstruction = quietButton("+ 指令", () => {
      state.draft.instructions.push("");
      state.capOpen = true;
      renderCenter();
    });
    const addComponent = quietButton("+ 组件", () => {
      state.draft.components.push({ kind: personaMode ? "skill" : "mcp", id: "", version: "" });
      state.capOpen = true;
      renderCenter();
    });
    body.append(el("div", { class: "cfg-cap-actions" }, addInstruction, addComponent));

    const details = el("details", { class: "cfg-cap" }, summary, body);
    details.open = state.capOpen;
    details.addEventListener("toggle", () => {
      state.capOpen = details.open;
    });
    return details;
  }

  function renderEditor() {
    state.dirty = isDirty();
    const head = el("div", { class: "cfg-head" });
    const name = el("span", { class: "cfg-head-name", title: state.current.configuration.name },
      state.current.configuration.name);
    const rev = markNumber(
      el("span", { class: "cfg-head-rev" }, `rev ${number(state.current.configuration.latestRevision)}`),
      "configurations",
    );
    const stateWord = el(
      "span",
      { class: "cfg-head-state" },
      state.conflict ? "有冲突" : state.dirty ? "未保存" : "已保存",
    );
    const reload = quietButton("重新载入", () => reloadCurrent());
    const publish = el(
      "button",
      { class: "cfg-publish", type: "button", "data-primary": "" },
      "发布版本",
    );
    publish.addEventListener("click", () => publishConfiguration());
    const actions = el("div", { class: "cfg-head-actions" }, reload, publish);
    head.append(name, rev, stateWord, actions);
    centerBody.append(head);

    const banner = actionBanner();
    if (banner) centerBody.append(banner);

    if (state.currentLoading) {
      centerBody.append(el("p", { class: "empty" }, "…"));
    }

    const draft = state.draft;
    const form = el("div", { class: "cfg-form" });
    form.append(
      personaSection(),
      section("模型", [
        textRow("Provider", () => draft.provider, (value) => { draft.provider = value; }),
        textRow("Model", () => draft.model, (value) => { draft.model = value; }),
      ]),
      section("运行", [
        numberRow("Context 预算", () => draft.budget.contextTokens, (value) => {
          draft.budget.contextTokens = Math.max(0, Math.trunc(value));
        }),
        numberRow("最大步数", () => draft.budget.maxSteps, (value) => {
          draft.budget.maxSteps = Math.max(0, Math.trunc(value));
        }, { max: 10000 }),
        numberRow("并发", () => draft.budget.concurrency, (value) => {
          draft.budget.concurrency = Math.max(0, Math.trunc(value));
        }, { max: 10000 }),
        numberRow("温度", () => draft.params.temperature, (value) => {
          draft.params.temperature = Number.isFinite(value) ? value : 0;
        }, { min: 0, max: 2, step: 0.1 }),
        numberRow("最大输出", () => draft.params.maxOutput, (value) => {
          draft.params.maxOutput = Math.max(0, Math.trunc(value));
        }),
        thinkingRow("思考强度", () => draft.params.thinking, (value) => {
          draft.params.thinking = value;
        }),
      ]),
      capabilitySection(),
    );
    centerBody.append(form);

    headerRefs = { stateWord, publish };
    syncHeader();
  }

  function renderRight() {
    inspector.textContent = "";
    if (state.unavailable) {
      rightSub.textContent = "—";
      inspector.append(el("p", { class: "empty" }, "Configuration 服务未接线"));
      return;
    }
    if (!state.selectedId) {
      rightSub.textContent = "—";
      inspector.append(el("p", { class: "empty" }, "未选择 Configuration"));
      return;
    }
    if (state.currentError) {
      rightSub.textContent = "—";
      inspector.append(el("p", { class: "empty" }, "版本历史不可用"));
      return;
    }
    rightSub.textContent = state.revisions.length ? `${state.revisions.length} 个版本` : "";
    if (state.revisions.length) markNumber(rightSub, "configurations");
    else rightSub.removeAttribute("data-num");

    if (state.historyLoading) {
      inspector.append(el("p", { class: "empty" }, "…"));
    } else if (state.historyError) {
      inspector.append(
        el(
          "div",
          { class: "banner" },
          el("span", {}, state.historyError.message || "读取版本失败"),
        ),
      );
    }

    const list = el("div", { class: "hist-list" });
    for (const item of state.revisions) {
      const selected = state.historyDetail && state.historyDetail.revision.revision === item.revision;
      const rev = markNumber(
        el("span", { class: "hist-rev" }, `rev ${number(item.revision)}`),
        "configurations",
      );
      const time = markNumber(
        el("span", { class: "hist-time", title: absoluteTime(item.createdAt) }, relativeTime(item.createdAt)),
        "configurations",
      );
      const row = el(
        "button",
        {
          class: `hist-row${selected ? " selected" : ""}`,
          type: "button",
          title: `${absoluteTime(item.createdAt)} · rev ${number(item.revision)}`,
        },
        rev,
        time,
      );
      row.addEventListener("click", () => loadHistoryDetail(item.revision));
      list.append(row);
    }
    inspector.append(list);

    if (state.historyDetail) {
      const revision = state.historyDetail.revision;
      inspector.append(historyDetailCard(revision));
    }

    const current = state.current;
    if (current) {
      const revision = current.revision;
      const summary = el(
        "section",
        { class: "cfg-summary" },
        el("div", { class: "cfg-section-title" }, "当前版本"),
      );
      const line = (label, value, source) => {
        const row = el(
          "div",
          { class: "cfg-summary-row" },
          el("span", { class: "cfg-summary-label" }, label),
          el("span", { class: "cfg-summary-value", title: value }, value),
        );
        if (source) markNumber(row.querySelector(".cfg-summary-value"), source);
        return row;
      };
      summary.append(
        line("Provider", text(revision.provider)),
        line("Model", text(revision.model)),
      );
      const draft = state.draft;
      if (draft) {
        const personaId = String(draft.persona || "").trim();
        const pin = personaPinnedRevision(draft);
        const known = catalogPersona(personaId);
        const entry = personaEntry(personaId, pin);
        const detail = entry && entry.status === "ok" ? entry.data || {} : {};
        const detailPersona = detail.persona || {};
        const detailSkills = Array.isArray(detail.skills) ? detail.skills : [];
        const catalogSkills = known && Array.isArray(known.skills) ? known.skills.length : 0;
        const detailReady = Boolean(entry && entry.status === "ok");
        const skillsCount = detailReady ? detailSkills.length : catalogSkills;
        const toolsCount = unionPersonaTools(detailSkills, detail.tools).length;
        const latest = number(detailPersona.revision) || number(known && known.revision);
        const revisionText = pin || (latest ? String(latest) : "");
        const toolsText = !personaId
          ? "0"
          : detailReady
            ? String(toolsCount)
            : entry && entry.status === "error"
              ? "—"
              : "…";
        summary.append(
          el("div", { class: "cfg-summary-group" }, "人格（草稿）"),
          line(
            "人格",
            personaId
              ? revisionText
                ? `${personaId} · r${revisionText}`
                : `${personaId} · 最新`
              : "无",
          ),
          line("固定版本", pin ? `r${pin}` : personaId ? "最新" : "无"),
          line("Skills", String(skillsCount), "personas"),
          line("工具", toolsText, detailReady ? "personas" : ""),
        );
      }
      const updated = markNumber(
        el("span", { class: "cfg-summary-value" }, absoluteTime(current.configuration.updatedAt)),
        "configurations",
      );
      summary.append(
        el(
          "div",
          { class: "cfg-summary-row" },
          el("span", { class: "cfg-summary-label" }, "更新于"),
          updated,
        ),
      );
      inspector.append(summary);
    }
  }

  function historyDetailCard(revision) {
    const card = el(
      "section",
      { class: "cfg-summary" },
      el("div", { class: "cfg-section-title" }, `rev ${number(revision.revision)} 详情`),
      el("p", { class: "cfg-readonly" }, "历史版本只读"),
    );
    const line = (label, value, source) => {
      const row = el(
        "div",
        { class: "cfg-summary-row" },
        el("span", { class: "cfg-summary-label" }, label),
        el("span", { class: "cfg-summary-value" }, value),
      );
      if (source) markNumber(row.querySelector(".cfg-summary-value"), source);
      return row;
    };
    const content = contentOf(revision);
    card.append(
      line("Provider", text(content.provider)),
      line("Model", text(content.model)),
      line("Persona", text(content.persona)),
      line("Context", String(content.budget.contextTokens), "configurations"),
      line("最大步数", String(content.budget.maxSteps), "configurations"),
      line("并发", String(content.budget.concurrency), "configurations"),
      line("温度", String(content.params.temperature), "configurations"),
      line("最大输出", String(content.params.maxOutput), "configurations"),
      line("思考强度", content.params.thinking || "默认"),
      line("Instructions", String(content.instructions.length), "configurations"),
      line("Components", String(content.components.length), "configurations"),
    );
    return card;
  }

  async function reloadCurrent() {
    state.conflict = false;
    state.actionError = "";
    state.actionKind = "";
    state.actionMessage = "";
    await loadCurrent();
  }

  function publishValidation(draft) {
    const personaId = String(draft.persona || "").trim();
    const toolComponents = draft.components.filter(
      (item) => item.kind === "tool" && String(item.id || "").trim(),
    );
    if (personaId && toolComponents.length) {
      return "人格模式下不能有 Tool 组件；请删除 Tool 组件或改用 skill。";
    }
    const personaComponents = draft.components.filter((item) => item.kind === "persona");
    if (personaComponents.length > 1) {
      return "一个配置只能固定一个人格版本；请清理重复的 persona 组件。";
    }
    if (!personaId && personaComponents.length) {
      return "存在 persona 组件但未选择人格；请选择人格或清理该组件。";
    }
    if (
      personaId &&
      personaComponents.length === 1 &&
      String(personaComponents[0].id || "").trim() !== personaId
    ) {
      return "persona 组件与所选人格不一致；请重新选择版本。";
    }
    return "";
  }

  async function publishConfiguration() {
    if (!state.current || !state.draft || state.publishBusy) return;
    const validation = publishValidation(state.draft);
    if (validation) {
      state.actionError = validation;
      state.actionKind = "validation";
      state.actionMessage = "";
      renderCenter();
      return;
    }
    state.publishBusy = true;
    state.actionError = "";
    state.actionKind = "";
    state.actionMessage = "";
    syncHeader();
    const draft = clone(state.draft);
    const payload = {
      provider: draft.provider.trim(),
      model: draft.model.trim(),
      persona: draft.persona.trim(),
      instructions: draft.instructions.map((item) => item.trim()).filter(Boolean),
      components: draft.components
        .map((item) => ({
          kind: item.kind,
          id: item.id.trim(),
          version: item.version.trim(),
        }))
        .filter((item) => item.id),
      budget: {
        contextTokens: number(draft.budget.contextTokens),
        maxSteps: number(draft.budget.maxSteps),
        concurrency: number(draft.budget.concurrency),
      },
      params: {
        temperature: number(draft.params.temperature),
        maxOutput: number(draft.params.maxOutput),
        thinking: draft.params.thinking,
      },
    };
    try {
      const result = await ctx.api.publishConfiguration(state.current.configuration.id, {
        expectedRevision: number(state.current.configuration.latestRevision),
        name: state.current.configuration.name,
        ...payload,
      });
      state.publishBusy = false;
      state.current = result;
      state.base = contentOf(result.revision);
      state.draft = clone(state.base);
      state.dirty = false;
      state.conflict = false;
      state.revisions = [];
      await loadList();
      await loadCurrent();
      state.actionMessage = `已发布 rev ${number(result.revision.revision)}`;
      renderCenter();
    } catch (err) {
      state.publishBusy = false;
      if (err && err.status === 409) {
        state.conflict = true;
      } else {
        state.actionError = (err && err.message) || "请求失败";
        state.actionKind = "";
      }
      renderCenter();
    }
  }

  newButton.addEventListener("click", () => {
    if (state.unavailable) return;
    state.creating = true;
    state.createError = null;
    renderCenter();
  });

  const offState = ctx.on("state", applyState);

  renderList();
  renderCenter();
  renderRight();
  loadExperiment();
  loadCatalogs();
  loadList().then(() => {
    if (state.selectedId) loadCurrent();
    else {
      renderCenter();
      renderRight();
    }
  });

  return {
    update(event) {
      if (event && event.type === "gap") {
        loadCatalogs();
        loadList().then(() => {
          if (state.selectedId) loadCurrent();
        });
      }
    },
    destroy() {
      offState();
      state.destroyed = true;
      state.token++;
      state.listToken++;
      state.historyToken++;
      state.experimentToken++;
      state.catalogToken++;
      root.textContent = "";
    },
  };
}
