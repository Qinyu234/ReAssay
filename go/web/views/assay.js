// assay 视图：Direct manipulation 的反面——System Inspection。
//
// 上半 Execution Graph：谁派发、谁写下、谁触及哪个路径。每条边都有出处
// （会话事件 / 链记录），点得开。
// 下半 Event Timeline：真实发生的事实，按时间排。
// 右：节点检查器——输入、依据、决策、调用、返回、影响。
//
// 只读：不做 undo、不做 fork、不做规则面板（core/GUI.md §5 assay）。

import { el, middleEllipsis, fmtTime } from "../dom.js";
import {
  buildGraph,
  layout,
  mergeTimeline,
  impactOf,
  pathsOf,
  opsOf,
  shortKind,
  baseName,
} from "./assay-model.js";

const SVGNS = "http://www.w3.org/2000/svg";
const CHAIN_LIMIT = 200;

function svg(tag, attrs) {
  const node = document.createElementNS(SVGNS, tag);
  for (const [key, value] of Object.entries(attrs || {})) {
    if (value == null) continue;
    node.setAttribute(key, String(value));
  }
  return node;
}

function markNumber(node, source) {
  node.setAttribute("data-num", "");
  node.setAttribute("data-source", source);
  return node;
}

// 数字只在有出处时才加 data-num；没有出处就不写数字。
function count(text, source) {
  return markNumber(el("span", { class: "num" }, String(text)), source);
}

function decodeArguments(raw) {
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return String(raw);
  }
}

export function mount(root, ctx) {
  root.textContent = "";

  const leftHead = el("div", { class: "pane-head" }, el("span", { class: "pane-title" }, "结构"));
  const leftSub = el("span", { class: "pane-sub" }, "—");
  leftHead.append(leftSub);
  const tree = el("div", { class: "tree-scroll assay-tree" });
  const leftFoot = el("div", { class: "pane-foot" }, "只读：不做 undo / fork / 规则面板");

  const left = el("aside", { class: "pane left", "data-panel": "left" }, leftHead, tree, leftFoot);

  const graphHead = el("div", { class: "pane-head" }, el("span", { class: "pane-title" }, "执行图"));
  const graphSub = el("span", { class: "pane-sub" }, "—");
  graphHead.append(graphSub);
  const graphScroll = el("div", { class: "graph-scroll" });
  const graphCanvas = el("div", { class: "graph-canvas" });
  graphScroll.append(graphCanvas);

  const tlHead = el("div", { class: "pane-head" }, el("span", { class: "pane-title" }, "事件时间线"));
  const tlSub = el("span", { class: "pane-sub" }, "—");
  tlHead.append(tlSub);
  const timeline = el("div", { class: "timeline-scroll" });

  const center = el(
    "section",
    { class: "pane center", "data-panel": "center" },
    graphHead,
    graphScroll,
    tlHead,
    timeline,
  );

  const rightHead = el("div", { class: "pane-head" }, el("span", { class: "pane-title" }, "检查器"));
  const rightSub = el("span", { class: "pane-sub" }, "—");
  rightHead.append(rightSub);
  const inspector = el("div", { class: "inspector-scroll" });
  const right = el("aside", { class: "pane right", "data-panel": "right" }, rightHead, inspector);

  root.append(left, center, right);

  const state = {
    sessions: [],
    sessionId: ctx.state.session || "",
    events: [],
    records: [],
    head: 0,
    selection: null,
    error: null,
    loading: true,
    token: 0,
  };

  // ---- 数据 -------------------------------------------------------------

  async function load() {
    const token = ++state.token;
    state.loading = true;
    state.error = null;
    try {
      const [sessions, chain] = await Promise.all([
        ctx.api.sessions(),
        ctx.api.chain({ limit: CHAIN_LIMIT }),
      ]);
      if (token !== state.token) return;
      state.sessions = Array.isArray(sessions) ? sessions : [];
      state.records = (chain && chain.records) || [];
      state.head = (chain && chain.head) || 0;
      if (!state.sessionId && state.sessions.length) {
        state.sessionId = state.sessions[0].id;
      }
      state.events = [];
      if (state.sessionId) {
        const detail = await ctx.api.session(state.sessionId);
        if (token !== state.token) return;
        state.events = (detail && detail.events) || [];
      }
      state.loading = false;
      render();
    } catch (err) {
      if (token !== state.token) return;
      state.loading = false;
      state.error = err;
      render();
    }
  }

  async function pickSession(id) {
    if (!id || id === state.sessionId) return;
    state.sessionId = id;
    state.selection = { kind: "session", id };
    const token = ++state.token;
    try {
      const detail = await ctx.api.session(id);
      if (token !== state.token) return;
      state.events = (detail && detail.events) || [];
      state.error = null;
    } catch (err) {
      if (token !== state.token) return;
      state.events = [];
      state.error = err;
    }
    render();
  }

  // ---- 选择 -------------------------------------------------------------

  function select(next) {
    state.selection = next;
    render();
  }

  function isSelected(node) {
    const current = state.selection;
    if (!current) return false;
    if (current.kind === "record") return node.id === `seq:${current.seq}`;
    if (current.kind === "tool") return node.id === `tool:${current.id}`;
    if (current.kind === "path") return node.id === `path:${current.id}`;
    if (current.kind === "session") return node.kind === "session";
    return false;
  }

  // ---- 左：结构树 -------------------------------------------------------

  function treeRow({ label, sub, selected, onClick, tone }) {
    const row = el(
      "button",
      {
        type: "button",
        class: `tree-row${selected ? " selected" : ""}${tone ? ` is-${tone}` : ""}`,
      },
      el("span", { class: "tree-name" }, label),
      sub ? el("span", { class: "tree-note" }, sub) : null,
    );
    row.addEventListener("click", onClick);
    return row;
  }

  function renderTree(graph) {
    tree.textContent = "";
    leftSub.textContent = "";

    tree.append(el("div", { class: "tree-group" }, "世界"));
    tree.append(
      treeRow({
        label: "world",
        sub: baseName(ctx.state.path || "") || "",
        selected: false,
        onClick: () => select({ kind: "world" }),
      }),
    );
    tree.append(
      treeRow({
        label: "chain",
        sub: `#${state.head}`,
        selected: state.selection && state.selection.kind === "chain",
        onClick: () => select({ kind: "chain" }),
      }),
    );

    tree.append(el("div", { class: "tree-group" }, "会话"));
    if (!state.sessions.length) {
      tree.append(el("p", { class: "empty" }, "没有会话"));
    }
    for (const session of state.sessions) {
      tree.append(
        treeRow({
          label: session.title || session.id,
          sub: `${session.events}`,
          selected: session.id === state.sessionId,
          onClick: () => pickSession(session.id),
        }),
      );
    }

    const tools = graph ? graph.nodes.filter((node) => node.kind === "tool") : [];
    if (tools.length) {
      tree.append(el("div", { class: "tree-group" }, "本次执行"));
      for (const node of tools) {
        tree.append(
          treeRow({
            label: node.label,
            sub: node.unmatched ? "无记录" : "",
            selected: isSelected(node),
            tone: node.unmatched ? "muted" : "",
            onClick: () => select({ kind: "tool", id: node.id.slice("tool:".length) }),
          }),
        );
      }
    }
  }

  // ---- 中上：执行图 -----------------------------------------------------

  function rowHeight() {
    const value = getComputedStyle(graphCanvas).getPropertyValue("--row-h");
    const parsed = Number.parseFloat(value);
    return Number.isFinite(parsed) ? parsed : 24;
  }

  function curvyPath(x1, y1, x2, y2) {
    const mid = (x1 + x2) / 2;
    return `M${x1.toFixed(1)},${y1.toFixed(1)} C${mid.toFixed(1)},${y1.toFixed(1)} ${mid.toFixed(1)},${y2.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}`;
  }

  function renderGraph(graph) {
    graphCanvas.textContent = "";
    const width = graphScroll.clientWidth || graphScroll.getBoundingClientRect().width;
    if (!width) {
      // 面板还没显示（hidden）。先不排；MutationObserver 会在它出现时重排。
      graphCanvas.dataset.pending = "1";
      return;
    }
    if (!graph.nodes.length) {
      graphCanvas.append(el("p", { class: "empty" }, "没有可画的东西"));
      return;
    }
    const placed = layout(graph, width, { rowHeight: rowHeight() });
    graphCanvas.style.height = `${placed.height}px`;
    const allowRed = !state.error;

    const layer = svg("svg", {
      class: "graph-edges",
      width: placed.width,
      height: placed.height,
      "aria-hidden": "true",
    });
    graphCanvas.append(layer);

    // 节点按 (行, 列) 追加：DOM 顺序 = 视觉顺序，V9 与读屏都不会被四列打乱。
    const ordered = [...placed.nodes].sort((a, b) => a.y - b.y || a.x - b.x);
    const unmatched = graph.stats.unmatched || [];
    let redUsed = false;
    for (const node of ordered) {
      const selected = isSelected(node);
      const box = el("div", {
        class: `gnode is-${node.kind}${selected ? " selected" : ""}`,
        "data-node-id": node.id,
        "data-column": String(node.column),
        style: `left:${node.x}px;top:${node.y}px;width:${node.w}px`,
      });
      box.append(el("span", { class: "gnode-kind" }, node.kind));
      box.append(el("span", { class: "gnode-label" }, middleEllipsis(node.label, 26)));
      if (node.sub) box.append(el("span", { class: "gnode-sub" }, middleEllipsis(node.sub, 30)));
      // 声称了、链上没有：红色只有这一个点（问题槽），其余收成灰字。
      if (node.kind === "tool" && allowRed && unmatched.includes(node.id.slice("tool:".length))) {
        if (!redUsed) {
          redUsed = true;
          box.setAttribute("data-emphasis", "critical");
          box.setAttribute("data-focus-slot", "problem");
          box.append(el("span", { class: "dot" }));
        } else {
          box.append(el("span", { class: "gnode-note" }, "无记录"));
        }
      }
      box.addEventListener("click", () => {
        if (node.kind === "session") select({ kind: "session", id: state.sessionId });
        else if (node.kind === "tool") select({ kind: "tool", id: node.id.slice("tool:".length) });
        else if (node.kind === "record") select({ kind: "record", seq: node.seq });
        else if (node.kind === "path") select({ kind: "path", id: node.sub || node.label });
        else select({ kind: node.kind });
      });
      graphCanvas.append(box);
    }

    // 边必须落在节点的实际渲染盒子上：量 getBoundingClientRect，不用模型猜。
    const canvasRect = graphCanvas.getBoundingClientRect();
    const boxes = new Map();
    for (const dom of graphCanvas.querySelectorAll(".gnode")) {
      const rect = dom.getBoundingClientRect();
      boxes.set(dom.dataset.nodeId, {
        left: rect.left - canvasRect.left,
        right: rect.right - canvasRect.left,
        top: rect.top - canvasRect.top,
        bottom: rect.bottom - canvasRect.top,
      });
    }

    for (const edge of placed.edges) {
      const from = boxes.get(edge.from);
      const to = boxes.get(edge.to);
      // 删掉端点不在可见节点里的边：说不出来处的边不画。
      if (!from || !to || !(to.left > from.right)) continue;
      const x1 = from.right;
      const y1 = (from.top + from.bottom) / 2;
      const x2 = to.left;
      const y2 = (to.top + to.bottom) / 2;
      const path = svg("path", {
        d: curvyPath(x1, y1, x2, y2),
        class: "gedge",
        "data-kind": edge.label,
        "data-from": edge.from,
        "data-to": edge.to,
        "data-count": edge.count,
      });
      layer.append(path);
      const text = svg("text", {
        x: (x1 + x2) / 2,
        y: (y1 + y2) / 2 - 2,
        class: "gedge-count",
        "text-anchor": "middle",
        "data-num": "",
        "data-source": "chain",
      });
      text.textContent = `×${edge.count}`;
      layer.append(text);
    }

    // 每列截断时在列底放真实的 +N；不把 overflow 重复挂到每个节点上。
    let canvasHeight = placed.height;
    for (const column of placed.columns) {
      if (!column.overflow) continue;
      const inColumn = placed.nodes.filter((node) => node.column === column.column);
      const bottom = inColumn.reduce((max, node) => Math.max(max, node.y + node.h), 0);
      const badge = el("div", {
        class: "graph-more",
        style: `left:${column.x}px;top:${bottom + 4}px;width:${column.w}px`,
      });
      const value = markNumber(el("span", { class: "num" }, `+${column.overflow}`), "chain");
      badge.append(value);
      graphCanvas.append(badge);
      canvasHeight = Math.max(canvasHeight, bottom + 4 + 16);
    }
    if (canvasHeight !== placed.height) {
      graphCanvas.style.height = `${canvasHeight}px`;
      layer.setAttribute("height", String(canvasHeight));
    }
  }

  // ---- 中下：时间线 -----------------------------------------------------

  function renderTimeline(rows) {
    timeline.textContent = "";
    if (!rows.length) {
      timeline.append(el("p", { class: "empty" }, "没有事件"));
      return;
    }
    for (const row of rows) {
      const line = el(
        "button",
        {
          type: "button",
          class: `tl-row${row.kind === "record" ? " is-record" : ""}`,
          "data-source-kind": row.source,
        },
        el("span", { class: "tl-mark" }),
        el("span", { class: "tl-time" }, fmtTime(row.time)),
        el("span", { class: "tl-label" }, row.label),
        el("span", { class: "tl-detail" }, middleEllipsis(row.detail, 64)),
      );
      line.addEventListener("click", () => {
        if (row.kind === "record") select({ kind: "record", seq: row.seq });
        else if (row.label === "助手" || row.label === "用户" || row.label === "通知") {
          select({ kind: "session", id: state.sessionId });
        } else {
          select({ kind: "tool", id: row.label });
        }
      });
      timeline.append(line);
    }
  }

  // ---- 右：检查器 -------------------------------------------------------

  function card(title, meta, ...children) {
    const head = el("div", { class: "card-head" }, el("span", {}, title));
    if (meta) head.append(el("span", { class: "card-meta" }, meta));
    return el("div", { class: "card" }, head, ...children);
  }

  function rows(pairs) {
    const list = el("dl", { class: "rev-list" });
    for (const [key, value] of pairs) {
      list.append(el("dt", {}, key));
      const dd = el("dd", {});
      if (value instanceof Node) dd.append(value);
      else dd.textContent = value == null || value === "" ? "—" : String(value);
      list.append(dd);
    }
    return list;
  }

  function pre(text, limit = 1200) {
    const body = String(text || "").slice(0, limit);
    return el("pre", { class: "fold-pre" }, body || "—");
  }

  function list(items, render) {
    const box = el("ul", { class: "path-list" });
    for (const item of items) box.append(el("li", { class: "path-item" }, render(item)));
    return box;
  }

  function renderInspector(graph) {
    inspector.textContent = "";
    rightSub.textContent = "";
    const selection = state.selection;

    if (!selection) {
      inspector.append(
        card(
          "选择",
          null,
          el("p", { class: "empty" }, "点图上的节点，或左边结构树里的一行"),
        ),
      );
      return;
    }

    if (selection.kind === "world") {
      rightSub.textContent = "world";
      inspector.append(
        card("world", ctx.state.path ? middleEllipsis(ctx.state.path, 28) : ""),
        card("链头", null, rows([["seq", count(state.head, "chain")], ["记录数", count(state.records.length, "chain")]])),
        card("说明", null, el("p", { class: "fold-pre" }, "world 的文件表由 /api/files 按目录给；这里不预取整棵树，所以不报文件总数。")),
      );
      return;
    }

    if (selection.kind === "chain") {
      rightSub.textContent = "chain";
      const kinds = new Map();
      for (const record of state.records) {
        const key = record.kind === "undo" ? "undo" : shortKind(record);
        kinds.set(key, (kinds.get(key) || 0) + 1);
      }
      const kindRows = [...kinds.entries()].map(([key, value]) => [key, count(value, "chain")]);
      inspector.append(
        card("chain", `最近 ${state.records.length} 条`),
        card("构成", null, rows(kindRows.length ? kindRows : [["—", "—"]])),
        card("最近", null, list(state.records.slice(0, 8), (record) => `#${record.seq} ${shortKind(record)} ${record.cmd || ""}`)),
      );
      return;
    }

    const impact = impactOf(selection, { records: state.records, events: state.events });
    const node = graph ? graph.nodes.find((item) => isSelected(item)) : null;

    if (selection.kind === "session") {
      const session = state.sessions.find((item) => item.id === state.sessionId) || {};
      rightSub.textContent = "session";
      inspector.append(
        card("会话", middleEllipsis(session.id || state.sessionId, 28)),
        card("输入", null, pre(session.title || "")),
        card(
          "决策",
          null,
          rows([
            ["事件", count(state.events.length, "sessions")],
            ["工具调用", count(impact.calls.length, "sessions")],
            ["未对上链", count((graph && graph.stats.unmatched.length) || 0, "sessions")],
          ]),
        ),
        card("影响", null, impact.paths.length ? list(impact.paths, (path) => path) : el("p", { class: "empty" }, "没有触及路径")),
      );
      return;
    }

    if (selection.kind === "tool") {
      const callId = selection.id;
      const own = state.records.filter((record) => record.call === callId);
      const result = state.events.filter((event) => event.tool_call_id === callId);
      rightSub.textContent = "tool";
      inspector.append(
        card("工具", middleEllipsis(callId, 26)),
        card("输入", null, pre(decodeArguments(node && node.args))),
        card(
          "依据",
          null,
          rows([
            ["会话", state.sessionId],
            ["派发", "assistant 的 tool_call"],
          ]),
        ),
        card(
          "决策",
          null,
          rows([
            ["写下记录", own.length ? count(own.length, "chain") : "0"],
            ["状态", own.length ? "已入链" : "链上没有"],
          ]),
        ),
        card("调用", null, own.length ? list(own, (record) => `#${record.seq} ${record.cmd || ""}`) : el("p", { class: "empty" }, "没有对应记录")),
        card("返回", null, result.length ? pre(result[result.length - 1].content) : el("p", { class: "empty" }, "还没有结果")),
        card("影响", null, impact.paths.length ? list(impact.paths, (path) => path) : el("p", { class: "empty" }, "没有触及路径")),
      );
      return;
    }

    if (selection.kind === "record") {
      const record = state.records.find((item) => item.seq === selection.seq);
      rightSub.textContent = record ? `#${record.seq}` : "";
      if (!record) {
        inspector.append(card("记录", null, el("p", { class: "empty" }, "这条记录不在最近 200 条里")));
        return;
      }
      const forward = (record.pairs || []).map((pair) => (pair.forward && pair.forward.kind) || "—");
      const inverse = (record.pairs || []).map((pair) => (pair.inverse && pair.inverse.kind) || "—");
      inspector.append(
        card(`#${record.seq}`, record.cmd || ""),
        card(
          "输入",
          null,
          rows([
            ["命令", record.cmd || "—"],
            ["group", record.group || "—"],
            ["stage", record.stage ? String(record.stage) : "—"],
            ["call", record.call || "—"],
          ]),
        ),
        card(
          "依据",
          null,
          rows([
            ["prev", record.prev ? String(record.prev).slice(0, 8) : "—"],
            ["来源", record.call ? "工具调用" : "补账 / 手工"],
          ]),
        ),
        card("决策", null, rows([["正元", forward.join(" / ") || "—"]])),
        card("调用", null, pathsOf(record).length ? list(pathsOf(record), (path) => `${path}  ${opsOf(record, path).join(" ")}`) : el("p", { class: "empty" }, "没有触及路径")),
        card("返回", null, rows([["逆元", inverse.join(" / ") || "—"], ["可逆", inverse.length === (record.pairs || []).length ? "是" : "否"]])),
        card(
          "影响",
          null,
          impact.later.length || impact.earlier.length
            ? list([...impact.earlier, ...impact.later], (item) => `#${item.seq} ${shortKind(item)}`)
            : el("p", { class: "empty" }, "之后没有别的记录碰这些路径"),
        ),
      );
      return;
    }

    if (selection.kind === "path") {
      const path = selection.id;
      rightSub.textContent = "path";
      inspector.append(
        card("路径", middleEllipsis(path, 30)),
        card("输入", null, rows([["动作", state.records.flatMap((record) => (pathsOf(record).includes(path) ? opsOf(record, path) : [])).join(" / ") || "—"]])),
        card("依据", null, rows([["首次", impact.later.length ? `#${impact.later[impact.later.length - 1].seq}` : "—"]])),
        card("调用", null, impact.later.length ? list(impact.later, (record) => `#${record.seq} ${shortKind(record)}`) : el("p", { class: "empty" }, "没有记录")),
        card("返回", null, el("p", { class: "empty" }, "路径没有返回值；要看内容去 edit")),
      );
      return;
    }

    inspector.append(card("节点", null, el("p", { class: "empty" }, "没有这个节点的检查器")));
  }

  // ---- 组装 -------------------------------------------------------------

  function render() {
    const graph = buildGraph({
      session: { id: state.sessionId, title: titleOf(state.sessionId) },
      events: state.events,
      records: state.records,
    });

    renderTree(graph);
    if (!state.selection) {
      state.selection = state.sessionId ? { kind: "session", id: state.sessionId } : null;
    }
    renderGraph(graph);

    const rowsTimeline = mergeTimeline({ events: state.events, records: state.records });
    tlSub.textContent = `${rowsTimeline.length} 行`;
    renderTimeline(rowsTimeline);

    graphSub.textContent = `${graph.nodes.length} 节点 / ${graph.edges.length} 边`;
    if (state.error) {
      const block = el(
        "div",
        { class: "error-block", "data-emphasis": "critical", "data-focus-slot": "problem" },
        el("span", { class: "dot" }),
        el("span", { class: "error-code" }, String(state.error.status || "ERR")),
        el("span", { class: "error-msg" }, state.error.message || "请求失败"),
      );
      inspector.textContent = "";
      inspector.append(block);
      return;
    }
    renderInspector(graph);
  }

  function titleOf(id) {
    const found = state.sessions.find((session) => session.id === id);
    return found ? found.title : id;
  }

  // ---- 生命周期 ---------------------------------------------------------

  // 面板 hidden 时 clientWidth 是 0，排不了版；等它出现再排。
  // 用 MutationObserver 而不是 rAF：无头 --dump-dom 不驱动渲染帧。
  const observer = new MutationObserver(() => {
    if (!root.hidden && graphCanvas.dataset.pending === "1") {
      delete graphCanvas.dataset.pending;
      load();
    }
  });
  observer.observe(root, { attributes: true, attributeFilter: ["hidden"] });

  const onResize = () => {
    if (root.hidden) return;
    load();
  };
  window.addEventListener("resize", onResize);

  // 密度只改间距与字号，但图的节点高度用 --row-h 算，必须按新 token 重排。
  let lastDensity = ctx.state.density;
  const offState = ctx.on("state", (snap) => {
    if (snap.density === lastDensity) return;
    lastDensity = snap.density;
    if (!root.hidden) render();
  });

  state.selection = state.sessionId ? { kind: "session", id: state.sessionId } : null;
  if (!root.hidden) load();
  else render();

  return {
    update(event) {
      if (event && event.type === "chain/record" && event.data) {
        const seq = Number(event.data.seq);
        if (Number.isFinite(seq) && !state.records.some((record) => record.seq === seq)) {
          state.records = [event.data, ...state.records].slice(0, CHAIN_LIMIT);
          if (seq > state.head) state.head = seq;
          if (!root.hidden) render();
        }
      }
      if (event && event.type === "gap") load();
    },
    destroy() {
      observer.disconnect();
      offState();
      window.removeEventListener("resize", onResize);
    },
  };
}
