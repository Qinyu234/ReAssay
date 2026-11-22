// assay 的纯模型：把 /api/chain 与 /api/sessions/{id} 摊成图、时间线、
// 影响面。这里不碰 DOM、不碰 fetch —— 可以脱离浏览器用 node --test 验。
//
// 一条硬规矩：图上的每条边都必须能说出「它来自链上的哪几条记录 / 会话里的
// 哪几条事件」。说不出来的边不画（见 core/GUI.md §5 assay）。

const COLUMNS = 4; // session → tool → chain → path
// 列间留出 12% 的空隙，边才画得开；列宽仍是图内部的，不改三栏布局。
const EDGE_FRACTIONS = [0.0, 0.28, 0.56, 0.84];
const EDGE_WIDTH_FRACTION = 0.16;
const ROW_GAP = 16;
const ROW_TOP = 18;
const MAX_PER_COLUMN = 12;
const DEFAULT_ROW_HEIGHT = 24;
const NODE_HEIGHT_EXTRA = 16;

// pathsOf 取一条记录触及的所有世界路径（forward 与 inverse 都算：撤销也动它）。
export function pathsOf(record) {
  const out = [];
  for (const pair of record.pairs || []) {
    for (const op of [pair.forward, pair.inverse]) {
      if (!op) continue;
      for (const path of [op.path, op.src, op.dst]) {
        if (path && !out.includes(path)) out.push(path);
      }
    }
  }
  return out;
}

// opsOf 是一条记录对某个路径做的动作（按种类去重，用于展示）。
export function opsOf(record, path) {
  const out = [];
  for (const pair of record.pairs || []) {
    const op = pair.forward || {};
    const touched = [op.path, op.src, op.dst].includes(path);
    if (!touched) continue;
    if (!out.includes(op.kind)) out.push(op.kind);
  }
  return out;
}

// opCountOf 是「这条记录在这个路径上做了几次动作」。
// 与 opsOf 不同：不去重——两次 splice 是两条边，图上的 ×N 必须是真的。
export function opCountOf(record, path) {
  let count = 0;
  for (const pair of record.pairs || []) {
    const op = pair.forward || {};
    if ([op.path, op.src, op.dst].includes(path)) count++;
  }
  return count || 1;
}

// callIDOf 从一个 tool 结果事件里取 call id（会话事件用的是 tool_call_id）。
function callIDOf(event) {
  return event.tool_call_id || (event.data && event.data.tool_call_id) || "";
}

// eventTime 把会话事件与链记录的时间统一成毫秒。链记录的 at 是 RFC3339。
export function eventTime(value) {
  if (typeof value === "number") return value;
  if (!value) return 0;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? parsed : 0;
}

// matchesCall 判断一条链记录是不是某次工具调用写下的。
// 会话侧给的是 tool_call_id，链侧是 call；两者相等才算对上。
export function matchesCall(record, callId) {
  return Boolean(record && callId) && record.call === callId;
}

// buildGraph 造「执行图」：session → tool → chain → path。
//
// 节点与边全部有出处：
//   session→tool   会话里 assistant 消息带的 tool_calls
//   tool→chain     记录.call === tool_call_id
//   chain→path     记录的 forward/inverse 里的路径
// external→chain   没有 call 的记录（补账、裸外部程序）挂到一个 external 节点，
//                  否则它们会凭空消失，图就在撒谎
export function buildGraph({ session, events = [], records = [] }) {
  const nodes = [];
  const edges = [];
  const byId = new Map();

  const add = (node) => {
    if (byId.has(node.id)) return byId.get(node.id);
    byId.set(node.id, node);
    nodes.push(node);
    return node;
  };
  const link = (from, to, label) => {
    const found = edges.find((edge) => edge.from === from && edge.to === to && edge.label === label);
    if (found) {
      found.count += 1;
      return;
    }
    edges.push({ from, to, label, count: 1 });
  };

  const sessionNode = add({
    id: `session:${session.id}`,
    kind: "session",
    column: 0,
    label: session.title || session.id,
    sub: `${events.length} 事件`,
  });

  // 1. 会话里的每个 tool call 是一个节点；同一 call 的多次出现合并。
  const callOrder = [];
  for (const event of events) {
    for (const call of event.tool_calls || []) {
      const id = call.id || "";
      if (!id) continue;
      if (!callOrder.includes(id)) callOrder.push(id);
      const node = add({
        id: `tool:${id}`,
        kind: "tool",
        column: 1,
        label: call.name || "tool",
        sub: id,
        args: call.arguments || "",
      });
      if (node) link(sessionNode.id, node.id, "派发");
    }
  }

  // 2. 结果事件挂回对应的 tool 节点（参数在 call 上，结果在 result 上）。
  const results = new Map();
  for (const event of events) {
    const id = callIDOf(event);
    if (!id) continue;
    if (!results.has(id)) results.set(id, []);
    results.get(id).push(event);
  }

  // 3. 记录分两类：能对上 call 的，与对不上的（补账 / 外部程序 / 手工撤销）。
  const external = add({
    id: "external",
    kind: "external",
    column: 1,
    label: "无 call 的记录",
    sub: "补账 / 外部程序",
  });

  const recordNodes = [];
  for (const record of records) {
    const callId = record.call || "";
    const owner = callId && byId.has(`tool:${callId}`) ? `tool:${callId}` : external.id;
    const node = add({
      id: `seq:${record.seq}`,
      kind: "record",
      column: 2,
      label: `#${record.seq} ${shortKind(record)}`,
      sub: record.cmd || "",
      seq: record.seq,
    });
    if (!node) continue;
    recordNodes.push(record);
    link(owner, node.id, callId ? "写下" : "补记");
  }

  // 4. 路径节点；边上的数字是这条记录在这个路径上做了几个动作。
  for (const record of recordNodes) {
    for (const path of pathsOf(record)) {
      const node = add({
        id: `path:${path}`,
        kind: "path",
        column: 3,
        label: baseName(path),
        sub: path,
      });
      if (!node) continue;
      const ops = opCountOf(record, path);
      for (let i = 0; i < ops; i++) link(`seq:${record.seq}`, node.id, "触及");
    }
  }

  // 对不上链的 tool：图上要能看出来（声称了、没有记录）。
  const unmatchedCalls = callOrder.filter(
    (id) => !records.some((record) => matchesCall(record, id)),
  );
  for (const node of nodes) {
    if (node.kind !== "tool") continue;
    const callId = node.id.slice("tool:".length);
    if (unmatchedCalls.includes(callId)) node.unmatched = true;
  }

  const externalUsed = edges.some((edge) => edge.from === external.id);
  if (!externalUsed) {
    nodes.splice(nodes.indexOf(external), 1);
    byId.delete(external.id);
  }

  return {
    nodes,
    edges,
    stats: {
      records: recordNodes.length,
      calls: callOrder.length,
      unmatched: unmatchedCalls,
      paths: nodes.filter((node) => node.kind === "path").length,
    },
  };
}

// layout 把节点摆成四列。纯函数：给同样的输入永远得到同样的坐标。
//
// rowHeight 来自密度 token（--row-h），节点高度 = rowHeight + 16；行距也是
// 节点高度 + 16，所以三档密度只改间距与字号，不改列。
export function layout(graph, width, options = {}) {
  const safeWidth = Math.max(360, Number(width) || 0);
  const rowHeight = Number.isFinite(Number(options.rowHeight))
    ? Math.max(20, Math.min(40, Number(options.rowHeight)))
    : DEFAULT_ROW_HEIGHT;
  const nodeWidth = Math.max(110, safeWidth * EDGE_WIDTH_FRACTION);
  const nodeHeight = rowHeight + NODE_HEIGHT_EXTRA;
  const rowPitch = nodeHeight + ROW_GAP;
  const placed = [];
  const columns = [];

  for (const column of Array.from({ length: COLUMNS }, (_, i) => i)) {
    const inColumn = graph.nodes.filter((node) => node.column === column);
    const kept = inColumn.slice(0, MAX_PER_COLUMN);
    kept.forEach((node, row) => {
      placed.push({
        ...node,
        x: safeWidth * EDGE_FRACTIONS[column],
        y: ROW_TOP + row * rowPitch,
        w: nodeWidth,
        h: nodeHeight,
        overflow: inColumn.length - kept.length,
      });
    });
    columns.push({
      column,
      x: safeWidth * EDGE_FRACTIONS[column],
      w: nodeWidth,
      count: inColumn.length,
      kept: kept.length,
      overflow: inColumn.length - kept.length,
    });
  }
  const byId = new Map(placed.map((node) => [node.id, node]));
  const height = placed.reduce((max, node) => Math.max(max, node.y + node.h + 12), 60);

  const paths = [];
  for (const edge of graph.edges) {
    const from = byId.get(edge.from);
    const to = byId.get(edge.to);
    // 端点不在已放置节点里就不画：说不出来处的边不画。
    if (!from || !to) continue;
    const x1 = from.x + from.w;
    const y1 = from.y + from.h / 2;
    const x2 = to.x;
    const y2 = to.y + to.h / 2;
    const mid = (x1 + x2) / 2;
    paths.push({
      ...edge,
      x1,
      y1,
      x2,
      y2,
      d: `M${x1.toFixed(1)},${y1.toFixed(1)} C${mid.toFixed(1)},${y1.toFixed(1)} ${mid.toFixed(1)},${y2.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}`,
    });
  }
  return { nodes: placed, edges: paths, columns, width: safeWidth, height };
}

// mergeTimeline 把会话事件与链记录并成一条按时间排的线。
//
// 两类东西的「时间」不同源（会话是写入时刻，链是 append 时刻），但都在同一
// 台机器上；这里不假装它们能精确排序，只按数值排，并在行上标出来源。
export function mergeTimeline({ events = [], records = [] }, limit = 160) {
  const rows = [];
  for (const event of events) {
    rows.push({
      kind: "event",
      source: eventSource(event),
      time: eventTime(event.time),
      seq: Number.isFinite(Number(event.seq)) ? Number(event.seq) : null,
      label: eventLabel(event),
      detail: eventDetail(event),
      id: `event:${event.seq}`,
    });
  }
  for (const record of records) {
    rows.push({
      kind: "record",
      source: "actual",
      time: eventTime(record.at),
      seq: record.seq,
      label: `#${record.seq} ${shortKind(record)}`,
      detail: record.cmd || "",
      id: `seq:${record.seq}`,
    });
  }
  rows.sort((a, b) => a.time - b.time || (a.seq || 0) - (b.seq || 0));
  return rows.slice(-limit);
}

// eventSource 是四来源里的三个（链记录那边固定是「实际」）。
export function eventSource(event) {
  if (event.role === "user") return "user";
  if (event.type === "tool" || event.role === "tool") return "actual";
  if (event.type === "notice") return "derived";
  return "claim";
}

function eventLabel(event) {
  if (event.type === "todo") return "todo";
  if (event.type === "notice") return "通知";
  if (event.role === "user") return "用户";
  if (event.role === "tool") return event.tool_call_id || "工具结果";
  return "助手";
}

function eventDetail(event) {
  if (event.type === "todo") {
    const items = event.items || [];
    return `清单 ${items.length} 项`;
  }
  const text = String(event.content || "").replace(/\s+/g, " ").trim();
  return text.slice(0, 120);
}

// impactOf 回答「这个节点影响什么、被什么影响」。
//
// 只沿真实数据走：记录 → 路径 → 之后/之前触及这些路径的记录。
// 不猜「语义影响」，那是另一码事（需要引用图，现在没有）。
export function impactOf(selection, { records = [], events = [] } = {}) {
  const empty = { paths: [], earlier: [], later: [], calls: [], events: [] };
  if (!selection) return empty;

  if (selection.kind === "path") {
    const path = selection.id;
    const touching = records.filter((record) => pathsOf(record).includes(path));
    return {
      paths: [path],
      earlier: [],
      later: touching,
      calls: records.filter((r) => pathsOf(r).includes(path) && r.call).map((r) => r.call),
      events: [],
    };
  }

  if (selection.kind === "record") {
    const record = records.find((item) => item.seq === selection.seq);
    if (!record) return empty;
    const paths = pathsOf(record);
    const touched = (item) => pathsOf(item).some((path) => paths.includes(path));
    return {
      paths,
      earlier: records.filter((item) => item.seq < record.seq && touched(item)).slice(-5),
      later: records.filter((item) => item.seq > record.seq && touched(item)).slice(0, 5),
      calls: record.call ? [record.call] : [],
      events: events.filter((event) => callIDOf(event) && callIDOf(event) === record.call),
    };
  }

  if (selection.kind === "tool") {
    const callId = selection.id;
    const own = records.filter((record) => matchesCall(record, callId));
    const paths = [];
    for (const record of own) {
      for (const path of pathsOf(record)) if (!paths.includes(path)) paths.push(path);
    }
    const lastSeq = own.length ? own[own.length - 1].seq : 0;
    return {
      paths,
      earlier: [],
      later: records
        .filter(
          (record) =>
            record.seq > lastSeq &&
            paths.length &&
            pathsOf(record).some((path) => paths.includes(path)),
        )
        .slice(0, 5),
      calls: [callId],
      events: events.filter((event) => callIDOf(event) === callId),
    };
  }

  if (selection.kind === "session") {
    const calls = new Set();
    for (const event of events) for (const call of event.tool_calls || []) calls.add(call.id);
    const own = records.filter((record) => record.call && calls.has(record.call));
    const paths = [];
    for (const record of own) for (const path of pathsOf(record)) if (!paths.includes(path)) paths.push(path);
    return { paths, earlier: [], later: [], calls: [...calls], events: [] };
  }

  return empty;
}

// shortKind 把记录压成一个词。撤销记录优先（它才是「这条记录干了什么」）。
export function shortKind(record) {
  if (record.kind === "undo") {
    return (record.pairs || []).length ? "撤销" : "撤销";
  }
  const kinds = new Set();
  for (const pair of record.pairs || []) {
    const kind = String((pair.forward && pair.forward.kind) || "");
    if (kind.startsWith("fs.sed") || kind === "fs.splice") kinds.add("改");
    else if (kind === "fs.rm" || kind === "fs.unlink") kinds.add("删");
    else if (kind === "fs.mv") kinds.add("移");
    else if (kind === "fs.mkdir" || kind === "fs.rmdir") kinds.add("目录");
    else if (kind) kinds.add("写");
  }
  if (kinds.size === 0) return "空";
  return [...kinds].join("/");
}

export function baseName(path) {
  const parts = String(path || "").split("/");
  return parts[parts.length - 1] || path || "";
}
