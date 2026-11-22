





const COLUMNS = 4; 

const EDGE_FRACTIONS = [0.0, 0.28, 0.56, 0.84];
const EDGE_WIDTH_FRACTION = 0.16;
const ROW_GAP = 16;
const ROW_TOP = 18;
const MAX_PER_COLUMN = 12;
const DEFAULT_ROW_HEIGHT = 24;
const NODE_HEIGHT_EXTRA = 16;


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



export function opCountOf(record, path) {
  let count = 0;
  for (const pair of record.pairs || []) {
    const op = pair.forward || {};
    if ([op.path, op.src, op.dst].includes(path)) count++;
  }
  return count || 1;
}


function callIDOf(event) {
  return event.tool_call_id || (event.data && event.data.tool_call_id) || "";
}


export function eventTime(value) {
  if (typeof value === "number") return value;
  if (!value) return 0;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? parsed : 0;
}



export function matchesCall(record, callId) {
  return Boolean(record && callId) && record.call === callId;
}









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

  
  const results = new Map();
  for (const event of events) {
    const id = callIDOf(event);
    if (!id) continue;
    if (!results.has(id)) results.set(id, []);
    results.get(id).push(event);
  }

  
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
