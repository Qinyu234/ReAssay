import { el, fmtBytes, middleEllipsis } from "../dom.js";

const LINE_HEIGHT = 20;
const READ_LINE_HEIGHT = 26;
const PAD_TOP = 8;
const HIGHLIGHT_LIMIT = 240000;

const GO_KEYWORDS = new Set(
  (
    "break case chan const continue default defer else fallthrough for func go goto if import " +
    "interface map package range return select struct switch type var true false nil iota " +
    "bool byte complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string " +
    "uint uint8 uint16 uint32 uint64 uintptr any comparable"
  ).split(" "),
);

const JS_KEYWORDS = new Set(
  (
    "await break case catch class const continue debugger default delete do else enum export extends " +
    "false finally for from function get if implements import in instanceof interface let new null of " +
    "package private protected public return set static super switch this throw true try typeof var " +
    "void while with yield async as type namespace declare readonly abstract keyof infer is asserts " +
    "satisfies unknown never"
  ).split(" "),
);

const SHELL_KEYWORDS = new Set(
  (
    "if then else elif fi for while until do done case esac function in select time coproc return " +
    "break continue local export readonly declare unset shift source alias echo exit set trap true false"
  ).split(" "),
);

const CSS_KEYWORDS = new Set(
  (
    "@media @supports @import @charset @font-face @keyframes @namespace @page @layer @container " +
    "@property @starting-style @scope"
  ).split(" "),
);

const PUNCTUATION = [
  "...",
  "===",
  "!==",
  ">>>",
  "<<=",
  ">>=",
  "=>",
  "->",
  "::",
  ":=",
  "==",
  "!=",
  "<=",
  ">=",
  "&&",
  "||",
  "++",
  "--",
  "+=",
  "-=",
  "*=",
  "/=",
  "%=",
  "?.",
  "??",
  "<<",
  ">>",
  "**",
  "|=",
  "&=",
  "^=",
];

const LANGUAGE_BY_EXT = {
  go: "go",
  js: "js",
  mjs: "js",
  cjs: "js",
  jsx: "js",
  ts: "ts",
  tsx: "ts",
  mts: "ts",
  cts: "ts",
  json: "json",
  jsonc: "json",
  css: "css",
  html: "html",
  htm: "html",
  xhtml: "html",
  svg: "html",
  md: "md",
  markdown: "md",
  mdx: "md",
  sh: "shell",
  bash: "shell",
  zsh: "shell",
  ksh: "shell",
  txt: "plain",
  text: "plain",
  log: "plain",
};

const SCAN_SPECS = {
  go: {
    line: ["//"],
    block: [["/*", "*/"]],
    quotes: ['"', "'", "`"],
    keywords: GO_KEYWORDS,
  },
  js: {
    line: ["//"],
    block: [["/*", "*/"]],
    quotes: ['"', "'", "`"],
    keywords: JS_KEYWORDS,
  },
  ts: {
    line: ["//"],
    block: [["/*", "*/"]],
    quotes: ['"', "'", "`"],
    keywords: JS_KEYWORDS,
  },
  json: {
    line: [],
    block: [],
    quotes: ['"'],
    keywords: new Set(["true", "false", "null"]),
  },
  css: {
    line: [],
    block: [["/*", "*/"]],
    quotes: ['"', "'"],
    keywords: CSS_KEYWORDS,
  },
  shell: {
    line: ["#"],
    block: [],
    quotes: ['"', "'", "`"],
    keywords: SHELL_KEYWORDS,
  },
};

function languageOf(path) {
  const name = String(path || "").split("/").pop().toLowerCase();
  const dot = name.lastIndexOf(".");
  if (dot < 0) return "plain";
  return LANGUAGE_BY_EXT[name.slice(dot + 1)] || "plain";
}

function escapeHTML(text) {
  return String(text).replace(
    /[&<>"']/g,
    (ch) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[ch],
  );
}

function newSink() {
  const lines = [[]];
  return {
    lines,
    push(cls, raw) {
      if (!raw) return;
      const parts = String(raw).split("\n");
      for (let i = 0; i < parts.length; i += 1) {
        if (i > 0) lines.push([]);
        if (parts[i]) lines[lines.length - 1].push({ cls, text: parts[i] });
      }
    },
    endLine() {
      lines.push([]);
    },
  };
}

function tokenizeScan(text, spec) {
  const sink = newSink();
  const len = text.length;
  let i = 0;
  while (i < len) {
    const ch = text[i];
    let hit = null;
    for (const prefix of spec.line) {
      if (text.startsWith(prefix, i)) {
        hit = prefix;
        break;
      }
    }
    if (hit) {
      let end = text.indexOf("\n", i);
      if (end < 0) end = len;
      sink.push("com", text.slice(i, end));
      i = end;
      continue;
    }
    let block = null;
    for (const pair of spec.block) {
      if (text.startsWith(pair[0], i)) {
        block = pair;
        break;
      }
    }
    if (block) {
      const close = text.indexOf(block[1], i + block[0].length);
      const end = close < 0 ? len : close + block[1].length;
      sink.push("com", text.slice(i, end));
      i = end;
      continue;
    }
    if (spec.quotes.includes(ch)) {
      const quote = ch;
      let j = i + 1;
      while (j < len) {
        if (text[j] === "\\") {
          j += 2;
          continue;
        }
        if (text[j] === quote) {
          j += 1;
          break;
        }
        if (text[j] === "\n" && quote !== "`") break;
        j += 1;
      }
      sink.push("str", text.slice(i, Math.min(j, len)));
      i = Math.min(j, len);
      continue;
    }
    if (ch === "\n") {
      sink.endLine();
      i += 1;
      continue;
    }
    if (/[ \t\r]/.test(ch)) {
      let j = i + 1;
      while (j < len && /[ \t\r]/.test(text[j])) j += 1;
      sink.push(null, text.slice(i, j));
      i = j;
      continue;
    }
    if (/[0-9]/.test(ch)) {
      const match =
        /^(?:0[xX][0-9a-fA-F_]+|0[bB][01_]+|0[oO][0-7_]+|(?:\d[\d_]*\.?[\d_]*|\.\d[\d_]*)(?:[eE][+-]?\d+)?)/.exec(
          text.slice(i),
        );
      if (match) {
        sink.push("num", match[0]);
        i += match[0].length;
        continue;
      }
    }
    if (/[A-Za-z_$]/.test(ch)) {
      let j = i + 1;
      while (j < len && /[A-Za-z0-9_$]/.test(text[j])) j += 1;
      const word = text.slice(i, j);
      sink.push(spec.keywords.has(word) ? "kw" : null, word);
      i = j;
      continue;
    }
    let punct = null;
    for (const candidate of PUNCTUATION) {
      if (text.startsWith(candidate, i)) {
        punct = candidate;
        break;
      }
    }
    sink.push("punct", punct || ch);
    i += (punct || ch).length;
  }
  return sink.lines;
}

function tokenizeHTML(text) {
  const sink = newSink();
  const len = text.length;
  let i = 0;
  while (i < len) {
    if (text.startsWith("<!--", i)) {
      const close = text.indexOf("-->", i + 4);
      const end = close < 0 ? len : close + 3;
      sink.push("com", text.slice(i, end));
      i = end;
      continue;
    }
    if (text[i] === "<") {
      sink.push("punct", "<");
      i += 1;
      if (text[i] === "/") {
        sink.push("punct", "/");
        i += 1;
      }
      if (text[i] === "!" || text[i] === "?") {
        const close = text.indexOf(">", i);
        const end = close < 0 ? len : close;
        sink.push("kw", text.slice(i, end));
        i = end;
        if (i < len) {
          sink.push("punct", ">");
          i += 1;
        }
        continue;
      }
      const name = /^[A-Za-z][A-Za-z0-9:-]*/.exec(text.slice(i));
      if (name) {
        sink.push("tag", name[0]);
        i += name[0].length;
      }
      while (i < len) {
        const ch = text[i];
        if (ch === ">") {
          sink.push("punct", ">");
          i += 1;
          break;
        }
        if (ch === "\n") {
          sink.endLine();
          i += 1;
          continue;
        }
        if (/[ \t\r]/.test(ch)) {
          let j = i + 1;
          while (j < len && /[ \t\r]/.test(text[j])) j += 1;
          sink.push(null, text.slice(i, j));
          i = j;
          continue;
        }
        if (ch === '"' || ch === "'") {
          const quote = ch;
          let j = i + 1;
          while (j < len) {
            if (text[j] === "\\") {
              j += 2;
              continue;
            }
            if (text[j] === quote) {
              j += 1;
              break;
            }
            j += 1;
          }
          sink.push("str", text.slice(i, Math.min(j, len)));
          i = Math.min(j, len);
          continue;
        }
        if (ch === "=") {
          sink.push("punct", "=");
          i += 1;
          continue;
        }
        if (ch === "/") {
          sink.push("punct", "/");
          i += 1;
          continue;
        }
        let j = i + 1;
        while (j < len && !/[\s=>"']/.test(text[j])) j += 1;
        sink.push("attr", text.slice(i, j));
        i = j;
      }
      continue;
    }
    let next = text.indexOf("<", i);
    if (next < 0) next = len;
    sink.push(null, text.slice(i, next));
    i = next;
  }
  return sink.lines;
}

function markdownInline(line) {
  const segments = [];
  const pattern =
    /(`[^`]*`|\[[^\]]*\]\([^)]*\)|\*\*[^*]+\*\*|__[^_]+__|\*[^*]+\*|_[^_]+_)/g;
  let last = 0;
  let match = pattern.exec(line);
  while (match) {
    if (match.index > last) segments.push({ cls: null, text: line.slice(last, match.index) });
    segments.push({ cls: "str", text: match[0] });
    last = match.index + match[0].length;
    match = pattern.exec(line);
  }
  if (last < line.length) segments.push({ cls: null, text: line.slice(last) });
  if (!segments.length) segments.push({ cls: null, text: line });
  return segments;
}

function tokenizeMarkdown(text) {
  const raw = text.split("\n");
  const lines = [];
  let fence = "";
  for (const line of raw) {
    if (fence) {
      lines.push([{ cls: "str", text: line }]);
      if (line.trim().startsWith(fence)) fence = "";
      continue;
    }
    const open = /^\s*(```+|~~~+)/.exec(line);
    if (open) {
      fence = open[1];
      lines.push([{ cls: "com", text: line }]);
      continue;
    }
    if (/^\s{0,3}#{1,6}\s/.test(line)) {
      lines.push([{ cls: "kw", text: line }]);
      continue;
    }
    lines.push(markdownInline(line));
  }
  return lines;
}

function highlightLines(text, lang) {
  if (SCAN_SPECS[lang] && text.length <= HIGHLIGHT_LIMIT) {
    return tokenizeScan(text, SCAN_SPECS[lang]);
  }
  if (lang === "html" && text.length <= HIGHLIGHT_LIMIT) return tokenizeHTML(text);
  if (lang === "md" && text.length <= HIGHLIGHT_LIMIT) return tokenizeMarkdown(text);
  return text.split("\n").map((line) => [{ cls: null, text: line }]);
}

function wrapSegment(cls, text) {
  if (!text) return "";
  const safe = escapeHTML(text);
  return cls ? `<span class="tk-${cls}">${safe}</span>` : safe;
}

function byteLength(text) {
  return new TextEncoder().encode(text).length;
}

async function digestText(text) {
  const bytes = new TextEncoder().encode(text);
  const hash = await crypto.subtle.digest("SHA-256", bytes);
  return [...new Uint8Array(hash)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

function touches(record, path) {
  if (!record || !path) return false;
  return (record.pairs || []).some((pair) =>
    [pair.forward, pair.inverse].some(
      (op) => op && (op.path === path || op.src === path || op.dst === path),
    ),
  );
}

function markNumber(node, source) {
  if (!node) return;
  node.setAttribute("data-num", "");
  node.setAttribute("data-source", source);
}

function clearNumber(node) {
  if (!node) return;
  node.removeAttribute("data-num");
  node.removeAttribute("data-source");
}

function baseName(path) {
  const parts = String(path || "").split("/");
  return parts[parts.length - 1] || path || "";
}

function errorBlock(err, options = {}) {
  const code = el(
    "span",
    { class: "error-code" },
    err && err.status ? String(err.status) : "ERR",
  );
  if (err && err.status) markNumber(code, options.source || "http");
  const block = el(
    "div",
    { class: "error-block", "data-emphasis": "critical" },
    el("span", { class: "dot" }),
    code,
    el("span", { class: "error-msg" }, (err && err.message) || "请求失败"),
  );
  if (options.slot) block.setAttribute("data-focus-slot", "problem");
  if (options.onRetry) {
    const retry = el("button", { class: "retry-btn", type: "button" }, "重试");
    retry.addEventListener("click", options.onRetry);
    block.append(retry);
  }
  return block;
}

function lineColAt(value, pos) {
  let line = 1;
  let last = -1;
  for (let i = 0; i < pos && i < value.length; i += 1) {
    if (value.charCodeAt(i) === 10) {
      line += 1;
      last = i;
    }
  }
  return { line, col: pos - last };
}

function offsetAt(value, line, col) {
  let pos = 0;
  let current = 1;
  while (current < line) {
    const next = value.indexOf("\n", pos);
    if (next < 0) return value.length;
    pos = next + 1;
    current += 1;
  }
  return Math.min(value.length, pos + col);
}

export function mount(root, ctx) {
  let path = ctx.state.path || "";
  let tabs = [];
  let activeTab = null;
  let lines = [""];

  let references = null;
  let refError = null;
  let refTimer = 0;
  let refToken = 0;

  let reading = false;
  let activeLine = 1;
  let lastReportedLine = 0;
  let lineTimer = 0;
  let cursorFrame = 0;
  let highlightFrame = 0;
  let findOpen = false;
  let findQuery = "";
  let findMatches = [];
  let findIndex = 0;

  let workspace = ctx.state.workspace || "";
  let createError = null;
  let treeActionError = null;
  let treeMenu = null;
  let createOpen = false;
  let renameTarget = "";
  let renameReturnFocus = null;

  const treeRoot = {
    name: "",
    path: "",
    dir: true,
    depth: -1,
    expanded: true,
    loaded: false,
    loading: false,
    error: null,
    children: [],
  };
  let treeCount = 0;

  root.textContent = "";

  const treeCountNode = el("span", { class: "pane-sub" }, "—");
  const treeNew = el(
    "button",
    { class: "text-btn tree-new", type: "button", title: "新建文件" },
    "新建文件",
  );
  const treeScroll = el("div", { class: "tree-scroll" });
  const treeAlertText = el("span", { class: "tree-alert-text" });
  const treeAlertClose = el(
    "button",
    {
      class: "tree-alert-close",
      type: "button",
      title: "关闭提示",
      "aria-label": "关闭提示",
    },
    "×",
  );
  const treeAlert = el(
    "div",
    { class: "tree-alert", role: "alert", hidden: true },
    treeAlertText,
    treeAlertClose,
  );
  const createInput = el("input", {
    class: "path-open",
    type: "text",
    placeholder: "相对路径，如 src/a.js",
    "aria-label": "新建文件的相对路径",
    spellcheck: "false",
    autocomplete: "off",
  });
  const createSubmit = el("button", { class: "tree-form-btn", type: "button" }, "创建");
  const createCancel = el("button", { class: "tree-form-btn", type: "button" }, "取消");
  const createForm = el(
    "div",
    { class: "tree-form", role: "group", "aria-label": "新建文件", hidden: true },
    createInput,
    el("div", { class: "tree-form-actions" }, createSubmit, createCancel),
  );
  const renameLabel = el("span", { class: "tree-form-label" });
  const renameInput = el("input", {
    class: "path-open",
    type: "text",
    "aria-label": "重命名后的相对路径",
    spellcheck: "false",
    autocomplete: "off",
  });
  const renameSubmit = el("button", { class: "tree-form-btn", type: "button" }, "确定");
  const renameCancel = el("button", { class: "tree-form-btn", type: "button" }, "取消");
  const renameForm = el(
    "div",
    { class: "tree-form", role: "group", "aria-label": "重命名文件", hidden: true },
    renameLabel,
    renameInput,
    el("div", { class: "tree-form-actions" }, renameSubmit, renameCancel),
  );
  const toggleCreate = () => {
    if (!workspace || createOpen) {
      closeCreate();
      return;
    }
    closeRename();
    closeTreeMenu();
    createOpen = true;
    createForm.hidden = false;
    createInput.value = "";
    createInput.focus();
  };
  treeNew.addEventListener("click", toggleCreate);
  treeAlertClose.addEventListener("click", () => {
    treeActionError = null;
    renderTreeAlert();
  });
  const workspaceNew = el("button", { class: "text-btn", type: "button" }, "新建 Workspace");
  workspaceNew.addEventListener("click", async () => {
    createError = null;
    try {
      await ctx.createObject("workspace");
    } catch (err) {
      createError = err;
    }
    renderTree();
  });
  const pathOpen = el("input", {
    class: "path-open",
    type: "text",
    placeholder: "输入文件路径",
    "aria-label": "输入文件路径",
    spellcheck: "false",
  });
  const pathGo = el("button", { class: "path-go", type: "button", "data-primary": "" }, "打开");
  const openPath = () => {
    const value = pathOpen.value.trim();
    if (!value) return;
    ctx.select("file", value);
  };
  pathGo.addEventListener("click", openPath);
  pathOpen.addEventListener("keydown", (event) => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    openPath();
  });
  const treeEmpty = el(
    "div",
    { class: "edit-empty" },
    el("p", { class: "edit-empty-line" }, "未选择 Workspace。仍然可以直接打开一个文件。"),
    el("div", { class: "path-row" }, pathOpen, pathGo),
    workspaceNew,
  );
  const left = el(
    "aside",
    { class: "pane left", "data-panel": "left" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "文件"),
      treeCountNode,
      treeNew,
    ),
    treeAlert,
    createForm,
    renameForm,
    treeScroll,
  );

  const tabList = el("div", {
    class: "tab-list",
    role: "tablist",
    "aria-label": "打开的文件",
  });
  const tabsBar = el("div", { class: "editor-tabs" }, tabList);

  const crumbs = el("nav", { class: "crumbs" });
  const sourceButton = el("button", { type: "button", "aria-pressed": "true" }, "源码");
  const readingButton = el("button", { type: "button", "aria-pressed": "false" }, "阅读");
  const findButton = el(
    "button",
    { class: "text-btn", type: "button", title: "在文件中查找（Ctrl+F）" },
    "查找",
  );
  const saveButton = el(
    "button",
    { class: "save-btn", type: "button", title: "保存（Ctrl+S）" },
    "保存",
  );
  const toolbar = el(
    "div",
    { class: "editor-toolbar" },
    crumbs,
    el(
      "div",
      { class: "editor-actions" },
      el("div", { class: "seg mini" }, sourceButton, readingButton),
      findButton,
      saveButton,
    ),
  );

  const notice = el("div", { class: "editor-notice", hidden: true, role: "status" });

  const findInput = el("input", {
    class: "find-input",
    type: "text",
    placeholder: "查找",
    "aria-label": "在文件中查找",
    spellcheck: "false",
    autocomplete: "off",
  });
  const findCount = el("span", { class: "find-count" }, "0/0");
  markNumber(findCount, "editor");
  const findPrev = el("button", { class: "find-btn", type: "button", title: "上一个匹配" }, "↑");
  const findNext = el("button", { class: "find-btn", type: "button", title: "下一个匹配" }, "↓");
  const findClose = el("button", { class: "find-btn", type: "button", title: "关闭查找（Esc）" }, "×");
  const findBar = el(
    "div",
    { class: "find-bar", hidden: true },
    findInput,
    findCount,
    findPrev,
    findNext,
    findClose,
  );

  const gutterInner = el("div", { class: "gutter-inner" });
  const gutter = el("div", { class: "gutter", "aria-hidden": "true" }, gutterInner);
  const highlighter = el("pre", { class: "highlight", "aria-hidden": "true" });
  const highlightLayer = el("div", { class: "highlight-layer" }, highlighter);
  const editorInput = el("textarea", {
    class: "editor-input",
    spellcheck: "false",
    wrap: "off",
    autocapitalize: "off",
    autocomplete: "off",
    "aria-label": "代码编辑区",
  });
  const editorArea = el("div", { class: "editor-area" }, highlightLayer, editorInput);
  const editorBody = el("div", { class: "editor-body" }, gutter, editorArea);
  const readLines = el("div", { class: "read-lines" });
  const readScroll = el("div", { class: "read-scroll", hidden: true }, readLines);
  const placeholder = el("div", { class: "editor-empty" });
  const stage = el("div", { class: "editor-stage" }, editorBody, readScroll, placeholder);
  const status = el("div", { class: "editor-status" });
  const center = el(
    "section",
    { class: "pane center", "data-panel": "center" },
    tabsBar,
    toolbar,
    notice,
    findBar,
    stage,
    status,
  );

  const inspectorSub = el("span", { class: "pane-sub" }, "—");
  const inspectorScroll = el("div", { class: "inspector-scroll" });
  const right = el(
    "aside",
    { class: "pane right", "data-panel": "right" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "引用"),
      inspectorSub,
    ),
    inspectorScroll,
  );

  root.append(left, center, right);

  sourceButton.addEventListener("click", () => setReading(false));
  readingButton.addEventListener("click", () => setReading(true));
  findButton.addEventListener("click", () => openFind());
  saveButton.addEventListener("click", () => saveActive());
  findPrev.addEventListener("click", () => stepFind(-1));
  findNext.addEventListener("click", () => stepFind(1));
  findClose.addEventListener("click", () => closeFind());
  findInput.addEventListener("input", () => refreshFind(true));
  findInput.addEventListener("keydown", (event) => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    stepFind(event.shiftKey ? -1 : 1);
  });
  createSubmit.addEventListener("click", submitCreate);
  createCancel.addEventListener("click", closeCreate);
  createInput.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      closeCreate();
      return;
    }
    if (event.key !== "Enter") return;
    event.preventDefault();
    submitCreate();
  });
  renameSubmit.addEventListener("click", submitRename);
  renameCancel.addEventListener("click", closeRename);
  renameInput.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      closeRename();
      return;
    }
    if (event.key !== "Enter") return;
    event.preventDefault();
    submitRename();
  });
  const onDocPointerDown = (event) => {
    if (!treeMenu || treeMenu.contains(event.target)) return;
    closeTreeMenu();
  };
  document.addEventListener("pointerdown", onDocPointerDown);

  function currentSelection() {
    const selection = ctx.state.selection;
    return selection && selection.kind === "line" ? Number(selection.id) : 0;
  }

  function findTab(target) {
    return tabs.find((tab) => tab.path === target) || null;
  }

  function createTab(target) {
    return {
      path: target,
      text: "",
      saved: "",
      digest: "",
      bytes: 0,
      truncated: false,
      loading: false,
      loaded: false,
      error: null,
      dirty: false,
      saving: false,
      conflict: false,
      saveError: null,
      noticeDismissed: false,
      view: null,
      pendingLine: 0,
      token: 0,
    };
  }

  function ensureTab(target) {
    let tab = findTab(target);
    if (!tab) {
      tab = createTab(target);
      tabs.push(tab);
    }
    return tab;
  }

  function captureView(tab) {
    if (!tab || tab !== activeTab || !tab.loaded) return;
    tab.view = {
      scrollTop: editorInput.scrollTop,
      scrollLeft: editorInput.scrollLeft,
      start: editorInput.selectionStart,
      end: editorInput.selectionEnd,
    };
  }

  function renderCrumbs() {
    crumbs.textContent = "";
    if (!path) {
      crumbs.append(el("span", { class: "cur" }, "—"));
      crumbs.removeAttribute("title");
      return;
    }
    const segments = path.split("/");
    segments.forEach((segment, index) => {
      if (index) crumbs.append(el("span", { class: "sep" }, "/"));
      crumbs.append(
        el("span", { class: index === segments.length - 1 ? "cur" : "" }, segment),
      );
    });
    crumbs.title = path;
  }

  function renderTabs() {
    tabList.textContent = "";
    if (!tabs.length) {
      tabList.append(el("span", { class: "tab-empty" }, "没有打开的文件"));
      return;
    }
    for (const tab of tabs) {
      const active = tab === activeTab;
      const wrapper = el("div", {
        class: `tab${active ? " active" : ""}`,
        title: tab.path,
      });
      const main = el(
        "button",
        {
          class: "tab-main",
          type: "button",
          role: "tab",
          "aria-selected": String(active),
          title: tab.path,
        },
        el("span", { class: "tab-name" }, baseName(tab.path)),
      );
      if (tab.dirty) main.append(el("span", { class: "tab-dirty" }));
      main.addEventListener("click", () => {
        if (tab === activeTab) return;
        ctx.select("file", tab.path);
      });
      const close = el(
        "button",
        {
          class: "tab-close",
          type: "button",
          title: `关闭 ${baseName(tab.path)}`,
          "aria-label": `关闭 ${baseName(tab.path)}`,
        },
        "×",
      );
      close.addEventListener("click", () => closeTab(tab));
      wrapper.append(main, close);
      tabList.append(wrapper);
    }
  }

  function renderToolbar() {
    const open = Boolean(activeTab && activeTab.loaded && !activeTab.error);
    const busy = Boolean(activeTab && (activeTab.loading || activeTab.error));
    sourceButton.disabled = !open;
    readingButton.disabled = !open;
    findButton.disabled = !open;
    sourceButton.setAttribute("aria-pressed", String(!reading));
    readingButton.setAttribute("aria-pressed", String(reading));
    if (activeTab) saveButton.setAttribute("data-primary", "");
    else saveButton.removeAttribute("data-primary");
    const readOnly = Boolean(activeTab && activeTab.truncated);
    saveButton.disabled =
      !activeTab ||
      busy ||
      !activeTab.loaded ||
      !activeTab.dirty ||
      activeTab.saving ||
      readOnly;
    saveButton.title = readOnly
      ? "文件已截断，只读"
      : activeTab && activeTab.saving
        ? "正在保存"
        : "保存（Ctrl+S）";
    if (path) pathGo.removeAttribute("data-primary");
    else pathGo.setAttribute("data-primary", "");
  }

  function renderNotice() {
    notice.hidden = true;
    notice.textContent = "";
    const tab = activeTab;
    if (!tab || tab.noticeDismissed || tab.loading || tab.error) return;
    let tone = "warn";
    let text = "";
    let actions = [];
    if (tab.conflict) {
      tone = "error";
      text = "文件已在别处修改，保存被拒绝（409）。你的草稿仍在。";
      actions = [
        { label: "重新载入", run: () => reloadActive() },
        { label: "关闭", run: () => dismissNotice() },
      ];
    } else if (tab.saveError) {
      tone = "error";
      const err = tab.saveError;
      const prefix = err && err.status ? `保存失败（${err.status}）：` : "保存失败：";
      text = `${prefix}${(err && err.message) || "请求失败"}`;
      actions = [
        { label: "重试", run: () => saveActive() },
        { label: "关闭", run: () => dismissNotice() },
      ];
    } else {
      return;
    }
    notice.dataset.tone = tone;
    notice.append(el("span", { class: "notice-text" }, text));
    for (const action of actions) {
      const button = el("button", { class: "notice-btn", type: "button" }, action.label);
      button.addEventListener("click", action.run);
      notice.append(button);
    }
    notice.hidden = false;
  }

  function renderBody() {
    const tab = activeTab;
    const show = Boolean(tab && tab.loaded && !tab.error);
    editorBody.hidden = !show || reading;
    readScroll.hidden = !show || !reading;
    placeholder.hidden = show;
    if (show) return;
    placeholder.textContent = "";
    if (!tab) {
      placeholder.append(
        el("p", { class: "editor-empty-line" }, "选择文件"),
        el("p", { class: "editor-empty-hint" }, "从左侧文件树打开，或直接输入路径。"),
      );
      return;
    }
    if (tab.error) {
      placeholder.append(
        errorBlock(tab.error, { source: "file", slot: true, onRetry: () => retryTab(tab) }),
      );
      return;
    }
    placeholder.append(el("p", { class: "editor-empty-line" }, "…"));
  }

  function renderStatus() {
    status.textContent = "";
    const tab = activeTab;
    if (!tab) {
      status.append(el("span", { class: "spacer" }), el("span", {}, "—"));
      return;
    }
    if (tab.loading) {
      status.append(el("span", {}, "读取中"), el("span", { class: "spacer" }));
      return;
    }
    if (tab.error) {
      status.append(el("span", {}, "读取失败"), el("span", { class: "spacer" }));
      return;
    }
    const info = lineColAt(editorInput.value, editorInput.selectionEnd);
    const lineNode = el("span", {}, `行 ${info.line}:${info.col}`);
    markNumber(lineNode, "file");
    status.append(lineNode);
    const selected = Math.abs(editorInput.selectionEnd - editorInput.selectionStart);
    if (selected) {
      const selNode = el("span", {}, `选 ${selected}`);
      markNumber(selNode, "file");
      status.append(selNode);
    }
    const sizeNode = el("span", {}, fmtBytes(tab.bytes));
    status.append(sizeNode);
    const countNode = el("span", {}, `${lines.length} 行`);
    markNumber(countNode, "file");
    status.append(countNode);
    if (tab.truncated) status.append(el("span", { class: "warn" }, "已截断"));
    status.append(el("span", { class: "spacer" }));
    let text = "已保存";
    let tone = "";
    if (tab.saving) text = "保存中";
    else if (tab.conflict) {
      text = "保存冲突";
      tone = "save-error";
    } else if (tab.saveError) {
      text = "保存失败";
      tone = "save-error";
    } else if (tab.dirty) {
      text = "未保存";
      tone = "save-dirty";
    } else if (tab.truncated) text = "只读";
    status.append(el("span", { class: `save-state ${tone}`.trim() }, text));
  }

  function renderInspector() {
    inspectorScroll.textContent = "";
    const selected = currentSelection();
    inspectorSub.textContent = path
      ? selected
        ? `${middleEllipsis(path, 36)}:${selected}`
        : middleEllipsis(path, 40)
      : "—";
    inspectorSub.title = path || "";
    if (selected && path) markNumber(inspectorSub, "file");
    else clearNumber(inspectorSub);

    const tab = activeTab;
    if (tab && tab.error) {
      inspectorScroll.append(el("p", { class: "empty" }, "文件读取失败"));
      syncFocus();
      return;
    }
    if (!path) {
      inspectorScroll.append(el("p", { class: "empty" }, "未选择文件"));
      syncFocus();
      return;
    }

    if (selected && lines[selected - 1] !== undefined) {
      const label = el("span", {}, `行 ${selected}`);
      markNumber(label, "file");
      inspectorScroll.append(
        el(
          "section",
          { class: "card" },
          el("div", { class: "card-head" }, label),
          el("pre", { class: "line-text" }, lines[selected - 1] || " "),
        ),
      );
    } else {
      inspectorScroll.append(el("p", { class: "empty" }, "未选中行"));
    }

    if (refError) {
      inspectorScroll.append(
        errorBlock(refError, { source: "references", slot: true, onRetry: retryReferences }),
      );
    } else {
      inspectorScroll.append(
        referenceCard("引用", references && references.outgoing, "没有引用其他文件", false),
        referenceCard("被引用", references && references.incoming, "没有文件引用它", true),
      );
      if (references && references.truncated) {
        inspectorScroll.append(el("p", { class: "empty" }, "结果已截断"));
      }
    }
    syncFocus();
  }

  function referenceRow(ref, jumpLine) {
    const lineNode = el("span", { class: "ref-line" }, String(ref.line));
    markNumber(lineNode, "references");
    const row = el(
      "button",
      { class: "ref-row", type: "button", title: `${ref.path}:${ref.line}` },
      el("span", { class: "ref-path" }, ref.path || "—"),
      lineNode,
      el("span", { class: "ref-text" }, ref.text == null || ref.text === "" ? " " : ref.text),
    );
    row.addEventListener("click", () => {
      ctx.select("file", ref.path);
      if (jumpLine) ctx.select("line", ref.line);
    });
    return row;
  }

  function referenceCard(title, items, emptyText, jumpLine) {
    const meta = el("span", { class: "card-meta" });
    const section = el(
      "section",
      { class: "card" },
      el("div", { class: "card-head" }, el("span", {}, title), meta),
    );
    if (!references) {
      meta.textContent = "…";
      section.append(el("p", { class: "empty" }, "…"));
      return section;
    }
    if (!items || !items.length) {
      section.append(el("p", { class: "empty" }, emptyText));
      return section;
    }
    meta.textContent = String(items.length);
    markNumber(meta, "references");
    const list = el("div", { class: "ref-list" });
    for (const ref of items) list.append(referenceRow(ref, jumpLine));
    section.append(list);
    return section;
  }

  function syncFocus() {
    const critical = Boolean((activeTab && activeTab.error) || refError);
    const focus = critical ? "error" : "normal";
    if (root.dataset.focus === focus) return;
    root.dataset.focus = focus;
    window.dispatchEvent(
      new CustomEvent("reassay:critical", {
        detail: { mode: ctx.state.mode, critical },
      }),
    );
  }

  function findGroups() {
    if (!findOpen || !findQuery) return null;
    const map = new Map();
    for (const match of findMatches) {
      if (!map.has(match.line)) map.set(match.line, []);
      map.get(match.line).push(match);
    }
    return map;
  }

  function lineInner(segments, groups, lineNo) {
    if (!groups) return segments.map((segment) => wrapSegment(segment.cls, segment.text)).join("") || " ";
    let out = "";
    let col = 0;
    for (const segment of segments) {
      const text = segment.text || "";
      if (!text) continue;
      const start = col;
      const end = col + text.length;
      let cursor = start;
      const matches = groups.get(lineNo) || [];
      for (const match of matches) {
        if (match.end <= start) continue;
        if (match.start >= end) break;
        const from = Math.max(start, match.start);
        const to = Math.min(end, match.end);
        if (from > cursor) out += wrapSegment(segment.cls, text.slice(cursor - start, from - start));
        const inner = wrapSegment(segment.cls, text.slice(from - start, to - start));
        out += `<mark class="find-hit${match.index === findIndex ? " active" : ""}">${inner}</mark>`;
        cursor = to;
      }
      if (cursor < end) out += wrapSegment(segment.cls, text.slice(cursor - start));
      col = end;
    }
    return out || " ";
  }

  function renderHighlight() {
    const tab = activeTab;
    if (!tab || !tab.loaded || tab.error) return;
    lines = tab.text.split("\n");
    const segments = highlightLines(tab.text, languageOf(tab.path));
    const groups = findGroups();
    let html = "";
    for (let i = 0; i < segments.length; i += 1) {
      html += `<span class="ed-line" data-line="${i + 1}">${lineInner(segments[i], groups, i + 1)}</span>`;
    }
    highlighter.innerHTML = html;
    let gutterHTML = "";
    for (let i = 0; i < lines.length; i += 1) {
      gutterHTML += `<span class="gutter-line" data-line="${i + 1}" data-num data-source="file">${i + 1}</span>`;
    }
    gutterInner.innerHTML = gutterHTML;
    gutter.style.width = `${Math.max(48, String(lines.length).length * 8 + 24)}px`;
    if (reading) renderRead(segments, groups);
    paintActiveLine();
  }

  function renderRead(segments, groups) {
    let html = "";
    for (let i = 0; i < segments.length; i += 1) {
      html += `<div class="read-line" data-line="${i + 1}"><span class="ln" data-num data-source="file">${i + 1}</span><span class="rsrc">${lineInner(segments[i], groups, i + 1)}</span></div>`;
    }
    readLines.innerHTML = html;
    paintReadSelection();
  }

  function paintActiveLine() {
    const previous = highlighter.querySelector(".ed-line.active");
    if (previous) previous.classList.remove("active");
    const gutterPrevious = gutterInner.querySelector(".gutter-line.active");
    if (gutterPrevious) gutterPrevious.classList.remove("active");
    const line = Math.min(Math.max(activeLine, 1), lines.length);
    const node = highlighter.querySelector(`.ed-line[data-line="${line}"]`);
    if (node) node.classList.add("active");
    const gutterNode = gutterInner.querySelector(`.gutter-line[data-line="${line}"]`);
    if (gutterNode) gutterNode.classList.add("active");
  }

  function paintReadSelection() {
    const selected = currentSelection() || activeLine;
    const node = readLines.querySelector(".read-line.selected");
    if (node) node.classList.remove("selected");
    const next = readLines.querySelector(`.read-line[data-line="${selected}"]`);
    if (next) next.classList.add("selected");
  }

  function setActiveLine(line) {
    activeLine = Math.min(Math.max(line, 1), Math.max(lines.length, 1));
    paintActiveLine();
    if (reading) paintReadSelection();
  }

  function syncScroll() {
    const top = editorInput.scrollTop;
    const left = editorInput.scrollLeft;
    highlighter.style.transform = `translate(${-left}px, ${-top}px)`;
    gutterInner.style.transform = `translateY(${-top}px)`;
  }

  function scrollLineVisible(line) {
    const top = PAD_TOP + (line - 1) * LINE_HEIGHT;
    const bottom = top + LINE_HEIGHT;
    const viewTop = editorInput.scrollTop;
    const viewBottom = viewTop + editorInput.clientHeight;
    if (top < viewTop + LINE_HEIGHT) {
      editorInput.scrollTop = Math.max(0, top - PAD_TOP - LINE_HEIGHT);
    } else if (bottom > viewBottom - LINE_HEIGHT) {
      editorInput.scrollTop = Math.max(0, bottom - editorInput.clientHeight + PAD_TOP + LINE_HEIGHT);
    }
    syncScroll();
  }

  function caretInfo() {
    return lineColAt(editorInput.value, editorInput.selectionEnd);
  }

  function setCaretToLine(line) {
    const target = Math.min(Math.max(line, 1), lines.length);
    const start = offsetAt(editorInput.value, target, 0);
    editorInput.setSelectionRange(start, start);
    setActiveLine(target);
    scrollLineVisible(target);
  }

  function pendingStateLine(line) {
    if (!line || line === lastReportedLine) return;
    lastReportedLine = line;
    const tab = activeTab;
    clearTimeout(lineTimer);
    lineTimer = setTimeout(() => {
      if (!activeTab || activeTab !== tab) return;
      ctx.select("line", line);
    }, 90);
  }

  function scheduleCursor() {
    if (cursorFrame) return;
    cursorFrame = requestAnimationFrame(() => {
      cursorFrame = 0;
      if (!activeTab || !activeTab.loaded || activeTab.error) return;
      const info = caretInfo();
      setActiveLine(info.line);
      renderStatus();
      pendingStateLine(info.line);
      if (findOpen) {
        paintActiveLine();
      }
    });
  }

  function scheduleHighlight() {
    if (highlightFrame) return;
    highlightFrame = requestAnimationFrame(() => {
      highlightFrame = 0;
      renderHighlight();
      syncScroll();
    });
  }

  function applyTabToEditor() {
    const tab = activeTab;
    if (!tab) {
      editorInput.value = "";
      highlighter.textContent = "";
      gutterInner.textContent = "";
      readLines.textContent = "";
      lines = [""];
      activeLine = 1;
      renderBody();
      return;
    }
    renderBody();
    if (!tab.loaded || tab.error) return;
    if (editorInput.value !== tab.text) editorInput.value = tab.text;
    editorInput.readOnly = tab.truncated;
    lines = tab.text.split("\n");
    const view = tab.view;
    let targetLine = tab.pendingLine || 0;
    if (view) {
      editorInput.scrollTop = view.scrollTop;
      editorInput.scrollLeft = view.scrollLeft;
      const start = Math.min(view.start, tab.text.length);
      const end = Math.min(view.end, tab.text.length);
      editorInput.setSelectionRange(start, end);
    } else if (!targetLine) {
      editorInput.scrollTop = 0;
      editorInput.scrollLeft = 0;
      editorInput.setSelectionRange(0, 0);
    }
    if (targetLine) {
      setCaretToLine(targetLine);
      tab.pendingLine = 0;
    } else {
      activeLine = caretInfo().line;
      paintActiveLine();
    }
    renderHighlight();
    syncScroll();
    if (reading) {
      readScroll.scrollTop = Math.max(0, (activeLine - 1) * READ_LINE_HEIGHT - 40);
      paintReadSelection();
    }
  }

  function activateTab(tab) {
    if (activeTab && activeTab !== tab) captureView(activeTab);
    activeTab = tab;
    path = tab.path;
    renderCrumbs();
    applyTabToEditor();
    renderTabs();
    renderToolbar();
    renderNotice();
    renderStatus();
    renderInspector();
    if (!tab.loaded && !tab.loading && !tab.error) loadTab(tab);
  }

  function clearEditor() {
    activeTab = null;
    editorInput.value = "";
    highlighter.textContent = "";
    gutterInner.textContent = "";
    readLines.textContent = "";
    lines = [""];
    activeLine = 1;
    renderCrumbs();
    closeFind(false);
    renderTabs();
    renderToolbar();
    renderNotice();
    renderBody();
    renderStatus();
    renderInspector();
  }

  function retryTab(tab) {
    tab.error = null;
    tab.loaded = false;
    loadTab(tab);
  }

  async function loadTab(tab) {
    const token = ++tab.token;
    tab.loading = true;
    tab.error = null;
    tab.loaded = false;
    if (tab === activeTab) {
      renderBody();
      renderToolbar();
      renderStatus();
    }
    try {
      const data = await ctx.api.file(tab.path);
      if (token !== tab.token) return;
      tab.text = String(data.content || "").replace(/\r\n?/g, "\n");
      tab.saved = tab.text;
      tab.digest = data.digest || "";
      tab.bytes = Number.isFinite(data.bytes) ? data.bytes : byteLength(tab.text);
      tab.truncated = Boolean(data.truncated);
      tab.dirty = false;
      tab.conflict = false;
      tab.saveError = null;
      tab.noticeDismissed = false;
      tab.loaded = true;
      tab.error = null;
      tab.view = null;
    } catch (err) {
      if (token !== tab.token) return;
      tab.error = err;
      tab.loaded = false;
    } finally {
      if (token === tab.token) {
        tab.loading = false;
        if (tab === activeTab) {
          if (tab.loaded) lines = tab.text.split("\n");
          applyTabToEditor();
          renderTabs();
          renderToolbar();
          renderNotice();
          renderStatus();
          renderInspector();
        }
      }
    }
  }

  function reloadActive() {
    const tab = activeTab;
    if (!tab) return;
    if (tab.dirty && !window.confirm("重新载入会丢弃当前草稿。继续？")) return;
    tab.conflict = false;
    tab.saveError = null;
    tab.noticeDismissed = false;
    tab.pendingLine = 0;
    loadTab(tab);
  }

  function dismissNotice() {
    if (!activeTab) return;
    activeTab.noticeDismissed = true;
    renderNotice();
  }

  async function saveActive() {
    const tab = activeTab;
    if (!tab || !tab.loaded || tab.loading || tab.error || tab.saving || tab.truncated) return;
    if (!tab.dirty) return;
    const text = tab.text;
    tab.saving = true;
    tab.saveError = null;
    tab.conflict = false;
    tab.noticeDismissed = false;
    renderToolbar();
    renderStatus();
    renderNotice();
    try {
      await ctx.api.saveFile(tab.path, text, tab.digest);
      tab.saved = text;
      tab.dirty = tab.text !== tab.saved;
      tab.bytes = byteLength(tab.text);
      tab.conflict = false;
      try {
        tab.digest = await digestText(text);
      } catch {
        tab.digest = "";
      }
      scheduleRefReload();
    } catch (err) {
      if (err && err.status === 409) {
        tab.conflict = true;
      } else {
        tab.saveError = err || { status: 0, message: "保存失败" };
      }
    } finally {
      tab.saving = false;
      if (tab === activeTab) {
        renderTabs();
        renderToolbar();
        renderStatus();
        renderNotice();
        renderInspector();
      }
    }
  }

  function closeTab(tab) {
    const index = tabs.indexOf(tab);
    if (index < 0) return;
    if (tab.dirty && !window.confirm(`关闭 ${baseName(tab.path)}？未保存的修改会丢失。`)) return;
    tabs.splice(index, 1);
    if (tab === activeTab) {
      activeTab = null;
      const fallback = tabs[index - 1] || tabs[index] || null;
      if (fallback) {
        ctx.select("file", fallback.path);
      } else {
        path = "";
        references = null;
        refError = null;
        refToken++;
        ctx.select("file", "");
        clearEditor();
      }
    } else {
      renderTabs();
    }
  }

  function computeFindMatches(text, query) {
    const lowerQuery = query.toLowerCase();
    if (!lowerQuery) return [];
    const out = [];
    const raw = text.split("\n");
    for (let i = 0; i < raw.length; i += 1) {
      const lower = raw[i].toLowerCase();
      let from = 0;
      while (from <= lower.length) {
        const at = lower.indexOf(lowerQuery, from);
        if (at < 0) break;
        out.push({
          line: i + 1,
          start: at,
          end: at + lowerQuery.length,
          index: out.length,
        });
        from = at + Math.max(1, lowerQuery.length);
      }
    }
    return out;
  }

  function renderFindCount() {
    findCount.textContent = findMatches.length ? `${findIndex + 1}/${findMatches.length}` : "0/0";
  }

  function scrollReadToLine(line) {
    readScroll.scrollTop = Math.max(
      0,
      (line - 1) * READ_LINE_HEIGHT - Math.floor(readScroll.clientHeight / 2),
    );
  }

  function jumpToFind() {
    const tab = activeTab;
    if (!tab || !findMatches.length) return;
    const match = findMatches[findIndex];
    const line = match.line;
    if (reading) {
      scrollReadToLine(line);
    } else {
      const start = offsetAt(editorInput.value, line, match.start);
      const end = start + (match.end - match.start);
      editorInput.setSelectionRange(start, end);
      setActiveLine(line);
      scrollLineVisible(line);
    }
    lastReportedLine = line;
    ctx.select("line", line);
  }

  function refreshFind(reset, jump = true) {
    if (!activeTab || !activeTab.loaded) return;
    findQuery = findInput.value.replace(/[\r\n]+/g, " ").trim();
    findMatches = computeFindMatches(activeTab.text, findQuery);
    if (reset) findIndex = 0;
    if (findIndex >= findMatches.length) findIndex = Math.max(0, findMatches.length - 1);
    renderHighlight();
    renderFindCount();
    if (jump && findMatches.length) jumpToFind();
  }

  function stepFind(direction) {
    if (!findOpen || !activeTab) return;
    if (!findMatches.length) return;
    findIndex = (findIndex + direction + findMatches.length) % findMatches.length;
    renderHighlight();
    renderFindCount();
    jumpToFind();
  }

  function openFind() {
    const tab = activeTab;
    if (!tab || !tab.loaded || tab.error) return;
    findOpen = true;
    findBar.hidden = false;
    const start = editorInput.selectionStart;
    const end = editorInput.selectionEnd;
    const selected = editorInput.value.slice(start, end);
    if (selected && !selected.includes("\n")) findInput.value = selected;
    findInput.focus();
    findInput.select();
    findIndex = 0;
    refreshFind(true);
  }

  function closeFind(focusEditor = true) {
    if (!findOpen) return;
    findOpen = false;
    findQuery = "";
    findMatches = [];
    findIndex = 0;
    findBar.hidden = true;
    findInput.value = "";
    renderFindCount();
    renderHighlight();
    if (focusEditor && activeTab && !reading) editorInput.focus({ preventScroll: true });
  }

  function setReading(next) {
    const tab = activeTab;
    if (!tab || !tab.loaded || tab.error) return;
    if (reading === next) return;
    if (next) {
      reading = true;
      renderBody();
      renderToolbar();
      renderHighlight();
      const line = caretInfo().line;
      readScroll.scrollTop = Math.max(0, (line - 1) * READ_LINE_HEIGHT - 40);
      paintReadSelection();
    } else {
      const readTop = readScroll.scrollTop;
      reading = false;
      renderBody();
      renderToolbar();
      syncScroll();
      editorInput.scrollTop = Math.max(
        0,
        Math.floor(readTop / READ_LINE_HEIGHT) * LINE_HEIGHT - PAD_TOP,
      );
      syncScroll();
      paintActiveLine();
    }
  }

  function applyTabEdit(outdent) {
    const tab = activeTab;
    if (!tab || !tab.loaded || tab.truncated) return;
    const value = editorInput.value;
    const start = editorInput.selectionStart;
    const end = editorInput.selectionEnd;
    if (start === end) {
      const lineStart = value.lastIndexOf("\n", start - 1) + 1;
      if (outdent) {
        let count = 0;
        while (count < 2 && value[lineStart + count] === " ") count += 1;
        if (!count) return;
        replaceText(
          lineStart,
          lineStart + count,
          "",
          Math.max(lineStart, start - count),
          Math.max(lineStart, end - count),
        );
        return;
      }
      replaceText(start, start, "  ", start + 2, end + 2);
      return;
    }
    if (!value.slice(start, end).includes("\n")) {
      if (outdent) {
        const lineStart = value.lastIndexOf("\n", start - 1) + 1;
        let count = 0;
        while (count < 2 && value[lineStart + count] === " ") count += 1;
        if (!count) return;
        const removeStart = Math.min(start, lineStart + count);
        const removeEnd = lineStart + count;
        if (removeEnd <= start) {
          replaceText(lineStart, removeEnd, "", start - count, end - count);
        } else {
          replaceText(lineStart, removeEnd, "", lineStart, Math.max(lineStart, end - count));
        }
        return;
      }
      replaceText(start, end, "  ", start + 2, start + 2);
      return;
    }
    const blockStart = value.lastIndexOf("\n", start - 1) + 1;
    const atLineStart = end > blockStart && value[end - 1] === "\n";
    const blockEndRaw = value.indexOf("\n", end);
    const blockEnd = atLineStart ? end - 1 : blockEndRaw < 0 ? value.length : blockEndRaw;
    const block = value.slice(blockStart, blockEnd);
    const parts = block.split("\n");
    if (!outdent) {
      const nextBlock = parts.map((line) => `  ${line}`).join("\n");
      const nextStart = start + 2;
      const nextEnd = end + 2 * parts.length;
      replaceText(blockStart, blockEnd, nextBlock, nextStart, nextEnd);
      return;
    }
    const removals = parts.map((line) => Math.min(2, /^ */.exec(line)[0].length));
    const nextBlock = parts.map((line, index) => line.slice(removals[index])).join("\n");
    const lineStarts = [];
    let cursor = blockStart;
    for (const part of parts) {
      lineStarts.push(cursor);
      cursor += part.length + 1;
    }
    const removedBefore = (pos) => {
      let total = 0;
      for (let i = 0; i < parts.length; i += 1) {
        const lineStart = lineStarts[i];
        const lineEnd = lineStart + parts[i].length;
        if (lineStart >= pos) break;
        if (pos <= lineEnd) {
          total += Math.min(removals[i], pos - lineStart);
          break;
        }
        total += removals[i];
      }
      return total;
    };
    const nextStart = start - removedBefore(start);
    const nextEnd = end - removedBefore(end);
    replaceText(blockStart, blockEnd, nextBlock, nextStart, nextEnd);
  }

  function replaceText(start, end, text, nextStart, nextEnd) {
    editorInput.setSelectionRange(start, end);
    let ok = false;
    try {
      ok = document.execCommand("insertText", false, text);
    } catch {
      ok = false;
    }
    if (!ok) {
      editorInput.setRangeText(text, start, end, "end");
      editorInput.dispatchEvent(new Event("input", { bubbles: true }));
    }
    const max = editorInput.value.length;
    editorInput.setSelectionRange(Math.min(nextStart, max), Math.min(nextEnd, max));
    scheduleCursor();
  }

  function onInput() {
    const tab = activeTab;
    if (!tab) return;
    const wasDirty = tab.dirty;
    tab.text = editorInput.value;
    tab.dirty = tab.text !== tab.saved;
    tab.bytes = byteLength(tab.text);
    lines = tab.text.split("\n");
    if (wasDirty !== tab.dirty) renderTabs();
    renderToolbar();
    renderStatus();
    scheduleHighlight();
    scheduleCursor();
    if (findOpen) refreshFind(false, false);
  }

  function renderAll() {
    renderCrumbs();
    renderTabs();
    renderToolbar();
    renderNotice();
    renderBody();
    renderStatus();
    renderInspector();
  }

  async function loadReferences() {
    const target = path;
    if (!target) return;
    const token = ++refToken;
    const selected = currentSelection();
    try {
      const data = await ctx.api.references({
        path: target,
        line: selected || undefined,
      });
      if (token !== refToken || path !== target) return;
      references = data;
      refError = null;
    } catch (err) {
      if (token !== refToken || path !== target) return;
      references = null;
      refError = err;
    }
    renderInspector();
  }

  function scheduleRefReload() {
    clearTimeout(refTimer);
    const target = path;
    refTimer = setTimeout(() => {
      if (!target || path !== target) return;
      const top = inspectorScroll.scrollTop;
      loadReferences().then(() => {
        inspectorScroll.scrollTop = top;
      });
    }, 120);
  }

  function retryReferences() {
    const top = inspectorScroll.scrollTop;
    loadReferences().then(() => {
      inspectorScroll.scrollTop = top;
    });
  }

  function compareEntries(a, b) {
    if (a.dir !== b.dir) return a.dir ? -1 : 1;
    return a.name.localeCompare(b.name, "en");
  }

  async function loadDir(node) {
    if (node.loading) return;
    node.loading = true;
    node.error = null;
    renderTree();

    try {
      const data = await ctx.api.files(node.path);
      node.children = (data.entries || [])
        .map((entry) => ({
          name: entry.name,
          path: node.path ? `${node.path}/${entry.name}` : entry.name,
          dir: Boolean(entry.dir),
          depth: node.depth + 1,
          expanded: false,
          loaded: false,
          loading: false,
          error: null,
          children: [],
        }))
        .sort(compareEntries);
      node.loaded = true;
      if (node.path === "") treeCount = node.children.length;
    } catch (err) {
      node.error = err;
    } finally {
      node.loading = false;
      renderTree();
    }
  }

  function toggleDir(node) {
    node.expanded = !node.expanded;
    if (node.expanded && !node.loaded) {
      loadDir(node);
      return;
    }
    renderTree();
  }

  function applyTreeSelection() {
    for (const row of treeScroll.querySelectorAll(".tree-row")) {
      const selected = !row.dataset.dir && row.dataset.path === path;
      row.classList.toggle("selected", selected);
      if (selected) row.setAttribute("data-emphasis", "active");
      else row.removeAttribute("data-emphasis");
    }
  }

  function renderTreeAlert() {
    treeAlert.hidden = !treeActionError;
    if (!treeActionError) {
      treeAlertText.textContent = "";
      return;
    }
    const err = treeActionError;
    const prefix = err && err.status ? `操作失败（${err.status}）：` : "操作失败：";
    treeAlertText.textContent = `${prefix}${(err && err.message) || "请求失败"}`;
  }

  function showTreeError(err) {
    treeActionError = err || { status: 0, message: "请求失败" };
    renderTreeAlert();
  }

  function clearTreeError() {
    treeActionError = null;
    renderTreeAlert();
  }

  function normalizeInputPath(value) {
    return String(value || "")
      .trim()
      .replace(/\\/g, "/");
  }

  function closeCreate() {
    const hadFocus = createForm.contains(document.activeElement);
    createOpen = false;
    createForm.hidden = true;
    createInput.value = "";
    if (hadFocus) treeNew.focus();
  }

  function closeRename() {
    const hadFocus = renameForm.contains(document.activeElement);
    const restore = renameReturnFocus;
    const target = renameTarget;
    renameReturnFocus = null;
    renameTarget = "";
    renameForm.hidden = true;
    renameInput.value = "";
    renameLabel.textContent = "";
    if (!hadFocus) return;
    if (restore && restore.isConnected) {
      restore.focus();
      return;
    }
    for (const row of treeScroll.querySelectorAll(".tree-row")) {
      if (row.dataset.path !== target) continue;
      row.focus();
      return;
    }
    treeNew.focus();
  }

  function closeTreeMenu() {
    if (!treeMenu) return;
    treeMenu.remove();
    treeMenu = null;
  }

  function openTreeMenu(target, x, y) {
    closeTreeMenu();
    closeCreate();
    closeRename();
    const menu = el("div", {
      class: "tree-menu",
      role: "menu",
      "aria-label": `${baseName(target)} 的文件操作`,
    });
    const renameItem = el(
      "button",
      { class: "tree-menu-item", type: "button", role: "menuitem" },
      "重命名",
    );
    renameItem.addEventListener("click", () => {
      closeTreeMenu();
      startRename(target);
    });
    const deleteItem = el(
      "button",
      { class: "tree-menu-item", type: "button", role: "menuitem" },
      "删除",
    );
    deleteItem.addEventListener("click", () => {
      closeTreeMenu();
      removeFile(target);
    });
    menu.append(
      el("div", { class: "tree-menu-head" }, baseName(target)),
      renameItem,
      deleteItem,
    );
    menu.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closeTreeMenu();
        focusTreeRow(target);
        return;
      }
      if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
      event.preventDefault();
      const items = [...menu.querySelectorAll(".tree-menu-item")];
      const index = items.indexOf(document.activeElement);
      const step = event.key === "ArrowDown" ? 1 : -1;
      const next = index < 0 ? 0 : (index + step + items.length) % items.length;
      items[next].focus();
    });
    document.body.append(menu);
    const width = menu.offsetWidth || 148;
    const height = menu.offsetHeight || 96;
    menu.style.left = `${Math.max(8, Math.min(x, window.innerWidth - width - 8))}px`;
    menu.style.top = `${Math.max(8, Math.min(y, window.innerHeight - height - 8))}px`;
    treeMenu = menu;
    renameItem.focus();
  }

  function startRename(target) {
    closeCreate();
    closeTreeMenu();
    const origin = document.activeElement;
    renameReturnFocus =
      origin && origin !== document.body && origin !== document.documentElement
        ? origin
        : null;
    renameTarget = target;
    renameLabel.textContent = `重命名 ${target}`;
    renameInput.value = target;
    renameForm.hidden = false;
    renameInput.focus();
    const at = target.lastIndexOf("/") + 1;
    renameInput.setSelectionRange(at, target.length);
  }

  async function submitCreate() {
    if (!createOpen) return;
    const target = normalizeInputPath(createInput.value);
    if (!target) {
      showTreeError({ status: 0, message: "请输入文件路径" });
      createInput.focus();
      return;
    }
    createSubmit.disabled = true;
    try {
      await ctx.api.saveFile(target, "", "");
      clearTreeError();
      closeCreate();
      await refreshTree(target);
      ctx.select("file", target);
    } catch (err) {
      showTreeError(err);
      createInput.focus();
    } finally {
      createSubmit.disabled = false;
    }
  }

  async function submitRename() {
    if (!renameTarget) return;
    const from = renameTarget;
    const to = normalizeInputPath(renameInput.value);
    if (!to) {
      showTreeError({ status: 0, message: "请输入新的文件路径" });
      renameInput.focus();
      return;
    }
    if (to === from) {
      closeRename();
      return;
    }
    const tab = findTab(from);
    if (
      tab === activeTab &&
      tab.dirty &&
      !window.confirm(`重命名 ${from} 会重新载入文件，未保存的修改会丢失。继续？`)
    ) {
      return;
    }
    renameSubmit.disabled = true;
    try {
      await ctx.api.renameFile(from, to);
      clearTreeError();
      closeRename();
      await refreshTree(to);
      let moved = path === from && !tab;
      if (tab) {
        tab.path = to;
        if (tab === activeTab) {
          path = to;
          tab.view = null;
          tab.pendingLine = 0;
          renderCrumbs();
          loadTab(tab);
          loadReferences();
          moved = true;
        } else if (tab.loading || tab.error) {
          tab.token += 1;
          tab.loading = false;
          tab.loaded = false;
          tab.error = null;
        }
      }
      if (moved) ctx.select("file", to);
      else renderTabs();
    } catch (err) {
      showTreeError(err);
      renameInput.focus();
    } finally {
      renameSubmit.disabled = false;
    }
  }

  function neighborFilePath(target) {
    const rows = [...treeScroll.querySelectorAll(".tree-row")].filter(
      (row) => !row.dataset.dir,
    );
    const index = rows.findIndex((row) => row.dataset.path === target);
    if (index < 0) return "";
    return (rows[index + 1] || rows[index - 1] || {}).dataset?.path || "";
  }

  async function removeFile(target) {
    const tab = findTab(target);
    const neighbor = neighborFilePath(target);
    const dirtyNote =
      tab && tab.dirty ? "标签中的未保存修改会一并丢弃。" : "";
    if (
      !window.confirm(
        `删除 ${target}？${dirtyNote}文件会移入 .reassay 隐藏区，内容已入对象库，可沿链上的逆元恢复。`,
      )
    ) {
      return;
    }
    try {
      await ctx.api.deleteFile(target);
    } catch (err) {
      showTreeError(err);
      return;
    }
    clearTreeError();
    const index = tab ? tabs.indexOf(tab) : -1;
    let focus = "";
    if (tab) {
      tab.token += 1;
      if (index >= 0) tabs.splice(index, 1);
    }
    const wasCurrent = tab ? tab === activeTab : path === target;
    let fallback = null;
    if (index >= 0) fallback = tabs[index - 1] || tabs[index] || null;
    if (fallback) focus = fallback.path;
    else if (!wasCurrent && activeTab) focus = activeTab.path;
    await refreshTree(focus || neighbor);
    if (wasCurrent) {
      activeTab = null;
      if (fallback) {
        ctx.select("file", fallback.path);
      } else {
        path = "";
        references = null;
        refError = null;
        refToken += 1;
        closeFind(false);
        ctx.select("file", "");
        clearEditor();
      }
    } else {
      renderTabs();
    }
  }

  function focusTreeRow(target) {
    if (!target) return false;
    for (const row of treeScroll.querySelectorAll(".tree-row")) {
      if (row.dataset.dir || row.dataset.path !== target) continue;
      row.focus({ preventScroll: true });
      return true;
    }
    return false;
  }

  function collectExpanded(node, out) {
    for (const child of node.children || []) {
      if (!child.dir || !child.expanded) continue;
      out.add(child.path);
      collectExpanded(child, out);
    }
  }

  async function restoreExpanded(node, expanded) {
    for (const child of node.children || []) {
      if (!child.dir || !expanded.has(child.path)) continue;
      child.expanded = true;
      await loadDir(child);
      await restoreExpanded(child, expanded);
    }
  }

  async function revealParent(target) {
    const parts = String(target || "").split("/");
    parts.pop();
    let node = treeRoot;
    let prefix = "";
    for (const part of parts) {
      if (!part) continue;
      prefix = prefix ? `${prefix}/${part}` : part;
      if (!node.loaded) await loadDir(node);
      const next = (node.children || []).find((child) => child.dir && child.path === prefix);
      if (!next) return;
      next.expanded = true;
      await loadDir(next);
      node = next;
    }
  }

  async function refreshTree(target) {
    const top = treeScroll.scrollTop;
    const expanded = new Set();
    collectExpanded(treeRoot, expanded);
    await loadDir(treeRoot);
    await restoreExpanded(treeRoot, expanded);
    if (target) await revealParent(target);
    renderTree();
    treeScroll.scrollTop = top;
    if (target && focusTreeRow(target)) return;
    const selected = activeTab ? activeTab.path : path;
    if (selected && focusTreeRow(selected)) return;
    const first = treeScroll.querySelector(".tree-row");
    if (first) first.focus({ preventScroll: true });
  }

  function retryTree() {
    const top = treeScroll.scrollTop;
    loadDir(treeRoot).then(() => {
      treeScroll.scrollTop = top;
    });
  }

  function renderTree() {
    treeScroll.textContent = "";
    treeNew.disabled = !workspace;
    treeNew.title = workspace ? "新建文件" : "先选择或新建 Workspace";
    if (!workspace) {
      treeCountNode.textContent = "—";
      clearNumber(treeCountNode);
      treeScroll.append(treeEmpty);
      if (createError) {
        treeScroll.append(errorBlock(createError, { source: "objects" }));
      }
      return;
    }
    treeCountNode.textContent = treeRoot.loaded ? `${treeCount} 项` : "…";
    if (treeRoot.loaded) markNumber(treeCountNode, "files");
    else clearNumber(treeCountNode);

    if (treeRoot.error) {
      treeScroll.append(errorBlock(treeRoot.error, { source: "files", onRetry: retryTree }));
      return;
    }

    const walk = (node) => {
      for (const child of node.children) {
        const caret = child.dir ? (child.expanded ? "▾" : "▸") : "";
        const row = el(
          "button",
          {
            class: "tree-row",
            type: "button",
            title: child.dir
              ? child.path
              : `${child.path}（右键或 Shift+F10 打开操作；F2 重命名，Delete 删除）`,
            style: `padding-left:${6 + child.depth * 8}px`,
            "data-path": child.path,
          },
          el("span", { class: "tree-caret" }, caret),
          el("span", { class: "tree-name" }, child.name),
          child.loading ? el("span", { class: "tree-note" }, "…") : null,
        );
        row.dataset.dir = child.dir ? "1" : "";
        if (!child.dir) row.setAttribute("aria-haspopup", "menu");
        if (!child.dir && child.path === path) {
          row.classList.add("selected");
          row.setAttribute("data-emphasis", "active");
        }
        if (child.error) row.title = `${child.path}：${child.error.message}`;
        row.addEventListener("click", () => {
          if (child.dir) toggleDir(child);
          else ctx.select("file", child.path);
        });
        if (!child.dir) {
          row.addEventListener("contextmenu", (event) => {
            event.preventDefault();
            openTreeMenu(child.path, event.clientX, event.clientY);
          });
          row.addEventListener("keydown", (event) => {
            if (event.key === "F2") {
              event.preventDefault();
              startRename(child.path);
              return;
            }
            if (event.key === "Delete") {
              event.preventDefault();
              removeFile(child.path);
              return;
            }
            if (event.key !== "ContextMenu" && !(event.shiftKey && event.key === "F10")) return;
            event.preventDefault();
            const rect = row.getBoundingClientRect();
            openTreeMenu(child.path, rect.left + 20, rect.bottom);
          });
        }
        treeScroll.append(row);
        if (child.dir && child.expanded) walk(child);
        if (child.dir && child.expanded && child.error) {
          treeScroll.append(errorBlock(child.error, { source: "files" }));
        }
      }
    };
    walk(treeRoot);
  }

  const offState = ctx.on("state", () => {
    const nextWorkspace = ctx.state.workspace || "";
    if (nextWorkspace !== workspace) {
      workspace = nextWorkspace;
      treeNew.disabled = !workspace;
      closeTreeMenu();
      closeCreate();
      closeRename();
      clearTreeError();
      if (workspace) {
        treeRoot.loaded = false;
        treeRoot.loading = false;
        treeRoot.error = null;
        treeRoot.children = [];
        loadDir(treeRoot);
      } else {
        renderTree();
      }
    }
    const next = ctx.state.path || "";
    if (next !== path) {
      path = next;
      references = null;
      refError = null;
      refToken++;
      clearTimeout(refTimer);
      closeFind(false);
      if (!path) {
        clearEditor();
        loadReferences();
        return;
      }
      const tab = ensureTab(path);
      activateTab(tab);
      applyTreeSelection();
      loadReferences();
      return;
    }
    const selected = currentSelection();
    if (selected) {
      if (activeTab && activeTab.loaded) {
        if (selected !== lastReportedLine) {
          lastReportedLine = selected;
          setCaretToLine(selected);
          if (!reading && document.activeElement !== findInput) {
            editorInput.focus({ preventScroll: true });
          }
        }
      } else if (activeTab) {
        activeTab.pendingLine = selected;
      }
    }
    applyTreeSelection();
    paintReadSelection();
    renderStatus();
    renderInspector();
  });

  editorInput.addEventListener("scroll", syncScroll);
  editorInput.addEventListener("input", onInput);
  editorInput.addEventListener("keydown", (event) => {
    if (event.key !== "Tab") return;
    event.preventDefault();
    applyTabEdit(event.shiftKey);
  });
  editorInput.addEventListener("keyup", scheduleCursor);
  editorInput.addEventListener("mouseup", scheduleCursor);
  editorInput.addEventListener("select", scheduleCursor);
  editorInput.addEventListener("click", scheduleCursor);

  const onSelectionChange = () => {
    if (document.activeElement !== editorInput) return;
    scheduleCursor();
  };
  document.addEventListener("selectionchange", onSelectionChange);

  gutter.addEventListener("click", (event) => {
    const tab = activeTab;
    if (!tab || !tab.loaded) return;
    const rect = gutter.getBoundingClientRect();
    const y = event.clientY - rect.top + editorInput.scrollTop - PAD_TOP;
    const line = Math.min(Math.max(Math.floor(y / LINE_HEIGHT) + 1, 1), lines.length);
    setCaretToLine(line);
    editorInput.focus({ preventScroll: true });
    ctx.select("line", line);
  });

  readLines.addEventListener("click", (event) => {
    const row = event.target.closest(".read-line");
    if (!row) return;
    const line = Number(row.dataset.line);
    if (!line) return;
    activeLine = line;
    paintReadSelection();
    ctx.select("line", line);
  });

  root.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && treeMenu) {
      event.preventDefault();
      closeTreeMenu();
      return;
    }
    if (event.key === "F2" && !event.defaultPrevented) {
      if (treeMenu) return;
      const active = document.activeElement;
      if (active && active.closest(".tree-row")) return;
      if (createForm.contains(active) || renameForm.contains(active)) return;
      if (!activeTab) return;
      event.preventDefault();
      startRename(activeTab.path);
      return;
    }
    const mod = event.ctrlKey || event.metaKey;
    if (mod && (event.key === "s" || event.key === "S")) {
      if (!activeTab) return;
      event.preventDefault();
      saveActive();
      return;
    }
    if (mod && (event.key === "f" || event.key === "F")) {
      if (!activeTab) return;
      event.preventDefault();
      openFind();
      return;
    }
    if (event.key !== "Escape") return;
    if (findOpen) {
      event.preventDefault();
      closeFind();
      return;
    }
    if (
      activeTab &&
      document.activeElement === editorInput &&
      editorInput.selectionStart !== editorInput.selectionEnd
    ) {
      const pos = editorInput.selectionEnd;
      editorInput.setSelectionRange(pos, pos);
      event.preventDefault();
      scheduleCursor();
      return;
    }
    event.preventDefault();
    ctx.select("clear", "");
  });

  treeScroll.addEventListener("keydown", (event) => {
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
    const rows = [...treeScroll.querySelectorAll(".tree-row")];
    if (!rows.length) return;
    event.preventDefault();
    let index = rows.indexOf(document.activeElement);
    if (index < 0) index = rows.findIndex((row) => row.classList.contains("selected"));
    const step = event.key === "ArrowDown" ? 1 : -1;
    const next = index < 0 ? 0 : Math.min(rows.length - 1, Math.max(0, index + step));
    rows[next].focus();
  });

  renderCrumbs();
  renderTabs();
  renderToolbar();
  renderBody();
  renderStatus();
  renderInspector();
  renderTree();
  if (workspace) loadDir(treeRoot);
  if (path) {
    const tab = ensureTab(path);
    activateTab(tab);
    loadReferences();
  }

  return {
    update(event) {
      if (!event) return;
      if (event.type === "gap") {
        if (path) loadReferences();
        return;
      }
      if (event.type === "chain/record" && touches(event.data, path)) {
        scheduleRefReload();
      }
    },
    destroy() {
      offState();
      closeTreeMenu();
      document.removeEventListener("pointerdown", onDocPointerDown);
      document.removeEventListener("selectionchange", onSelectionChange);
      clearTimeout(lineTimer);
      clearTimeout(refTimer);
      cancelAnimationFrame(cursorFrame);
      cancelAnimationFrame(highlightFrame);
      for (const tab of tabs) tab.token += 1;
      refToken++;
      root.textContent = "";
    },
  };
}
