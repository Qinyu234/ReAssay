// edit 视图：左文件树、中源码/阅读、右检查器（选中行 + 链上 diff）。

import { el, middleEllipsis } from "../dom.js";

const CHAIN_LIMIT = 200;
const DIFF_RENDER_LIMIT = 400;
const DIFF_LCS_LIMIT = 400 * 400;

function splitText(text) {
  if (!text) return [];
  const lines = text.split("\n");
  if (lines.length && lines[lines.length - 1] === "") lines.pop();
  return lines;
}

function decodeContent(raw) {
  if (!raw) return "";
  try {
    const binary = atob(raw);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
    return new TextDecoder("utf-8").decode(bytes);
  } catch {
    return "";
  }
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

// 行级 LCS：先削掉公共前后缀，再对中间段做 DP。中间段过大时退化成
// 「整段删 + 整段加」，仍然是正确的最小改动上界，只是不追求最少。
function lineDiff(before, after) {
  const a = splitText(before);
  const b = splitText(after);
  let prefix = 0;
  const shortest = Math.min(a.length, b.length);
  while (prefix < shortest && a[prefix] === b[prefix]) prefix++;
  let suffix = 0;
  while (
    suffix < a.length - prefix &&
    suffix < b.length - prefix &&
    a[a.length - 1 - suffix] === b[b.length - 1 - suffix]
  ) {
    suffix++;
  }
  const left = a.slice(prefix, a.length - suffix);
  const right = b.slice(prefix, b.length - suffix);

  if (left.length * right.length > DIFF_LCS_LIMIT) {
    return [
      ...left.map((text) => ({ kind: "-", text })),
      ...right.map((text) => ({ kind: "+", text })),
    ];
  }

  const n = left.length;
  const m = right.length;
  const width = m + 1;
  const dp = new Uint16Array((n + 1) * width);
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      dp[i * width + j] =
        left[i] === right[j]
          ? dp[(i + 1) * width + j + 1] + 1
          : Math.max(dp[(i + 1) * width + j], dp[i * width + j + 1]);
    }
  }

  const ops = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (left[i] === right[j]) {
      i++;
      j++;
    } else if (dp[(i + 1) * width + j] >= dp[i * width + j + 1]) {
      ops.push({ kind: "-", text: left[i++] });
    } else {
      ops.push({ kind: "+", text: right[j++] });
    }
  }
  while (i < n) ops.push({ kind: "-", text: left[i++] });
  while (j < m) ops.push({ kind: "+", text: right[j++] });
  return ops;
}

// 从一对 forward/inverse 反算改动前后。拿不到就返回 null，不猜。
function beforeAfter(pair, path) {
  const forward = pair.forward || {};
  const inverse = pair.inverse || {};
  let before = null;
  let after = null;
  let note = "";

  if (inverse.kind === "fs.redirect" && inverse.path === path) {
    before = decodeContent(inverse.content);
  } else if (inverse.kind === "fs.unlink" && inverse.path === path) {
    before = "";
  }

  if (forward.kind === "fs.redirect" && forward.path === path) {
    after = decodeContent(forward.content);
  } else if (forward.kind === "fs.unlink" && forward.path === path) {
    after = "";
  } else if (forward.kind === "fs.redirect_append" && forward.path === path) {
    if (before != null) after = before + decodeContent(forward.content);
    else note = "追加记录不含前像。";
  } else if (forward.kind === "fs.rm" && forward.path === path) {
    after = "";
    if (before == null) note = "删除记录不含前像：逆元只存摘要。";
  }

  return { before, after, note };
}

function lastPairFor(record, path) {
  const pairs = record.pairs || [];
  for (let i = pairs.length - 1; i >= 0; i--) {
    const pair = pairs[i];
    if (touches({ pairs: [pair] }, path)) return pair;
  }
  return null;
}

export function mount(root, ctx) {
  let path = ctx.state.path || "";
  let file = null;
  let lines = [];
  let truncated = false;
  let loading = false;
  let loadError = null;

  let chain = null;
  let chainLoading = false;
  let chainError = null;
  let chainTimer = 0;
  let chainToken = 0;
  let fileToken = 0;
  // 「改动」卡片的 Active 强调：数据变了亮一下，6 秒后回落（§4.2 Focus Decay）。
  let diffCard = null;
  let diffEmphasis = "passive";
  let diffDecayTimer = 0;

  let reading = false;
  let autoOpened = false;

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

  // --- 左：文件树 ---------------------------------------------------------

  const treeCountNode = el("span", { class: "pane-sub" }, "—");
  const treeScroll = el("div", { class: "tree-scroll" });
  const left = el(
    "aside",
    { class: "pane left", "data-panel": "left" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "文件"),
      treeCountNode,
    ),
    treeScroll,
    // 规格里左栏还有「反向引用树」（Obsidian 那种）。没有 backlinks 接口，
    // 就不画一棵假树：留一行灰色的「未接线」，让人知道缺的是哪一块。
    el(
      "div",
      { class: "pane-foot" },
      el(
        "span",
        {
          class: "unwired",
          "data-unwired": "需要 backlinks API",
          title: "需要 backlinks API：谁引用了当前文件",
        },
        "反向引用 未接线",
      ),
    ),
  );

  // --- 中：源码 / 阅读 ----------------------------------------------------

  const crumbs = el("nav", { class: "crumbs" });
  const sourceButton = el("button", { type: "button", "aria-pressed": "true" }, "源码");
  const readingButton = el("button", { type: "button", "aria-pressed": "false" }, "阅读");
  const toggle = el("div", { class: "seg mini" }, sourceButton, readingButton);
  const codeScroll = el("div", { class: "code-scroll" });
  const status = el("div", { class: "editor-status" });
  const center = el(
    "section",
    { class: "pane center", "data-panel": "center" },
    el("div", { class: "editor-head" }, crumbs, toggle),
    codeScroll,
    status,
  );

  sourceButton.addEventListener("click", () => setReading(false));
  readingButton.addEventListener("click", () => setReading(true));

  // --- 右：检查器 ---------------------------------------------------------

  const inspectorSub = el("span", { class: "pane-sub" }, "—");
  const inspectorScroll = el("div", { class: "inspector-scroll" });
  const saveButton = el(
    "button",
    {
      class: "save-btn",
      type: "button",
      "aria-disabled": "true",
      tabindex: "0",
      "data-unwired": "需要 POST /api/file",
      "data-text-disabled": "",
      title: "需要 POST /api/file",
    },
    "保存",
  );
  const right = el(
    "aside",
    { class: "pane right", "data-panel": "right" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "检查器"),
      inspectorSub,
    ),
    inspectorScroll,
    // 规格里右栏还有评论卡与引用面板。没有接口就不画假卡。
    el(
      "div",
      { class: "pane-foot" },
      el(
        "span",
        {
          class: "unwired",
          "data-unwired": "需要 comments / references API",
          title: "需要 comments / references API：行级评论与引用关系",
        },
        "评论 / 引用 未接线",
      ),
    ),
    el("div", { class: "save-bar" }, saveButton, el("span", { class: "unwired" }, "未接线")),
  );

  root.append(left, center, right);

  // --- 状态渲染 -----------------------------------------------------------

  function setReading(next) {
    reading = next;
    codeScroll.classList.toggle("reading", reading);
    sourceButton.setAttribute("aria-pressed", String(!reading));
    readingButton.setAttribute("aria-pressed", String(reading));
  }

  function renderCrumbs() {
    crumbs.textContent = "";
    if (!path) {
      crumbs.append(el("span", { class: "cur" }, "—"));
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

  function currentSelection() {
    const selection = ctx.state.selection;
    return selection && selection.kind === "line" ? Number(selection.id) : 0;
  }

  function applySelection() {
    const selected = currentSelection();
    for (const row of codeScroll.querySelectorAll(".code-line.selected")) {
      row.classList.remove("selected");
      row.removeAttribute("data-emphasis");
      row.removeAttribute("data-focus-slot");
    }
    if (!selected) return;
    const row = codeScroll.querySelector(`.code-line[data-line="${selected}"]`);
    if (row) {
      row.classList.add("selected");
      row.setAttribute("data-emphasis", "active");
      row.setAttribute("data-focus-slot", "selection");
    }
  }

  function renderCode() {
    codeScroll.textContent = "";
    codeScroll.classList.toggle("reading", reading);

    if (!path) {
      codeScroll.append(el("p", { class: "empty" }, "选择文件"));
      return;
    }
    if (loadError) {
      codeScroll.append(el("p", { class: "empty" }, "—"));
      return;
    }
    if (loading) {
      codeScroll.append(el("p", { class: "empty" }, "…"));
      return;
    }

    const wrap = el("div", { class: "code-lines" });
    if (!lines.length) {
      wrap.append(el("p", { class: "empty" }, "空文件"));
    }
    lines.forEach((text, index) => {
      const number = index + 1;
      const row = el(
        "button",
        {
          class: "code-line",
          type: "button",
          "data-line": String(number),
          "data-emphasis": "passive",
        },
        el("span", { class: "ln", "data-num": "", "data-source": "file" }, String(number)),
        el("span", { class: "src" }, text === "" ? " " : text),
      );
      row.addEventListener("click", () => ctx.select("line", number));
      wrap.append(row);
    });
    codeScroll.append(wrap);
    applySelection();
  }

  function renderStatus() {
    status.textContent = "";
    if (path) {
      const count = el("span", {}, `${lines.length} 行`);
      markNumber(count, "file");
      status.append(count);
      if (truncated) status.append(el("span", { class: "warn" }, "已截断"));
    }
    status.append(el("span", { class: "spacer" }));
    const selected = currentSelection();
    if (selected && lines[selected - 1] !== undefined) {
      const line = el("span", {}, `行 ${selected}`);
      markNumber(line, "file");
      status.append(line);
    }
  }

  function retryFile() {
    const codeTop = codeScroll.scrollTop;
    const inspectTop = inspectorScroll.scrollTop;
    loadFile(path).then(() => {
      codeScroll.scrollTop = codeTop;
      inspectorScroll.scrollTop = inspectTop;
    });
  }

  function retryChain() {
    const top = inspectorScroll.scrollTop;
    loadChain().then(() => {
      inspectorScroll.scrollTop = top;
    });
  }

  function retryTree() {
    const top = treeScroll.scrollTop;
    loadDir(treeRoot).then(() => {
      treeScroll.scrollTop = top;
    });
  }

  function renderInspector() {
    inspectorScroll.textContent = "";
    const selected = currentSelection();
    inspectorSub.textContent = path ? (selected ? `${middleEllipsis(path, 36)}:${selected}` : middleEllipsis(path, 40)) : "—";
    inspectorSub.title = path || "";
    if (selected && path) markNumber(inspectorSub, "file");
    else clearNumber(inspectorSub);

    if (loadError) {
      inspectorScroll.append(
        errorBlock(loadError, { source: "file", slot: true, onRetry: retryFile }),
      );
    } else if (!path) {
      inspectorScroll.append(el("p", { class: "empty" }, "未选择文件"));
    } else if (selected && lines[selected - 1] !== undefined) {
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

    inspectorScroll.append(renderDiff());

    // 问题槽：错误是 Critical，红色只出现在错误块本身。
    const critical = Boolean(loadError || chainError);
    const focus = critical ? "error" : "normal";
    if (root.dataset.focus !== focus) {
      root.dataset.focus = focus;
      window.dispatchEvent(
        new CustomEvent("reassay:critical", {
          detail: { mode: ctx.state.mode, critical },
        }),
      );
    }
  }

  function renderDiff() {
    const meta = el("span", { class: "card-meta" }, chainLoading ? "…" : "");
    const head = el("div", { class: "card-head" }, el("span", {}, "改动"), meta);
    const section = el("section", { class: "card" }, head);
    diffCard = section;
    applyDiffEmphasis();

    if (!path) {
      section.append(el("p", { class: "empty" }, "未选择文件"));
      return section;
    }
    if (chainError) {
      section.append(
        loadError
          ? el("p", { class: "empty" }, "—")
          : errorBlock(chainError, { source: "chain", onRetry: retryChain, slot: true }),
      );
      return section;
    }
    if (!chain) {
      section.append(el("p", { class: "empty" }, "…"));
      return section;
    }

    const record = (chain.records || []).find((item) => touches(item, path));
    if (!record) {
      section.append(el("p", { class: "empty" }, "这条路径还没有改动记录。"));
      return section;
    }

    meta.textContent = `#${record.seq}`;
    markNumber(meta, "chain");
    const pair = lastPairFor(record, path);
    if (!pair) {
      section.append(el("p", { class: "empty" }, "该记录不含此路径的指令。"));
      return section;
    }

    const { before, after, note } = beforeAfter(pair, path);
    if (note || before == null || after == null) {
      section.append(el("p", { class: "empty" }, note || "该记录不含可反算的前后像。"));
      return section;
    }

    const ops = lineDiff(before, after);
    const removed = ops.filter((op) => op.kind === "-").length;
    const added = ops.filter((op) => op.kind === "+").length;
    meta.textContent = `#${record.seq}  −${removed} +${added}`;

    if (!ops.length) {
      section.append(el("p", { class: "empty" }, "内容没有变化。"));
      return section;
    }

    const list = el("div", { class: "diff-list" });
    for (const op of ops.slice(0, DIFF_RENDER_LIMIT)) {
      list.append(
        el(
          "div",
          { class: `diff-row ${op.kind === "+" ? "d-add" : "d-del"}` },
          el("span", { class: "d-sign" }, op.kind),
          el("span", { class: "d-text" }, op.text === "" ? " " : op.text),
        ),
      );
    }
    section.append(list);
    if (ops.length > DIFF_RENDER_LIMIT) {
      const more = el("p", { class: "empty" }, `+${ops.length - DIFF_RENDER_LIMIT} 行`);
      markNumber(more, "chain");
      section.append(more);
    }
    return section;
  }

  function renderAll() {
    renderCrumbs();
    renderCode();
    renderStatus();
    renderInspector();
  }

  // --- 数据 ---------------------------------------------------------------

  async function loadFile(target) {
    const token = ++fileToken;
    loading = true;
    loadError = null;
    file = null;
    lines = [];
    truncated = false;
    renderCode();
    renderStatus();
    renderInspector();

    try {
      const data = await ctx.api.file(target);
      if (token !== fileToken || ctx.state.path !== target) return;
      file = data;
      lines = splitText(data.content || "");
      truncated = Boolean(data.truncated);
    } catch (err) {
      if (token !== fileToken || ctx.state.path !== target) return;
      loadError = err;
      file = null;
      lines = [];
      truncated = false;
    } finally {
      if (token === fileToken) {
        loading = false;
        renderAll();
      }
    }
  }

  async function loadChain() {
    const token = ++chainToken;
    chainLoading = true;
    if (!chain) renderInspector();
    try {
      const data = await ctx.api.chain({ limit: CHAIN_LIMIT });
      if (token !== chainToken) return;
      chain = data;
      chainError = null;
    } catch (err) {
      if (token !== chainToken) return;
      chainError = err;
    } finally {
      if (token === chainToken) {
        chainLoading = false;
        renderInspector();
      }
    }
  }

  // SSE 推来新记录：只换右栏内容，不重载中栏，不动滚动位置与选区。
  function scheduleChainReload() {
    clearTimeout(chainTimer);
    chainTimer = setTimeout(async () => {
      const scrolled = inspectorScroll.scrollTop;
      await loadChain();
      inspectorScroll.scrollTop = scrolled;
    }, 80);
  }

  // Active 强调 + Focus Decay：链上换了一条触及当前路径的记录，右栏的「改动」
  // 先亮起左侧竖条，6 秒后自己回落。只动那一条 2px 线，不改背景、不闪、不滚。
  function emphasizeDiff() {
    diffEmphasis = "active";
    applyDiffEmphasis();
    clearTimeout(diffDecayTimer);
    diffDecayTimer = setTimeout(() => {
      diffEmphasis = "passive";
      applyDiffEmphasis();
    }, 6000);
  }

  function applyDiffEmphasis() {
    if (!diffCard) return;
    diffCard.setAttribute("data-emphasis", diffEmphasis);
  }

  // --- 文件树 -------------------------------------------------------------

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
      if (node.path === "") {
        treeCount = node.children.length;
        if (!autoOpened && !path) {
          autoOpened = true;
          const first = node.children.find((child) => !child.dir);
          if (first) ctx.select("file", first.path);
        }
      }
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

  function renderTree() {
    treeScroll.textContent = "";
    treeCountNode.textContent = treeRoot.loaded ? `${treeCount} 项` : "…";
    if (treeRoot.loaded) markNumber(treeCountNode, "files");
    else clearNumber(treeCountNode);

    if (treeRoot.error) {
      treeScroll.append(
        errorBlock(treeRoot.error, { source: "files", onRetry: retryTree }),
      );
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
            title: child.path,
            style: `padding-left:${6 + child.depth * 8}px`,
            "data-emphasis": "passive",
          },
          el("span", { class: "tree-caret" }, caret),
          el("span", { class: "tree-name" }, child.name),
          child.loading ? el("span", { class: "tree-note" }, "…") : null,
        );
        if (!child.dir && child.path === ctx.state.path) {
          row.classList.add("selected");
          row.setAttribute("data-emphasis", "active");
        }
        if (child.error) row.title = `${child.path}：${child.error.message}`;
        row.addEventListener("click", () => {
          if (child.dir) toggleDir(child);
          else ctx.select("file", child.path);
        });
        treeScroll.append(row);
        if (child.dir && child.expanded) walk(child);
        if (child.dir && child.expanded && child.error) {
          treeScroll.append(errorBlock(child.error, { source: "files" }));
        }
      }
    };
    walk(treeRoot);
  }

  // --- 订阅与生命周期 -----------------------------------------------------

  const offState = ctx.on("state", () => {
    const next = ctx.state.path || "";
    if (next !== path) {
      path = next;
      renderAll();
      if (path) loadFile(path);
      else loadChain();
      return;
    }
    applySelection();
    renderStatus();
    renderInspector();
  });

  // 树内 ↑↓ 移动焦点；Enter 由 button 自己触发 click；Esc 清选区。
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

  root.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    ctx.select("clear", "");
  });

  renderAll();
  loadChain();
  if (path) loadFile(path);
  loadDir(treeRoot);

  return {
    update(event) {
      if (!event) return;
      if (event.type === "gap") {
        // 补不上的旧事件只影响右栏 diff；不动中栏的滚动与选区。
        loadChain();
        return;
      }
      if (event.type === "chain/record" && touches(event.data, path)) {
        emphasizeDiff();
        scheduleChainReload();
      }
    },
    destroy() {
      offState();
      fileToken++;
      chainToken++;
      clearTimeout(chainTimer);
      clearTimeout(diffDecayTimer);
      diffCard = null;
      root.textContent = "";
    },
  };
}
